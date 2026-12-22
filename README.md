# 永箔 OA 后端 · oaback

本分支为永箔 OA 原生客户端提供专属后端。旧版 OA 网页源码见[历史快照 `a3291c64`](https://github.com/frankford824/golangOMP/tree/a3291c647a9a8614848af1782d10135cb2b388ce/vue)。开发和发布在 Linux / WSL 下进行，Go 版本见 `go.mod`（当前 1.24.0）。发布机需要能用 `ssh jst_ecs` 免交互登录并管理现有 OA systemd 服务。

| 改什么 | 发布单元 | 主要代码 |
|---|---|---|
| 审批、人事、订单报表、供应链、价格、会话适配 | `office` | `cmd/oa-extension`、`internal/oa`、`transport/http.go` |
| 群聊、私聊、附件、业务卡片、精确订单行查询 | `im` | `cmd/oa-im`、`internal/im`、`transport/im.go` |
| 客户端交稿、审核、任务附件上传 | `im` | `cmd/server/oa_workflow.go`、`service/task_resource_workflow.go`、`service/task_asset_center_service.go` |

IM API 和设计工作流共用一个运行目录。`internal/oa/orders` 等公共代码可能影响两个单元，此时两个都测试并依次发布，先发提供兼容接口的一侧。通用任务列表、主站和资产工作台功能由共享 Go MAIN 承接。

入职办理、档案、合同、薪酬、首次改密及到期提醒的接入说明见[人事生命周期接口](docs/oa/hr-lifecycle.md)。

## 从修改到上线

分支推送到远端后，新开发者可用 `git clone -b oaback https://github.com/frankford824/golangOMP.git` 获取源码。以审批改动为例：

```bash
git switch oaback
git pull --ff-only
# 编辑代码后
./oa check office
git add -p                         # 新文件用 git add <文件路径>
git commit -m "fix(oa-finance): 修正审批分类统计"
git push origin oaback
./oa deploy office
```

修改聊天或交稿，把命令中的 `office` 换成 `im`。直接向 `oaback` 提交，推送后由有发布权限的人执行发布命令。一次发布选一个单元；发布读取远端 `origin/oaback` 当时的提交并打印 SHA。可在已推送若干提交后一起发布。

`./oa check` 跑所选单元的 Go 测试。迭代中也可用 `go test ./internal/oa/office -run TestTemplateDefaultsPutAndGet` 精确复测。接口有变化时一起修改对应契约，并运行：

```bash
go run ./cmd/tools/openapi-validate docs/api/oa-openapi.yaml
```

共享工作流接口契约在 `docs/api/openapi.yaml`；改动该文件时同样验证它，并运行 `python3 scripts/docs/generate_frontend_docs.py`。本地联调接开发配置时，办公扩展可用 `go run ./cmd/oa-extension`，IM 用 `go run ./cmd/oa-im`，设计工作流须用 `OA_TASK_WORKFLOW_ONLY=1 go run ./cmd/server`。办公服务的开发环境需提供 `OA_EXTENSION_DSN`、`OA_SOURCE_DSN`、`OA_FORMAL_DATABASE`，草稿和收款账户使用 `OA_OFFICE_ENCRYPTION_KEY`。IM 另需开发网关的 `YB_IM_API_KEY` 与 `YB_IM_JWT`。日常单元测试可直接运行。

## 发布、验收与回滚

`./oa deploy office` 或 `./oa deploy im` 自动构建、传输并校验二进制，从线上当前版本复制网页、配置及其他配套文件，原子切换该单元的 `current` 链接，只重启二进制发生变化的服务。若启动或就绪检查失败，脚本自动切回上一个版本。相同二进制重复发布只检查就绪状态。

```bash
./oa status office
./oa rollback office              # 回到这个单元上一次切换前的整套版本
./oa status im
ssh jst_ecs journalctl -u yongbo-oa-live -n 80 --no-pager
```

发布命令成功表示进程就绪。业务验收使用已登录客户端实际操作本次改动的功能，例如查看一张审批单、发送一条测试消息或查询已知 SKU。两个单元分别发布时，各自保留上一版和回滚记录。每次切换记录在对应目录的 `oaback-releases.log`。新版本内的 `OABACK_COMMIT`、`OABACK_SHA256SUMS`、`OABACK_PARENT` 分别记录提交、产物哈希及回滚目标。

| 单元 | 正式目录与进程 | 本机就绪检查 |
|---|---|---|
| office | `/srv/yongbo-oa-live/current` · `yongbo-oa-live` | `127.0.0.1:18095/oa-api/health` |
| im | `/srv/yongbo-oa-im/current` · `yongbo-oa-im`、`yongbo-oa-im-workflow` | `127.0.0.1:18195/ready`、`127.0.0.1:18198/ready` |

OA 域名当前只提供客户端接口。旧网页静态文件保留在 office 版本的 `web/` 中以便恢复，Nginx 对网页请求返回 404。Centrifugo 与 IM 共用版本目录，通过 `/ws/im` 提供实时连接。常规 Go 发布复用现网的网页、网关、systemd 单元和 Nginx 配置。

## 只有改到基础设施时才处理

- **数据库**。SQL 放在 `db/migrations/`。先在测试库验证，再单独授权在正式库应用。复用 `deploy/run-pending-migrations.sh`，其迁移目录是脚本上一级的 `db/migrations/`，正式执行时在发布暂存目录中仅放本次已核准的 SQL。先上兼容旧版的表结构，再发 Go；程序回滚只切二进制，数据库修订单独处理。暂存布局为 `<stage>/db/migrations/<批准文件>.sql` 和 `<stage>/deploy/run-pending-migrations.sh`，核准后执行 `bash <stage>/deploy/run-pending-migrations.sh --base-dir /root/ecommerce_ai`。
- **运行配置**。办公服务的配置在 `/etc/yongbo-oa-live/`，IM 与工作流配置在 `/etc/yongbo-oa-im/`。各服务所读文件及运行账号见 `deploy/oa-live/*.service`，开发配置应连接测试库与开发网关，密钥留在环境中。办公服务和 IM 会复用本机 `8080` 的共享身份服务。
- **网关和告警接收器**。IM 路由见 `deploy/oa-live/im-nginx.inc`，首次安装或网关变更参考 `install-im.sh`。发布脚本本身变更时可运行 `bash deploy/oa-live/tests/backend-release.sh` 在本地演练。Python 告警接收器有自己的[操作说明](deploy/oa-live/dw-alerts/README.md)。
- **构建与基线**。只生成本地程序时执行 `bash deploy/oa-live/build-backend.sh /tmp/oa-build`，输出位置选新目录。历史线上哈希、迁移和接口归属见[后端基线](deploy/oa-live/BACKEND_BASELINE.md)。共享后端的独立发布流程见[MAIN 发布文档](deploy/DEPLOYMENT_WORKFLOW.md)。
