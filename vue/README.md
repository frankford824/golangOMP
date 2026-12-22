# 设计流转自动化管理系统 - 前端

基于 `Vue 3 + TypeScript + Vite + Vue Router + Pinia + Tailwind CSS` 的业务前端项目。

> 当前项目已对接后端 API（非纯 mock），包含登录/注册、任务流转、审核、定制、仓库、组织与权限、导出与日志等核心功能。

## 快速开始

```bash
npm install
npm run dev
```

默认访问：`http://localhost:5173`

常用命令：

```bash
npm run dev
npm run build
npm run build:test
npm run build:prod
npm run preview
```

## 技术栈与目录

- 技术栈：Vue 3、TypeScript、Vite、Pinia、Vue Router、Axios、Tailwind CSS
- 主要目录：
  - `src/views`：页面层（任务中心、工作台、组织权限、日志等）
  - `src/components`：业务组件与基础组件
  - `src/services/api`：后端 API 封装
  - `src/domain`：读模型映射、业务规则与领域函数
  - `src/stores`：Pinia 状态管理
  - `src/oa`：OA 专属功能
  - `src/asset-workbench`：独立资产工作台

## 当前功能范围（高层）

- 认证：登录、注册、当前用户信息、密码相关流程
- 任务：列表筛选、详情、创建、设计/审核/仓库相关状态流转
- 工作台：设计工作台、审核工作台
- 协同：定制管理、仓库接收
- 组织权限：组织结构维护、用户与角色管理
- 运维侧：导出中心、日志管理、规则配置、看板/KPI/财务等视图

## 对接说明

- API 通过 `src/services/http.ts` 统一封装，使用相对路径 `baseURL: '/'`
- 开发环境依赖 Vite 代理；生产环境通常由 Nginx 反向代理
- 主站和 OA 的会话处理见 `src/services/http.ts` 和 `src/services/oaSession.ts`
- 接口字段遵循后端契约；展示层允许做中文映射，但不应改变提交字段语义

## 展示层约束（重要）

- 用户可见文案可做中文映射（状态、枚举、错误文案、占位提示等）
- 纯展示改动保持提交语义不变。涉及接口变更时按[根规则](../AGENTS.md)同步契约与调用方
- 映射逻辑优先放在读模型/展示层，避免污染 API DTO

## 开发与联调

- [前端开发约定](AGENTS.md)说明主站、OA 和资产工作台的入口、构建及验证方式。
- [主 OpenAPI](../docs/api/openapi.yaml) 覆盖原生 `/v1/*`，包括 OA 对它的调用。
- [OA 扩展 OpenAPI](../docs/api/oa-openapi.yaml) 覆盖 `/oa-api/*`。
