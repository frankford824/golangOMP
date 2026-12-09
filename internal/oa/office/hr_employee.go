package office

import (
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"time"
)

const archiveFields = "gender birth_date id_type id_number hukou_type native_place current_address education school major graduation_date previous_company bank_name bank_branch bank_account social_security_city housing_fund_city emergency_name emergency_relation emergency_phone documents"
const contractFields = "contract_no legal_entity contract_type status start_date end_date probation_end_date signed_date attachments remark"
const moneyFields = "probation_base_cents regular_base_cents position_allowance_cents performance_target_cents meal_transport_cents social_security_base_cents housing_fund_base_cents"
const payFields = "pay_mode " + moneyFields + " housing_fund_rate_bp variable_rule"
const presetFields = "name department_name job_title_pattern default_roles default_modules default_im_groups username_rule enabled"

func identityDigest(id string) (string, error) {
	key, e := base64.StdEncoding.DecodeString(os.Getenv("OA_OFFICE_ENCRYPTION_KEY"))
	if e != nil || len(key) != 32 {
		return "", errors.New("OA encryption key unavailable")
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("hr/identity-lookup/v1"))
	salt := mac.Sum(nil)
	sum := sha256.Sum256(append(salt, []byte(strings.ToUpper(strings.TrimSpace(id)))...))
	return hex.EncodeToString(sum[:]), nil
}
func maskHR(s string) string {
	v := []rune(s)
	if len(v) <= 4 {
		return "****"
	}
	return "****" + string(v[len(v)-4:])
}
func (h *hrRequest) archiveView(owner string, id any) (any, error) {
	reveal := h.r.URL.Query().Get("reveal")
	if reveal != "" && reveal != "0" && reveal != "1" {
		return nil, invalidHR("reveal 须为 0 或 1")
	}
	if reveal == "1" {
		if !permit(h.actor, "people.archive.sensitive") {
			return nil, forbiddenHR()
		}
		perm := h.action
		h.action = "people.archive.sensitive"
		var e error
		if owner == "user_id" {
			e = h.employee(hrInt(id))
		} else {
			_, e = h.caseRow(false)
		}
		h.action = perm
		if e != nil {
			return nil, e
		}
	}
	suffix := "WHERE " + owner + "=?"
	if reveal == "1" {
		suffix += " FOR UPDATE"
	}
	a, e := h.one(hrArchives, suffix, id)
	if errors.Is(e, sql.ErrNoRows) {
		return nil, nil
	}
	if e != nil || reveal != "1" {
		return a, e
	}
	if e = h.exec("INSERT INTO oa_hr_sensitive_views(archive_id,viewer_id) VALUES(?,?)", a["id"], h.actor.ID); e != nil {
		return nil, e
	}
	var identity, bank sql.NullString
	e = h.tx.QueryRowContext(h.Context, "SELECT id_number_enc, bank_account_enc FROM oa_employee_archives WHERE id=? FOR UPDATE", a["id"]).Scan(&identity, &bank)
	if e != nil {
		return nil, e
	}
	for k, v := range map[string]sql.NullString{"id_number": identity, "bank_account": bank} {
		if v.Valid {
			a[k], e = openBoundOfficeValue(v.String, fmt.Sprintf("hr/%v/%s", a["id"], k))
			if e != nil {
				return nil, e
			}
		}
	}
	return a, nil
}
func (h *hrRequest) saveArchive(owner string, id any, input hrRecord) (hrRecord, error) {
	if e := hrAllowed(input, archiveFields+" version id_number_masked bank_account_masked"); e != nil {
		return nil, e
	}
	a, e := h.one(hrArchives, "WHERE "+owner+"=? FOR UPDATE", id)
	created := errors.Is(e, sql.ErrNoRows)
	if created {
		if hrInt(input["version"]) != 0 {
			return nil, staleHR()
		}
		if e = h.insert(hrArchives, hrRecord{owner: id, "documents": []any{}}); e != nil {
			return nil, e
		}
		a, e = h.one(hrArchives, "WHERE "+owner+"=? FOR UPDATE", id)
	}
	if e != nil {
		return nil, e
	}
	if !created {
		if e = versionHR(input, a); e != nil {
			return nil, e
		}
	}
	patch := hrSubset(input, archiveFields)
	for _, k := range []string{"birth_date", "graduation_date"} {
		if v := patch[k]; v != nil && !hrDate(hrString(v)) {
			return nil, invalidHR("档案日期无效")
		}
	}
	for _, k := range []string{"id_number", "bank_account"} {
		v, ok := patch[k]
		if !ok {
			continue
		}
		delete(patch, k)
		s := strings.TrimSpace(hrString(v))
		if s == "" || strings.ContainsAny(s, "*•＊") {
			continue
		}
		if len(s) > 80 {
			return nil, invalidHR("证件或卡号过长")
		}
		patch[k+"_enc"], e = sealBoundOfficeValue(s, fmt.Sprintf("hr/%v/%s", a["id"], k))
		if e != nil {
			return nil, e
		}
		patch[k+"_masked"] = maskHR(s)
		if k == "id_number" {
			patch["id_number_hash"], e = identityDigest(s)
			if e != nil {
				return nil, e
			}
		}
	}
	if !created {
		patch["version"] = hrInt(a["version"]) + 1
	}
	if e = h.update(hrArchives, a["id"], patch); e != nil {
		return nil, e
	}
	return h.one(hrArchives, "WHERE id=?", a["id"])
}

