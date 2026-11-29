# LuckyTV 本地桌面版快速开始

LuckyTV 桌面版是无需登录的本地优先工作区。项目、画布、素材、任务记录和模型配置默认保存在本机；只有执行生成时，才会按你配置的渠道请求外部模型服务。

## 下载与首次打开

从 [官方发布页](https://github.com/glanderness/LuckyTV/releases/latest) 下载对应系统的安装包。Mac 的 Apple 芯片选择 `darwin-arm64`，Intel 芯片选择 `darwin-amd64`；解压后将 `LuckyTV.app` 放入「应用程序」。

目前 Mac 版本尚未完成 Apple 开发者签名和公证。首次打开时，如果提示「Apple 无法验证 LuckyTV.app 是否包含恶意软件」，请先确认安装包来自官方发布页，再打开「系统设置 → 隐私与安全性」，找到 LuckyTV 并点击「仍要打开」，按系统提示确认。受组织管理的 Mac 可能需要联系管理员。

这是 macOS 对未公证应用的检查，换一个下载地址不会消除它。无需关闭整个系统的安全检查。具体操作见 [Apple 的打开应用说明](https://support.apple.com/zh-cn/102445)。

已经能正常打开的旧版本，可在应用内检查更新；更新器会校验更新清单签名和安装包哈希。这些校验不等于 Apple 公证。

## 构建桌面版

环境要求：Go 1.27.4 或更新版本（以 `backend/go.mod` 为准）、Bun 1.4.4、Node.js 26.13.1（用于打包内置 Agent Host），以及 Wails 所需的系统组件。

在仓库根目录执行：

```bash
LUCKYTV_GO_DIR=/path/to/go ./scripts/build-luckytv-release.sh
```

macOS 应用输出到 `backend/cmd/desktop/build/bin/LuckyTV.app`。

Windows amd64 必须在 Windows 本机构建（需要 PATH 中的 Go、Bun，以及编译 go-sqlite3 的 GCC）：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\build-luckytv-windows-release.ps1
```

输出为 `backend\cmd\desktop\build\bin\LuckyTV.exe`，官方插件在旁边的 `plugin-packages\`。前提与数据目录见 `docs/desktop-release.md`。

首次打开后直接进入本地工作区，不需要注册或登录。

## 配置模型

打开“模型配置”。当前推荐配置自己的模型渠道：填写 Base URL、API Key 和模型目录，或安装协议插件。旧的「连接 LuckyTV」官方算力连接仍保留兼容代码，但生产 origin 已停用，不能作为可用的生成渠道。设置中的“云端模型”是独立的可选服务入口，可在服务已部署且完成登录后读取托管模型目录；云端账户、点数与本地模型渠道相互独立。

正式云服务的微信登录、支付和托管模型任务需要对应的生产配置，开发环境中的沙箱登录和回环支付不能作为线上充值能力。没有云服务时，桌面本地工作区仍可使用已配置的自有渠道。

模型请求可能访问外部供应商，但 LuckyTV 不会把项目数据同步到 SaaS 存储。素材会先写入本地资源目录，再作为本地资源引用提交给模型渠道。

## 本地开发与验证

需要同时调试前后端时，可参考 `scripts/luckytv-shared-dev.sh`。验证本地发行边界：

```bash
LUCKYTV_GO_DIR=/path/to/go ./scripts/verify-luckytv-local-release.sh
```

## 用命令行批量操作

安装包自带 `luckytv` 命令行工具，可以直接用 shell 脚本批量读取和整理画布、素材与任务，不需要经过助手，也不需要启动 MCP 服务。macOS 的路径是 `/Applications/LuckyTV.app/Contents/MacOS/cli/luckytv`，Windows 是 `LuckyTV.exe` 同级的 `cli\luckytv.exe`。

在侧栏的「LuckyTV MCP」页选一个工具并「生成连接配置」，配置里已经包含 `LUCKYTV_DATA_DIR`、`LUCKYTV_CLIENT_ID` 与 `LUCKYTV_CLIENT_TOKEN`，把它们抽出来放进环境变量即可；只读凭据只能读。纯命令行批量跑不需要启动 MCP。完整用法见 [luckytv 命令行基础使用](docs/content/docs/backend/luckytv-cli.mdx)。

## 数据位置与备份

桌面运行时会在本地工作区保存 SQLite 数据库、资源文件、模型配置和迁移备份。升级迁移前会自动创建数据库备份；如需迁移或恢复，请先退出 LuckyTV 并完整复制工作区数据目录。

登录、云存储、团队同步和计费不属于 LuckyTV 本地版。以本地能力契约、精简 schema 和发行门禁为准，详见 `docs/local-first-architecture.md`。
