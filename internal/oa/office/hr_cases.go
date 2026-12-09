package office

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

const caseFields = "candidate_name mobile email department_id team_id manager_id job_title job_level employment_type cost_center planned_join_date probation_months account_provision_mode preset_roles preset_shop_ids offer_salary remark"

var caseStates = strings.Fields("draft pending_approval pre_onboarding provisioning completed rejected cancelled")

func (h *hrRequest) caseRow(lock bool) (hrRecord, error) {
	suffix := "WHERE id=?"
	if lock {
		suffix += " FOR UPDATE"
	}
	c, e := h.one(hrCases, suffix, h.r.PathValue("id"))
	if e != nil {
		return nil, e
	}
	own := hrInt(c["created_by"])
	if h.action == "people.onboarding.approve" {
		own = h.actor.ID
	} // exact pending assignee is checked again under lock
	return c, h.checkOrg(hrInt(c["department_id"]), hrInt(c["team_id"]), own)
}
func (h *hrRequest) caseList() (any, error) {
	page, ok := activityParam(h.r, "page", 1, 1000000)
	size, valid := activityParam(h.r, "size", 30, 200)
	if !ok || !valid {
		return nil, invalidHR("分页参数无效")
	}
	q := h.r.URL.Query()
	where, args := h.orgFilter("c.department_id", "c.team_id", "c.created_by")
	if q.Get("department_id") != "" {
		id := number(q.Get("department_id"))
		if id <= 0 {
			return nil, invalidHR("部门无效")
		}
		where += " AND c.department_id=?"
		args = append(args, id)
	}
	if v := q.Get("q"); v != "" {
		where += " AND (c.candidate_name LIKE ? OR c.case_no LIKE ? OR c.mobile LIKE ?)"
		for i := 0; i < 3; i++ {
			args = append(args, "%"+v+"%")
		}
	}
	counts := map[string]int64{"all": 0}
	for _, state := range caseStates {
		counts[state] = 0
	}
	rows, e := h.tx.QueryContext(h.Context, "SELECT status,COUNT(*) FROM oa_onboarding_cases c WHERE "+where+" GROUP BY status", args...)
	if e != nil {
		return nil, e
	}
	for rows.Next() {
		var k string
		var n int64
		if e = rows.Scan(&k, &n); e != nil {
			rows.Close()
			return nil, e
		}
		counts[k] = n
		counts["all"] += n
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	total := counts["all"]
	if state := q.Get("status"); state != "" && state != "all" {
		if !slices.Contains(caseStates, state) {
			return nil, invalidHR("入职状态无效")
		}
		total = counts[state]
		where += " AND c.status=?"
		args = append(args, state)
	}
	items, e := h.rows(hrCases, "c WHERE "+where+" ORDER BY c.created_at DESC,c.id DESC LIMIT ? OFFSET ?", append(args, size, (page-1)*size)...)
	return hrRecord{"items": items, "total": total, "counts": counts}, e
}
func (h *hrRequest) caseDetail() (any, error) {
	c, e := h.caseRow(false)
	if e != nil {
		return nil, e
	}
	id := c["id"]
	c["archive"], e = h.archiveView("onboarding_case_id", id)
	if e != nil {
		return nil, e
	}
	contract, e := h.one(hrContracts, "WHERE onboarding_case_id=?", id)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	c["contract"] = contract
	c["checklists"], e = h.rows(hrChecks, "WHERE case_id=? ORDER BY id", id)
	if e != nil {
		return nil, e
	}
	c["approval_steps"], e = h.rows(hrSteps, "WHERE case_id=? ORDER BY step_no", id)
	return c, e
}
func validateCase(c hrRecord) error {
	for _, k := range strings.Fields("candidate_name mobile job_title") {
		if strings.TrimSpace(hrString(c[k])) == "" {
			return invalidHR("缺少 " + k)
		}
	}
	if hrInt(c["department_id"]) < 1 || !hrDate(hrString(c["planned_join_date"])) {
		return invalidHR("部门或计划入职日期无效")
	}
	if v := hrString(c["employment_type"]); !slices.Contains(strings.Fields("full_time internship labor_service part_time outsourced"), v) {
		return invalidHR("用工类型无效")
	}
	if !slices.Contains(strings.Fields("auto manual rehire_reactivate skip"), hrString(c["account_provision_mode"])) {
		return invalidHR("账号办理方式无效")
	}
	if v := hrInt(c["probation_months"]); v < 0 || v > 127 {
		return invalidHR("试用月数无效")
	}
	return nil
}
func (h *hrRequest) caseCreate() (any, error) {
	if e := hrAllowed(h.body, caseFields+" submit_immediately archive contract"); e != nil {
		return nil, e
	}
	c := hrRecord{"status": "draft", "employment_type": "full_time", "account_provision_mode": "auto", "probation_months": 3, "preset_roles": []any{}, "preset_shop_ids": []any{}, "offer_salary": hrRecord{}, "version": 1}
	for k, v := range hrSubset(h.body, caseFields) {
		c[k] = v
	}
	if e := validateCase(c); e != nil {
		return nil, e
	}
	if e := h.checkOrg(hrInt(c["department_id"]), hrInt(c["team_id"]), h.actor.ID); e != nil {
		return nil, e
	}
	day := businessDate().Format(time.DateOnly)
	if e := h.exec("INSERT INTO oa_hr_case_numbers(case_day,last_number) VALUES(?,1) ON DUPLICATE KEY UPDATE last_number=last_number+1", day); e != nil {
		return nil, e
	}
	var seq int
	if e := h.tx.QueryRowContext(h.Context, "SELECT last_number FROM oa_hr_case_numbers WHERE case_day=?", day).Scan(&seq); e != nil {
		return nil, e
	}
	c["id"] = identifier()
	c["case_no"] = fmt.Sprintf("RZ-%s-%03d", strings.ReplaceAll(day, "-", ""), seq)
	c["created_by"] = h.actor.ID
	if e := h.insert(hrCases, c); e != nil {
		return nil, e
	}
	for _, item := range [][3]string{{"profile", "个人档案", "HR"}, {"contract", "签订合同", "HR"}, {"compensation", "入职定薪", "HR"}, {"account", "工作台账号", "IT"}} {
		if e := h.exec("INSERT INTO oa_onboarding_checklists(case_id,item_key,label,owner_role) VALUES(?,?,?,?)", c["id"], item[0], item[1], item[2]); e != nil {
			return nil, e
		}
	}
	if e := h.caseMaterials(c); e != nil {
		return nil, e
	}
	if h.body["submit_immediately"] == true {
		if e := h.startApproval(c); e != nil {
			return nil, e
		}
	}
	return h.one(hrCases, "WHERE id=?", c["id"])
}
func (h *hrRequest) checkItem(id any, key, state string) error {
	return h.exec("UPDATE oa_onboarding_checklists SET status=?,completed_by=IF(?='pending',NULL,?),completed_at=IF(?='pending',NULL,NOW()) WHERE case_id=? AND item_key=?", state, state, h.actor.ID, state, id, key)
}
func (h *hrRequest) caseMaterials(c hrRecord) error {
	id := c["id"]
	if v, ok := h.body["archive"]; ok {
		m, ok := v.(map[string]any)
		if !ok {
			return invalidHR("档案无效")
		}
		if len(hrSubset(m, archiveFields)) == 0 {
			return invalidHR("请填写个人档案或材料")
		}
		if _, e := h.saveArchive("onboarding_case_id", id, m); e != nil {
			return e
		}
		if e := h.checkItem(id, "profile", "done"); e != nil {
			return e
		}
	}
	if v, ok := h.body["contract"]; ok {
		m, ok := v.(map[string]any)
		if !ok {
			return invalidHR("合同无效")
		}
		if _, e := h.contractWrite(0, hrString(id), "", m); e != nil {
			return e
		}
		if e := h.checkItem(id, "contract", "done"); e != nil {
			return e
		}
	}
	if v, ok := h.body["offer_salary"]; ok {
		m, ok := v.(map[string]any)
		if !ok {
			return invalidHR("薪酬方案无效")
		}
		state := "pending"
		if len(m) > 0 {
			if e := validatePay(m, true); e != nil {
				return e
			}
			state = "done"
		}
		return h.checkItem(id, "compensation", state)
	}
	return nil
}
func (h *hrRequest) caseEdit() (any, error) {
	if e := hrAllowed(h.body, caseFields+" version archive contract"); e != nil {
		return nil, e
	}
	c, e := h.caseRow(true)
	if e != nil {
		return nil, e
	}
	if e = versionHR(h.body, c); e != nil {
		return nil, e
	}
	if c["status"] != "draft" && c["status"] != "pre_onboarding" && c["status"] != "provisioning" {
		return nil, staleHR()
	}
	if c["created_user_id"] != nil {
		return nil, staleHR()
	}
	patch := hrSubset(h.body, caseFields)
	for k, v := range patch {
		if c["status"] != "draft" && k != "remark" && jsonData(c[k]) != jsonData(v) {
			return nil, invalidHR("审批通过后不能更改申请条件")
		}
		c[k] = v
	}
	if e = validateCase(c); e != nil {
		return nil, e
	}
	if e = h.checkOrg(hrInt(c["department_id"]), hrInt(c["team_id"]), hrInt(c["created_by"])); e != nil {
		return nil, e
	}
	if e = h.caseMaterials(c); e != nil {
		return nil, e
	}
	patch["version"] = hrInt(c["version"]) + 1
	if e = h.update(hrCases, c["id"], patch); e != nil {
		return nil, e
	}
	return h.one(hrCases, "WHERE id=?", c["id"])
}
func (h *hrRequest) transition(c hrRecord, status string, extra hrRecord) (hrRecord, error) {
	if extra == nil {
		extra = hrRecord{}
	}
	extra["status"] = status
	extra["version"] = hrInt(c["version"]) + 1
	if e := h.update(hrCases, c["id"], extra); e != nil {
		return nil, e
	}
	return h.one(hrCases, "WHERE id=?", c["id"])
}
func (h *hrRequest) versionedCase(states ...string) (hrRecord, error) {
	c, e := h.caseRow(true)
	if e != nil {
		return nil, e
	}
	if e = versionHR(h.body, c); e != nil {
		return nil, e
	}
	if !slices.Contains(states, hrString(c["status"])) {
		return nil, staleHR()
	}
	return c, nil
}
func (h *hrRequest) notice(user any, kind string, payload hrRecord) error {
	return h.exec("INSERT INTO notifications(user_id,notification_type,payload) VALUES(?,?,?)", user, kind, jsonData(payload))
}
func (h *hrRequest) startApproval(c hrRecord) error {
	id := c["id"]
	salary, _ := c["offer_salary"].(map[string]any)
	if e := validatePay(salary, true); e != nil {
		return e
	}
	var manager int64
	e := h.tx.QueryRowContext(h.Context, `SELECT u.id FROM oa_office_org_managers m JOIN users u ON u.id=m.manager_id AND u.status='active' WHERE m.org_kind='department' AND m.org_id=?`, c["department_id"]).Scan(&manager)
	if errors.Is(e, sql.ErrNoRows) {
		return invalidHR("用人部门尚未配置在职主管")
	}
	if e != nil {
		return e
	}
	// A department can retain a manager after their approval grant changes.
	// Fail submission with an actionable validation error instead of stranding the case.
	var super bool
	if e = h.tx.QueryRowContext(h.Context, `SELECT `+hrProtectedUser+` FROM users u WHERE id=?`, manager).Scan(&super); e != nil {
		return e
	}
	reviewer := *h
	reviewer.action = "people.onboarding.approve"
	reviewer.actor.ID = manager
	reviewer.actor.SuperAdmin = super
	if e = reviewer.checkOrg(hrInt(c["department_id"]), hrInt(c["team_id"]), manager); e != nil {
		var f hrFault
		if errors.As(e, &f) && f.status == 403 {
			return invalidHR("部门主管尚未取得本部门的入职审批权限")
		}
		return e
	}
	type node struct {
		name, role string
		id         int64
	}
	nodes := []node{{"用人部门主管审批", "department_admin", manager}, {"人事合规与编制备案", "hr", 0}}
	total, e := monthlyOffer(salary)
	if e != nil {
		return e
	}
	high := hrString(c["job_level"]) != "" && slices.Contains(strings.FieldsFunc(os.Getenv("OA_HR_HIGH_JOB_LEVELS"), func(r rune) bool { return r == ',' }), hrString(c["job_level"]))
	if total >= 1200000 || high {
		nodes = append(nodes, node{"薪酬与总经办核准", "general_manager", 0})
	}
	// Keep previous rounds for the case history. The next pending node is
	// always a later step in the newly appended round.
	var previous int
	if e = h.tx.QueryRowContext(h.Context, "SELECT COALESCE(MAX(step_no),0) FROM oa_onboarding_approval_steps WHERE case_id=?", id).Scan(&previous); e != nil {
		return e
	}
	for i, n := range nodes {
		if n.id == 0 {
			uids, err := h.roleRecipients(n.role, "people.onboarding.approve", hrInt(c["department_id"]), hrInt(c["team_id"]))
			if err != nil {
				return err
			}
			if len(uids) == 0 {
				return invalidHR("尚未配置审批人：" + n.name)
			}
			n.id = uids[0]
		}
		state := "waiting"
		if i == 0 {
			state = "pending"
		}
		if e = h.exec("INSERT INTO oa_onboarding_approval_steps(case_id,step_no,node_name,approver_id,approver_role,status) VALUES(?,?,?,?,?,?)", id, previous+i+1, n.name, n.id, n.role, state); e != nil {
			return e
		}
		if i == 0 {
			if e = h.notice(n.id, "oa_onboarding_approval", hrRecord{"case_id": id, "title": n.name, "step_no": previous + 1}); e != nil {
				return e
			}
		}
	}
	_, e = h.transition(c, "pending_approval", nil)
	return e
}
func (h *hrRequest) submitCase() (any, error) {
	c, e := h.versionedCase("draft")
	if e != nil {
		return nil, e
	}
	if e = h.startApproval(c); e != nil {
		return nil, e
	}
	return h.one(hrCases, "WHERE id=?", c["id"])
}
func (h *hrRequest) decisionCase() (any, error) {
	c, e := h.versionedCase("pending_approval")
	if e != nil {
		return nil, e
	}
	id := c["id"]
	step, e := h.one(hrSteps, "WHERE case_id=? AND status='pending' FOR UPDATE", id)
	if e != nil {
		return nil, e
	}
	if hrInt(step["approver_id"]) != h.actor.ID {
		return nil, forbiddenHR()
	}
	action := hrString(h.body["action"])
	outcome := map[string]string{"approve": "approved", "return": "returned", "reject": "rejected"}[action]
	if outcome == "" {
		return nil, invalidHR("审批动作无效")
	}
	if e = h.exec("UPDATE oa_onboarding_approval_steps SET status=?,comment=?,decided_at=NOW() WHERE id=?", outcome, h.body["comment"], step["id"]); e != nil {
		return nil, e
	}
	state := "draft"
	switch action {
	case "reject":
		state = "rejected"
	case "approve":
		next, e := h.one(hrSteps, "WHERE case_id=? AND status='waiting' AND step_no>? ORDER BY step_no LIMIT 1 FOR UPDATE", id, step["step_no"])
		if errors.Is(e, sql.ErrNoRows) {
			state = "pre_onboarding"
		} else if e != nil {
			return nil, e
		} else {
			state = "pending_approval"
			if e = h.update(hrSteps, next["id"], hrRecord{"status": "pending"}); e != nil {
				return nil, e
			}
			if e = h.notice(next["approver_id"], "oa_onboarding_approval", hrRecord{"case_id": id, "step_no": next["step_no"], "title": next["node_name"]}); e != nil {
				return nil, e
			}
		}
	}
	return h.transition(c, state, nil)
}
func (h *hrRequest) arriveCase() (any, error) {
	c, e := h.versionedCase("pre_onboarding")
	if e != nil {
		return nil, e
	}
	day := hrString(h.body["actual_join_date"])
	if !hrDate(day) || day > businessDate().Format(time.DateOnly) {
		return nil, invalidHR("实际到岗日期无效")
	}
	return h.transition(c, "provisioning", hrRecord{"actual_join_date": day})
}
func (h *hrRequest) completeCase() (any, error) {
	c, e := h.versionedCase("provisioning")
	if e != nil {
		return nil, e
	}
	var ready bool
	e = h.tx.QueryRowContext(h.Context, "SELECT COUNT(*)=4 AND SUM(status IN ('done','waived'))=4 FROM oa_onboarding_checklists WHERE case_id=?", c["id"]).Scan(&ready)
	if e != nil {
		return nil, e
	}
	if !ready {
		return nil, invalidHR("办理清单尚未完成")
	}
	return h.transition(c, "completed", nil)
}
func (h *hrRequest) cancelCase() (any, error) {
	c, e := h.versionedCase("draft", "pending_approval", "pre_onboarding", "provisioning", "rejected")
	if e != nil {
		return nil, e
	}
	reason := strings.TrimSpace(hrString(h.body["reason"]))
	if reason == "" {
		return nil, invalidHR("请填写取消原因")
	}
	if e = h.exec("UPDATE oa_onboarding_approval_steps SET status='returned',comment=?,decided_at=NOW() WHERE case_id=? AND status='pending'", reason, c["id"]); e != nil {
		return nil, e
	}
	return h.transition(c, "cancelled", hrRecord{"remark": reason})
}
