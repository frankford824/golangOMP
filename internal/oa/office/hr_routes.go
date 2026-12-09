package office

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"workflow/internal/oa/platform"
)

func (app office) mountHR(mux *http.ServeMux) {
	mux.HandleFunc("GET /oa-api/onboarding/cases", app.hrEndpoint("people.onboarding.view", (*hrRequest).caseList))
	mux.HandleFunc("GET /oa-api/onboarding/cases/{id}", app.hrEndpoint("people.onboarding.view", (*hrRequest).caseDetail))
	mux.HandleFunc("POST /oa-api/onboarding/cases", app.hrEndpoint("people.onboarding.manage", (*hrRequest).caseCreate))
	mux.HandleFunc("PUT /oa-api/onboarding/cases/{id}", app.hrEndpoint("people.onboarding.manage", (*hrRequest).caseEdit))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/submit", app.hrEndpoint("people.onboarding.manage", (*hrRequest).submitCase))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/decision", app.hrEndpoint("people.onboarding.approve", (*hrRequest).decisionCase))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/arrive", app.hrEndpoint("people.onboarding.manage", (*hrRequest).arriveCase))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/provision-preview", app.hrEndpoint("people.account.provision", (*hrRequest).provisionPreview))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/provision-account", app.hrEndpoint("people.account.provision", (*hrRequest).provisionAccount))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/complete", app.hrEndpoint("people.onboarding.manage", (*hrRequest).completeCase))
	mux.HandleFunc("POST /oa-api/onboarding/cases/{id}/cancel", app.hrEndpoint("people.onboarding.manage", (*hrRequest).cancelCase))
	mux.HandleFunc("GET /oa-api/people/{id}/archive", app.hrEndpoint("people.manage", (*hrRequest).readHRArchive))
	mux.HandleFunc("PUT /oa-api/people/{id}/archive", app.hrEndpoint("people.manage", (*hrRequest).editHRArchive))
	mux.HandleFunc("GET /oa-api/people/{id}/contracts", app.hrEndpoint("people.manage", (*hrRequest).listContracts))
	mux.HandleFunc("POST /oa-api/people/{id}/contracts", app.hrEndpoint("people.contract.manage", (*hrRequest).createContract))
	mux.HandleFunc("PUT /oa-api/hr/contracts/{contractId}", app.hrEndpoint("people.contract.manage", (*hrRequest).editContract))
	mux.HandleFunc("GET /oa-api/people/{id}/compensations", app.hrEndpoint("people.compensation.view", (*hrRequest).listPay))
	mux.HandleFunc("POST /oa-api/people/{id}/compensations", app.hrEndpoint("people.compensation.manage", (*hrRequest).createPay))
	mux.HandleFunc("GET /oa-api/hr/provision-presets", app.hrEndpoint("people.account.provision", (*hrRequest).listPresets))
	mux.HandleFunc("POST /oa-api/hr/provision-presets", app.hrEndpoint("people.account.provision", (*hrRequest).createPreset))
	mux.HandleFunc("PUT /oa-api/hr/provision-presets/{id}", app.hrEndpoint("people.account.provision", (*hrRequest).editPreset))
}

// HR actions share the editable role catalog with the native client.
func loadHRActions(ctx context.Context, db *sql.DB, actor *platform.Actor) error {
	query := grantsQuery + ` SELECT DISTINCT p.permission_code FROM grants g
 JOIN auth_roles r ON r.code=g.code JOIN auth_role_permissions p ON p.role_id=r.id
 JOIN auth_permissions ap ON ap.code=p.permission_code AND ap.enabled=1 WHERE ap.module='people'`
	args := []any{actor.ID, actor.ID}
	if actor.SuperAdmin {
		query = "SELECT code FROM auth_permissions WHERE enabled=1 AND module='people'"
		args = nil
	}
	rows, e := db.QueryContext(ctx, query, args...)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var code string
		if e = rows.Scan(&code); e != nil {
			return e
		}
		actor.Actions[code] = true
	}
	return rows.Err()
}

func (h *hrRequest) orgFilter(dept, team, own string) (string, []any) {
	if h.actor.SuperAdmin {
		return "1=1", nil
	}
	// The legacy personnel permission has its own scoped access predicate.
	if h.action == "people.manage" {
		parts := []string{"0=1"}
		args := []any{}
		for _, id := range h.actor.PeopleDepartments {
			if id == companyPeopleScope {
				return "1=1", nil
			}
			parts = append(parts, dept+"=?")
			args = append(args, id)
		}
		for _, id := range h.actor.PeopleTeams {
			parts = append(parts, team+"=?")
			args = append(args, id)
		}
		if len(args) == 0 && h.actor.DepartmentID > 0 {
			return dept + "=?", []any{h.actor.DepartmentID}
		}
		return "(" + strings.Join(parts, " OR ") + ")", args
	}
	query := "EXISTS (" + grantsQuery + ` SELECT 1 FROM grants g
 JOIN auth_roles r ON r.code=g.code JOIN auth_role_permissions p ON p.role_id=r.id AND p.permission_code=?
 JOIN auth_permissions cap ON cap.code=p.permission_code AND cap.enabled=1
 LEFT JOIN auth_assignment_scope_subjects s ON s.assignment_id=g.id AND g.id>0
 WHERE g.scope_mode='global' OR (g.scope_mode='self' AND ` + own + `=g.user_id)
 OR (g.scope_mode='own_department' AND ` + dept + `=g.department_id)
 OR (g.scope_mode='own_team' AND ` + team + `=g.team_id)
 OR (g.scope_mode='selected_org' AND ((COALESCE(s.subject_type,g.policy_type)='department' AND COALESCE(s.subject_id,g.policy_id)=` + dept + `)
 OR (COALESCE(s.subject_type,g.policy_type)='team' AND COALESCE(s.subject_id,g.policy_id)=` + team + `))))`
	return query, []any{h.actor.ID, h.actor.ID, h.action}
}
func (h *hrRequest) checkOrg(dept, team, own int64) error {
	where, args := h.orgFilter("target.dept", "target.team", "target.uid")
	args = append([]any{dept, team, own}, args...)
	var ok bool
	e := h.tx.QueryRowContext(h.Context, "SELECT "+"EXISTS(SELECT 1 FROM (SELECT ? dept, ? team, ? uid) target WHERE "+where+")", args...).Scan(&ok)
	if e != nil {
		return e
	}
	if !ok {
		return forbiddenHR()
	}
	return nil
}

const hrProtectedUser = `is_config_super_admin OR EXISTS(SELECT 1 FROM user_roles WHERE user_id=u.id AND role='SuperAdmin') OR EXISTS(SELECT 1 FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id WHERE a.user_id=u.id AND r.code='super_admin') OR EXISTS(SELECT 1 FROM auth_org_role_policies op JOIN auth_roles r ON r.id=op.role_id WHERE r.code='super_admin' AND r.archived_at IS NULL AND op.enabled=1 AND ((op.subject_type='department' AND op.subject_id=u.department_id) OR (op.subject_type='team' AND op.subject_id=u.team_id)))`

func (h *hrRequest) employee(id int64) error {
	var dept, team int64
	var protected bool
	e := h.tx.QueryRowContext(h.Context, `SELECT COALESCE(department_id,0),COALESCE(team_id,0),`+hrProtectedUser+` FROM users u WHERE id=? AND status<>'deleted' FOR UPDATE`, id).Scan(&dept, &team, &protected)
	if e != nil {
		return e
	}
	if protected && !h.actor.SuperAdmin {
		return forbiddenHR()
	}
	return h.checkOrg(dept, team, id)
}
