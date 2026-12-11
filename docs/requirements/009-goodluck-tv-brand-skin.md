# 好运 TV 品牌与幸运皮肤

- 编号：`009`
- 状态：已实施；浏览器与桌面构建验收已完成，安装器打包待执行
- 负责人：待确认
- 创建时间：2026-11-30
- 关联需求：`002-current-product-baseline.md` · `007-narration-audio-timeline.md` · `008-luckytv-app-newapi-plan-one.md`
- 关联提交：无

## 1. 背景与问题

当前产品可见品牌仍使用 LuckyTV/BF 视觉：启动加载器使用黑色背景与 LuckyTV 图形 mask，工作区侧栏和画布顶栏通过 `BrandLogoFrame` 显示现有 LuckyTV 标志，桌面资源仍使用黑白应用图标。现有主题系统已经支持明暗模式、可持久化皮肤和 Ant Design token 同步，但没有“好运 TV”品牌皮肤。

用户希望将产品可见品牌统一为“好运 TV”，使用红色作为幸运主色，并拥有可在日间/夜间切换的整套视觉皮肤。改造必须覆盖启动加载、工作区品牌、桌面图标、颜色 token、控件状态和明暗模式，避免只替换一个 logo 后出现品牌与交互色不一致。

## 2. 目标与非目标

### 目标

- 将产品可见默认品牌从 LuckyTV 调整为“好运 TV”；技术包名、API 路径、内部 Go/React 标识和外部集成保持兼容。
- 设计好运 TV 主标志、紧凑图标、桌面应用图标和启动页版本，替换当前 BF/LuckyTV 黑白视觉。
- 新增内置“好运红”皮肤，提供日间和夜间两套 token，继续复用现有明暗主题切换、系统跟随和持久化机制。
- 让启动加载页、侧栏左上角、画布顶栏、favicon、桌面图标和主要控件使用同一套好运品牌资产与颜色角色。
- 保持用户已有自定义 logo、皮肤、画布外观和本地数据，不因默认品牌变化覆盖明确配置。

### 非目标

- 不重命名仓库、Go module、npm 包、API 路径、SQLite 表、数据目录、桌面协议或外部 MCP 配置。
- 不把红色扩散到成功、警告、危险和选中状态；这些语义继续由现有 token 角色负责。
- 不为日间/夜间另建第三套主题状态；继续使用现有 `light` / `dark` / `system` 机制。
- 不在本阶段重做所有页面布局、插画、视频素材或业务图标。
- 不改变用户上传的自定义品牌资产。

## 3. 用户场景与需求

- 作为用户，我希望应用加载时看到好运品牌，而不是黑色 BF/LuckyTV 标志。
- 作为创作者，我希望主界面左上角显示“好运 TV”，侧栏收起后仍保留可识别的好运紧凑图标。
- 作为创作者，我希望日间模式明亮温暖、夜间模式深色低亮，两种模式都保持文字与控件可读。
- 作为已有用户，我希望升级后原来的自定义 logo、主题和本地画布数据仍然保留。
- 作为桌面用户，我希望 Windows 应用图标、启动画面和窗口内品牌一致。

## 4. 范围与边界

- 前端：`web/src/components/ui/aceternity/full-screen-loader.tsx`、`web/src/components/brand/brand-logo.tsx`、`web/src/components/layout/workspace-sidebar-nav.tsx`、`web/src/pages/canvas/canvas-project-top-bar.tsx`、`web/src/lib/skin-themes.ts`、`web/src/lib/app-theme.ts`、`web/src/styles/globals.css`、外观状态与设置页面。
- 后端：`backend/internal/appearance` 默认外观、桌面窗口标题/描述、Wails 图标和启动资源配置。
- 资源：`web/public` logo/favicons、`assets/app-icon.svg`、桌面图标 PNG/ICO、好运加载页预览 SVG。
- 权威状态：工作区主题由 `use-theme-store` 管理；皮肤由 `PublicAppearance.activeSkin` 与 `use-appearance-store` 管理；品牌 logo 由 `PublicAppearance.logoUrl` / `darkLogoUrl` 和内置资源回退决定。
- 不改变 API、数据库、模型配置、插件协议、MCP 客户端配置、已有自定义 logo 和已保存自定义皮肤。

## 5. 验收标准

