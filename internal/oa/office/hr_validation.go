package office

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Validate nested input before converting it to driver values. In particular,
// MySQL must never coerce fractional cents, an invalid employee number or a role list.
func validateHRBody(m hrRecord) error {
	for k, v := range m {
		if v == nil {
			switch k {
			case "email", "job_level", "cost_center", "remark", "end_date", "probation_end_date", "signed_date", "birth_date", "graduation_date", "source_ref_id", "note", "bank_account", "id_number":
				continue
			}
			return invalidHR(k + " 不能为 null")
		}
		switch k {
		case "offer_salary", "archive", "contract":
			child, ok := v.(map[string]any)
			if !ok {
				return invalidHR(k + " 必须为对象")
			}
			if e := validateHRBody(child); e != nil {
				return e
			}
		case "submit_immediately", "must_change_password", "send_welcome_notice", "enabled":
			if _, ok := v.(bool); !ok {
				return invalidHR(k + " 必须为布尔值")
			}
		case "preset_roles", "roles", "default_roles", "default_modules", "preset_shop_ids", "shop_ids", "default_im_groups", "im_groups", "documents", "attachments":
			a, ok := v.([]any)
			if !ok || len(a) > 500 {
				return invalidHR(k + " 必须为数组，最多 500 项")
			}
			seen := map[string]bool{}
			for _, item := range a {
				switch k {
				case "documents", "attachments":
					continue
				case "default_im_groups", "im_groups":
					n, ok := item.(json.Number)
					if !ok {
						return invalidHR("群编号无效")
					}
					i, e := n.Int64()
					if e != nil || i <= 0 {
						return invalidHR("群编号无效")
					}
				case "shop_ids", "preset_shop_ids":
					if _, ok := item.(string); !ok {
						n, ok := item.(json.Number)
						if !ok {
							return invalidHR("店铺编号无效")
						}
						i, e := n.Int64()
						if e != nil || i <= 0 {
							return invalidHR("店铺编号无效")
						}
					} else if hrString(item) == "" {
						return invalidHR("店铺编号无效")
					}
				default:
					if s, ok := item.(string); !ok || strings.TrimSpace(s) == "" || len(s) > 96 {
						return invalidHR(k + " 包含无效值")
					}
				}
				key := jsonData(item)
				if seen[key] {
					return invalidHR(k + " 包含重复值")
				}
				seen[key] = true
			}
		default:
			numeric := strings.HasSuffix(k, "_cents") || strings.HasSuffix(k, "_bp")
			switch k {
			case "version", "department_id", "team_id", "manager_id", "reactivate_user_id", "employee_no", "probation_months":
				numeric = true
			}
			if numeric {
				n, ok := v.(json.Number)
				if !ok {
					return invalidHR(k + " 必须为非负整数")
				}
				i, e := n.Int64()
				if e != nil || i < 0 {
					return invalidHR(k + " 必须为非负整数")
				}
			} else if s, ok := v.(string); !ok || utf8.RuneCountInString(s) > 2048 {
				return invalidHR(k + " 必须为有效文本")
			}
		}
	}
	return nil
}
