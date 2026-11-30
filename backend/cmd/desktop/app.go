package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"luckytv/backend/internal/bootstrap"
	"luckytv/backend/internal/desktopstorage"
	"luckytv/backend/internal/model"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DesktopRuntimeConfig struct {
	BaseURL          string `json:"baseURL"`
	LaunchToken      string `json:"launchToken"`
	UIBootstrapToken string `json:"uiBootstrapToken"`
}

type DesktopApp struct {
	mu                      sync.RWMutex
	migrationMu             sync.Mutex
	workspaceLockMu         sync.Mutex
	cloudHandoffMu          sync.Mutex
	cloudHandoff            *desktopCloudHandoff
	migrating               bool
	migrationCancel         context.CancelFunc
	migrationProgress       desktopstorage.Progress
	referenceUploadProgress model.TaskReferenceProgress
	closing                 bool
	storageRoot             string
	dataDir                 string
	tempDir                 string
	wailsCtx                context.Context
	pendingSkillLink        string
	boot                    desktopBootAttempt
	openRuntime             func(ctx context.Context, dataDir string, onPhase func(phase, detail string)) (*bootstrap.Runtime, error)
	chooseSavePath          func(ctx context.Context, fileName string) (string, error)
	copyOwnedMedia          func(resourceID, destPath string) error
	copyEagleMedia          func(baseURL, itemID, destPath string) error
}

// Wails reflects every field type reachable from a bound object. Keeping the
// backend Runtime inside DesktopApp caused reflection to retain the legacy
// Service's entire exported compatibility surface. The registry keeps that runtime
// private to the host process while the bound object exposes only its tiny API.
var (
	desktopRuntimeRegistryMu sync.RWMutex
	desktopRuntimeRegistry   = make(map[*DesktopApp]*bootstrap.Runtime)
)

func (a *DesktopApp) runtime() *bootstrap.Runtime {
	desktopRuntimeRegistryMu.RLock()
	defer desktopRuntimeRegistryMu.RUnlock()
	return desktopRuntimeRegistry[a]
}

type desktopAssetHandler struct {
	app *DesktopApp
}

func newDesktopApp(dataDir string) *DesktopApp {
	return &DesktopApp{dataDir: dataDir}
}

func (a *DesktopApp) start(ctx context.Context) error {
	return a.startSingleflight(ctx)
}

func openDesktopRuntime(ctx context.Context, dataDir string) (*bootstrap.Runtime, error) {
	return openDesktopRuntimeWithPhase(ctx, dataDir, nil)
}

func openDesktopRuntimeWithPhase(ctx context.Context, dataDir string, onPhase func(phase, detail string)) (*bootstrap.Runtime, error) {
	listenAddr := strings.TrimSpace(os.Getenv("CANVAS_DESKTOP_BACKEND_ADDR"))
	if listenAddr == "" {
		listenAddr = "127.0.0.1:0"
	}
	runtime, err := bootstrap.Open(ctx, bootstrap.Config{
		Profile:         bootstrap.ProfileDesktop,
		DataDir:         dataDir,
		DatabaseDriver:  "sqlite",
		ListenAddr:      listenAddr,
		LaunchToken:     strings.TrimSpace(os.Getenv("CANVAS_DESKTOP_LAUNCH_TOKEN")),
		AutoMigrate:     true,
		ShutdownTimeout: 10 * time.Minute,
		OnBootPhase:     onPhase,
	})
	if err != nil {
		return nil, err
	}
	if err := runtime.Start(); err != nil {
		_ = runtime.Close(context.Background())
		return nil, err
	}
	// The DSH bridge is optional: it only lets DeepSeek Harness attach to this
	// workspace. A failure (for example a stale or foreign control socket) must
	// not stop the desktop from opening; the explicit --harness-runtime path
	// still fails because it checks that the bridge exists.
	if err := startDesktopHarness(runtime, dataDir); err != nil {
		log.Printf("DSH 桥接未启动，不影响桌面使用：%v", err)
	}
	return runtime, nil
}

