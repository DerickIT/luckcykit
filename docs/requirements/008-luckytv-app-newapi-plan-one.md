# `luckytv.app` 自建 NewAPI 方案一与分阶段实施

- 编号：`008`
- 状态：已批准；工程实现、真实外部服务联调和生产验收尚未完成
- 创建时间：2026-11-29
- 关联需求：[004 云服务生产闭环与 OneAPI 托管模型](004-cloud-hosted-model-oneapi.md) · [005 微信云账户、点数与 API Token 生产闭环](005-wechat-cloud-production.md) · [002 当前产品需求基线](002-current-product-baseline.md)
- 关联设计：[云服务架构](../technical/cloud-service-architecture.md) · [云服务技术设计](../technical/cloud-service.md) · [云服务中的 Agent 与 Skills](../skills/cloud-service-skills.md)

## 1. 背景与目标

LuckyTV 当前是本地优先的创作工作台。本地 workspace、画布、项目、素材、任务和 BYOK 模型渠道可以独立运行；仓库同时已有 `backend/internal/cloud` 的云服务基础，包括云账号、会话、API Token、点数账本、模型目录和托管文本任务切片。这些代码和 fake/行为测试尚未代表真实公网云服务已经上线。

本记录固化后续建设 `luckytv.app` 自有云服务的方案一。它解决三个边界容易混淆的问题：旧 LuckyTV 官方模型/钱包连接已经退役；SkillHub 是独立的技能目录与发布服务；新的 `luckytv.app` Cloud API 是客户账户、权限、托管模型、点数和运营服务的业务权威。

目标是先以独立部署的模块化单体形成可验证闭环，再按模态和运营需求逐阶段扩展。首期不把本地工作区改成强制登录的 SaaS，也不提前拆成微服务。

## 2. 已确认方案一

```text
LuckyTV Desktop / Web Client
          |
          | 只访问 Cloud API，提交公开模型 ID
          v
luckytv.app Cloud
  ├─ Account / Identity / Session
  ├─ Catalog / Permission / Pricing
  ├─ Credit Ledger / Reservation / Settlement
  ├─ Model Task / Usage / Result
  ├─ SkillHub / Skill Factory
  └─ Operations / Audit
          |
          | 服务端固定适配器与服务端凭据
          v
自建 NewAPI（当前代码称 OneAPI-compatible 上游）
          |
          v
配置好的供应商渠道与模型
```

SkillHub 可以作为同一平台下的独立服务部署，不与 Cloud API 共享云账户、点数账本或 NewAPI 凭据；图中的 Cloud 表示 `luckytv.app` 平台域，不表示所有模块必须在一个进程内。

| 组件 | 权威职责 |
| --- | --- |
| `luckytv.app` Cloud | 客户账户、身份、权限、公开模型目录、公开模型 ID、价格版本、订单、点数账本、任务、usage 结算、SkillHub/技能工厂业务和运营审计 |
| 自建 NewAPI | 上游模型聚合、渠道路由、供应商凭据、上游模型可用性和协议中转；不承担 LuckyTV 客户账户、点数账本或公开权限 |
| 客户端 | 展示云目录、提交公开模型 ID、查看自身任务和额度；不得决定上游地址、渠道、密钥、价格或结算结果 |
| SkillHub | 技能目录、版本、发布、安装元数据和投稿流程；不拥有云模型账本 |
| 技能工厂 | 技能草稿、AI 起草、编辑、打包、测试和投稿准备；不能绕过云权限、账本或用户确认 |
| 运营侧 | 受控维护模型目录、价格版本、订单、退款/冲正、对账和审计；不向客户端暴露 NewAPI 管理面 |

NewAPI 只作为受控上游依赖。客户端不能提交或覆盖任意上游 URL、NewAPI API Key、内部模型 ID、渠道 ID、供应商 Header、客户端价格、余额或 usage。Cloud API 也不提供任意 URL 代理，不把 NewAPI 管理 API 或管理密钥暴露给客户端、Skill 或 Agent。

## 3. 模型标识、协议与计费

公开模型标识和上游模型标识必须分离：

```text
publicModelId
  -> cloud catalog / permission / priceVersion
  -> server-side upstream mapping
  -> NewAPI model ID and configured channel
```

当前代码中的 `LUCKYTV_CLOUD_ONEAPI_BASE_URL`、`LUCKYTV_CLOUD_ONEAPI_API_KEY` 和 `UpstreamID` 是既有实现命名。产品方案称为自建 NewAPI，不要求本次重命名环境变量；其含义是 Cloud 侧只调用固定的 OpenAI-compatible 数据面。

首阶段仅纳入文本 Chat Completions：固定调用 `/v1/chat/completions`，服务端注入模型和认证信息，客户端只提交公开模型 ID、消息和受限参数。当前模型目录从静态配置加载，公开投影隐藏上游模型 ID；展示名暂为模型 ID，能力固定为 `text`。动态模型发布、价格编辑、供应商成本同步和完整运营 API 尚未实现。

任务创建前按模型配置的最大输入与最大输出上限计算预留，当前实现不会因为请求提供了更小的输出上限而缩减预留；随后冻结公开模型映射、价格版本、输入/输出费率、token 上限和上游模型引用。任务按可信 usage 结算并释放未使用预留。点数是云端内部的抽象计量单位，不等同于人民币成本、供应商账单或 token 数量；真实成本、兑换关系和价格发布流程仍需单独确定。

