package office

import (
	"database/sql"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"workflow/internal/oa/platform"
)

type categoryTotal struct {
	financeCategory
	Amount      int64            `json:"amount_cents"`
	Documents   int              `json:"document_count"`
	Lines       int              `json:"line_count"`
	Departments map[string]int64 `json:"department_amounts_cents"`
	Shops       map[string]int64 `json:"shop_amounts_cents"`
}
type categoryBook struct {
	totals        map[financeCategory]*categoryTotal
	amount        int64
	paid, pending int64
	posted        map[financeCategory]*postedCategory
	book          *excelize.File
	row           int
}

type postedCategory struct {
	financeCategory
	Count  int   `json:"count"`
	Amount int64 `json:"amount_cents"`
}

func (b *categoryBook) add(d document) error {
	items := d.reportLines()
	booked := d.State == "approved" || d.State == "paid"
	actual := int64(0)
	if d.State == "approved" {
		actual = d.payableAmount()
		b.pending += actual
	}
	if d.State == "paid" {
		if d.Payment == nil {
			return fmt.Errorf("paid document %s missing payment", d.ID)
		}
		actual = d.Payment.Amount
		b.paid += actual
	}
	if b.posted == nil {
		b.posted = map[financeCategory]*postedCategory{}
	}
	seen := map[financeCategory]bool{}
	record := func(c financeCategory, cents int64) {
		g := b.posted[c]
		if g == nil {
			g = &postedCategory{financeCategory: c}
			b.posted[c] = g
		}
		g.Amount += cents
		if !seen[c] {
			g.Count++
		}
	}
	for _, l := range items {
		c := d.lineCategory(l)
		if booked {
			record(c, l.Amount)
		}
		g := b.totals[c]
		if g == nil {
			g = &categoryTotal{financeCategory: c, Departments: map[string]int64{}, Shops: map[string]int64{}}
			b.totals[c] = g
		}
		g.Amount += l.Amount
		b.amount += l.Amount
		g.Lines++
		if !seen[c] {
			g.Documents++
			seen[c] = true
		}
		g.Departments[d.DepartmentName] += l.Amount
		g.Shops[d.ShopID] += l.Amount
		if b.book != nil {
			b.row++
			at := ""
			if d.SubmittedAt != nil {
				at = d.SubmittedAt.In(time.FixedZone("CST", 8*3600)).Format(time.DateTime)
			}
			date, ref := "", ""
			if d.Payment != nil {
				date, ref = d.Payment.Date, d.Payment.BankReference
			}
			recognized := int64(0)
			if booked {
				recognized = l.Amount
			}
			values := []any{d.ID, at, d.ApplicantName, d.DepartmentName, d.Template.Name, d.Reason, float64(l.Amount) / 100, capitalRMB(l.Amount), c.L1, c.L2, d.ShopID, d.Holder, financeStateLabel(d.State), date, ref, d.Warehouse, float64(recognized) / 100, "申请明细"}
			cell, _ := excelize.CoordinatesToCellName(1, b.row)
			if err := b.book.SetSheetRow("明细", cell, &values); err != nil {
				return err
			}
		}
	}
	if booked && actual != d.Amount {
		c := pendingReduction
		if len(seen) == 1 {
			for only := range seen {
				c = only
			}
		}
		diff := actual - d.Amount
		record(c, diff)
		if b.book != nil {
			b.row++
			cell, _ := excelize.CoordinatesToCellName(1, b.row)
			values := []any{d.ID, "", d.ApplicantName, d.DepartmentName, d.Template.Name, "核定金额与申请金额差额", 0, "", c.L1, c.L2, d.ShopID, d.Holder, financeStateLabel(d.State), "", "", d.Warehouse, float64(diff) / 100, "核减调整"}
			if err := b.book.SetSheetRow("明细", cell, &values); err != nil {
				return err
			}
		}
	}

	return nil
}
func capitalRMB(cents int64) string {
	digits := []rune("零壹贰叁肆伍陆柒捌玖")
	units := []string{"", "拾", "佰", "仟"}
	groupUnits := []string{"", "万", "亿", "兆"}
	whole := cents / 100
	var groups []int64
	for v := whole; v > 0; v /= 10000 {
		groups = append(groups, v%10000)
	}
	var out strings.Builder
	zero := false
	for i := len(groups) - 1; i >= 0; i-- {
		v := groups[i]
		if v == 0 {
			zero = true
			continue
		}
		if out.Len() > 0 && (zero || v < 1000) {
			out.WriteRune(digits[0])
		}
		zero = false
		started := false
		for k, p := 3, int64(1000); k >= 0; k, p = k-1, p/10 {
			n := (v / p) % 10
			if n == 0 {
				if started {
					zero = true
				}
				continue
			}
			if zero {
				out.WriteRune(digits[0])
				zero = false
			}
			out.WriteRune(digits[n])
			out.WriteString(units[k])
			started = true
		}
		zero = false
		out.WriteString(groupUnits[i])
	}
	if whole == 0 {
		out.WriteRune(digits[0])
	}
	out.WriteString("元")
	j, f := (cents/10)%10, cents%10
	if j > 0 {
		out.WriteRune(digits[j])
		out.WriteString("角")
	} else if f > 0 && whole > 0 {
		out.WriteString("零")
	}
	if f > 0 {
		out.WriteRune(digits[f])
		out.WriteString("分")
	} else if j == 0 {
		out.WriteString("整")
	}
	return out.String()
}

