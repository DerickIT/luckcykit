package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	httptransport "luckytv/backend/internal/transport/http"
)

func newUISessionTestRouter(t *testing.T, env *assistantTestEnv, desktopTrust func(*http.Request) bool) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RuntimeDependenciesMiddleware(RuntimeDependencies{DesktopTrust: desktopTrust}))
	RegisterAgentUISessionRoutes(router.Group("/api"), env.service, newUISessionStore(), desktopTrust)
	// 桌面形态由组合根装启动令牌中间件：只有它会把「令牌校验通过」写进请求上下文，
	// 受信任桌面来源才成立；测试必须走同一条链路。
	return httptransport.RequireLaunchToken("launch")(router)
}

func postUISession(t *testing.T, router http.Handler, origin string, headers map[string]string) (int, map[string]any) {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:18090/api/assistant/ui-session", nil)
	request.Host = "127.0.0.1:18090"
	request.RemoteAddr = "127.0.0.1:23456"
	request.Header.Set("Origin", origin)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	var body map[string]any
	if recorder.Body.Len() > 0 {
		_ = json.Unmarshal(recorder.Body.Bytes(), &body)
	}
	return recorder.Code, body
}

// 凭据隔离：桌面组合凭据（启动令牌 + UI 引导凭据）才是身份。
// 只有 Origin、或只有其中一枚凭据，都不得签发 UI 会话。
func TestUISessionRequiresComposedDesktopTrust(t *testing.T) {
	t.Setenv("LUCKYTV_UI_BOOTSTRAP", "")
	env := newAssistantTestEnv(t, nil)
	trust := func(r *http.Request) bool {
		return r.Header.Get("X-Desktop-Token") == "launch" && r.Header.Get("X-Luckytv-UI-Bootstrap") == "ui"
	}
	router := newUISessionTestRouter(t, env, trust)

	for _, tc := range []struct {
		name    string
		headers map[string]string
	}{
		{"origin-only", nil},
		{"launch-only", map[string]string{"X-Desktop-Token": "launch"}},
		{"bootstrap-only", map[string]string{"X-Luckytv-UI-Bootstrap": "ui"}},
		{"foreign-pair", map[string]string{"X-Desktop-Token": "launch", "X-Luckytv-UI-Bootstrap": "other"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, body := postUISession(t, router, "http://wails.localhost", tc.headers)
			if code != http.StatusForbidden {
				t.Fatalf("%s 不应签发会话，得到 %d %v", tc.name, code, body)
			}
			if _, ok := body["reason"].(string); !ok {
				t.Fatalf("%s 应返回机器可读原因: %v", tc.name, body)
			}
		})
	}

	code, body := postUISession(t, router, "http://wails.localhost", map[string]string{
		"X-Desktop-Token": "launch", "X-Luckytv-UI-Bootstrap": "ui",
	})
	if code != http.StatusOK {
		t.Fatalf("组合凭据应签发会话: %d %v", code, body)
	}
	data, _ := body["data"].(map[string]any)
	if token, _ := data["token"].(string); token == "" {
		t.Fatalf("未返回会话令牌: %v", body)
	}
	bootstrap, _ := data["bootstrap"].(map[string]any)
	if desktopShell, _ := bootstrap["desktopShell"].(bool); !desktopShell {
		t.Fatalf("应标记为 desktopShell: %v", body)
	}
}

// 拒绝时必须能自查：响应带 denyReason/origin/host，而不是只有一句用户语。
func TestUISessionRejectionCarriesDiagnostics(t *testing.T) {
	t.Setenv("LUCKYTV_UI_BOOTSTRAP", "")
	env := newAssistantTestEnv(t, nil)
	router := newUISessionTestRouter(t, env, nil)

	// 带上启动令牌，确保请求真的走到来源校验这一层，而不是被令牌中间件提前挡下。
	code, body := postUISession(t, router, "https://evil.example", map[string]string{"X-Desktop-Token": "launch"})
	if code != http.StatusForbidden {
		t.Fatalf("外部来源应被拒绝，得到 %d %v", code, body)
	}
	details, _ := body["details"].(map[string]any)
	if denyReason, _ := details["denyReason"].(string); denyReason != "origin_not_allowed" {
		t.Fatalf("应说明拒绝原因，得到 %v", body)
	}
	if origin, _ := details["origin"].(string); origin != "https://evil.example" {
		t.Fatalf("应回显来源，得到 %v", body)
	}
}
