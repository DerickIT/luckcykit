// Package localdiag 记录本机同源/跨域拒绝的请求，便于桌面形态自查
// “助手/操作层为什么不可用”。只写数据目录下的诊断文件，不记录
// Cookie、令牌值或请求体。
package localdiag

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	httptransport "luckytv/backend/internal/transport/http"
)

// RecordRejectedRequest 追加一行拒绝记录到 <CANVAS_BACKEND_DATA_DIR>/logs/rejected-requests.jsonl。
// 未设置数据目录或运行在 go test 二进制时是 no-op。
func RecordRejectedRequest(r *http.Request, reason string) {
	if r == nil {
		return
	}
	dir := os.Getenv("CANVAS_BACKEND_DATA_DIR")
	if dir == "" || runningUnderGoTest() {
		return
	}
	forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-Host"))
	line, err := json.Marshal(map[string]any{
		"at":              time.Now().Format(time.RFC3339),
		"reason":          reason,
		"method":          r.Method,
		"path":            r.URL.Path,
		"host":            r.Host,
		"forwardedHost":   forwarded,
		"origin":          r.Header.Get("Origin"),
		"remoteAddr":      r.RemoteAddr,
		"hasDesktopToken": r.Header.Get(httptransport.LaunchTokenHeader) != "",
	})
	if err != nil {
		return
	}
	writeLine(filepath.Join(dir, "logs", "rejected-requests.jsonl"), line)
}

// writeLine 追加一行；文件超过 1 MB 时保留上一份，避免诊断文件无限增长。
func writeLine(path string, line []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	if info, statErr := os.Stat(path); statErr == nil && info.Size() > 1<<20 {
		_ = os.Rename(path, path+".1")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	_, _ = file.Write(append(line, '\n'))
}

// RecordAssistantStatus 记录一次助手状态判定：界面显示“助手没有启动成功”时，
// 用这份文件回看当时是模型未配置、宿主启动失败还是探测不可达。
func RecordAssistantStatus(fields map[string]any) {
	if runningUnderGoTest() {
		return
	}
	dir := os.Getenv("CANVAS_BACKEND_DATA_DIR")
	if dir == "" {
		return
	}
	fields["at"] = time.Now().Format(time.RFC3339)
	line, err := json.Marshal(fields)
	if err != nil {
		return
	}
	writeLine(filepath.Join(dir, "logs", "assistant-status.jsonl"), line)
}

// 测试二进制（go test 生成的 *.test / *.test.exe）不应把夹具请求写进真实数据目录。
func runningUnderGoTest() bool {
	name := strings.ToLower(os.Args[0])
	return strings.HasSuffix(name, ".test") || strings.HasSuffix(name, ".test.exe")
}
