package office

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mozillazg/go-pinyin"
	"golang.org/x/crypto/bcrypt"
)

var hrUsername = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.-]{1,63}$")

func initialSecret() (string, error) {
	var raw [18]byte
	if _, e := rand.Read(raw[:]); e != nil {
		return "", e
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}
func nextEmployeeNo(used []int) (int, error) {
	seen := make([]bool, 10000)
	maximum := -1
	for _, n := range used {
		if n >= 0 && n < len(seen) {
			seen[n] = true
			maximum = max(maximum, n)
		}
	}
	if maximum < 9999 {
		return maximum + 1, nil
	}
	for n, b := range seen {
		if !b {
			return n, nil
		}
	}
	return 0, invalidHR("工号已用尽")
}
func usernameStem(name string) string {
	a := pinyin.NewArgs()
	a.Style = pinyin.Normal
	a.Fallback = func(r rune, a pinyin.Args) []string {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			return []string{strings.ToLower(string(r))}
		}
		return nil
	}
	s := strings.Join(pinyin.LazyPinyin(name, a), "")
	if len(s) < 2 {
		s = "yb" + s
	}
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}
func (h *hrRequest) accountPlan(c hrRecord) (hrRecord, error) {
	var dept string
	if e := h.tx.QueryRowContext(h.Context, "SELECT name FROM org_departments WHERE id=? AND enabled=1", c["department_id"]).Scan(&dept); e != nil {
		return nil, e
	}
	preset, e := h.one(hrPresets, `WHERE enabled=1 AND ((job_title_pattern<>'' AND LOCATE(job_title_pattern,?)>0) OR (department_name<>'' AND department_name=?)) ORDER BY (job_title_pattern<>'' AND LOCATE(job_title_pattern,?)>0) DESC,CHAR_LENGTH(job_title_pattern) DESC,id LIMIT 1`, c["job_title"], dept, c["job_title"])
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	roles := hrList(c["preset_roles"])
	if len(roles) == 0 {
		roles = hrList(preset["default_roles"])
	}
	if len(roles) == 0 {
		roles = []any{"member"}
	}
	groups := hrList(preset["default_im_groups"])
	if groups == nil {
		groups = []any{}
	}
	rows, e := h.tx.QueryContext(h.Context, "SELECT employee_no FROM users WHERE employee_no IS NOT NULL ORDER BY employee_no")
	if e != nil {
		return nil, e
	}
	var used []int
	for rows.Next() {
		var n int
		if e = rows.Scan(&n); e != nil {
			rows.Close()
			return nil, e
		}
		used = append(used, n)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	n, e := nextEmployeeNo(used)
	if e != nil {
		return nil, e
	}
	stem := usernameStem(hrString(c["candidate_name"]))
	switch preset["username_rule"] {
	case "pinyin_empno":
		stem += strconv.Itoa(n)
	case "prefix_empno":
		stem = fmt.Sprintf("yb%04d", n)
	}
	username := stem
	for i := 2; ; i++ {
		var taken bool
		if e = h.tx.QueryRowContext(h.Context, "SELECT EXISTS(SELECT 1 FROM users WHERE username=?)", username).Scan(&taken); e != nil {
			return nil, e
		}
		if !taken {
			break
		}
		username = stem + strconv.Itoa(i)
	}
	plan := hrRecord{"suggested_username": username, "suggested_employee_no": n, "matched_preset_id": preset["id"], "matched_preset_name": preset["name"], "recommended_roles": roles, "recommended_im_groups": groups}
	matches, e := h.tx.QueryContext(h.Context, `SELECT u.id,u.username,u.status FROM users u WHERE u.status IN ('active','disabled') AND (u.mobile=? OR EXISTS(SELECT 1 FROM oa_employee_archives prev JOIN oa_employee_archives draft ON prev.id_number_hash=draft.id_number_hash WHERE prev.user_id=u.id AND draft.onboarding_case_id=?)) ORDER BY u.id LIMIT 2`, c["mobile"], c["id"])
	if e != nil {
		return nil, e
	}
	defer matches.Close()
	for matches.Next() {
		var uid int64
		var uname, status string
		if e = matches.Scan(&uid, &uname, &status); e != nil {
			return nil, e
		}
		if status == "active" || plan["existing_disabled_user_id"] != nil {
			return nil, hrFault{409, "身份匹配到在职员工或多个历史账号，请核对"}
		}
		plan["existing_disabled_user_id"] = uid
		plan["existing_disabled_username"] = uname
	}
	return plan, matches.Err()
}
func (h *hrRequest) provisionPreview() (any, error) {
	c, e := h.caseRow(false)
	if e != nil {
		return nil, e
	}
	plan, e := h.accountPlan(c)
	if e != nil {
		return nil, e
	}
	plan["suggested_password"], e = initialSecret()
	return plan, e
}
func (h *hrRequest) provisionAccount() (any, error) {
	c, e := h.caseRow(true)
	if e != nil {
		return nil, e
	}
	if result := c["provision_result"]; result != nil {
		return result, nil
	}
	if c["created_user_id"] != nil {
		return nil, staleHR()
	}
	if e = versionHR(h.body, c); e != nil {
		return nil, e
	}
	if c["status"] != "provisioning" {
		return nil, staleHR()
	}
	mode := hrString(h.body["mode"])
	result := hrRecord{"mode": mode, "provisioned_by": h.actor.ID, "provisioned_at": time.Now().UTC().Format(time.RFC3339), "assigned_roles": []any{}, "assigned_shop_ids": []any{}, "assigned_im_groups": []any{}}
	if mode == "skip" {
		if _, e = h.transition(c, "provisioning", hrRecord{"provision_result": result, "account_provision_mode": mode}); e != nil {
			return nil, e
		}
		return result, h.checkItem(c["id"], "account", "waived")
	}
	if !slices.Contains([]string{"auto", "manual", "rehire_reactivate"}, mode) {
		return nil, invalidHR("开通方式无效")
	}
	var ready int
	if e = h.tx.QueryRowContext(h.Context, "SELECT COUNT(*) FROM oa_onboarding_checklists WHERE case_id=? AND item_key IN ('profile','contract','compensation') AND status='done'", c["id"]).Scan(&ready); e != nil {
		return nil, e
	}
	if ready != 3 {
		return nil, invalidHR("开通前请完成档案、合同和入职定薪")
	}
	if e = lockManagers(h.Context, h.tx); e != nil {
		return nil, e
	}
	plan, e := h.accountPlan(c)
	if e != nil {
		return nil, e
	}
	roles := plan["recommended_roles"]
	if v, ok := h.body["roles"]; ok {
		roles = v
	}
	groups := plan["recommended_im_groups"]
	if v, ok := h.body["im_groups"]; ok {
		groups = v
	}
	shops := c["preset_shop_ids"]
	if v, ok := h.body["shop_ids"]; ok {
		shops = v
	}
	if len(hrList(roles)) == 0 {
		roles = []any{"member"}
	}
	uid := hrInt(plan["existing_disabled_user_id"])
	if (uid != 0) != (mode == "rehire_reactivate") || mode == "rehire_reactivate" && (uid <= 0 || hrInt(h.body["reactivate_user_id"]) != uid) {
		return nil, hrFault{409, "返聘须选择经身份匹配的停用账号"}
	}
	username := hrString(h.body["username"])
	if username == "" {
		if mode == "manual" {
			return nil, invalidHR("手动开通需要登录名")
		}
		username = hrString(plan["suggested_username"])
	}
	n := int(hrInt(plan["suggested_employee_no"]))
	if v, ok := h.body["employee_no"]; ok {
		n = int(hrInt(v))
	}
	if !hrUsername.MatchString(username) || n < 0 || n > 9999 {
		return nil, invalidHR("登录名或工号无效")
	}
	password := hrString(h.body["initial_password"])
	if password == "" {
		password, e = initialSecret()
		if e != nil {
			return nil, e
		}
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, invalidHR("初始密码须为 8 至 72 字节")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if e != nil {
		return nil, e
	}
	var dept, team string
	if e = h.tx.QueryRowContext(h.Context, "SELECT name FROM org_departments WHERE enabled=1 AND id=?", c["department_id"]).Scan(&dept); e != nil {
		return nil, e
	}
	var teamID any
	if hrInt(c["team_id"]) > 0 {
		teamID = c["team_id"]
		if e = h.tx.QueryRowContext(h.Context, "SELECT name FROM org_teams WHERE enabled=1 AND id=? AND department_id=?", teamID, c["department_id"]).Scan(&team); e != nil {
			return nil, e
		}
	}
	var protectedOrg bool
	if e = h.tx.QueryRowContext(h.Context, `SELECT EXISTS(SELECT 1 FROM auth_org_role_policies p JOIN auth_roles r ON r.id=p.role_id WHERE p.enabled=1 AND r.archived_at IS NULL AND r.code='super_admin' AND ((p.subject_type='department' AND p.subject_id=?) OR (p.subject_type='team' AND p.subject_id=?)))`, c["department_id"], teamID).Scan(&protectedOrg); e != nil {
		return nil, e
	}
	if protectedOrg {
		return nil, forbiddenHR()
	}
	if uid == 0 {
		res, e := h.tx.ExecContext(h.Context, `INSERT INTO users(username,employee_no,display_name,department,department_id,team,team_id,mobile,email,password_hash,status,employment_type,must_change_password) VALUES(?,?,?,?,?,?,?,?,?,?,'active',?,1)`, username, n, c["candidate_name"], dept, c["department_id"], team, teamID, c["mobile"], hrString(c["email"]), hash, c["employment_type"])
		if e != nil {
			return nil, e
		}
		uid, e = res.LastInsertId()
		if e != nil {
			return nil, e
		}
	} else {
		if uid == h.actor.ID {
			return nil, forbiddenHR()
		}
		if e = h.employee(uid); e != nil {
			return nil, e
		}
		var protected bool
		var oldNo sql.NullInt64
		var oldStatus string
		if e = h.tx.QueryRowContext(h.Context, `SELECT username,employee_no,status,`+hrProtectedUser+` FROM users u WHERE id=? FOR UPDATE`, uid).Scan(&username, &oldNo, &oldStatus, &protected); e != nil {
			return nil, e
		}
		if protected || oldStatus != "disabled" {
			return nil, forbiddenHR()
		}
		if oldNo.Valid && h.body["employee_no"] == nil {
			n = int(oldNo.Int64)
		}
		if e = h.exec("UPDATE users SET status='active', display_name=?,employee_no=?,department=?,department_id=?,team=?,team_id=?,mobile=?,email=?,employment_type=?,password_hash=?,must_change_password=1,managed_departments_json=NULL,managed_teams_json=NULL WHERE id=?", c["candidate_name"], n, dept, c["department_id"], team, teamID, c["mobile"], hrString(c["email"]), c["employment_type"], hash, uid); e != nil {
			return nil, e
		}
		for _, q := range []string{"DELETE FROM user_roles WHERE user_id=?", "DELETE FROM auth_user_role_assignments WHERE user_id=?", "UPDATE user_sessions SET revoked_at=NOW() WHERE user_id=? AND revoked_at IS NULL"} {
			if e = h.exec(q, uid); e != nil {
				return nil, e
			}
		}
	}
	var policyRevision int64
	if e = h.tx.QueryRowContext(h.Context, "SELECT policy_revision FROM auth_policy_state WHERE singleton_id=1 FOR UPDATE").Scan(&policyRevision); e != nil {
		return nil, e
	}
	if e = h.assignRoles(uid, hrList(roles)); e != nil {
		return nil, e
	}
	if e = h.exec("UPDATE auth_policy_state SET policy_revision=? WHERE singleton_id=1", policyRevision+1); e != nil {
		return nil, e
	}
	if e = h.exec("INSERT INTO auth_policy_events(policy_revision,actor_id,action,target_type,target_id,reason,after_json) VALUES(?,?,'onboarding_provision','user',?,?,?)", policyRevision+1, h.actor.ID, strconv.FormatInt(uid, 10), c["case_no"], jsonData(roles)); e != nil {
		return nil, e
	}
	if e = h.bindEmployment(c, uid, n, mode, hrList(shops)); e != nil {
		return nil, e
	}
	if e = h.addJoiningGroups(uid, hrList(groups)); e != nil {
		return nil, e
	}
	if h.body["send_welcome_notice"] == true {
		if e = h.notice(uid, "oa_onboarding_welcome", hrRecord{"case_id": c["id"], "title": "欢迎入职"}); e != nil {
			return nil, e
		}
	}
	result["user_id"] = uid
	result["username"] = username
	result["employee_no"] = n
	result["assigned_roles"] = roles
	result["assigned_shop_ids"] = shops
	result["assigned_im_groups"] = groups
	result["must_change_password"] = true
	if _, e = h.transition(c, "provisioning", hrRecord{"created_user_id": uid, "account_provision_mode": mode, "provision_result": result}); e != nil {
		return nil, e
	}
	if e = h.checkItem(c["id"], "account", "done"); e != nil {
		return nil, e
	}
	// The transaction wrapper commits before encoding the response. Never persist the secret.
	result["one_time_password"] = password
	return result, nil
}
func (h *hrRequest) bindEmployment(c hrRecord, uid int64, n int, mode string, shops []any) error {
	day := hrString(c["actual_join_date"])
	p, e := lockPerson(h.r, h.tx, person{ID: uid})
	if e != nil {
		return e
	}
	p.Joined = day
	p.ManagerID = hrInt(c["manager_id"])
	p.EmploymentType = hrString(c["employment_type"])
	p.Version++
	if p.ManagerID > 0 {
		var active bool
		if e = h.tx.QueryRowContext(h.Context, "SELECT EXISTS(SELECT 1 FROM users WHERE id=? AND status='active' AND id<>?)", p.ManagerID, uid).Scan(&active); e != nil {
			return e
		}
		if !active {
			return invalidHR("直属主管无效")
		}
	}
	kind := "hire"
	if mode == "rehire_reactivate" {
		kind = "rehire"
	}
	event := change{Kind: kind, ActorID: h.actor.ID, EffectiveDate: day, DepartmentID: hrInt(c["department_id"]), TeamID: hrInt(c["team_id"]), ManagerID: p.ManagerID, JobTitle: hrString(c["job_title"]), JobLevel: hrString(c["job_level"]), EmploymentType: p.EmploymentType}
	p.Events = append(p.Events, event)
	if len(shops) > 0 {
		if h.app.bindings == nil {
			return errors.New("shop directory unavailable")
		}
		_, _, directory, e := h.app.bindings(h.Context, &n)
		if e != nil {
			return e
		}
		for _, v := range shops {
			sid := fmt.Sprint(v)
			if !slices.ContainsFunc(directory, func(s BindingShop) bool { return s.ID == sid && s.Selectable }) {
				return invalidHR("店铺不可分配")
			}
			p.Terms = append(p.Terms, term{ShopID: sid, From: day})
		}
	}
	if e = savePerson(h.r, h.tx, p); e != nil {
		return e
	}
	if e = recordPersonEvent(h.Context, h.tx, uid, event); e != nil {
		return e
	}
	if e = h.exec(`INSERT INTO oa_office_person_profiles(user_id,version,manager_id,joined,job_title,job_level,cost_center,updated_by) VALUES(?,1,?,?,?,?,?,?) ON DUPLICATE KEY UPDATE version=version+1,manager_id=VALUES(manager_id),joined=VALUES(joined),job_title=VALUES(job_title),job_level=VALUES(job_level),cost_center=VALUES(cost_center),updated_by=VALUES(updated_by)`, uid, p.ManagerID, day, event.JobTitle, event.JobLevel, hrString(c["cost_center"]), h.actor.ID); e != nil {
		return e
	}
	if e = h.exec("INSERT INTO oa_office_person_contacts(user_id,payload,employment_type) VALUES(?,JSON_OBJECT(),?) ON DUPLICATE KEY UPDATE employment_type=VALUES(employment_type)", uid, p.EmploymentType); e != nil {
		return e
	}
	if p.ManagerID > 0 {
		if e = checkManagerGraph(h.Context, h.tx); e != nil {
			return e
		}
	}
	if e = h.bindArchive(c["id"], uid, mode == "rehire_reactivate"); e != nil {
		return e
	}
	var seq int
	if e = h.tx.QueryRowContext(h.Context, "SELECT COALESCE(MAX(seq_no),0)+1 FROM oa_employee_contracts WHERE user_id=?", uid).Scan(&seq); e != nil {
		return e
	}
	if e = h.exec(`UPDATE oa_employee_contracts SET user_id=?,seq_no=?,contract_no=IF(contract_no=CONCAT('YB-HT-',YEAR(created_at),'-',onboarding_case_id,'-1'), CONCAT('YB-HT-',YEAR(created_at),'-',?,'-',?),contract_no),version=version+1 WHERE onboarding_case_id=?`, uid, seq, uid, seq, c["id"]); e != nil {
		return e
	}
	salary, _ := c["offer_salary"].(map[string]any)
	if len(salary) == 0 {
		return invalidHR("开通前请完成入职定薪")
	}
	salary["source_type"] = "onboarding"
	salary["source_ref_id"] = c["id"]
	salary["effective_date"] = day
	if _, e = h.addPay(uid, salary, false); e != nil {
		return e
	}
	return nil
}
func (h *hrRequest) addJoiningGroups(uid int64, groups []any) error {
	var e error
	for _, v := range groups {
		gid := hrInt(v)
		var last int64
		if e = h.tx.QueryRowContext(h.Context, "SELECT c.last_seq FROM im_groups g JOIN im_conversations c ON c.id=g.conversation_id WHERE g.conversation_id=? FOR SHARE", gid).Scan(&last); e != nil {
			return e
		}
		var full bool
		if e = h.tx.QueryRowContext(h.Context, "SELECT COUNT(*)>=100 AND COALESCE(SUM(user_id=?),0)=0 FROM im_group_members WHERE conversation_id=?", uid, gid).Scan(&full); e != nil {
			return e
		}
		if full {
			return invalidHR("目标群已满")
		}
		if e = h.exec("INSERT INTO im_group_members(conversation_id,user_id,history_start_seq) VALUES(?,?,?) ON DUPLICATE KEY UPDATE user_id=im_group_members.user_id", gid, uid, last+1); e != nil {
			return e
		}
	}
	return nil
}
func (h *hrRequest) assignRoles(uid int64, roles []any) error {
	if e := h.exec("INSERT INTO user_roles(user_id,role) VALUES(?,'Member')", uid); e != nil {
		return e
	}
	for _, v := range roles {
		code := hrString(v)
		var rid int64
		var elevated bool
		e := h.tx.QueryRowContext(h.Context, `SELECT r.id,EXISTS(SELECT 1 FROM auth_role_permissions p JOIN auth_permissions cap ON cap.code=p.permission_code WHERE p.role_id=r.id AND cap.enabled=1 AND (p.permission_code='access.manage' OR cap.module='people')) FROM auth_roles r WHERE code=? AND archived_at IS NULL`, code).Scan(&rid, &elevated)
		if e != nil {
			return e
		}
		if code == "super_admin" || elevated && !h.actor.SuperAdmin {
			return forbiddenHR()
		}
		scope := "self"
		if code == "department_admin" {
			scope = "own_department"
		} else if code == "team_lead" {
			scope = "own_team"
		}
		if e = h.exec("INSERT INTO auth_user_role_assignments(user_id,role_id,scope_mode,assigned_by) VALUES(?,?,?,?)", uid, rid, scope, h.actor.ID); e != nil {
			return e
		}
	}
	return nil
}