func (a *DesktopApp) stop(ctx context.Context) error {
	a.clearCloudHandoff()
	a.mu.Lock()
	runtime := a.runtime()
	a.boot = desktopBootAttempt{
		state: DesktopStartupState{State: "idle", DataDir: a.dataDir},
	}
	if runtime == nil {
		a.clearUpdater()
		a.mu.Unlock()
		return nil
	}
	desktopRuntimeRegistryMu.Lock()
	delete(desktopRuntimeRegistry, a)
	desktopRuntimeRegistryMu.Unlock()
	a.clearUpdater()
	a.mu.Unlock()
	return closeDesktopRuntime(ctx, runtime)
}

func (a *DesktopApp) CloudSession(operation, payload string) (string, error) {
	a.mu.RLock()
	dataDir := a.dataDir
	a.mu.RUnlock()
	switch operation {
	case "read":
		return readCloudSession(dataDir)
	case "write":
		return "", writeCloudSession(dataDir, payload)
	case "clear":
		return "", clearCloudSession(dataDir)
	case "begin-handoff":
		return a.beginCloudHandoff(payload)
	case "poll-handoff":
		return a.pollCloudHandoff(payload)
	case "clear-handoff":
		a.clearCloudHandoff()
		return "", nil
	default:
		return "", errors.New("invalid cloud session operation")
	}
}

func validCloudAuthorizationURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Scheme == "https" && u.Host != "" && u.User == nil && u.RawQuery != "" && (u.Fragment == "" || u.Fragment == "wechat_redirect")
}

func (a *DesktopApp) OpenCloudAuthorizationURL(raw string) error {
	if !validCloudAuthorizationURL(raw) {
		return errors.New("invalid cloud authorization URL")
	}
	app, err := wailsApp()
	if err != nil {
		return err
	}
	return app.Browser.OpenURL(strings.TrimSpace(raw))
}

func (a *DesktopApp) OpenLuckyTVGitHub() error {
	app, err := wailsApp()
	if err != nil {
		return err
	}
	return app.Browser.OpenURL("https://github.com/glanderness/LuckyTV")
}

func (a *DesktopApp) OpenLuckyTVWebsite() error {
	app, err := wailsApp()
	if err != nil {
		return err
	}
	return app.Browser.OpenURL("https://luckytv.app/")
}

func (a *DesktopApp) OpenLuckyTVX() error {
	app, err := wailsApp()
	if err != nil {
		return err
	}
	return app.Browser.OpenURL("https://x.com/luckynoode")
}

func (a *DesktopApp) SaveOwnedMedia(fileName string, resourceID string) (bool, error) {
	return a.saveToChosenPath(fileName, func(path string) error {
		return a.copyMedia(resourceID, path)
	})
}

func (a *DesktopApp) SaveEagleMedia(fileName string, baseURL string, itemID string) (bool, error) {
	return a.saveToChosenPath(fileName, func(path string) error {
		return a.copyEagle(baseURL, itemID, path)
	})
}

func (a *DesktopApp) SaveOwnedArtifact(fileName string, data []byte) (bool, error) {
	return a.saveToChosenPath(fileName, func(path string) error {
		return bootstrap.WriteOwnedArtifact(path, data)
	})
}

func (a *DesktopApp) SaveOwnedArchive(fileName string, entries []bootstrap.OwnedArchiveEntry) (bool, error) {
	return a.saveToChosenPath(fileName, func(path string) error {
		runtime := a.runtime()
		if runtime == nil {
			return errors.New("本地后端尚未就绪")
		}
		ctx, err := a.dialogContext()
		if err != nil {
			return err
		}
		return runtime.WriteOwnedArchiveTo(ctx, entries, path)
	})
}

func (a *DesktopApp) saveToChosenPath(fileName string, write func(path string) error) (bool, error) {
	ctx, err := a.dialogContext()
	if err != nil {
		return false, err
	}
	path, err := a.promptSavePath(ctx, bootstrap.SanitizeSaveFileName(fileName))
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(path) == "" {
		return false, nil
	}
	if err := ctx.Err(); err != nil {
		return false, errors.New("应用已关闭，无法保存文件")
	}
	if err := write(path); err != nil {
		return false, err
	}
	return true, nil
}

