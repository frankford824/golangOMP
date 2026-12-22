# 永箔工作流 · Yongbo Workflow

这个仓库包含运营主站、资产工作台及两者共用的 Go 后端。主站负责商品开发、任务流转、审核、成本和 ERP 对接。资产工作台负责素材交付、质检、计件和结算。两套前端独立构建、独立发布。

## 先选分支和入口

| 分支 | 用途 | 从哪里开始 |
| --- | --- | --- |
| `main` | 经验证的稳定代码基线 | 查看本指南及[架构索引](docs/V1_BACKEND_SOURCE_OF_TRUTH.md) |
| `dev/external-developer` | 共享后端、主站和资产工作台的日常开发与集成 | 后端看 `cmd/server/`，前端看 [Vue 开发约定](vue/AGENTS.md) |
| `oaback` | OA 原生客户端后端，包含人事、审批、订单、供应链、IM 及专属工作流 | 使用 [OA 后端指南](https://github.com/frankford824/golangOMP/blob/oaback/README.md) 和该分支的契约 |

OA 客户端调用的通用任务、资产等 `/v1/*` 接口仍由共享后端提供。本分支保留旧 OA 网页及扩展代码。修改 OA 专属服务时，请先切换到 `oaback`，避免把改动写到旧实现。

## 本地开发

Linux 和 WSL 下从仓库根目录开始。Go 版本以 [go.mod](go.mod) 为准，当前为 1.24.0。前端使用 Node.js 22 和 npm。仅开发前端时，可以先用测试模式查看主站。

### 共享后端

1. 准备独立的 MySQL 开发库和 Redis。确认库表及基础数据与当前版本匹配。
2. 参考 [MAIN 配置模板](deploy/main.env.example) 设置环境变量。至少核对 `MYSQL_DSN`、`REDIS_ADDR`、`REDIS_PASSWORD`、`REDIS_DB`。按需设置 `ERP_BRIDGE_BASE_URL`、`UPLOAD_SERVICE_*` 等外部服务地址，避免本地请求写入正式业务。
3. 参考 [身份配置示例](config/auth_identity.example.json) 准备本地身份配置，用 `AUTH_SETTINGS_FILE` 指定路径。首次创建配置管理员需要设置密码，已有管理员可省略密码以保留现有密码哈希。前端访问配置默认读取 [config/frontend_access.json](config/frontend_access.json)。

配置就绪后在仓库根目录启动服务。

```bash
go run ./cmd/server
```

MAIN 默认监听 8080。ERP Bridge 使用同一入口，在独立进程按 [Bridge 模板](deploy/bridge.env.example) 配置 8081。只读成本接口 `/api/cost/*` 仅在此模式挂载，使用独立的 `ERP_BRIDGE_COST_API_TOKEN`。同步服务 8082 单独维护。

### Vue 前端

```bash
cd vue
npm ci
```

在 `vue/` 中按任务选择命令，启动开发服务后以终端显示的地址为准。

| 用途 | 命令 | 入口或产物 |
| --- | --- | --- |
| 主站联调 | `VITE_DEV_API_PROXY_TARGET=http://127.0.0.1:8080 npm run dev` | `src/main.ts`，将 `/v1` 代理到本地服务 |
| 主站测试数据 | `npm run dev -- --mode test` | 仅用于本地界面验证 |
| 资产工作台开发 | `npm run dev:asset` | `src/asset-workbench/main.ts`，访问 `/asset.html` |
| 主站构建 | `npm run build:prod` | `vue/dist/index.html` |
| 资产工作台构建 | `npm run build:asset` | `vue/dist-asset/asset.html` |

不要将真实口令、密钥、生产令牌或本地环境文件提交到 Git。前端构建变量会进入浏览器，请勿用它们保存服务端凭据。

## 查找代码和接口

| 问题 | 依据 |
| --- | --- |
| 接口在哪里挂载、什么条件下生效 | [路由入口](transport/http.go)、[服务初始化](cmd/server/main.go)及所调用的注册函数 |
| 请求、响应及分页字段 | [共享 OpenAPI](docs/api/openapi.yaml) 和[前端接口索引](docs/frontend/INDEX.md) |
| 任务状态、组织权限、资源版本、定制和 SKU 策划 | [V8 架构与业务约束](docs/V1_BACKEND_SOURCE_OF_TRUTH.md) |
| 业务在哪一层实现 | `transport/handler/` 处理 HTTP，`service/` 编排业务，`domain/` 定义模型，`repo/mysql/` 负责持久化，`workers/` 处理后台工作 |
| OA 专属请求 | [oaback 的 OA OpenAPI](https://github.com/frankford824/golangOMP/blob/oaback/docs/api/oa-openapi.yaml) 及该分支的实际路由 |

查询历史任务时可使用历史类型筛选。新增策划任务使用 `sku_planning`。处理资源时按工作版本和定稿版本指针读取，权限由服务端按能力和组织范围判定。

## 验证改动

日常迭代先跑与改动相关的测试，按 [AGENTS.md](AGENTS.md) 扩大检查范围。以下命令均从仓库根目录执行。

```bash
# 后端完整检查，包含 vet、构建、测试、迁移静态检查及主契约校验
./scripts/agent-check.sh

# 前端单元测试、双入口构建和静态检查
(cd vue && npm run test:unit && npm run build:prod && npm run build:asset)
(cd vue && npm run design:audit && npm run asset:audit)

# 浏览器检查。首次运行前安装 Playwright 所需的 Chromium 及系统依赖
(cd vue && npx playwright install chromium)
(cd vue && npm run a11y:audit && npm run asset:a11y && npm run load:audit)
```

主 OpenAPI 变更时，在同一逻辑改动中同步接口实现、文档和 TypeScript 类型。生成后检查差异。

```bash
python3 scripts/docs/generate_frontend_docs.py
(cd vue && npm run gen:api-types && npm run gen:api-types:check)
git diff -- docs/frontend vue/src/services/v1Types/__generated__.ts
```

## 合并与发布

- 功能在开发分支集成。更新 `main` 前核对合并范围和检查结果，保留开发分支的提交历史。实际线上版本按组件的发布记录、Git 标签、二进制或静态产物清单核实。
- [共享后端发布](deploy/DEPLOYMENT_WORKFLOW.md)与[主站静态发布](deploy/FRONTEND_DIST_PUBLISH_SOP.md)分别执行。前端依赖新接口时先确认后端已提供该接口。
- 主站发布目录为仓库根的 `dist/front/`，按手册从 `vue/dist/` 准备。资产工作台使用[独立发布脚本](deploy/publish-asset-front.sh)读取 `vue/dist-asset/`。发布前核对 `static-artifact-manifest.json` 中的应用、入口和目标域名。
- 合并、发布与数据库迁移是独立操作。执行迁移前按完整文件名核对目标库台账和所属服务，不能按最大编号推断执行状态。生产变更需明确授权。