- [x] 未配置自定义外观的新工作区加载时显示好运 TV 主标志、红色幸运主色和暖色/深红背景，不再显示 BF/LuckyTV 黑白标志。
- [x] 侧栏、画布顶栏显示“好运 TV”；侧栏收起后显示好运紧凑图标；资源失败时 fallback 使用好运标记，不再出现字母 B。
- [x] 日间模式使用好运红浅色 token，正文对比度不低于 4.5:1（内置皮肤 overlay/text 对比度测试通过）。
- [x] 夜间模式使用深酒红/炭黑表面和暖红主操作，红色不与成功、警告、危险状态混淆。
- [x] 日间/夜间和好运皮肤选择刷新、重启后保持；系统跟随模式继续有效（沿用既有主题与外观持久化，未改协议）。
- [x] 已有自定义 logo 或自定义皮肤升级后不被覆盖；只有内置默认外观迁移到好运 TV（`document_test.go` 覆盖）。
- [x] Windows 桌面构建的应用图标、窗口标题和启动画面统一使用好运 TV 资产（Wails 构建通过，窗口标题为「好运 TV」，exe 内 16–256px 图标均为好运红；安装器验收未执行）。
- [x] `prefers-reduced-motion: reduce` 下取消光带和旋转动画，保留静态 logo 与状态反馈。

## 6. 约束与决策

- 可见产品品牌采用“好运 TV”；内部兼容标识继续保留 LuckyTV，不做全仓库重命名。
- 幸运主色采用朱红/暖红，辅助色采用少量香槟金；金色不替代成功/警告语义。
- 复用现有皮肤系统新增锁定皮肤 `goodluck`，不在页面 CSS 末尾新增全局覆盖层。
- 日间/夜间继续使用现有主题切换，不增加第三种主题状态。
- 最终 logo 默认按“好运四叶草 + TV 辅助字标”推进（四叶草代表幸运，与“好运”语义一致）；若用户提供正式品牌资产，替换资源文件而不改调用链。
- 外观 schema 建议从 7 增至 8；`configured=true`、自定义 logo 或自定义皮肤存在时不自动迁移。
- 资源全部随包或本地静态加载，不增加远程 logo、远程字体或启动页网络请求。

## 7. 技术方案

### 视觉方向

采用“朱砂四叶草 + 金色点睛 + 好运 TV 字标”方案：

- 主标志：圆角朱红底、奶白四叶草（四片心形叶瓣以中心为轴旋转 90° 排布），外圈金色细环；四瓣在 45° 方向留缝，16–24px 仍可识别为四叶草。
- 字标：中文“好运”为主识别，`TV` 为小型英文辅助，不再在主界面显示 LuckyTV。
- 金色只用于启动光带、logo 外框、徽章或低面积强调，不铺满页面。

建议 token 草案：

| 角色 | 日间 | 夜间 |
| --- | --- | --- |
| 页面背景 | `#FFF9F5` | `#160B0C` |
| 基础表面 | `#FFFFFF` | `#211214` |
| 次级表面 | `#FFF0EA` | `#2C1719` |
| 主要文字 | `#321719` | `#FFF3EE` |
| 次要文字 | `#765A5B` | `#D6B7B2` |
| 主操作 | `#C6282D` | `#E34A4F` |
| 主操作悬停 | `#A91F25` | `#F06A6E` |
| 主操作前景 | `#FFFFFF` | `#2B0A0C` |
| 选中背景 | `#F8D9D2` | `#572125` |
| 边界 | `#E9C9C1` | `#573235` |
| 金色点睛 | `#B87918` | `#E5B85C` |

### 数据流

```text
PublicAppearance / 默认外观
        ├─ brandName / logoUrl / darkLogoUrl
        └─ activeSkin = goodluck
                 ↓
AppProviders
        ├─ applySkinTheme(activeSkin, light|dark)
        └─ ConfigProvider(getAntThemeConfig(...))
                 ↓
FullScreenLoader / BrandLogo / Sidebar / CanvasTopBar
```

- `FullScreenLoader` 改为消费 `appearanceLogoURL` 或好运内置资源，不再硬编码 `/lucky-logo.png`。
- `BrandLogo` / `BrandLogoFrame` 继续作为唯一品牌入口，fallback 改为好运紧凑 SVG/字形组件。
- 侧栏、画布顶栏只消费品牌组件，不写具体红色色值。

### 资源文件

