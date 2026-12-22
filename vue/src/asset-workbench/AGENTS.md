# 资产工作台

在 [Vue 约定](../../AGENTS.md) 基础上，保持工作台独立构建和样式隔离。

- `app/` 负责接线，`pages/` 编排页面，`features/` 承载业务操作，`shared/` 复用工作台内部能力。复杂列表优先用现有 WorkbenchDataGrid。
- 可复用通用 HTTP、登录与权限基础能力及下载、导出、格式化工具。禁止引入主站 AppShell、路由、views 或 main.css。复用 AssetPreviewMedia 时只传已解析的 `resolvedPreviewUrl`，不走主站 assetId 预览契约。
- 样式限定在 `.aw-root`，使用 `aw-` 类名和 `--aw-*` 变量，复用 `styles/tokens.css` 和 `styles/recipes.css`。需要填写原因时用页面内表单。
- 新增页面、组件或调整依赖、样式边界时，在 `vue/` 运行 `npm run asset:audit`。具体检查见[架构审计脚本](../../scripts/asset-workbench-architecture-audit.mjs)。
