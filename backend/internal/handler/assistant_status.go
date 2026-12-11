package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"luckytv/backend/internal/assistantruntime"
	"luckytv/backend/internal/localdiag"
)

// hostStartGrace 是宿主从拉起到健康的宽限期：这段时间里状态是「正在启动」而不是「不可达」。
const hostStartGrace = 20 * time.Second

// assistantStatusHandler 汇总助手可用性：模型解析、宿主探测、按需拉起/重启，
// 并附带本地诊断（宿主日志路径、最近一次启动错误）。诊断不含凭据与请求内容。
// 只在宿主缺失、模型未配置或宿主未就绪时返回机器可读 reason，不返回空回复。
func assistantStatusHandler(host *assistantruntime.Host, opsURL, launchToken func(*gin.Context) string) func(*gin.Context) {
	withDiagnostics := func(fields gin.H) gin.H {
		if path := host.LogPath(); path != "" {
			fields["logPath"] = path
		}
		if err := host.State().LastError; err != nil {
			fields["detail"] = err.Error()
		}
		return fields
	}
	// respond 记录一次判定再返回：界面出现“助手没有启动成功”时可以回看
	// 当时是模型未配置、启动失败还是探测不可达（写入数据目录 logs/assistant-status.jsonl）。
	respond := func(c *gin.Context, available bool, reason string, extra gin.H) {
		fields := gin.H{"available": available}
		if reason != "" {
			fields["reason"] = reason
		}
		for key, value := range extra {
			fields[key] = value
		}
		state := host.State()
		record := map[string]any{
			"available": available,
			"reason":    reason,
			"running":   state.Running,
			"endpoint":  state.Endpoint != "",
			"logPath":   host.LogPath(),
		}
		if !state.LaunchedAt.IsZero() {
			record["launchedAt"] = state.LaunchedAt.Format(time.RFC3339)
		}
		if state.LastError != nil {
			record["lastError"] = state.LastError.Error()
		}
		localdiag.RecordAssistantStatus(record)
		ok(c, withDiagnostics(fields))
	}
	unavailable := func(c *gin.Context, reason string) {
		respond(c, false, reason, nil)
	}
	return func(c *gin.Context) {
		if host == nil {
			unavailable(c, "host_unreachable")
			return
		}
		provider, reason := host.ResolveProvider()
		if reason != "" {
			unavailable(c, reason)
			return
		}
		modelInfo := gin.H{"id": provider.Model, "channelId": provider.ChannelID, "channelName": provider.ChannelName}
		health := host.Probe(c.Request.Context())
		state := host.State()
		if health.OK {
			if state.Fingerprint != "" && state.Fingerprint != provider.Fingerprint() {
				if health.Busy {
					respond(c, false, "host_busy", gin.H{"model": gin.H{"id": health.Model}})
					return
				}
				if err := host.Restart(provider, opsURL(c), launchToken(c)); err != nil {
					unavailable(c, "host_start_failed")
					return
				}
				respond(c, false, "host_starting", gin.H{"model": modelInfo})
				return
			}
			respond(c, true, "", gin.H{"model": modelInfo})
			return
		}
		if state.Running {
			// 探测超时或失败不是空闲证据，不能授权杀掉仍在跑的子进程。
			// 用户显式 POST /assistant/host/restart 才是重试。
			if time.Since(state.LaunchedAt) < hostStartGrace {
				respond(c, false, "host_starting", gin.H{"model": modelInfo})
				return
			}
			respond(c, false, "host_unreachable", gin.H{"model": modelInfo})
			return
		}
		launched, err := host.Ensure(provider, opsURL(c), launchToken(c), true)
		if err != nil {
			respond(c, false, "host_start_failed", gin.H{"model": modelInfo})
			return
		}
		if launched || (state.Running && time.Since(state.LaunchedAt) < hostStartGrace) {
			respond(c, false, "host_starting", gin.H{"model": modelInfo})
			return
		}
		respond(c, false, "host_unreachable", gin.H{"model": modelInfo})
	}
}
