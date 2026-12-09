package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"
	"workflow/internal/oa/platform"
)

type FinanceOrder struct {
	Number       string           `json:"online_order_no"`
	ID           string           `json:"order_id,omitempty"`
	ShopID       string           `json:"shop_id,omitempty"`
	ShopName     string           `json:"shop_name,omitempty"`
	Platform     string           `json:"platform,omitempty"`
	Time         string           `json:"order_time,omitempty"`
	Status       string           `json:"status,omitempty"`
	Brush        bool             `json:"is_brush"`
	Matched      bool             `json:"matched"`
	Ambiguous    bool             `json:"ambiguous,omitempty"`
	Amount       *int64           `json:"order_amount_cents,omitempty"`
	Payable      *string          `json:"payable_amount,omitempty"`
	Collected    *string          `json:"collected_amount,omitempty"`
	Purpose      string           `json:"link_purpose,omitempty"`
	LinkedAmount *int64           `json:"linked_amount_cents,omitempty"`
	Duplicate    bool             `json:"duplicate_risk,omitempty"`
	Documents    []linkedDocument `json:"already_linked_documents,omitempty"`
}
type linkedDocument struct {
	ID      string     `json:"document_id"`
	State   string     `json:"state"`
	Amount  int64      `json:"amount_cents"`
	Creator string     `json:"creator_name"`
	Created *time.Time `json:"created_at,omitempty"`
}
type FinanceOrderLookup func(context.Context, platform.Actor, []string, string) (map[string]FinanceOrder, error)

var ErrFinanceScope = errors.New("outside order scope")

func orderLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrFinanceScope) {
		deny(w)
		return
	}
	platform.Error(w, 503, "订单数据暂时无法核验，请稍后重试")
}

func orderNumbersValid(numbers []string) bool {
	if len(numbers) > 50 {
		return false
	}
	seen := map[string]bool{}
	for _, n := range numbers {
		if !textOK(n, 64) || seen[n] || strings.TrimSpace(n) != n || strings.ContainsAny(n, "\r\n\t,") {
			return false
		}
		seen[n] = true
	}
	return true
}
func (a *application) normalizeLinks() string {
	var numbers []string
	var sum int64
	for i := range a.Orders {
		link := &a.Orders[i]
		n := strings.TrimSpace(link.Number)
		purpose := link.Purpose
		if purpose == "" {
			purpose = "general"
		}
		if !slices.Contains([]string{"general", "brush_principal", "brush_commission", "dropship", "aftersale"}, purpose) {
			return "订单关联用途无效"
		}
		if v := link.LinkedAmount; v != nil {
			if *v < 0 || *v > maxFinanceAmount-sum {
				return "订单分摊金额无效"
			}
			sum += *v
		}
		*link = FinanceOrder{Number: n, Purpose: purpose, LinkedAmount: link.LinkedAmount}
		numbers = append(numbers, n)
	}
	if !orderNumbersValid(numbers) || sum > a.Amount {
		return "请核对订单数量、订单号及分摊金额"
	}
	if len(numbers) > 0 {
		if a.Extra == nil {
			a.Extra = map[string]string{}
		}
		a.Extra["关联订单号"] = strings.Join(numbers, ", ")
	} else if a.Extra["关联订单号"] != "" || a.Extra["关联订单明细"] != "" {
		return "请通过关联订单列表核验单号"
	}
	delete(a.Extra, "关联订单明细")
	return ""
}
func (a application) replayKey() string {
	a.Orders = slices.Clone(a.Orders)
	a.Items = slices.Clone(a.Items)
	a.Extra = maps.Clone(a.Extra)
	_ = a.normalizeExpenseLines()
	return jsonData(a)
}
func effectiveLinkMode(t template) string {
	if t.OrderLinkMode != "" {
		return t.OrderLinkMode
	}
	if slices.Contains(t.Required, "关联订单号") {
		return "required"
	}
	if slices.Contains(t.Fields, "关联订单号") {
		return "optional"
	}
	return "none"
}
func (app office) verifyLinks(w http.ResponseWriter, r *http.Request, a *application, t template) bool {
	mode := effectiveLinkMode(t)
	if mode == "required" && len(a.Orders) == 0 || mode == "none" && len(a.Orders) > 0 {
		bad(w, "关联订单不符合模板设置")
		return false
	}
	shop := a.ShopID
	if shop == "ALL" {
		shop = ""
	}
	if shop == "" && len(a.Orders) == 0 {
		return true
	}
	numbers := make([]string, len(a.Orders))
	for i, l := range a.Orders {
		numbers[i] = l.Number
	}
	rows, err := app.orderLookup(r.Context(), platform.ActorFrom(r), numbers, shop)
	if err != nil {
		orderLookupError(w, err)
		return false
	}
	for i, l := range a.Orders {
		row := rows[l.Number]
		if !row.Matched || row.Ambiguous || shop != "" && row.ShopID != shop {
			bad(w, "订单未能唯一匹配当前可见店铺："+l.Number)
			return false
		}
		row.Purpose, row.LinkedAmount = l.Purpose, l.LinkedAmount
		a.Orders[i] = row
	}
	return true
}
func (app office) lookupBatch(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Numbers []string `json:"online_order_nos"`
	}
	if !decode(w, r, &input) {
		return
	}
	if len(input.Numbers) == 0 || !orderNumbersValid(input.Numbers) {
		bad(w, "请提供 1 至 50 个不重复的订单号")
		return
	}
	actor := platform.ActorFrom(r)
	found, err := app.orderLookup(r.Context(), actor, input.Numbers, "")
	if err != nil {
		orderLookupError(w, err)
		return
	}
	result := make([]FinanceOrder, len(input.Numbers))
	for i, n := range input.Numbers {
		result[i] = found[n]
		result[i].Number = n
	}
	if err = addDuplicateRisks(r.Context(), app.db, actor, "", result); err != nil {
		internal(w)
		return
	}
	platform.JSON(w, 200, map[string]any{"items": result})
}

type orderQueryer interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func addDuplicateRisks(ctx context.Context, db orderQueryer, actor platform.Actor, exclude string, links []FinanceOrder) error {
	byNumber := map[string]int{}
	args := []any{exclude}
	for i, l := range links {
		if l.Matched {
			byNumber[l.Number] = i
			args = append(args, l.Number)
		}
	}
	if len(args) == 1 {
		return nil
	}
	rows, err := db.QueryContext(ctx, "SELECT l.online_order_no,l.shop_id,d.payload FROM oa_office_document_orders l JOIN oa_office_documents d ON d.id=l.document_id WHERE d.id<>? AND d.state NOT IN ('rejected','voided') AND l.online_order_no IN (?"+strings.Repeat(",?", len(args)-2)+") ORDER BY d.id", args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var n, shop string
		var raw []byte
		if err := rows.Scan(&n, &shop, &raw); err != nil {
			return err
		}
		l := &links[byNumber[n]]
		if l.ShopID != shop {
			continue
		}
		l.Duplicate = true
		var d document
		err := json.Unmarshal(raw, &d)
		if err != nil {
			return err
		}
		if d.canRead(actor) {
			l.Documents = append(l.Documents, linkedDocument{d.ID, d.State, d.Amount, d.ApplicantName, d.SubmittedAt})
		}
	}
	return rows.Err()
}
