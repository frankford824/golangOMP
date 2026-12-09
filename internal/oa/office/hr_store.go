package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"

	mysql "github.com/go-sql-driver/mysql"
	"workflow/internal/oa/platform"
)

// Only server-defined table names and column lists enter SQL. Request values are bound.
type hrRecord = map[string]any
type hrTable struct{ name, fields string }

var (
	hrCases     = hrTable{"oa_onboarding_cases", "id case_no status candidate_name mobile email department_id team_id manager_id job_title job_level employment_type cost_center planned_join_date actual_join_date probation_months account_provision_mode preset_roles_json preset_shop_ids_json offer_salary_json provision_result_json created_user_id created_by remark version created_at updated_at"}
	hrSteps     = hrTable{"oa_onboarding_approval_steps", "id case_id step_no node_name approver_id approver_role status comment decided_at"}
	hrChecks    = hrTable{"oa_onboarding_checklists", "id case_id item_key label status owner_role completed_by completed_at note"}
	hrArchives  = hrTable{"oa_employee_archives", "id user_id onboarding_case_id gender birth_date id_type id_number_masked hukou_type native_place current_address education school major graduation_date previous_company bank_name bank_branch bank_account_masked social_security_city housing_fund_city emergency_name emergency_relation emergency_phone documents_json version updated_at"}
	hrContracts = hrTable{"oa_employee_contracts", "id user_id onboarding_case_id contract_no seq_no legal_entity contract_type status start_date end_date probation_end_date signed_date attachments_json remark version created_at updated_at"}
	hrPay       = hrTable{"oa_employee_compensations", "id user_id effective_date end_date source_type source_ref_id pay_mode probation_base_cents regular_base_cents position_allowance_cents performance_target_cents meal_transport_cents social_security_base_cents housing_fund_base_cents housing_fund_rate_bp variable_rule status note operator_id created_at"}
	hrPresets   = hrTable{"oa_hr_provision_presets", "id name department_name job_title_pattern default_roles_json default_modules_json default_im_groups_json username_rule enabled updated_at"}
)

func (t hrTable) projection() string {
	var parts []string
	for _, col := range strings.Fields(t.fields) {
		name := strings.TrimSuffix(col, "_json")
		expr := col
		if strings.HasSuffix(col, "_at") {
			expr = "DATE_FORMAT(TIMESTAMPADD(SECOND,UNIX_TIMESTAMP(" + col + "),'1970-01-01'),'%Y-%m-%dT%H:%i:%sZ')"
		} else if col == "enabled" {
			expr = "CAST(IF(enabled,'true','false') AS JSON)"
		}
		parts = append(parts, "'"+name+"',"+expr)
	}
	return "JSON_OBJECT(" + strings.Join(parts, ",") + ")"
}

type hrRequest struct {
	context.Context
	tx     *sql.Tx
	r      *http.Request
	actor  platform.Actor
	app    office
	body   hrRecord
	action string
}
type hrHandler func(*hrRequest) (any, error)
type hrFault struct {
	status  int
	message string
}