// A returning employee can submit masked values or omit an existing bank card.
// Ciphertext is authenticated against the archive ID, so copying the bytes to
// the new case would make the retained value unreadable.
func (h *hrRequest) bindArchive(caseID any, uid int64, rehire bool) error {
	if rehire {
		old, e := h.one(hrArchives, "WHERE user_id=? FOR UPDATE", uid)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return e
		}
		if old != nil {
			fresh, e := h.one(hrArchives, "WHERE onboarding_case_id=? FOR UPDATE", caseID)
			if e != nil {
				return e
			}
			patch := hrRecord{}
			for _, key := range []string{"id_number", "bank_account"} {
				var before, after sql.NullString
				if e = h.tx.QueryRowContext(h.Context, "SELECT prev."+key+"_enc, fresh."+key+"_enc FROM oa_employee_archives prev JOIN oa_employee_archives fresh ON fresh.id=? WHERE prev.id=?", fresh["id"], old["id"]).Scan(&before, &after); e != nil {
					return e
				}
				if !before.Valid {
					continue
				}
				if after.Valid {
					if key == "id_number" {
						var same bool
						if e = h.tx.QueryRowContext(h.Context, "SELECT old.id_number_hash=fresh.id_number_hash FROM oa_employee_archives old JOIN oa_employee_archives fresh ON fresh.id=? WHERE old.id=?", fresh["id"], old["id"]).Scan(&same); e != nil {
							return e
						}
						if !same {
							return hrFault{409, "证件号码与返聘账号不一致"}
						}
					}
					continue
				}
				value, e := openBoundOfficeValue(before.String, fmt.Sprintf("hr/%v/%s", old["id"], key))
				if e != nil {
					return e
				}
				patch[key+"_enc"], e = sealBoundOfficeValue(value, fmt.Sprintf("hr/%v/%s", fresh["id"], key))
				if e != nil {
					return e
				}
				patch[key+"_masked"] = old[key+"_masked"]
				if key == "id_number" {
					patch["id_number_hash"], e = identityDigest(value)
					if e != nil {
						return e
					}
				}
			}
			if e = h.update(hrArchives, fresh["id"], patch); e != nil {
				return e
			}
			if e = h.update(hrArchives, old["id"], hrRecord{"user_id": nil, "version": hrInt(old["version"]) + 1}); e != nil {
				return e
			}
		}
	}
	return h.exec("UPDATE oa_employee_archives SET user_id=?,version=version+1 WHERE onboarding_case_id=?", uid, caseID)
}

