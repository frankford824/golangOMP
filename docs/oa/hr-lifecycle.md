# 入职和在职人事接口 v1.0

原生客户端从 `GET /oa-api/me` 获取操作权限，具体路径和数据结构见 [OA OpenAPI](../api/oa-openapi.yaml)。八项新权限进入现有的角色权限目录。迁移只给已存在且名称匹配的角色编码添加建议权限，管理员可通过现有角色管理流程调整。组织范围和当前审批人由服务端校验。

## 入职办理

- 创建返回入职单当前版本。已有入职单、敏感档案和合同写入时携带各自的 `version`。新建档案可省略版本或传 0。返回 409 后重新读详情。清单状态随材料写入更新。
- 草稿可以直接提交。第一个节点取用人部门已配置的在职主管，第二个节点取该组织范围内有入职审批授权的 HR。加签节点取总经办。存在多名同角色审批人时按用户 ID 取第一位。退回后的再次提交保留上一轮的节点。审批中心的 `oa_onboarding_case` 待办使用 `payload.document_id` 调用入职单的 `decision` 接口。
- 金额单位是分。加签月总包按转正底薪、岗位津贴、绩效目标和餐交补贴之和计算，达到 1,200,000 分即加签。额外高职级从环境变量 `OA_HR_HIGH_JOB_LEVELS` 读取，用英文逗号分隔实际职级名称。
- 预览返回临时密码建议。客户端可将建议作为 `initial_password` 提交；省略时，服务端会另行生成。首次成功开通的响应包含 `one_time_password`，后续详情或重试只返回办理结果。客户端应在内存中展示，避免记录密码。
- 开号事务同时更新共享账号和角色、店铺任期、合同和档案关联、入职定薪、任职异动、群成员和清单。返聘须核对已停用账号的匹配结果。选 `skip` 时清单账号项记为 `waived`，档案和合同仍可按入职单查询，薪酬保留在 offer 中。
- 入职确认后，薪酬调整新增一条记录，旧方案的结束日为新方案生效日前一天。历史按生效日期倒序返回。按指定日期取薪时，同时检查生效日和结束日。
- 查看身份证和银行卡明文需要 `reveal=1`，同时校验业务查看权限、敏感查看权限和人员范围。审计写入与读取在同一事务提交。掩码回传保留原密文。继续使用既有 `OA_OFFICE_ENCRYPTION_KEY`，证件查重使用独立用途派生的盐。
- OA 进程按上海时间 09:00 扫描合同、试用期和待报到提醒。进程在 09:00 后启动时补扫当天。通知和去重记录在同一事务写入现有通知中心。

## 后端交付与验证

1. 在测试库应用 `db/migrations/165_oa_hr_lifecycle.sql` 的正向段。生产迁移、授权和发布仍按仓库流程执行。
2. OA 写连接与共享身份数据必须处于同一正式数据库。既有 OA 运行权限上，新增权限按 `deploy/oa-live/provision.py --hr-lifecycle` 配置。
3. 共享 MAIN 身份服务需要包含初始密码限制的版本。登录响应 `data.user.must_change_password=true` 时，客户端先调用 `PUT /v1/auth/password` 或 `POST /v1/me/change-password`，成功后重新登录。上线顺序为迁移、服务账号权限、共享身份服务、OA office。办公进程负责启动提醒任务。
4. 隔离 MySQL 8 回归使用 `OA_HR_TEST_SOCKET=/path/to/test/mysql.sock go test ./internal/oa/office -run TestHR -count=1`。测试通过本地 Unix socket 创建独立的临时数据库并在结束时删除。共享身份的首次改密单测为 `go test ./service -run TestProvisionedAccountMustRotatePasswordBeforeBusinessAccess`。
