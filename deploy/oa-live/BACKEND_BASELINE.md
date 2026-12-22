# oaback 后端基线

本分支承载 OA 专属接口、IM 和设计工作流的 Go 实现。OA 域名也向客户端提供共享任务、资产等接口，这些请求继续由正式 MAIN 处理。共享 MAIN 的修复在共享 Go 基线维护。

## 独立构建

使用 Linux 或 WSL、Go 1.24.0，从本检出根目录执行以下命令，输出位置选一个新目录。

```bash
bash deploy/oa-live/build-backend.sh /tmp/yongbo-oa-backend
(cd /tmp/yongbo-oa-backend && sha256sum -c SHA256SUMS)
./oa check office  # 修改 IM 或交稿时用 ./oa check im
```

构建使用本分支的 Go 模块和 go.sum，可在仅有源码及 Go 模块依赖的检出中完成。该入口只生成三个 Linux amd64 文件和校验清单。日常提交、线上发布与回滚从[分支首页](../../README.md)进入。旧版 OA 网页的[构建脚本](https://github.com/frankford824/golangOMP/blob/a3291c647a9a8614848af1782d10135cb2b388ce/vue/scripts/build-oa.sh)和[发布脚本](https://github.com/frankford824/golangOMP/tree/a3291c647a9a8614848af1782d10135cb2b388ce/deploy/oa-live)保存在提交 `a3291c64` 中。

| 程序 | 源码入口 | 正式职责 |
|---|---|---|
| oa-extension | cmd/oa-extension | OA 登录会话适配、人事、财务审批、订单、供应链与价格服务；监听 18095 |
| oa-im | cmd/oa-im | 会话、附件及业务卡片，另承担精确订单明细路由；监听 18195 |
| oa-workflow | cmd/server | 通过 im-workflow.service 的 `OA_TASK_WORKFLOW_ONLY=1` 启动，只承接指定的交稿、审核及上传操作；监听 18198 |

工作流服务启动时必须使用上述专用模式。Centrifugo 是外部运行依赖，线上使用 v6.10.4，通过 18196 提供 `/ws/im`。进程环境、数据库连接和密钥通过现有服务器配置注入。OA 主接口契约在 `docs/api/oa-openapi.yaml`，工作流转发规则在 `deploy/oa-live/im-nginx.inc`。数据告警的 Python 接收服务在 `deploy/oa-live/dw-alerts/`，其 receiver.py 与现网文件的 SHA-256 均为 `517d4008aa755af352864f93b5966312789ccd360197a2e9a2357fc870b4d0ab`。正式库使用现有的 152–158、160–164 迁移，159 属于共享 ERP 变更。

## 2026-12-09 对账

| 正式组件 | 原构建基线 | 正式 SHA-256 |
|---|---|---|
| oa-extension | a3291c647a9a 加审批 v1.2、供应链等补丁 | 570f2a8d2f653f5a39e33d0742f25f545f90a973eceedc85b5cfcae2a85d5569 |
| oa-im | 8f81961b068c 加 12 月 5 日 IM 补丁 | 92a54ca731d243f4518f6d85f9fd5122a75100c8e593a80672b2ee099d1ae1fe |
| oa-workflow | 8f81961b068c 加 12 月 5 日稍后构建的工作流补丁 | e65a189c4e16c65736446f0d945a67f24191d807525a3de7d3c15fc76e447899 |
| Centrifugo | 外部网关 v6.10.4 | 1dfe4b0b727fd689cc3d49a09fd479a28c1c7cf5648287228481b50dc40aab12 |

上述三份 Go 正式程序来自不同源码快照。审查包保存了原始基线、补丁、构建命令及哈希。日常构建用本分支的统一源码，因此会生成一组新的构建哈希。本分支也保留现有的验收任务配置与回退路径。正式流量切换应单独安排。