如果上游超时、HTTP 5xx、usage 缺失或 usage 不可信，结果属于未知状态：任务进入待核对状态，保留预留，不按零成本完成，也不自动重发可能已经收费的请求。当前代码尚无完整的管理员补录 usage、人工结算、人工释放和退款 API，这些是生产上线前置条件。

## 4. 身份、数据和权限边界

- 生产云身份以微信开放平台网站应用和 UnionID 为准；Web 使用安全 Cookie，会话由服务端撤销；桌面使用一次性 loopback handoff code 换取云会话。
- 邮箱 OTP 只保留给 004 定义的 loopback 沙箱/测试组合根，不与生产微信身份并列，也不按邮箱、昵称或头像自动合并身份。
- 本地 workspace owner、SkillHub 市场授权和 Cloud account 始终分离。云服务断开不应锁定本地项目、画布、BYOK 或本地任务。
- API Token 必须短期、可撤销、带 scope，并只允许访问当前账号有权访问的对象。账号、任务、订单、账本和技能投稿均由服务端检查归属。
- 云服务使用独立 PostgreSQL 生产数据边界；SQLite 只用于沙箱和测试。媒体或异步结果需要对象存储时，使用受控私有对象和短期下载授权，不把本地工作区自动同步到云端。
- Skill、Agent 和客户端文本不能改变身份、价格、权限、支付、NewAPI 密钥或账本。涉及收费、生成、投稿、发布、退款和调账的写操作必须由服务端合同和明确授权控制。

## 5. 分阶段路线

1. **身份与 Web/API 边界**：完成 Cloud API 的会话、账号归属、API Token、CORS、错误合同和独立部署边界；先用沙箱和 fake provider 验证。
2. **SkillHub 技能市场**：稳定技能目录、版本、完整性、授权、安装、投稿草稿和审核边界。技能市场是内容分发服务，不与模型点数或技能付费分成绑定。
3. **技能工厂**：把现有技能草稿生成、私人保存、编辑、测试和人工确认投稿整理成可识别流程；AI 只能生成草稿，不能自行上传或公开发布。
4. **文本托管模型**：以固定 OpenAI-compatible Chat Completions 接入自建 NewAPI，完成公开模型目录、权限、幂等、预留、usage 结算和未知状态对账。
5. **图片与音频**：分别定义图片请求/结果引用、音频输入输出、异步任务、usage 和计价适配器，不把文本响应合同直接套用到媒体模型。
6. **视频与生产运营**：在明确长任务、参考素材、对象存储、回调/轮询、取消、分段结果、成本上限和恢复合同后接入视频；随后完成生产支付、退款/冲正、运营后台、监控和对账。

## 6. 明确不属于本阶段

- 不恢复旧 `luckytv.app` 官方模型、账户、钱包或余额体系。
- 不让 Cloud 客户端直连 NewAPI，不开放 NewAPI 管理 API 或任意上游代理。
- 不把本地项目、画布、素材和任务自动云同步，不在首期实现多人协作和公开分享。
- 不让技能或 Agent 自动支付、退款、调账、修改价格、读取密钥或跨账号访问任务。
- 不把图片、音频、视频、真实支付、真实微信公网登录、真实 NewAPI、生产 PostgreSQL 或公网部署写成已验收能力。
- 不因为接入中转站而把供应商成本、模型能力、内容审核和上游可用性责任从 Cloud 的客户合同中隐去；Cloud 仍是客户侧价格、权限、任务和结算权威。

## 7. 当前状态矩阵

| 能力 | 当前状态 |
| --- | --- |
| 固定上游地址、服务端 Key 和服务端模型映射 | Cloud 代码合同与 fake/行为测试已有；真实 NewAPI 未联调 |
| 文本 Chat Completions 任务 | 有云端异步任务队列、幂等、预留、usage 校验和结算基础；尚未完成客户端到云端生产端到端接入 |
| 价格快照与点数账本 | 代码/行为测试已有；当前模型和价格主要由配置注入，动态运营维护 API 未完成 |
| unknown/pending reconciliation | 代码已保留预留并禁止自动重发；待核对运营处理 API 未完成 |
| 微信 UnionID、Cookie、桌面 handoff、API Token | 代码路径和行为测试已有；公网应用、真实凭据和生产部署未联调 |
| SkillHub 客户端适配 | 本地安装、版本、授权和投稿流程已有；SkillHub 服务端不在本仓库 |
| 技能工厂 | 已有本地编辑、AI 技能草稿和人工投稿准备链路；独立云端工厂产品尚未完成 |
| 图片/音频托管适配器 | 未实现或未纳入当前文本合同 |
| 视频、对象存储和生产支付/退款 | 后续阶段，未实现/未验收 |

## 8. 验收与记录要求

方案“已批准”只表示产品和架构边界已经确定。每个阶段必须分别记录代码实现、fake/行为测试、真实外部联调和生产验收证据；静态配置校验、健康检查或 fake provider 不能替代真实 NewAPI、微信、支付、PostgreSQL、对象存储和公网链路验收。

实施中不得写入真实模型密钥、微信/支付凭据、Cookie、客户数据或生产数据库；不启动真实外部发布、支付、邮件或付费模型调用。任何未知上游状态都必须进入可对账流程，不能通过重试掩盖费用不确定性。

## 9. 变更记录

| 日期 | 变更 | 原因/决策 |
| --- | --- | --- |
| 2026-11-29 | 建立方案一总路线 | 确认 LuckyTV 自建 NewAPI/OneAPI 作为上游，Cloud 负责客户侧账户、权限、目录、价格、点数、任务和运营；按文本、图片/音频、视频和生产运营分阶段实施 |