- `web/public/goodluck-logo-light.svg`
- `web/public/goodluck-logo-dark.svg`
- `web/public/goodluck-mark.svg`（favicon、侧栏收起、画布顶栏、启动空壳共用）
- `assets/app-icon.png`（1024×1024 RGBA，由 `go run ./scripts/goodluck-icon/main.go assets/app-icon.png` 生成，并同步到 `backend/cmd/desktop/build/appicon.png`；生成器把 0–1 的覆盖率直接写进 alpha 字节会得到 alpha=1/255 的近乎透明图标，必须乘 255）
- 四叶草几何在光栅与矢量两侧同源：每瓣为两枚半径 100、圆心 `(±72, -260)` 的圆 + 由中心 `±26` 收窄到 `±72` 的梯形楔，四瓣按 `rotate(0/90/180/270)` 叠加，中心再补 `r=18` 圆盘消除接缝；SVG 用 `<use>` 复用同一 `#leaf` 定义
- `assets/goodluck-app-icon.svg`（矢量设计参考）
- `assets/goodluck-loading-preview.svg`
- 原 `assets/app-icon.svg`、`assets/luckytv-loading-preview.svg` 保留为历史/设计参考；Wails 构建入口继续读取 `backend/cmd/desktop/build/appicon.png`，因此构建脚本路径不变。

### 桌面窗口

- `desktopWindowOptions()` 由 `Height: 960` 单值改为 `Width: 1440` / `Height: 900`。此前 Wails 默认宽 800，实测 RECT 800×960，CSS 视口 800px 落在 `globals.css` 的 `@media (max-width: 1023px)` 断点内，侧栏宽度被置 0，只剩竖条布局。
- `startupWorkAreaMargin = 32`：`fitRectToWorkArea` 对两轴分别 clamp 到「工作区尺寸 − 64」，再固定居中。旧实现「窗口已能放下就原地保留」会把窗口停在 Wails 默认位置，不居中。
- 侧栏折叠状态只读 `localStorage["infinite-canvas:workspace-sidebar-collapsed"] === "1"`；新装/未操作过的工作区没有该键，因此窗口进入桌面断点后侧栏默认展开，无需改折叠逻辑。

### 迁移策略

1. 服务端默认外观切换为“好运 TV + goodluck”，`SchemaVersion` 由 7 增至 8。
2. 已配置外观原样保留。
3. 读取时用指针探针判断旧内置默认：仅当品牌名、slug、hero、logo/视频/SEO/ICP 全为空或等于旧默认，且皮肤库恰为 `classic,studio-indigo,warm-persimmon,brand-violet` 四项时，才整体替换为 `DefaultSetting()`；迁移不写库。
4. 自定义皮肤和用户资源不删除、不覆盖。
5. 回滚只切换默认常量和内置资源映射，不删除数据库字段。

## 8. 实施任务

- [x] 建立好运 TV logo、mark、app-icon、loading preview SVG/PNG（图形为四叶草）
- [x] 增加后端默认外观和安全迁移逻辑（含 `document_test.go` 6 个用例）
- [x] 在 `skin-themes.ts` 增加锁定 `goodluck` 皮肤和日间/夜间 token
- [x] 将全屏加载器改为消费外观 logo，清理硬编码 LuckyTV mask
- [x] 将侧栏、画布顶栏、favicon、窗口标题切换到好运品牌入口
- [x] 更新 Wails 图标、manifest、构建资源和桌面标题
- [x] 好运红作为内置锁定皮肤随外观默认下发；仓库当前没有皮肤选择 UI，皮肤由外观配置决定，日夜切换继续使用现有主题入口
- [x] 增加旧默认外观迁移测试（`backend/internal/appearance/document_test.go`）；加载器、侧栏、顶栏的 fallback 通过类型检查与构建验证，未新增组件快照测试
- [x] 更新文档、CHANGELOG、资源说明
- [x] 浏览器人工验收（夜间/日间皮肤、启动空壳、侧栏展开与收起、画布顶栏、favicon、小屏、减少动效、资源失败兜底）
- [x] 桌面构建验收（Wails windows/amd64 构建、exe 图标/窗口标题、打包 zip 启动冒烟）
- [ ] 安装器打包验收（本机无 NSIS `makensis`，未执行）
- [x] 执行 `node scripts/structure-budget.mjs`、前端构建

## 9. 验证计划与结果

