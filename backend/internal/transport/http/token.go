package httptransport

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

const LaunchTokenHeader = "X-Desktop-Token"

type desktopAuthenticatedKey struct{}

// DesktopAuthenticated can only be set after the launch credential was verified.
func DesktopAuthenticated(r *http.Request) bool {
	trusted, _ := r.Context().Value(desktopAuthenticatedKey{}).(bool)
	return trusted
}

func NewLaunchToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}

func RequireLaunchToken(token string) func(http.Handler) http.Handler {
	want := []byte(token)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodOptions || r.URL.Path == "/api/health/live" {
				next.ServeHTTP(w, r)
				return
			}
			got := []byte(r.Header.Get(LaunchTokenHeader))
			if len(want) == 0 || len(got) != len(want) || subtle.ConstantTimeCompare(got, want) != 1 {
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusForbidden)
				_ = json.NewEncoder(w).Encode(map[string]any{
					"code":   http.StatusForbidden,
					"data":   nil,
					"msg":    "桌面运行时授权无效",
					"reason": "desktop_token_required",
				})
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), desktopAuthenticatedKey{}, true)))
		})
	}
}

// MarkDesktopAuthenticated 只做“凭据校验后标记”，不强制所有请求都带令牌。
// 开发态桌面（Wails 窗口 + 独立后端）由启动脚本把同一枚令牌交给后端与客户端：
// 带对令牌的请求按受信任桌面 UI 处理（可接受 Wails origin），其余请求照常走同源判断。
// 校验失败不改写上下文，也不拒绝请求，避免把浏览器开发模式挡在外面。
func MarkDesktopAuthenticated(token string) func(http.Handler) http.Handler {
	want := []byte(token)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(want) > 0 {
				got := []byte(r.Header.Get(LaunchTokenHeader))
				if len(got) == len(want) && subtle.ConstantTimeCompare(got, want) == 1 {
					r = r.WithContext(context.WithValue(r.Context(), desktopAuthenticatedKey{}, true))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