func (a *DesktopApp) dialogContext() (context.Context, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.wailsCtx == nil {
		return nil, errors.New("应用尚未就绪，无法保存文件")
	}
	if err := a.wailsCtx.Err(); err != nil {
		return nil, errors.New("应用已关闭，无法保存文件")
	}
	return a.wailsCtx, nil
}

func (a *DesktopApp) promptSavePath(ctx context.Context, fileName string) (string, error) {
	a.mu.RLock()
	choose := a.chooseSavePath
	a.mu.RUnlock()
	if choose != nil {
		return choose(ctx, fileName)
	}
	app, err := wailsApp()
	if err != nil {
		return "", err
	}
	opts := mediaSaveDialogOptions(fileName, runtime.GOOS)
	return app.Dialog.SaveFileWithOptions(&opts).PromptForSingleSelection()
}

func mediaSaveDialogOptions(fileName, platform string) application.SaveFileDialogOptions {
	options := application.SaveFileDialogOptions{
		Filename: fileName,
		Title:    "保存文件",
	}
	// Native save panels use this filter to preserve the format when a user
	// renames a file. Let the panel resolve the extension before overwrite checks.
	if ext := filepath.Ext(fileName); (platform == "windows" || platform == "darwin") && len(ext) > 1 {
		options.Filters = []application.FileFilter{{
			DisplayName: strings.ToUpper(ext[1:]) + " 文件 (*" + ext + ")",
			Pattern:     "*" + ext,
		}}
	}
	return options
}

func (a *DesktopApp) copyMedia(resourceID, destPath string) error {
	a.mu.RLock()
	copyFn := a.copyOwnedMedia
	a.mu.RUnlock()
	if copyFn != nil {
		return copyFn(resourceID, destPath)
	}
	runtime := a.runtime()
	if runtime == nil {
		return errors.New("本地后端尚未就绪")
	}
	return runtime.CopyOwnedResourceTo(resourceID, destPath)
}

func (a *DesktopApp) copyEagle(baseURL, itemID, destPath string) error {
	a.mu.RLock()
	copyFn := a.copyEagleMedia
	a.mu.RUnlock()
	if copyFn != nil {
		return copyFn(baseURL, itemID, destPath)
	}
	runtime := a.runtime()
	if runtime == nil {
		return errors.New("本地后端尚未就绪")
	}
	return runtime.CopyEagleItemTo(baseURL, itemID, destPath)
}

// ServiceStartup is called by Wails v3 when the application starts. It replaces
// the v2 OnStartup hook and gives us the application-lifetime context.
func (a *DesktopApp) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.startup(ctx)
	return nil
}

func (a *DesktopApp) startup(ctx context.Context) {
	a.mu.Lock()
	a.wailsCtx = ctx
	a.mu.Unlock()
	if err := prepareDesktopApp(a); err != nil {
		log.Printf("启动本地后端失败: %v", err)
	}
}

func (a *DesktopApp) revealWindow() {
	window, err := mainWindow()
	if err != nil {
		return
	}
	window.UnMinimise()
	window.Show()
}

// shutdown is the Wails v3 OnShutdown hook. The variadic context keeps existing
// test callers compiling without exposing this as a bound service method.
func (a *DesktopApp) shutdown(_ ...context.Context) {
	a.mu.Lock()
	a.wailsCtx = nil
	a.closing = true
	if a.migrationCancel != nil {
		a.migrationCancel()
	}
	a.mu.Unlock()
	a.migrationMu.Lock()
	defer a.migrationMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := a.stop(ctx); err != nil {
		log.Printf("关闭本地后端失败: %v", err)
	}
}

