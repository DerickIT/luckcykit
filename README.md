<p align="center">
  <img src="assets/readme/luckytv-wordmark.svg" width="560" alt="LuckyTV — AI 视频创作工作台">
</p>

<p align="center"><strong>本地优先 · AI 原生 · 可编辑工作流</strong></p>

<p align="center">
  在自由画布上连接剧本、素材、模型与剪辑步骤，<br>
  把生成过程和结果留在可继续编辑的创作工程中。
</p>

<p align="center">
  <a href="README.en.md">English</a> ·
  <a href="https://github.com/glanderness/LuckyTV/releases/latest">下载桌面版</a> ·
  <a href="QUICKSTART.md">快速开始</a> ·
  <a href="docs/content/docs/overview/features.mdx">功能清单</a> ·
  <a href="docs/index.md">全部文档</a>
</p>

<p align="center">
  <a href="https://github.com/glanderness/LuckyTV/releases/latest"><img src="https://img.shields.io/github/v/release/glanderness/LuckyTV?style=flat-square&amp;label=Latest%20release&amp;labelColor=303030&amp;color=525252" alt="最新正式版"></a>
  <a href="https://github.com/glanderness/LuckyTV/stargazers"><img src="https://img.shields.io/github/stars/glanderness/LuckyTV?style=flat-square&amp;logo=github&amp;label=Stars&amp;labelColor=303030&amp;color=E86C36" alt="GitHub Stars"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Source%20Available-525252?style=flat-square&amp;labelColor=303030" alt="源码可用许可，具体范围见 LICENSE"></a>
</p>

## LuckyTV 是什么

LuckyTV 是运行在本机或自托管环境中的 AI 短剧与视频创作工作台。桌面本地工作区无需注册账号：项目、画布、素材、任务记录和模型配置保存在本机。只有在你发起生成或使用需要联网的服务时，应用才会连接相应的模型供应商或服务。

## 核心能力

- **画布创作**：用节点和连线组织剧本、图片、视频、音频与生成结果；导入素材、编辑提示词、查看生成历史并继续迭代。
- **模型自由接入**：配置自有 API Key，接入内置渠道、OpenAI 兼容服务、本机模型服务或协议插件；模型能力由所选服务决定，生成可能按供应商规则收费。
- **创作助手与 Skills**：让助手围绕画布准备创作方案并在确认后推进操作；通过技能市场安装和管理创作方法，也可从外部 Agent 经 MCP 接入本地工作区。
- **可复用工作流**：把画布步骤封装为有版本的模板，替换输入后再次运行；本地媒体处理可与模型生成组合。
- **项目、素材与剪辑**：按项目管理章节和素材，使用时间线编排片段、字幕与导出。转写等能力需要相应的本机服务和工具。
- **本地数据与恢复**：工作区保存在本地；任务状态、生成结果和诊断信息可用于查看进度、继续取回和排查问题。

能力范围、使用入口和当前限制见[功能清单](docs/content/docs/overview/features.mdx)。

## 快速开始

1. 从 [LuckyTV Releases](https://github.com/glanderness/LuckyTV/releases/latest) 下载适合系统的桌面包。
2. 按[安装说明](docs/desktop-install.md)打开应用；Windows 与 macOS 安装包及 Ubuntu 24.04 x64 DEB 的适用方式各不相同。
3. 首次启动直接进入本地工作区。在「模型配置」中添加可用的模型渠道，再创建项目或画布开始创作。

生成需要可访问的模型服务和相应凭据，并可能产生供应商费用。桌面安装、模型配置和从源码构建见[快速开始指南](QUICKSTART.md)。

## 部署与开发

普通用户建议使用桌面版。需要自托管 Web 工作区时，仓库提供 Docker Compose 部署配置：Web 服务通过 3000 端口访问，后端在 Compose 网络内提供 API，SQLite 和资源使用持久化数据卷。该配置面向单机本地工作区，不代表已配置好多用户 SaaS 云服务。

- [Docker Compose 配置](docker-compose.yml)
- [本地优先架构与数据边界](docs/local-first-architecture.md)
- [桌面端与后端本地开发](docs/desktop-local-development.md)
- [Linux 安装说明](docs/linux-install.md)

云端账户、支付和托管模型是与本地工作区分开的可选服务能力，需要单独部署、配置和验收；不是本地使用或自有模型渠道生成的前置条件。

## 安全与数据

模型请求会按你配置的渠道发送必要的提示词或参考素材；LuckyTV 本地工作区不会因此自动同步到 SaaS 存储。请仅配置你信任的模型服务，并保护 API Key、工作区数据目录、数据库和备份。

生产部署须使用 HTTPS，设置明确的 `CANVAS_CORS_ORIGINS`，并限制数据目录和密钥文件的访问权限。不要将真实密钥、`.env`、数据库或备份提交到仓库。详见[安全策略](SECURITY.md)和[本地优先架构](docs/local-first-architecture.md)。

## 文档与参与

- [完整文档索引](docs/index.md)
- [功能清单](docs/content/docs/overview/features.mdx)
- [快速开始](QUICKSTART.md)
- [桌面安装](docs/desktop-install.md) · [Linux 安装](docs/linux-install.md) · [桌面发布](docs/desktop-release.md)
- [贡献指南](CONTRIBUTING.md) · [安全策略](SECURITY.md)
- [许可条款](LICENSE) · [许可范围说明](docs/content/docs/overview/licensing.mdx) · [第三方声明](NOTICE)

欢迎通过 GitHub Issues 和 Pull Requests 参与。LuckyTV 使用源码可用许可；不同文件和历史内容可能适用不同条款，请阅读 [LICENSE](LICENSE)、[许可范围说明](docs/content/docs/overview/licensing.mdx) 与 [NOTICE](NOTICE)。