| 验证项 | 结果 | 证据/说明 |
| --- | --- | --- |
| SVG/图标静态检查 | 通过（元数据） | `assets/app-icon.png` 为 1024×1024 RGBA；`assets/goodluck-app-icon.svg`、`goodluck-loading-preview.svg` viewBox 与渐变/描边结构由 `scripts/goodluck-icon/main.go` 同源生成；未做像素级视觉比对（本机无 SVG 光栅化工具） |
| 前端类型检查 | 通过 | `cd web && bun run typecheck`（`tsc --noEmit` 无输出） |
| 前端构建 | 通过 | `cd web && bun run build`（9.64s，仅有既存 chunk 体积提示） |
| 皮肤与迁移测试 | 通过 | `cd backend && go test ./internal/appearance -count=1` → 13 passed；`go test ./internal/app -run 'Appearance\|Skin' -count=1` → ok（含默认品牌、旧 schema 回填、内置皮肤对比度） |
| 后端编译 | 通过 | `cd backend && go build ./...` |
| 浏览器验收（夜间） | 通过 | `http://localhost:3000/`：`data-skin=goodluck`、`--primary=#e34a4f`、`--background=#160b0c`、`theme-color=#160b0c`；侧栏标记 36×36（`--primary` 10% 底 + 30% 描边）、内部印章 20×20、词标「好运 TV」 |
| 浏览器验收（日间） | 通过 | 同址切 `light`：`--primary=#c6282d`、`--background=#fff9f5`、`theme-color=#fff9f5`，标记与词标同上 |
| 启动空壳 | 通过 | 限速重载后 `#root:empty`：`::after` 为 `url(/goodluck-mark.svg)`、112×112、`animation: appearance-bootstrap-breathe`；`prefers-reduced-motion: reduce` 下该动画为 `none`，静态显示印章 |
| 侧栏收起 / 画布顶栏 | 通过 | 收起态 rail header 同时显示 36×36 紧凑标记（印章 20×20）与展开按钮；画布顶栏 `.canvas-topbar-brand-mark` 24×24、印章 18×18、主色 12%/30% 描边 |
| 资源失败兜底 | 通过 | 通过 CDP 令 `/goodluck-mark.svg` 全部失败后，标记回落为 `assets/app-icon.png`（`naturalWidth=1024`、18×18、可见）；修复了原 onError 隐藏样式导致兜底不可见的问题 |
| 小屏（390×844） | 通过 | 首页显示 36×36 标记，无横向溢出 |
| 浏览器验收补充 | 部分 | favicon `link[rel~="icon"]` 指向 `/goodluck-mark.svg`（无法像素级目检浏览器标签）；启动空壳的 `::after` 未做图形缺失兜底（`index.html` 内联样式无法引用打包资源） |
| 桌面验收 | 通过（安装器除外） | `scripts/build-luckytv-test-windows.ps1` 全流程通过：前端 build、Wails v3.1.0 windows/amd64 构建、agent-host 打包；产物 `dist/LuckyTV-test-win-x64/LuckyTV.exe`（145.6 MiB）+ `dist/LuckyTV-test-win-x64.zip`（278.2 MiB） |
| 桌面窗口与启动 | 通过 | 启动 `dist/.../LuckyTV.exe --data-dir .local/project-workbench-debug`：Win32 窗口标题为「好运 TV」、进程响应正常；`boot.jsonl` 记录 `ready` 用时 1498ms；WebView2 在 22:57 写入 `Local Storage`（`theme_store`、`luckytv:canvas-graph-trace:v1`）与 IndexedDB（`http_wails.localhost`），说明打包后的前端脚本已执行 |
| 桌面窗口尺寸与居中 | 通过 | 启动 `dist/LuckyTV-test-win-x64/LuckyTV.exe --data-dir .local/project-workbench-debug`：`GetWindowRect` 得到外框 1440×900、客户区 1424×861、DPI 96，位置 `(560,246)`；工作区 `0,0–2560,1392`，与工作区中心偏差 `dx=0 dy=0`；窗口标题码点 `22909,36816,32,84,86` = 「好运 TV」；`go test ./cmd/desktop -run TestFitRectToWorkArea` 8 用例通过 |
| 侧栏默认展开 | 通过（结构证据） | 客户区宽 1424 > 1023 断点，桌面布局生效；折叠状态仅由 `localStorage` 折叠键决定，打包profile 内无该键，因此侧栏为展开态；无交互桌面，未取得窗口内 DOM/截图 |
| 桌面图标 | 修复后通过 | 初次构建发现生成器把 0–1 覆盖率直接写入 alpha（`assets/app-icon.png` 全部 alpha=1/255，图标几乎全透明，exe 图标平均 RGB≈12,0,0）；修正为 `a/total*255` 后重新生成并同步 `backend/cmd/desktop/build/appicon.png`，exe 内 16/32/48/64/128/256px 图标平均 RGB 约 168–189,75–81,71–78、红色像素 75–82% |
| 四叶草图标（像素探针） | 通过 | 1024 版 `assets/app-icon.png`：alpha 0–255；奶白像素 281628（四象限 70335/70420/70421/70452，对称）；奶白 bbox `153,153–871,871`、最大半径 369.8（金环内沿 430，留 60px）；中心与轴向 r=60/120/200/300 均为 `#F8F2F2` 家族奶白；`r=250` 处非奶白角为 4 组 `40–50/130–140/220–230/310–320`（四道 V 形缝）；56 与 96 列 ASCII 渲染确认四瓣、瓣尖缺口与中心接合 |
| 四叶草矢量与光栅一致性 | 通过 | 浏览器 canvas 光栅化 `goodluck-mark.svg`（1024）：奶白 bbox `160,160–862,862`、最大半径 362、`r=250` 缝隙角度与 PNG 完全相同（`40/45/50/130/135/140/220/225/230/310/315/320`）；`goodluck-logo-light.svg`（840×240）缝隙角度同样一致，奶白外沿半径 82 < 印章半宽 104 |
| 桌面视觉像素比对 | 未执行 | 当前会话无交互桌面：`SetForegroundWindow` 失败、`CopyFromScreen` 返回全黑，WebView2 走硬件合成，`PrintWindow` 只得到空白；因此未做窗口内截图像素断言 |
| 安装器打包 | 未执行 | 本机无 NSIS `makensis`，`scripts/package-desktop-installer.py` 未运行 |
| 结构检查 | 通过 | `node scripts/structure-budget.mjs`、`node scripts/deadcode-budget.mjs`（647 项 = 基线 647）、`git diff --check` |

