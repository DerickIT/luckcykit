# LuckyTV 文档

LuckyTV 是一个本地优先的 AI 短剧与影视创作工作台。本页只收录公开使用、开发和维护所需的文档。

## 开始使用

- [项目首页与快速开始](../README.md)
- [快速开始指南](../QUICKSTART.md)
- [功能概览](content/docs/overview/features.mdx)
- [Agent、Skills 与工作流实机案例](content/docs/overview/examples.mdx)
- [桌面安装说明](desktop-install.md)
- [Linux 安装说明](linux-install.md)
- [桌面端更新与离线安装包](content/docs/backend/desktop-updater.mdx)
- [本地优先架构](local-first-architecture.md)
- [桌面端本地开发](desktop-local-development.md)
- [桌面端发布](desktop-release.md)

## 配置与数据

- [本地工作区数据源](local-workspace-data-sources.md)
- [模型配置持久化](local-model-config-persistence.md)
- [存储与导出设置](storage-settings.md)
- [桌面账号与钱包](content/docs/backend/desktop-account.mdx)
- [提示词长度由服务端校验](content/docs/backend/video-prompt-limits.mdx)

## 开发参考

- [AI 辅助开发工作流与技术约束](ai-development-workflow.md)
- [需求记录规范与模板](requirements/README.md)
- [LuckyTV 当前产品需求基线（代码反推）](requirements/002-current-product-baseline.md)
- [恢复短剧项目工作台入口](requirements/003-restore-drama-workbench-entry.md)
- [云服务生产闭环与 OneAPI 托管模型](requirements/004-cloud-hosted-model-oneapi.md)
- [微信云账户、点数与 API Token 生产闭环](requirements/005-wechat-cloud-production.md)
- [声明式模型目录](requirements/006-declarative-model-catalog.md)
- [旁白音频时间线](requirements/007-narration-audio-timeline.md)
- [luckytv.app 自建 NewAPI 方案一与分阶段实施](requirements/008-luckytv-app-newapi-plan-one.md)
- [早期微信登录与托管模型讨论稿](requirements/001-wechat-auth-hosted-model-service.md)
- [云服务架构方案](technical/cloud-service-architecture.md)
- [云服务技术设计](technical/cloud-service.md)
- [云服务 Agent 与 Skills 设计](skills/cloud-service-skills.md)
- [依赖安全基线](technical/dependency-security.md)
- [后端本地开发](content/docs/backend/local-development.mdx)
- [外部 Agent 接入](content/docs/backend/external-agents.mdx)
- [luckytv 命令行基础使用](content/docs/backend/luckytv-cli.mdx)
- [HTTP API](content/docs/backend/http-api.mdx)
- [代码地图](content/docs/backend/code-map.mdx)
- [后端数据库](content/docs/backend/backend-database.mdx)
- [任务运行时稳定性](content/docs/backend/task-runtime-stability.mdx)
- [生成失败归类](content/docs/backend/generation-errors.mdx)
- [开发一个插件](content/docs/plugins/plugin-development.mdx)
- [插件参考](content/docs/plugins/plugin-reference.mdx)
- [接入生成服务](content/docs/plugins/plugin-generation.mdx)
- [写一个技能](content/docs/plugins/skills.mdx)
- [插件系统怎么运转](content/docs/plugins/plugin-system.mdx)
- [AI 审美批改插件](content/docs/plugins/ai-art-critique.mdx)

## 项目治理

- [贡献指南](../CONTRIBUTING.md)
- [安全策略](../SECURITY.md)
- [项目许可](../LICENSE)
- [许可范围与使用场景](content/docs/overview/licensing.mdx)
- [第三方声明](../THIRD_PARTY_NOTICES.md)
- [媒体组件的许可与源码交付](media-source-distribution.md)
