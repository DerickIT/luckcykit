# 声明式插件的模型目录

- 编号：`006`
- 状态：实施中
- 负责人：待确认
- 创建时间：2026-11-29
- 关联 Issue / PR：无

## 1. 背景与问题

声明式插件只描述生成请求，用户必须手动填写模型 ID。Ollama 等本机服务已经有 `/api/tags` 这类模型列表接口，但通用 `/models` 目录只认 OpenAI `data` 和 Gemini `models` 形状，并且强制要求 API Key；无鉴权的本机服务因此无法直接读取模型。

## 2. 目标与非目标

### 目标

- 插件 manifest 可以用 `models` 声明目录请求，用 `modelsResponse` 把任意响应映射成模型 ID、显示名和能力。
- 「读取模型」对声明式插件走插件自己的目录合同，不要求 API Key，返回项与现有目录接口相同。
- Ollama 插件默认可以读取本机模型列表，同时保留手动添加模型 ID。

### 非目标

- 不替代 JS 插件的 `models(ctx)`。
- 不把模型目录响应扩展成任意参数、价格或媒体能力描述。
- 不自动为所有内置插件补 `models`；没有目录接口的协议继续手动添加模型。

## 3. 用户场景与需求

- 作为使用 Ollama 的本地创作者，我希望点「读取模型」直接看到本机已拉取的模型，而不是手抄模型 ID。
- 作为插件作者，我希望用 JSON 描述已有模型列表接口，不用为此写 JS 模块。

## 4. 范围与边界

- 涉及模块：`backend/internal/protocol`（manifest 合同与解析）、`backend/internal/generation`（目录请求与错误分类）、`plugin-packages`（生成器与 Ollama 包）、插件文档与 SDK 类型。
- 权限与数据归属：沿用渠道读取权限；目录请求由本地后端发起，密钥和 Header 不进入浏览器 URL。
- 明确不改变的现有行为：通用 OpenAI/Gemini 目录、JS 插件 `models()`、手动添加模型 ID 和任务生成流程。

## 5. 验收标准

- [ ] Given 插件声明了 `models` 和 `modelsResponse`，当用户点「读取模型」，则后端按声明请求并返回 `id`、`displayName`、`modelType`。
- [ ] Given 插件没有声明目录能力，当用户读取模型，则继续走通用 `/models` 或返回 `catalog_unsupported`。
- [ ] Given 渠道地址被出站策略拒绝，当用户读取模型，则返回 `catalog_address_invalid`（400），而不是网络失败。
- [ ] Given 插件目录表达式配置错误，当用户读取模型，则返回 `catalog_config_invalid`（502）。
- [ ] Given Ollama 服务返回 `{"models":[...]}`，当用户读取模型，则列表按 ID 去重排序，且请求不带 Authorization。

## 6. 约束与决策

- 已确认决策：目录能力放在 provider 级 `models` / `modelsResponse`；`ParseModelCatalog` 唯一负责能力缺省和去重；目录请求与通用目录共用 25 秒超时和地址策略。
- 兼容性/迁移约束：`models` 为可选字段，旧 manifest 不变；`apiVersion` 仍按现有 v2/v3 规则校验；生成器全量运行时只升级可安全生成的包，已提交的更高版本、API 版本或同版本手工合同保持不变，避免降级。
- 安全约束：沿用 `outbound.ValidateOutboundURL`，禁止 URL 凭据；日志不写密钥。

## 7. 技术方案

### 职责与数据流

`POST /ai/models` → `generation.FetchChannelModelCatalog` → 解析 `protocol` 得到的 adapter：JS 插件走 `ModuleProvider.models()`，声明式插件走 `ModelCatalogAdapter.BuildModelCatalog` / `ParseModelCatalog`；否则走通用 `modelcatalog.LoadChannelModelCatalog`。宿主负责出站、超时、错误分类和响应形状。

### API / 数据 / 配置变更

- API：`POST /ai/models` 行为扩展，新增 `catalog_config_invalid` 失败原因。
- 数据库迁移：无。
- 配置与部署：无新增环境变量。
- 文档：插件接入文档、HTTP API 文档、manifest schema、插件 SDK 类型、Ollama 插件文档。

### 失败、权限和恢复

地址拒绝返回 400 `catalog_address_invalid`；上游 HTTP 错误沿用 `ChannelModelsUpstreamError`；超时返回 504；回调解析失败返回 502 `catalog_response_invalid`；manifest 构建失败返回 502 `catalog_config_invalid`。目录读取失败不影响手动添加模型或已有模型生成。

## 8. 实施任务

- [x] 探查现有调用链与测试
- [x] 实现服务端目录合同与错误分类
- [x] 更新 Ollama 插件与生成器
- [x] 更新测试与文档
- [ ] 执行真实 Ollama 端到端验收

## 9. 验证计划与结果

| 验证项 | 结果 | 证据/说明 |
| --- | --- | --- |
| 自动化测试 | 通过 | `go test ./internal/protocol/ ./internal/generation/ -count=1`，1141 passed |
| 构建/静态检查 | 通过 | `go build ./...`、`cd web && bun run build`、`node scripts/structure-budget.mjs`、`node scripts/deadcode-budget.mjs`、`git diff --check` |
| 手工/端到端验收 | 未执行 | 需要本机 Ollama 服务；当前以 httptest 夹具验证 `/api/tags` 与 `/api/chat` 路径 |
| 安全与数据检查 | 通过（静态） | 目录请求复用 `outbound.ValidateOutboundURL`、25 秒超时和既有出站 Header 清洗；错误响应不写入密钥 |

## 10. 风险与开放问题

- 风险：声明式目录目前只映射 ID、显示名和能力，不能表达价格、参数或媒体能力；需要这些信息的协议仍应写 JS 或走通用目录。
- 缓解措施：保持 `modelsResponse` 可选字段最小化，后续按真实插件需求扩展。声明式目录与 JS 插件一样视为权威模型列表，不叠加宿主静态附加模型；需要附加模型时由插件自己列出。
- 开放问题：其他声明式插件是否应逐步补充 `models`。

## 11. 变更记录

| 日期 | 变更 | 原因/决策 |
| --- | --- | --- |
| 2026-11-29 | 初稿 | 声明式插件模型目录实现 |
