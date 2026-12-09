package office

import (
	"maps"
	"slices"
	"strings"
)

// The template snapshot belongs to the document throughout its resubmissions.
func (input *application) normalizeWithTemplate(t template) string {
	fallback := financeCategory{t.DefaultL1, t.DefaultL2}
	if fallback.L2 != "" {
		if input.L1 == "" && input.L2 == "" && input.Extra["一级科目"] == "" && input.Extra["二级科目"] == "" && len(input.Items) == 0 {
			input.financeCategory = fallback
		}
		for i := range input.Items {
			line := &input.Items[i]
			if strings.TrimSpace(line.Category) == "" && line.L1 == "" && line.L2 == "" {
				line.financeCategory = fallback
			}
		}
	}
	if issue := input.normalizeExpenseLines(); issue != "" {
		return issue
	}
	if len(input.Items) == 0 && input.L2 != "" {
		for _, p := range [][2]string{{"一级科目", input.L1}, {"二级科目", input.L2}} {
			if slices.Contains(t.Fields, p[0]) && input.Extra[p[0]] == "" {
				if input.Extra == nil {
					input.Extra = map[string]string{}
				}
				input.Extra[p[0]] = p[1]
			}
		}
	}
	return ""
}

var unclassified = financeCategory{"未归类", "未归类"}
var pendingReduction = financeCategory{"核减待归类", "核减待归类"}

func (d document) lineCategory(l expenseLine) financeCategory {
	if d.FinalCategory != nil {
		return *d.FinalCategory
	}
	c := l.financeCategory
	if !c.normalize(l.Category) || c.L2 == "" {
		return unclassified
	}
	return c
}
func (d document) reportLines() []expenseLine {
	if len(d.Items) > 0 {
		return d.Items
	}
	c := d.financeCategory
	if c.L2 == "" {
		c = financeCategory{d.Extra["一级科目"], d.Extra["二级科目"]}
	}
	return []expenseLine{{financeCategory: c, Amount: d.Amount}}
}

type categoryChange struct {
	Before []financeCategory `json:"before"`
	After  financeCategory   `json:"after"`
}

func (d *document) reclassify(c financeCategory, entry *history) {
	if c.L2 == "" {
		return
	}
	var before []financeCategory
	for _, l := range d.reportLines() {
		v := d.lineCategory(l)
		if !slices.Contains(before, v) {
			before = append(before, v)
		}
	}
	if len(before) == 1 && before[0] == c && (d.financeCategory == c || d.FinalCategory != nil) {
		return
	}
	if d.SubmittedCategory == nil {
		original := d.financeCategory
		d.SubmittedCategory = &original
	}
	d.FinalCategory = &c
	d.financeCategory = c
	entry.CategoryChange = &categoryChange{before, c}
	var names []string
	for _, v := range before {
		names = append(names, v.L1+" / "+v.L2)
	}
	entry.Comment = strings.TrimSpace(entry.Comment + "\n费用分类由 " + strings.Join(names, "、") + " 调整为 " + c.L1 + " / " + c.L2)
}
func (d document) submissionReplayKey() string {
	if d.SubmittedCategory != nil {
		d.financeCategory = *d.SubmittedCategory
	}
	return d.application.replayKey()
}
func (d *document) showFinalCategory() {
	d.SubmittedCategory = nil
	if d.FinalCategory == nil {
		return
	}
	d.financeCategory = *d.FinalCategory
	d.Extra = maps.Clone(d.Extra)
	if d.Extra != nil {
		if _, ok := d.Extra["一级科目"]; ok {
			d.Extra["一级科目"] = d.L1
		}
		if _, ok := d.Extra["二级科目"]; ok {
			d.Extra["二级科目"] = d.L2
		}
	}
	if len(d.Items) == 1 {
		d.Items = slices.Clone(d.Items)
		d.Items[0].financeCategory = d.financeCategory
		d.Items[0].Category = d.L1 + " / " + d.L2
	}
}
