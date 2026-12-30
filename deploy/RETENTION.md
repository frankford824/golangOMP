# 生产发布与磁盘保留

在 jst_ecs 上，/root/ecommerce_ai/ops/retention/retention.py 是发布和每日 02:35 回收使用的同一份策略。常规发布不得改变保留数。不得用 --keep 10、--keep 10000、--keep-releases 0 或临时环境变量关闭轮转。不要在运行标准发布命令前另做一次相同版本的全备。

| 范围 | 自动处理规则 |
|---|---|
| backups/production-release | 按文件名的 UTC 时间保留最新三份 jst_erp 全备及校验文件。正常切换时在迁移前执行一次单事务导出。压缩流可读、包含建表语句和导出完成标记，且记录 SHA-256 后才可轮转。保留集损坏时停止删除并报告。 |
| releases | 按数值版本保留最新五个完整版本。当前版本、切换前版本和被占用的目录受到额外保护。并行候选不触发正式轮转。 |
| /var/www/backups | 仅识别两个域名的标准时间戳目录。主站、资产工作台各保留最近五份回滚副本。检查应用标识、入口及所引用的静态资源。特殊命名的人工快照不自动清理。 |
| incoming | 发布验证后比对解压文件和压缩包。定时兜底只删有逐文件一致压缩包的解压副本。顶层无独立校验凭据的传输包在版本目录已移除且满三天后清理，packages 和人工排查文件不参与。 |
| 中断文件和静态暂存 | 仅处理满 24 小时、未占用的已知命名临时文件。静态暂存目录须与线上站点或备份内容匹配。 |
| 日志 | 仅轮转过的标准 MAIN、Bridge、Sync 压缩日志保留 14 天，合计目标上限 2 GiB，至少保留最近 24 小时。活跃日志、专项日志、审计记录和数据库文件不处理。 |
| Go 构建缓存 | 目标上限 4 GiB，仅回收超过 72 小时的标准冷缓存，编译中或有运行的 Actions 作业时跳过。 |

所有正式入口共用 run/ops-retention.lock。发布冲突时立即退出，定时任务最多等待 30 分钟。启动守护进程前关闭继承的锁描述符。生产主机使用 Linux、Python 3.11 以上、flock、ionice、Node、rsync 和现有部署依赖。

## 操作和核验

默认只列计划。执行前应核对 current、保留清单和已占用路径。以下命令在服务器运行。

```bash
cd /root/ecommerce_ai
ops/retention/ops-retention-cleanup.sh --dry-run
ops/retention/ops-retention-cleanup.sh --scope backups --dry-run
ops/retention/ops-retention-cleanup.sh --apply
ops/retention/ops-retention-cleanup.sh --dry-run
```

记录位于 ops/retention/history/YYYY-MM.jsonl。每次清理记录操作前后容量和实际回收对象。完整巡检还记录各主要目录的占用，最近一次快照保存在 last-snapshot.json。日增量超过 5 GiB、用量达到 80%、85%、90% 或执行失败时写入本机系统日志。发布要求整盘使用率未进入 df 的 95% 区间，且在预留预计新全备的 125% 和 1 GiB 发布空间后还有 10 GiB 可用。静态发布预留 128 MiB 加 10 GiB。容量不足先排查，不能通过砍掉最后的有效备份放行。

全备校验回执绑定路径、设备、inode、大小、纳秒级 mtime 和 ctime、SHA-256，最长复用七天。回执失效会重新流式读取，定时任务使用低优先级。文件完整性验证不代表完成了数据库恢复演练。保留集有损坏时先移交核验，禁止自动删除较老的正常恢复点。

临时例外仅在有授权时添加到 ops/retention/holds.json。每项须给出单个绝对路径、原因和过期 Unix 秒。例外只能增加保护，不能减少保留数。

```json
[{"path":"/root/ecommerce_ai/releases/v1.500","reason":"专项回滚演练","expires_unix":1798704000}]
```

## 独立更新运维脚本

1. 在仓库运行 bash deploy/tests/self-hosted-release.test.sh 和 bash deploy/tests/deploy-process-guards.test.sh。核对现有入口、服务器磁盘、健康状态和 current 指向。不要运行后端发布或数据库迁移来安装回收策略。
2. 在生产锁内备份原脚本和 /etc/cron.d/ecommerce_ai_retention。保留 ops/retention/ 下的校验回执、历史、例外文件。将 retention.py、retention-lock.sh、ops-retention-cleanup.sh、backup-production-db.sh、publish-front-on-host.sh、verify-static-artifact.mjs 安装到 ops/retention/。同步 scripts/ 和 current/deploy/ 的同名运维文件和 remote-deploy.sh、deploy-on-host.sh、lib.sh。用同目录临时文件原子替换，脚本由 root 持有。
3. 先执行预演，再将 ops-retention.cron 正式安装为 /etc/cron.d/ecommerce_ai_retention，root:root，0644。显式运行一次定时任务，再预演确认没有意外待删对象。验证正式版本、两站入口、进程及服务健康。
4. 需要回退时先停用回收任务，在生产锁内恢复备份的运维文件。旧任务可能误处理整目录，应保持停用至重新核验。回退脚本不能恢复已删除的历史文件。

脚本本身不执行数据库记录清理、表重建或 Binlog 操作。勿用历史工作树内未升级的发布脚本手动切换生产。
