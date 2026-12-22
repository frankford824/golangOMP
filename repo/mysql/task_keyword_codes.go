package mysqlrepo

import (
	"strings"
	"unicode"
)

// Only split a list entirely made of codes; spaces in product names retain
// their existing phrase-search meaning. A repeated code still uses list mode.
func taskListKeywordCodes(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return unicode.IsSpace(r) || strings.ContainsRune(",，;；、", r)
	})
	if len(parts) < 2 {
		return nil
	}
	codes := make([]string, 0, len(parts))
	seen := make(map[string]bool, len(parts))
	for _, part := range parts {
		code := strings.ToUpper(part)
		letter, digit := false, false
		for _, r := range code {
			switch {
			case r >= 'A' && r <= 'Z':
				letter = true
			case r >= '0' && r <= '9':
				digit = true
			case r == '-' || r == '_' || r == '.':
			default:
				return nil
			}
		}
		if !letter || !digit {
			return nil
		}
		if !seen[code] {
			codes = append(codes, code)
			seen[code] = true
		}
	}
	return codes
}

// Mixed Chinese and digits describe products (e.g. 2027金羊纳福). Only
// ASCII identifiers should skip the text index in the task list.
func normalizeTaskListKeyword(raw string) normalizedSearchKeyword {
	kw := normalizeSearchKeyword(raw)
	if strings.ContainsFunc(kw.Raw, func(r rune) bool { return r > unicode.MaxASCII }) {
		kw.IsCode, kw.IsTaskNo, kw.IsSKUCode = false, false, false
	}
	return kw
}

// Match every literal term in a single name. Different children of a batch
// must not each satisfy a different part of the query.
func taskListNameMatch(terms []string) (string, []interface{}) {
	args := make([]interface{}, 0, 3*len(terms))
	match := func(column string) string {
		parts := make([]string, 0, len(terms))
		for _, term := range terms {
			parts = append(parts, "INSTR("+column+", ?) > 0")
			args = append(args, term)
		}
		return "(" + strings.Join(parts, " AND ") + ")"
	}
	title := match("t.product_name_snapshot")
	full := match("child.product_name_snapshot")
	short := match("child.product_short_name")
	return "(" + title + " OR EXISTS (SELECT 1 FROM task_sku_items child WHERE child.task_id = t.id AND (" + full + " OR " + short + ")))", args
}
