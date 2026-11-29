# LuckyTV 桌面发布

桌面发布只使用 GitHub Actions 和 GitHub Releases。工作流在 `main` 上构建四个平台的 ZIP、安装包和更新清单，然后把它们作为同一版本的 Release 资产发布。仓库不需要对象存储、镜像仓库或额外的发布 Token。

发布版本唯一来自根目录 `VERSION`。`confirm_version` 必须与它完全一致，例如 `v2.2.6`。对应的 `CHANGELOG.md` 小节会成为 Release 说明。一个版本的 tag、Release 和资产一旦公开就不再覆盖；修复发布问题时递增版本号。

公开发布仍需核对[媒体组件的许可与源码交付](media-source-distribution.md)。流水线会附带许可文件和 macOS `ffprobe` 源码包，预构建组件的完整源码材料仍需由发布者准备。

## 本地构建

构建前端和 macOS/Linux 桌面包：

```bash
./scripts/build-luckytv-release.sh
```

Windows amd64 必须在 Windows 主机执行：

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\build-luckytv-windows-release.ps1
```

脚本只使用本机已有工具，不会安装全局依赖或修改 PATH。Go 可通过 `LUCKYTV_GO_DIR` 指向本地工具链；macOS 额外媒体组件可用 `LUCKYTV_FFMPEG_RUNTIME` 和 `LUCKYTV_FFMPEG_LICENSE` 指定。发布脚本会在编译前生成前端产物并复制到 Wails 嵌入目录，不需要启动 Vite 开发服务器。

Windows 发布需要 Go、Bun、`CGO_ENABLED=1`、支持 DWARF 5 的 UCRT64 GCC/binutils、Microsoft WebView2 Runtime，以及由 `LUCKYTV_NODE_RUNTIME` 指定的随包 Node 运行时。不能使用构建机全局 Node 代替随包运行时。官方插件应先运行 `plugin-packages/build-packages.sh`，Windows 产物中的 `plugin-packages\` 和 `agent-host\` 必须与 `LuckyTV.exe` 一起分发。

## 产物和验收

发布流水线会为 `darwin-arm64`、`darwin-amd64`、`windows-amd64` 和 `linux-amd64` 生成完整 ZIP、原生安装包和必要的源代码包。稳定版本的更新清单是 `desktop-update.json`，其中每个平台 URL 指向同一 GitHub Release 的资产：

```text
https://github.com/<owner>/<repo>/releases/download/vX.Y.Z/LuckyTV-vX.Y.Z-windows-amd64.zip
```

清单用 Ed25519 签名，客户端在下载后校验签名、大小和 SHA-256。更新包和清单都作为 Release 资产上传，Actions 临时产物只用于同一次工作流的作业之间传递文件。

本地可执行最小检查：

```bash
cd backend
go test ./cmd/update-release
go run ./cmd/update-release package --platform windows-amd64 --input cmd/desktop/build/bin --output /tmp/LuckyTV-vX.Y.Z-windows-amd64.zip
```

## GitHub 配置和发版

使用以下命令生成自动更新密钥：

```bash
cd backend
go run ./cmd/update-release gen-key --private-key /path/to/luckytv-updater.private --public-key /path/to/luckytv-updater.public
```

把生成内容配置到当前 GitHub 仓库：

| GitHub 位置 | 名称 | 内容 |
| --- | --- | --- |
| Actions secret | `LUCKYTV_UPDATER_PRIVATE_KEY` | 64 字节 Ed25519 私钥的标准 Base64 |
| Actions variable | `LUCKYTV_UPDATER_PUBLIC_KEY` | 对应公钥的标准 Base64 |

私钥只放在 Actions secret，不提交到仓库。工作流会验证私钥推导出的公钥、`VERSION`、CHANGELOG、tag 唯一性和四个平台资产是否齐全。

在 GitHub Actions 中手动运行 **Release desktop**，选择 `main`，填写与 `VERSION` 相同的 `confirm_version`。成功流程是：校验版本和密钥、创建 draft Release、构建四个平台、生成并验证清单、上传全部资产，最后将 Release 标记为公开和 latest。

失败的 draft 只能在确认没有公开下载后清理，然后使用更高版本重新发布。不要重用已经公开的 tag 或资产。

## 数据目录和更新安全

更新器只替换应用目录中的程序文件，不删除用户数据：

| 系统 | 应用文件 | 用户数据 |
| --- | --- | --- |
| macOS | `LuckyTV.app` | `~/Library/Application Support/LuckyTV` |
| Windows | `LuckyTV.exe`、官方插件和 Agent | `%AppData%\LuckyTV` |
| Linux | `LuckyTV-linux` 和随包目录 | `~/.config/LuckyTV`（遵循 `XDG_CONFIG_HOME`） |

更新前会校验签名、文件大小和哈希，并在失败时保留当前版本。更新目录不能与用户数据目录重叠；ZIP、安装包和 Release 资产中不得包含 `.env`、SQLite 数据库、`.settings-key` 或用户数据。macOS 当前使用 ad hoc 签名，不包含 Developer ID 公证；首次打开可能需要用户在系统设置中允许。

## 回滚和发布前检查

不要删除或覆盖已公开 Release。发布错误时递增 patch 版本，修复后发布新的稳定版本。发布前确认 `VERSION`、CHANGELOG、tag 和 Release 标题一致；四个平台 ZIP、安装包、`desktop-update.json` 和许可/源码包均已上传；清单签名和每个资产的 SHA-256 校验通过；没有发布用外部存储凭据，也没有把密钥、本地数据库或构建产物写入提交。