func (h *hrRequest) employeeID() (int64, error) {
	id := number(h.r.PathValue("id"))
	if id <= 0 {
		return 0, invalidHR("员工编号无效")
	}
	return id, h.employee(id)
}
func (h *hrRequest) readHRArchive() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	return h.archiveView("user_id", id)
}
func (h *hrRequest) editHRArchive() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	return h.saveArchive("user_id", id, h.body)
}
func (h *hrRequest) listContracts() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	items, e := h.rows(hrContracts, "WHERE user_id=? ORDER BY seq_no DESC", id)
	return hrPage(items), e
}
func (h *hrRequest) createContract() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	return h.contractWrite(id, "", "", h.body)
}
func (h *hrRequest) editContract() (any, error) {
	id := h.r.PathValue("contractId")
	var uid sql.NullInt64
	var cid sql.NullString
	e := h.tx.QueryRowContext(h.Context, "SELECT user_id,onboarding_case_id FROM oa_employee_contracts WHERE id=?", id).Scan(&uid, &cid)
	if e != nil {
		return nil, e
	}
	if uid.Valid {
		if e = h.employee(uid.Int64); e != nil {
			return nil, e
		}
		return h.contractWrite(uid.Int64, "", id, h.body)
	}
	if !cid.Valid {
		return nil, sql.ErrNoRows
	}
	c, e := h.one(hrCases, "WHERE id=? FOR UPDATE", cid.String)
	if e != nil {
		return nil, e
	}
	if c["created_user_id"] != nil {
		return nil, staleHR()
	}
	if e = h.checkOrg(hrInt(c["department_id"]), hrInt(c["team_id"]), hrInt(c["created_by"])); e != nil {
		return nil, e
	}
	result, e := h.contractWrite(0, cid.String, id, h.body)
	if e != nil {
		return nil, e
	}
	return result, h.update(hrCases, cid.String, hrRecord{"version": hrInt(c["version"]) + 1})
}
func (h *hrRequest) contractWrite(uid int64, cid, id string, in hrRecord) (hrRecord, error) {
	if e := hrAllowed(in, contractFields+" version"); e != nil {
		return nil, e
	}
	var current hrRecord
	var e error
	if id != "" {
		current, e = h.one(hrContracts, "WHERE id=? FOR UPDATE", id)
		if e != nil {
			return nil, e
		}
	} else if cid != "" {
		current, e = h.one(hrContracts, "WHERE onboarding_case_id=? FOR UPDATE", cid)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return nil, e
		}
	}
	patch := hrSubset(in, contractFields)
	merged := hrRecord{"status": "draft"}
	for k, v := range current {
		merged[k] = v
	}
	for k, v := range patch {
		merged[k] = v
	}
	if strings.TrimSpace(hrString(merged["legal_entity"])) == "" || !slices.Contains(strings.Fields("fixed_term open_ended labor_service internship part_time"), hrString(merged["contract_type"])) || !slices.Contains(strings.Fields("draft active expiring expired terminated renewed"), hrString(merged["status"])) {
		return nil, invalidHR("合同主体、类型或状态无效")
	}
	start := hrString(merged["start_date"])
	if !hrDate(start) {
		return nil, invalidHR("合同开始日期无效")
	}
	for _, k := range []string{"end_date", "probation_end_date", "signed_date"} {
		if v := merged[k]; v != nil {
			if !hrDate(hrString(v)) || k != "signed_date" && hrString(v) < start {
				return nil, invalidHR("合同日期无效")
			}
		}
	}
	if current != nil {
		if e = versionHR(in, current); e != nil {
			return nil, e
		}
		id = hrString(current["id"])
		patch["version"] = hrInt(current["version"]) + 1
		if uid > 0 && current["status"] == "draft" && merged["status"] == "active" {
			if e = h.exec("UPDATE oa_employee_contracts SET status='renewed',version=version+1 WHERE user_id=? AND seq_no<? AND status IN ('active','expiring')", uid, current["seq_no"]); e != nil {
				return nil, e
			}
		}
		e = h.update(hrContracts, id, patch)
	} else {
		if hrInt(in["version"]) != 0 {
			return nil, staleHR()
		}
		id = identifier()
		patch["id"] = id
		seq := 1
		subject := cid
		if uid > 0 {
			if e = h.tx.QueryRowContext(h.Context, "SELECT COALESCE(MAX(seq_no),0)+1 FROM oa_employee_contracts WHERE user_id=?", uid).Scan(&seq); e != nil {
				return nil, e
			}
			patch["user_id"] = uid
			subject = fmt.Sprint(uid)
			if seq > 1 && merged["status"] == "active" {
				if e = h.exec("UPDATE oa_employee_contracts SET status='renewed',version=version+1 WHERE user_id=? AND status IN ('active','expiring')", uid); e != nil {
					return nil, e
				}
			}
		} else {
			patch["onboarding_case_id"] = cid
		}
		patch["seq_no"] = seq
		if hrString(patch["contract_no"]) == "" {
			patch["contract_no"] = fmt.Sprintf("YB-HT-%d-%s-%d", businessDate().Year(), subject, seq)
		}
		if patch["attachments"] == nil {
			patch["attachments"] = []any{}
		}
		e = h.insert(hrContracts, patch)
	}
	if e != nil {
		return nil, e
	}
	return h.one(hrContracts, "WHERE id=?", id)
}
func validatePay(m hrRecord, offer bool) error {
	fields := payFields
	if !offer {
		fields += " effective_date source_type source_ref_id note"
	}
	if e := hrAllowed(m, fields); e != nil {
		return e
	}
	if !slices.Contains(strings.Fields("monthly commission_plus_base piece_plus_base daily hourly"), hrString(m["pay_mode"])) {
		return invalidHR("计薪方式无效")
	}
	for _, k := range strings.Fields(moneyFields + " housing_fund_rate_bp") {
		if v, ok := m[k]; ok {
			n, ok := v.(json.Number)
			if !ok {
				return invalidHR(k + " 必须为整数")
			}
			i, e := n.Int64()
			if e != nil || i < 0 || k == "housing_fund_rate_bp" && i > 10000 {
				return invalidHR(k + " 超出范围")
			}
		}
	}
	return nil
}
func monthlyOffer(m hrRecord) (int64, error) {
	var total int64
	for _, k := range strings.Fields("regular_base_cents position_allowance_cents performance_target_cents meal_transport_cents") {
		v := hrInt(m[k])
		if v < 0 || v > math.MaxInt64-total {
			return 0, invalidHR("薪酬总额超出范围")
		}
		total += v
	}
	return total, nil
}
func (h *hrRequest) listPay() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	items, e := h.rows(hrPay, "WHERE user_id=? ORDER BY effective_date DESC, (end_date IS NULL OR end_date>=effective_date) DESC,created_at DESC,id DESC", id)
	return hrPage(items), e
}
func (h *hrRequest) createPay() (any, error) {
	id, e := h.employeeID()
	if e != nil {
		return nil, e
	}
	return h.addPay(id, h.body, true)
}
func (h *hrRequest) addPay(uid int64, m hrRecord, event bool) (hrRecord, error) {
	if e := validatePay(m, false); e != nil {
		return nil, e
	}
	day := hrString(m["effective_date"])
	if !hrDate(day) || !slices.Contains(strings.Fields("onboarding confirm adjustment correction"), hrString(m["source_type"])) {
		return nil, invalidHR("调薪生效日或来源无效")
	}
	// The employee row is locked by employeeID or by provisioning. Split
	// the interval containing the new date, preserving later scheduled raises.
	var next sql.NullString
	if e := h.tx.QueryRowContext(h.Context, "SELECT DATE_FORMAT(MIN(effective_date),'%Y-%m-%d') FROM oa_employee_compensations WHERE user_id=? AND effective_date>?", uid, day).Scan(&next); e != nil {
		return nil, e
	}
	previous, e := h.one(hrPay, "WHERE user_id=? AND effective_date<=? AND (end_date IS NULL OR end_date>=?) ORDER BY effective_date DESC LIMIT 1 FOR UPDATE", uid, day, day)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return nil, e
	}
	if previous != nil {
		d, _ := time.Parse(time.DateOnly, day)
		if e = h.update(hrPay, previous["id"], hrRecord{"status": "superseded", "end_date": d.AddDate(0, 0, -1).Format(time.DateOnly)}); e != nil {
			return nil, e
		}
	}
	row := hrSubset(m, payFields+" effective_date source_type source_ref_id note")
	if next.Valid {
		d, _ := time.Parse(time.DateOnly, next.String)
		row["end_date"] = d.AddDate(0, 0, -1).Format(time.DateOnly)
		row["status"] = "superseded"
	}
	row["id"] = identifier()
	row["user_id"] = uid
	row["operator_id"] = h.actor.ID
	if e = h.insert(hrPay, row); e != nil {
		return nil, e
	}
	if event {
		if e = recordPersonEvent(h.Context, h.tx, uid, change{Kind: "salary_change", OperationID: hrString(row["id"]), EffectiveDate: day, ActorID: h.actor.ID}); e != nil {
			return nil, e
		}
	}
	return h.one(hrPay, "WHERE id=?", row["id"])
}
func (h *hrRequest) listPresets() (any, error) {
	items, e := h.rows(hrPresets, "ORDER BY name,id")
	return hrPage(items), e
}
func (h *hrRequest) createPreset() (any, error) { return h.savePreset("") }
func (h *hrRequest) editPreset() (any, error)   { return h.savePreset(h.r.PathValue("id")) }
func (h *hrRequest) savePreset(id string) (any, error) {
	if e := hrAllowed(h.body, presetFields); e != nil {
		return nil, e
	}
	patch := hrSubset(h.body, presetFields)
	m := hrRecord{"username_rule": "pinyin"}
	if id != "" {
		old, e := h.one(hrPresets, "WHERE id=? FOR UPDATE", id)
		if e != nil {
			return nil, e
		}
		for k, v := range old {
			m[k] = v
		}
	}
	for k, v := range patch {
		m[k] = v
	}
	if hrString(m["name"]) == "" || hrString(m["job_title_pattern"])+hrString(m["department_name"]) == "" || !slices.Contains(strings.Fields("pinyin pinyin_empno prefix_empno"), hrString(m["username_rule"])) {
		return nil, invalidHR("权限包名称、匹配条件或用户名规则无效")
	}
	var e error
	if id == "" {
		id = identifier()
		patch["id"] = id
		for _, k := range strings.Fields("department_name job_title_pattern") {
			if patch[k] == nil {
				patch[k] = ""
			}
		}
		for _, k := range strings.Fields("default_roles default_modules default_im_groups") {
			if patch[k] == nil {
				patch[k] = []any{}
			}
		}
		e = h.insert(hrPresets, patch)
	} else {
		e = h.update(hrPresets, id, patch)
	}
	if e != nil {
		return nil, e
	}
	return h.one(hrPresets, "WHERE id=?", id)
}