## 10. 风险与开放问题

- 风险：全仓库替换 LuckyTV 会影响外部集成、API、MCP 和用户配置。
- 缓解：只改产品可见默认品牌，内部标识和协议保持兼容。
- 风险：红色被误用为危险状态。
- 缓解：主操作、选中、成功、警告、危险继续使用独立 token 角色。
- 风险：默认迁移覆盖用户偏好。
- 缓解：只迁移未配置的内置默认外观。
- 开放问题：最终 logo 是印章字体、现代无衬线字标，还是正式品牌资产；默认先按“好运印章 + TV”推进。

## 11. 变更记录

| 日期 | 变更 | 原因/决策 |
| --- | --- | --- |
| 2026-11-30 | 初稿 | 确认好运 TV 可见品牌、幸运红皮肤、日间/夜间 token、启动页与桌面资产统一改造方向 |
| 2026-11-30 | 实施完成，进入验收 | 品牌入口、好运红皮肤、schema 8 迁移、桌面图标与启动空壳已落地；前端 typecheck/build、外观迁移测试、后端编译与结构预算通过；浏览器与桌面人工验收待执行 |
| 2026-11-30 | 浏览器验收通过 | 品牌标记改用皮肤主色 `--primary`（`--workspace-accent` 在工作区壳内被静态灰覆写）；logo 边框开关与后端默认 `true` 对齐；标记失败兜底改为随包 `assets/app-icon.png` 并移除会残留的隐藏样式；夜间/日间、启动空壳、收起侧栏、画布顶栏、小屏、减少动效均实测通过 |
| 2026-12-01 | 标志改为四叶草、桌面窗口改为 1440×900 居中 | 用户要求图标与品牌标记用四叶草代表幸运，并解决首次打开为 800×960 竖条、侧栏被 1023px 断点隐藏的问题：图标生成器与五处 SVG 同步改为「双圆瓣 + 梯形楔」四叶草几何（光栅/矢量缝隙角度一致）；`desktopWindowOptions` 增加 `Width: 1440`、`Height` 960→900，`fitRectToWorkArea` 改为两轴 clamp + 固定居中；实测窗口 1440×900 且居中、exe 16–256px 图标为红底奶白四叶草 |
| 2026-11-30 | 桌面构建验收通过，修复图标透明缺陷 | `scripts/build-luckytv-test-windows.ps1` 产出 `dist/LuckyTV-test-win-x64`（exe + zip），窗口标题为「好运 TV」、启动 1.5s 进入 ready、WebView2 已写入本地状态；图标生成器 alpha 未乘 255 导致 `assets/app-icon.png` 近乎全透明（exe 图标与前端 fallback 均受影响），已修正并重新生成两侧图标；本机无 NSIS，安装器未打包 |
