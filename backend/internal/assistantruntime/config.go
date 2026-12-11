package assistantruntime

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const hostConfigFile = "agent_config.json"

// HostConfig 记录当前使用的文本模型与宿主启动命令；由本机用户在设置里配置。
type HostConfig struct {
	Model       string   `json:"model"`
	HostCommand string   `json:"hostCommand"`
	HostArgs    []string `json:"hostArgs,omitempty"`
	UpdatedAt   string   `json:"updatedAt,omitempty"`
}

// EffectiveConfig 依次取：数据目录里的本机配置 → 随包 agent-host → 仓库源码里的 agent-host。
// 源码形态（go run / go test / 直接 go build 的开发二进制）没有随包布局，
// 未命中前两级时从工作目录向上找仓库的 agent-host，避免开发态出现「助手不可用」。
func (h *Host) EffectiveConfig() (HostConfig, bool) {
	config, configured := readHostConfig(h.dataDir())
	if strings.TrimSpace(config.HostCommand) == "" {
		if bundled := BundledConfig(h.executablePath(), h.goos()); bundled.HostCommand != "" {
			config.HostCommand = bundled.HostCommand
			config.HostArgs = bundled.HostArgs
			configured = true
		}
	}
	if h != nil && h.opts.SourceFallback && strings.TrimSpace(config.HostCommand) == "" {
		lookPath := h.opts.LookPath
		if lookPath == nil {
			lookPath = exec.LookPath
		}
		// 先看工作目录（go run 的常规形态），再看可执行文件所在目录
		// （构建到仓库内的开发二进制，工作目录可能已经不在仓库里）。
		for _, start := range h.sourceSearchRoots() {
			if source, ok := SourceHostConfig(start, lookPath); ok {
				config.HostCommand = source.HostCommand
				config.HostArgs = source.HostArgs
				configured = true
				break
			}
		}
	}
	return config, configured
}

// sourceSearchRoots 是源码回退的搜索起点：工作目录，其次是宿主可执行文件所在目录。
func (h *Host) sourceSearchRoots() []string {
	roots := make([]string, 0, 2)
	if cwd, err := os.Getwd(); err == nil {
		roots = append(roots, cwd)
	}
	if executable := h.executablePath(); executable != "" {
		roots = append(roots, filepath.Dir(executable))
	}
	return roots
}

// SourceHostConfig 解析仓库源码里的 agent-host：工作目录（或其中一层父目录）必须是
// 带 backend/go.mod 的仓库根，且存在 agent-host/server.mjs；运行时用 PATH 上的 node，
// 其次 bun。打包形态先命中 BundledConfig，不会走到这里，也不会因为用户目录里
// 恰好有个 agent-host 目录就被当成宿主。
func SourceHostConfig(cwd string, lookPath func(string) (string, error)) (HostConfig, bool) {
	entry := findRepoAgentHost(cwd)
	if entry == "" {
		return HostConfig{}, false
	}
	for _, runtimeName := range []string{"node", "bun"} {
		path, err := lookPath(runtimeName)
		if err != nil || strings.TrimSpace(path) == "" {
			continue
		}
		return HostConfig{HostCommand: path, HostArgs: []string{entry}}, true
	}
	return HostConfig{}, false
}

// findRepoAgentHost 自 cwd 逐级向上查找「仓库根 + agent-host/server.mjs」。
func findRepoAgentHost(cwd string) string {
	dir, err := filepath.Abs(cwd)
	if err != nil {
		return ""
	}
	// 允许 8 层：构建到 backend/cmd/desktop/build/bin 的开发二进制也在其中。
	for depth := 0; depth <= 8; depth++ {
		if isFile(filepath.Join(dir, "backend", "go.mod")) && isFile(filepath.Join(dir, "agent-host", "server.mjs")) {
			return filepath.Join(dir, "agent-host", "server.mjs")
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func (h *Host) WriteConfig(config HostConfig) error {
	return writeHostConfig(h.dataDir(), config)
}

func readHostConfig(dataDir string) (HostConfig, bool) {
	raw, err := os.ReadFile(filepath.Join(dataDir, hostConfigFile))
	if err != nil {
		return HostConfig{}, false
	}
	var config HostConfig
	if json.Unmarshal(raw, &config) != nil {
		return HostConfig{}, false
	}
	return config, true
}

func writeHostConfig(dataDir string, config HostConfig) error {
	encoded, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dataDir, ".agent-config-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(encoded); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, filepath.Join(dataDir, hostConfigFile))
}

// BundledConfig 从可执行文件布局解析随包 Node 运行时。
// 桌面两种布局都直接执行 Node；Windows 不能依赖 POSIX shell。
func BundledConfig(executable, goos string) HostConfig {
	if strings.TrimSpace(executable) == "" {
		return HostConfig{}
	}
	root := filepath.Join(filepath.Dir(executable), "..", "Resources", "agent-host")
	node := filepath.Join(root, "runtime", "bin", "node")
	if goos == "linux" {
		root = filepath.Join(filepath.Dir(executable), "agent-host")
		node = filepath.Join(root, "runtime", "bin", "node")
	}
	if goos == "windows" {
		root = filepath.Join(filepath.Dir(executable), "agent-host")
		node = filepath.Join(root, "runtime", "node.exe")
	}
	entry := filepath.Join(root, "server.mjs")
	for _, file := range []string{node, entry} {
		if info, err := os.Stat(file); err != nil || info.IsDir() {
			return HostConfig{}
		}
	}
	return HostConfig{HostCommand: node, HostArgs: []string{entry}}
}

// BundledNpmCommand returns the bundled node with the npm CLI shipped next to
// it, or nil when the layout carries no npm (developer runs use npm on PATH).
func BundledNpmCommand(executable, goos string) []string {
	node := BundledConfig(executable, goos).HostCommand
	if node == "" {
		return nil
	}
	cli := filepath.Join(filepath.Dir(node), "..", "lib", "node_modules", "npm", "bin", "npm-cli.js")
	if goos == "windows" {
		cli = filepath.Join(filepath.Dir(node), "node_modules", "npm", "bin", "npm-cli.js")
	}
	if info, err := os.Stat(cli); err != nil || info.IsDir() {
		return nil
	}
	return []string{node, cli}
}
