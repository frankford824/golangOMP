# 共享 Go 后端审查基线

正式版本 `v1.476-task-filing-b521b49e` 使用提交 `7635850a89bbb407892eceb899ac85d5eaeafc74` 和已上线的任务建档重试、任务列表业务时间补丁。共享主站与资产工作台的前端入口分别是 `vue/src/main.ts` 和 `vue/src/asset-workbench/main.ts`。

## 构建与校验

Linux 或 WSL 下，从当前目录所在的仓库根目录执行，使用 Go 1.24.0。

```bash
bash scripts/agent-check.sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 GOWORK=off go build -trimpath -buildvcs=false -o /tmp/yongbo-shared-main ./cmd/server
sha256sum /tmp/yongbo-shared-main
```

2026-12-09 从本基线构建的 MAIN 与正式 MAIN、Bridge 二进制一致，SHA-256 为 `61785099ec543999415959934932f775f3b662bb918694e2e2d1c331dfd0cfbd`。正式补丁 SHA-256 为 `b521b49eb56de61b7f5899b6397b626e00442593daba85825ec26c0ff4193d2c`。

本基线以正式版本建立为 detached worktree，用于审查已上线差异。后续进入集成线时应从当前集成 HEAD 审核、应用这组差异。业务代码以当前分支规则交付，生产发布仍按 `deploy/DEPLOYMENT_WORKFLOW.md` 操作。
