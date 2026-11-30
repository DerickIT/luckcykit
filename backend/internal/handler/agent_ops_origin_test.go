package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	httptransport "luckytv/backend/internal/transport/http"
)

func TestIsLoopbackRequestOriginRules(t *testing.T) {
	cases := []struct {
		name    string
		host    string
		remote  string
		origin  string
		allowed string
		want    bool
	}{
		{"no origin", "127.0.0.1:18090", "127.0.0.1:5555", "", "", true},
		{"same origin", "127.0.0.1:18090", "127.0.0.1:5555", "http://127.0.0.1:18090", "", true},
		{"other loopback port", "127.0.0.1:18090", "127.0.0.1:5555", "http://127.0.0.1:9999", "", false},
		{"fake localhost subdomain", "127.0.0.1:18090", "127.0.0.1:5555", "http://localhost.attacker.example", "", false},
		{"allowed product origin", "127.0.0.1:18090", "127.0.0.1:5555", "https://app.luckytv.local", "https://app.luckytv.local", true},
		{"non loopback remote", "127.0.0.1:18090", "10.0.0.9:5555", "", "", false},
		{"non loopback host", "evil.example:80", "127.0.0.1:5555", "", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("LUCKYTV_ALLOWED_ORIGINS", tc.allowed)
			req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+"/api/ops", nil)
			req.Host = tc.host
			req.RemoteAddr = tc.remote
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if got := isLoopbackRequest(req); got != tc.want {
				t.Fatalf("isLoopbackRequest=%v want %v", got, tc.want)
			}
		})
	}
}

// Wails 窗口来源本身不构成身份：Origin 由页面决定，任何本机页面都能声称自己是窗口。
// 只有「已通过桌面启动令牌校验」的 Wails 来源才放行，其余一律拒绝。
func TestWailsOriginRequiresAuthenticatedDesktopTransport(t *testing.T) {
	t.Setenv("LUCKYTV_ALLOWED_ORIGINS", "")
	t.Setenv("CANVAS_BACKEND_DATA_DIR", "")
	desktopOrigins := []string{"wails://wails", "http://wails.localhost", "https://wails.localhost", "http://WAILS.LOCALHOST"}
	foreignOrigins := []string{"wails://attacker", "https://evil.example", "http://wails.localhost.attacker.example", "null", "http://wails.localhost:8080"}
	for _, origin := range append(append([]string{}, desktopOrigins...), foreignOrigins...) {
		for _, token := range []string{"", "wrong", "test-desktop-token"} {
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:54321/api/assistant/ui-session", nil)
			req.RemoteAddr = "127.0.0.1:12345"
			req.Header.Set("Origin", origin)
			req.Header.Set(httptransport.LaunchTokenHeader, token)
			if isLoopbackRequest(req) {
				t.Fatalf("origin=%s 未校验令牌就放行", origin)
			}
			accepted := false
			httptransport.RequireLaunchToken("test-desktop-token")(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				accepted = isLoopbackRequest(r)
			})).ServeHTTP(httptest.NewRecorder(), req)
			want := token == "test-desktop-token" && (origin == "wails://wails" || isDesktopShellOrigin(origin))
			if accepted != want {
				t.Fatalf("origin=%s token-present=%v accepted=%v want=%v", origin, token != "", accepted, want)
			}
		}
	}
}

// 桌面来源也必须建立在回环连接上：远程主机伪造 Origin 头没有任何意义。
func TestDesktopShellOriginRequiresLoopbackTransport(t *testing.T) {
	t.Setenv("LUCKYTV_ALLOWED_ORIGINS", "")
	t.Setenv("CANVAS_BACKEND_DATA_DIR", "")
	for _, tc := range []struct{ host, remote string }{
		{"127.0.0.1:54321", "10.1.2.3:5555"},
		{"192.168.1.10:54321", "127.0.0.1:5555"},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:54321/api/assistant/ui-session", nil)
		req.Host = tc.host
		req.RemoteAddr = tc.remote
		req.Header.Set("Origin", "http://wails.localhost")
		if isLoopbackRequest(req) {
			t.Fatalf("host=%s remote=%s must not be trusted", tc.host, tc.remote)
		}
	}
}

// 开发态前端经 Vite 代理：Host 被改写成后端地址，原始主机名在 X-Forwarded-Host 里。
// 只接受“转发主机也是本机”的同源，避免代理头被用来放行外部来源。
func TestIsLoopbackRequestAcceptsLoopbackForwardedHost(t *testing.T) {
	t.Setenv("LUCKYTV_ALLOWED_ORIGINS", "")
	t.Setenv("CANVAS_BACKEND_DATA_DIR", "")
	build := func(origin, forwarded, host string) *http.Request {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/api/assistant/status", nil)
		req.Host = host
		req.RemoteAddr = "127.0.0.1:5555"
		req.Header.Set("Origin", origin)
		req.Header.Set("X-Forwarded-Host", forwarded)
		return req
	}
	if !isLoopbackRequest(build("http://127.0.0.1:3000", "127.0.0.1:3000", "127.0.0.1:8080")) {
		t.Fatal("本机转发主机应视为同源")
	}
	if isLoopbackRequest(build("https://evil.example", "https://evil.example", "127.0.0.1:8080")) {
		t.Fatal("非本机转发主机不得放行")
	}
	if isLoopbackRequest(build("http://127.0.0.1:3000", "127.0.0.1:4000", "127.0.0.1:8080")) {
		t.Fatal("转发主机与 Origin 不一致时不得放行")
	}
}
