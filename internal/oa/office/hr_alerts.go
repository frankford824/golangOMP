package office

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	mysql "github.com/go-sql-driver/mysql"
	"log"
	"time"
)

// Select direct and organization-policy grants. Matching the job alone never
// makes an employee an approver; the same capability and scope are required.
func (h *hrRequest) roleRecipients(role, permission string, dept, team int64) ([]int64, error) {
	roles := map[string][]string{"hr": {"hr", "hr_admin"}, "general_manager": {"general_manager", "general_office"}, "it": {"it", "admin"}}[role]
	if len(roles) != 2 {
		return nil, errors.New("unknown HR recipient role")
	}
	rows, e := h.tx.QueryContext(h.Context, `WITH effective AS (
 SELECT u.id uid,u.department_id,u.team_id,r.id rid,a.scope_mode,s.subject_type,s.subject_id FROM users u
 JOIN auth_user_role_assignments a ON a.user_id=u.id JOIN auth_roles r ON r.id=a.role_id
 LEFT JOIN auth_assignment_scope_subjects s ON s.assignment_id=a.id
 WHERE u.status='active' AND r.archived_at IS NULL AND r.code IN (?,?)
 UNION ALL
 SELECT u.id,u.department_id,u.team_id,r.id,op.scope_mode,op.subject_type,op.subject_id FROM users u
 JOIN auth_org_role_policies op ON op.enabled=1 AND ((op.subject_type='department' AND op.subject_id=u.department_id) OR (op.subject_type='team' AND op.subject_id=u.team_id))
 JOIN auth_roles r ON r.id=op.role_id WHERE u.status='active' AND r.archived_at IS NULL AND r.code IN (?,?))
 SELECT DISTINCT g.uid FROM effective g JOIN auth_role_permissions p ON p.role_id=g.rid AND p.permission_code=? JOIN auth_permissions cap ON cap.code=p.permission_code AND cap.enabled=1
 WHERE g.scope_mode='global' OR (g.scope_mode='own_department' AND g.department_id=?) OR (g.scope_mode='own_team' AND g.team_id=?) OR (g.scope_mode='selected_org' AND ((g.subject_type='department' AND g.subject_id=?) OR (g.subject_type='team' AND g.subject_id=?))) ORDER BY g.uid`, roles[0], roles[1], roles[0], roles[1], permission, dept, team, dept, team)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
func (h *hrRequest) remind(key string, uid int64, kind string, payload hrRecord) error {
	// Only a duplicate receipt suppresses delivery. All other SQL errors roll back.
	_, e := h.tx.ExecContext(h.Context, "INSERT INTO oa_hr_reminder_receipts(event_key,user_id) VALUES(?,?)", key, uid)
	var duplicate *mysql.MySQLError
	if errors.As(e, &duplicate) && duplicate.Number == 1062 {
		return nil
	}
	if e != nil {
		return e
	}
	return h.notice(uid, kind, payload)
}
func runHRAlerts(ctx context.Context, db *sql.DB, now time.Time) error {
	tx, e := db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if e != nil {
		return e
	}
	defer tx.Rollback()
	h := hrRequest{Context: ctx, tx: tx}
	day := now.Format(time.DateOnly)
	// Keep expiring contracts in the scan so the seven-day alert still fires.
	contracts, e := h.rows(hrContracts, `WHERE status IN ('active','expiring') AND user_id IS NOT NULL AND ((end_date BETWEEN ? AND DATE_ADD(?,INTERVAL 30 DAY)) OR (probation_end_date BETWEEN ? AND DATE_ADD(?,INTERVAL 15 DAY))) ORDER BY id FOR UPDATE`, day, day, day, day)
	if e != nil {
		return e
	}
	for _, c := range contracts {
		var dept, team, manager int64
		var status string
		args := append(directoryDates(), c["user_id"])
		e = tx.QueryRowContext(ctx, directoryPeople+"SELECT department_id,team_id,manager_id,hr_status FROM directory WHERE id=?", args...).Scan(&dept, &team, &manager, &status)
		if errors.Is(e, sql.ErrNoRows) {
			continue
		}
		if e != nil {
			return e
		}
		recipients, e := h.roleRecipients("hr", "people.onboarding.manage", dept, team)
		if e != nil {
			return e
		}
		if manager > 0 {
			recipients = append(recipients, manager)
		}
		for _, field := range []string{"end_date", "probation_end_date"} {
			due, err := time.Parse(time.DateOnly, hrString(c[field]))
			if err != nil {
				continue
			}
			today, _ := time.Parse(time.DateOnly, day)
			days := int(due.Sub(today).Hours() / 24)
			if days < 0 {
				continue
			}
			threshold := 30
			kind := "oa_contract_expiring"
			if field == "probation_end_date" {
				if days > 15 || status != "probation" {
					continue
				}
				threshold = 15
				kind = "oa_probation_review"
			} else {
				if days > 30 {
					continue
				}
				if days <= 7 {
					threshold = 7
				}
				if c["status"] == "active" {
					if e = h.exec("UPDATE oa_employee_contracts SET status='expiring',version=version+1 WHERE id=?", c["id"]); e != nil {
						return e
					}
				}
			}
			key := fmt.Sprintf("%s:%v:%v:%d", kind, c["id"], c[field], threshold)
			for _, uid := range recipients {
				if e = h.remind(key, uid, kind, hrRecord{"contract_id": c["id"], "user_id": c["user_id"], "due_date": c[field], "days": days}); e != nil {
					return e
				}
			}
		}
	}
	cases, e := h.rows(hrCases, "WHERE status='pre_onboarding' AND planned_join_date=DATE_ADD(?,INTERVAL 1 DAY)", day)
	if e != nil {
		return e
	}
	for _, c := range cases {
		for role, perm := range map[string]string{"hr": "people.onboarding.manage", "it": "people.account.provision"} {
			ids, e := h.roleRecipients(role, perm, hrInt(c["department_id"]), hrInt(c["team_id"]))
			if e != nil {
				return e
			}
			for _, uid := range ids {
				if e = h.remind(fmt.Sprintf("arrival:%v:%v", c["id"], c["planned_join_date"]), uid, "oa_onboarding_arrival", hrRecord{"case_id": c["id"], "planned_join_date": c["planned_join_date"]}); e != nil {
					return e
				}
			}
		}
	}
	return tx.Commit()
}

// RunHRAlerts catches up on restart after 09:00 Shanghai time. Delivery receipts
// and notifications commit together across concurrent instances and retries.
func RunHRAlerts(ctx context.Context, db *sql.DB) {
	zone := time.FixedZone("Asia/Shanghai", 8*3600)
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			now := time.Now().In(zone)
			at := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, zone)
			if !now.Before(at) {
				attempt, cancel := context.WithTimeout(ctx, 5*time.Minute)
				e := runHRAlerts(attempt, db, now)
				cancel()
				if e != nil {
					log.Print("OA HR reminder scan failed; retrying in five minutes")
					timer.Reset(5 * time.Minute)
					continue
				}
				at = at.AddDate(0, 0, 1)
			}
			timer.Reset(time.Until(at))
		}
	}
}