// ServeHTTP is only attached to Wails' in-process AssetServer. It gives the
// WebView a binding-independent bootstrap path without exposing the token on
// the loopback HTTP listener. Keeping it separate from DesktopApp prevents
// Wails from trying to expose net/http internals as frontend bindings.
func (h desktopAssetHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Canvas snapshots created before the desktop API prefix was introduced may
	// still point media elements at `/resources/...`. Keep those snapshots
	// playable by routing the legacy path through the authenticated local API.
	if strings.HasPrefix(r.URL.Path, "/resources/") {
		request := r.Clone(r.Context())
		request.URL.Path = "/api" + r.URL.Path
		r = request
	}
	if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
		if !isTrustedDesktopAssetAPIRequest(r) {
			writeUntrustedDesktopOrigin(w)
			return
		}
		state := h.app.StartupState()
		if state.State == "idle" {
			state = h.app.ensureBootStarted()
		}
		if state.State == "ready" {
			if rt := h.app.runtime(); rt != nil {
				request := r.Clone(r.Context())
				request.RemoteAddr = "127.0.0.1:0"
				if host := strings.TrimPrefix(strings.TrimSuffix(rt.BaseURL(), "/api"), "http://"); host != "" {
					request.Host = host
				} else {
					request.Host = "127.0.0.1"
				}
				request.Header.Set("X-Desktop-Token", rt.LaunchToken())
				if uiToken := rt.UIBootstrapToken(); uiToken != "" && request.Header.Get("X-Luckytv-UI-Bootstrap") == "" && shouldInjectUIBootstrapToken(r) {
					request.Header.Set("X-Luckytv-UI-Bootstrap", uiToken)
				}
				rt.Handler().ServeHTTP(w, request)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusServiceUnavailable)
		if state.State == "starting" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"code":    http.StatusServiceUnavailable,
				"data":    nil,
				"msg":     "本地工作区正在启动",
				"reason":  "workspace_starting",
				"details": map[string]any{"phase": state.Phase, "detail": state.Detail},
			})
			return
		}
		msg := state.Error
		if msg == "" {
			msg = "本地工作区启动失败"
		}
		reason := state.Reason
		if reason == "" {
			reason = "workspace_start_failed"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code":    http.StatusServiceUnavailable,
			"data":    nil,
			"msg":     msg,
			"reason":  reason,
			"details": map[string]any{"phase": state.Phase},
		})
		return
	}
	if r.URL.Path != "/__desktop/runtime-config" || (r.Method != http.MethodGet && r.Method != http.MethodPost) {
		http.NotFound(w, r)
		return
	}
	if !isTrustedDesktopAssetAPIRequest(r) {
		writeUntrustedDesktopOrigin(w)
		return
	}
	var state DesktopStartupState
	if r.Method == http.MethodPost {
		state = h.app.RetryStartup()
	} else {
		state = h.app.StartupState()
		if state.State == "idle" {
			state = h.app.ensureBootStarted()
		}
	}
	if strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")) != "" && !shouldInjectUIBootstrapToken(r) {
		state.UIBootstrapToken = ""
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(state)
}

func writeUntrustedDesktopOrigin(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusForbidden)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"code":   http.StatusForbidden,
		"data":   nil,
		"msg":    "不受信任的页面来源无法访问本地接口",
		"reason": "untrusted_origin",
	})
}

func isTrustedDesktopAssetAPIRequest(r *http.Request) bool {
	secFetch := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site")))
	// same-origin：页面内 fetch；none：用户在窗口里直接导航/点击触发的顶层请求。
	// 其余取值（cross-site / same-site）说明请求来自别的站点，继续拒绝。
	switch secFetch {
	case "", "same-origin", "none":
	default:
		return false
	}
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" && !bootstrap.IsAllowedDesktopOrigin(origin) {
		return false
	}
	return true
}

func shouldInjectUIBootstrapToken(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin != "" && bootstrap.IsAllowedDesktopOrigin(origin) {
		return true
	}
	// 窗口自身的顶层导航（Sec-Fetch-Site: none）与同源 fetch 一样由产品页面发起，
	// 引导密钥要一并注入，否则刷新窗口后助手会话无法重新建立。
	switch strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))) {
	case "same-origin", "none":
		return true
	default:
		return false
	}
}
