package bootstrap

import (
	"net/http"
	"testing"
)

// 开发态由 Vite 代理 /api，changeOrigin 会把 Host 改写成后端地址，
// 但浏览器发出的 Origin 仍是本机前端地址。桌面壳的启动令牌 + UI 引导密钥
// 必须配合 LUCKYTV_ALLOWED_ORIGINS 才能进入操作层，否则助手与画布提交一律 403。
func TestOpsAcceptsDesktopTokensFromAllowedDevOrigin(t *testing.T) {
	t.Setenv("LUCKYTV_UI_BOOTSTRAP", "")
	t.Setenv("LUCKYTV_ALLOWED_ORIGINS", "http://127.0.0.1:3000,http://localhost:3000")
	harness := newDesktopHarness(t)

	listing := harness.call(requestOptions{
		method:      "GET",
		path:        "/ops",
		origin:      "http://127.0.0.1:3000",
		launchToken: harness.rt.LaunchToken(),
		uiBootstrap: harness.rt.UIBootstrapToken(),
	})
	if listing.Code != http.StatusOK {
		t.Fatalf("受信任桌面界面应能列出操作，得到 %d %s", listing.Code, listing.Body.String())
	}
}

// 不配置 allowlist 时，开发态 Origin 与改写后的 Host 不同源，
// 操作层必须继续拒绝。
func TestOpsRejectsDevOriginWithoutAllowlist(t *testing.T) {
	t.Setenv("LUCKYTV_UI_BOOTSTRAP", "")
	t.Setenv("LUCKYTV_ALLOWED_ORIGINS", "")
	harness := newDesktopHarness(t)

	listing := harness.call(requestOptions{
		method:      "GET",
		path:        "/ops",
		origin:      "http://127.0.0.1:3000",
		launchToken: harness.rt.LaunchToken(),
		uiBootstrap: harness.rt.UIBootstrapToken(),
	})
	if listing.Code != http.StatusForbidden {
		t.Fatalf("未放行的开发 Origin 必须被拒绝，得到 %d %s", listing.Code, listing.Body.String())
	}
}