func (app office) categoryReport(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	if !permit(actor, "finance.report") {
		global, err := app.globalReportAdmin(r, actor)
		if err != nil {
			internal(w)
			return
		}
		if !global {
			deny(w)
			return
		}
	}
	f, issue := parseFinanceFilters(r, false)
	if issue != "" {
		bad(w, issue)
		return
	}
	if f.start == "" {
		bad(w, "请选择报表起止日期")
		return
	}
	if f.state == "" {
		f.state = "paid,approved"
	}
	export := strings.HasSuffix(r.URL.Path, "/export")
	if format := r.URL.Query().Get("format"); export && format != "" && format != "xlsx" {
		bad(w, "导出格式须为 xlsx")
		return
	}
	query, args := financeQuery("1=1", nil, f, true)
	rows, err := app.db.QueryContext(r.Context(), query+"SELECT payload FROM matched ORDER BY submitted_date,id", args...)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	b := categoryBook{totals: map[financeCategory]*categoryTotal{}, row: 1}
	if export {
		b.book = excelize.NewFile()
		defer b.book.Close()
		if err := b.book.SetSheetName("Sheet1", "汇总"); err != nil {
			internal(w)
			return
		}
		if _, err := b.book.NewSheet("明细"); err != nil {
			internal(w)
			return
		}
		for sheet, headers := range map[string][]string{"明细": strings.Fields("审批编号 提交时间 申请人 部门 模板名 事由 申请金额（元） 金额大写 一级科目 二级科目 归属店铺 收款户名 审批状态 实付日期 银行流水号 场地仓库 入账金额（元） 行类型"), "汇总": strings.Fields("一级科目 二级科目 入账金额（元） 占比 单据数")} {
			if err := b.book.SetSheetRow(sheet, "A1", &headers); err != nil {
				internal(w)
				return
			}
		}
	}
	documents := 0
	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			internal(w)
			return
		}
		if export && b.row+max(1, len(doc.Items))+1 > 1048576 {
			bad(w, "超出 Excel 行数上限，请缩小期间")
			return
		}
		if err = b.add(doc); err != nil {
			internal(w)
			return
		}
		documents++
	}
	if rows.Err() != nil {
		internal(w)
		return
	}
	groups := make([]*categoryTotal, 0, len(b.totals))
	for _, g := range b.totals {
		groups = append(groups, g)
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].L1 == groups[j].L1 {
			return groups[i].L2 < groups[j].L2
		}
		return groups[i].L1 < groups[j].L1
	})
	posted := make([]*postedCategory, 0, len(b.posted))
	for _, g := range b.posted {
		posted = append(posted, g)
	}
	sort.Slice(posted, func(i, j int) bool {
		if posted[i].L1 == posted[j].L1 {
			return posted[i].L2 < posted[j].L2
		}
		return posted[i].L1 < posted[j].L1
	})
	total := b.paid + b.pending
	if !export {
		platform.JSON(w, 200, map[string]any{"total_amount_cents": total, "paid_amount_cents": b.paid, "pending_amount_cents": b.pending, "by_category": posted, "groups": groups, "amount_cents": b.amount, "document_count": documents, "amount_basis": "requested", "date_basis": f.basis})
		return
	}
	for i, g := range posted {
		share := float64(0)
		if total > 0 {
			share = float64(g.Amount) / float64(total)
		}
		values := []any{g.L1, g.L2, float64(g.Amount) / 100, share, g.Count}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		if err := b.book.SetSheetRow("汇总", cell, &values); err != nil {
			internal(w)
			return
		}
	}
	percent, err := b.book.NewStyle(&excelize.Style{NumFmt: 10})
	if err != nil {
		internal(w)
		return
	}
	if err = b.book.SetColStyle("汇总", "D", percent); err != nil {
		internal(w)
		return
	}
	buf, err := b.book.WriteToBuffer()
	if err != nil {
		internal(w)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", "attachment; filename=oa-finance-categories.xlsx")
	w.Header().Set("Cache-Control", "private, no-store")
	_, _ = w.Write(buf.Bytes())
}

func (app office) financeCounts(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	tx, err := app.db.BeginTx(r.Context(), &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		internal(w)
		return
	}
	defer tx.Rollback()
	counts := map[string]int64{"pay": 0, "all": 0}
	for _, q := range []struct {
		name, scope string
		args        []any
	}{
		{"mine", "d.applicant=?", []any{actor.ID}},
		{"todo", "d.state='waiting' AND " + financePendingScope + " AND d.applicant<>?", []any{actor.ID, actor.ID, actor.ID}},
		{"done", financeDoneScope, []any{actor.ID}}, {"cc", financeCCScope, []any{actor.ID}},
		{"pay", "d.state='approved' AND d.applicant<>?", []any{actor.ID}}, {"all", "1=1", nil},
	} {
		if q.name == "pay" && !permit(actor, "finance.pay") || q.name == "all" && !financeAdmin(actor) && !permit(actor, "finance.report") {
			continue
		}
		var n int64
		if err := tx.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM oa_office_documents d WHERE "+q.scope, q.args...).Scan(&n); err != nil {
			internal(w)
			return
		}
		counts[q.name] = n
	}
	if err := tx.Commit(); err != nil {
		internal(w)
		return
	}
	platform.JSON(w, 200, counts)
}

// A template publisher can maintain forms. Company-wide expense data requires
// a report grant or a verified global system administrator.
func (app office) globalReportAdmin(r *http.Request, actor platform.Actor) (bool, error) {
	if actor.ID <= 0 || !actor.SuperAdmin {
		return false, nil
	}
	var global bool
	err := app.source.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM users u
 WHERE u.id=? AND u.status='active' AND (u.is_config_super_admin OR EXISTS (
 SELECT 1 FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id
 WHERE a.user_id=u.id AND a.scope_mode='global' AND r.code='super_admin' AND r.archived_at IS NULL)))`, actor.ID).Scan(&global)
	return global, err
}