func (e hrFault) Error() string { return e.message }
func invalidHR(s string) error  { return hrFault{422, s} }
func staleHR() error            { return hrFault{409, "记录状态或版本已变化，请刷新后重试"} }
func forbiddenHR() error        { return hrFault{403, "无权办理此操作"} }
func (h *hrRequest) exec(q string, args ...any) error {
	_, err := h.tx.ExecContext(h.Context, q, args...)
	return err
}
func (h *hrRequest) rows(t hrTable, suffix string, args ...any) ([]hrRecord, error) {
	rows, err := h.tx.QueryContext(h.Context, "SELECT "+t.projection()+" FROM "+t.name+" "+suffix, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []hrRecord{}
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var record hrRecord
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&record); err != nil {
			return nil, err
		}
		result = append(result, record)
	}
	return result, rows.Err()
}
func (h *hrRequest) one(t hrTable, suffix string, args ...any) (hrRecord, error) {
	items, e := h.rows(t, suffix, args...)
	if e != nil {
		return nil, e
	}
	if len(items) == 0 {
		return nil, sql.ErrNoRows
	}
	return items[0], nil
}
func fieldSQL(k string) string {
	switch k {
	case "offer_salary", "preset_roles", "preset_shop_ids", "provision_result", "documents", "attachments", "default_roles", "default_modules", "default_im_groups":
		return k + "_json"
	}
	return k
}
func writeFields(data hrRecord) ([]string, []any) {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	vals := make([]any, len(keys))
	for i, k := range keys {
		v := data[k]
		keys[i] = fieldSQL(k)
		if strings.HasSuffix(keys[i], "_json") && v != nil {
			v = jsonData(v)
		}
		vals[i] = v
	}
	return keys, vals
}
func (h *hrRequest) insert(t hrTable, data hrRecord) error {
	keys, vals := writeFields(data)
	return h.exec("INSERT INTO "+t.name+" ("+strings.Join(keys, ",")+") VALUES ("+strings.TrimRight(strings.Repeat("?,", len(keys)), ",")+")", vals...)
}
func (h *hrRequest) update(t hrTable, id any, data hrRecord) error {
	keys, vals := writeFields(data)
	for i := range keys {
		keys[i] += "=?"
	}
	if len(keys) == 0 {
		return nil
	}
	return h.exec("UPDATE "+t.name+" SET "+strings.Join(keys, ",")+" WHERE id=?", append(vals, id)...)
}
func hrInt(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}
func hrString(v any) string { s, _ := v.(string); return s }
func hrSubset(m hrRecord, fields string) hrRecord {
	out := hrRecord{}
	for _, key := range strings.Fields(fields) {
		if v, ok := m[key]; ok {
			out[key] = v
		}
	}
	return out
}
func hrAllowed(m hrRecord, fields string) error {
	keys := strings.Fields(fields)
	for k := range m {
		if !slices.Contains(keys, k) {
			return invalidHR("不支持的字段 " + k)
		}
	}
	return nil
}
func versionHR(input, row hrRecord) error {
	v, ok := input["version"]
	if !ok || hrInt(v) != hrInt(row["version"]) {
		return staleHR()
	}
	return nil
}
func hrDate(s string) bool             { d, e := time.Parse(time.DateOnly, s); return e == nil && d.Year() >= 1000 }
func hrList(v any) []any               { a, _ := v.([]any); return a }
func hrPage(items []hrRecord) hrRecord { return hrRecord{"items": items, "total": len(items)} }
func hrError(w http.ResponseWriter, r *http.Request, e error) {
	status, msg := 500, "暂时无法完成人事操作"
	var fault hrFault
	var dbErr *mysql.MySQLError
	switch {
	case errors.As(e, &fault):
		status, msg = fault.status, fault.message
	case errors.Is(e, sql.ErrNoRows):
		status, msg = 404, "记录不存在"
	case errors.As(e, &dbErr):
		switch dbErr.Number {
		case 1062, 1205, 1213:
			status, msg = 409, "数据冲突，请刷新后重试"
		case 1264, 1292, 1406, 3819:
			status, msg = 422, "字段值超出允许范围"
		}
	}
	if r.Header.Get(platform.ErrorFormatHeader) == "v2" {
		platform.Error(w, status, msg)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": http.StatusText(status), "message": msg})
}
func (app office) hrEndpoint(permission string, fn hrHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		actor := platform.ActorFrom(r)
		if !permit(actor, permission) {
			hrError(w, r, forbiddenHR())
			return
		}
		h := hrRequest{Context: r.Context(), actor: actor, r: r, app: app, body: hrRecord{}, action: permission}
		if r.Method != "GET" && r.ContentLength != 0 {
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512<<10))
			dec.UseNumber()
			if e := dec.Decode(&h.body); e != nil || h.body == nil {
				hrError(w, r, hrFault{400, "无效的 JSON 请求"})
				return
			}
			if dec.Decode(new(any)) != io.EOF {
				hrError(w, r, hrFault{400, "请求只能包含一个对象"})
				return
			}
		}
		if e := validateHRBody(h.body); e != nil {
			hrError(w, r, e)
			return
		}
		isolation := sql.LevelReadCommitted
		if r.Method == "GET" {
			isolation = sql.LevelRepeatableRead
		}
		tx, e := app.db.BeginTx(h.Context, &sql.TxOptions{Isolation: isolation})
		if e != nil {
			hrError(w, r, e)
			return
		}
		defer tx.Rollback()
		h.tx = tx
		result, e := fn(&h)
		if e == nil {
			e = tx.Commit()
		}
		if e != nil {
			hrError(w, r, e)
			return
		}
		platform.JSON(w, 200, result)
	}
}
