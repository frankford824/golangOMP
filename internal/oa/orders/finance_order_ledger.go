package orders

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"workflow/internal/oa/platform"
)

type paidOrderCosts struct {
	Amount    int64            `json:"paid_allocated_cents"`
	Documents int              `json:"paid_document_count"`
	Pending   int              `json:"unallocated_paid_document_count"`
	ByPurpose map[string]int64 `json:"by_purpose_cents"`
}

// Only the confirmed allocation recorded on the single paid document counts.
// The earlier linked_amount_cents is a request-time proposal.
func paidCosts(ctx context.Context, db interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}, shop, number string) (paidOrderCosts, error) {
	result := paidOrderCosts{ByPurpose: map[string]int64{}}
	rows, err := db.QueryContext(ctx, `SELECT l.link_purpose,COUNT(*),COUNT(a.amount_cents),COALESCE(SUM(a.amount_cents),0)
 FROM oa_office_document_orders l JOIN oa_office_documents d ON d.id=l.document_id AND d.state='paid'
 LEFT JOIN JSON_TABLE(d.payload,'$.payment.order_allocations[*]' COLUMNS (
 online_order_no VARCHAR(64) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin PATH '$.online_order_no',
 amount_cents BIGINT PATH '$.amount_cents')) a ON a.online_order_no=l.online_order_no
 WHERE l.shop_id=? AND l.online_order_no=? GROUP BY l.link_purpose`, shop, number)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var purpose string
		var all, count int
		var sum int64
		if err = rows.Scan(&purpose, &all, &count, &sum); err != nil {
			return result, err
		}
		result.ByPurpose[purpose] = sum
		result.Amount += sum
		result.Documents += count
		result.Pending += all - count
	}
	return result, rows.Err()
}
func (s *server) financeOrderLedger(w http.ResponseWriter, r *http.Request) {
	actor := platform.ActorFrom(r)
	if !actor.SuperAdmin || s.source == nil {
		platform.Error(w, 403, "无单笔净利权限")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var global bool
	if err := s.source.QueryRowContext(ctx, financeGlobalRole, actor.ID).Scan(&global); err != nil {
		writeError(w, errUnavailable)
		return
	}
	if !global {
		platform.Error(w, 403, "无单笔净利权限")
		return
	}
	q := r.URL.Query()
	n, shop := strings.TrimSpace(q.Get("online_order_no")), strings.TrimSpace(q.Get("shop_id"))
	if n == "" || len(n) > 64 || shop == "" || len(shop) > 128 || q.Has("from") || q.Has("to") || q.Has("offset") || q.Has("platform") {
		platform.Error(w, 400, "单笔净利按店铺和完整订单号查询全部实付记录")
		return
	}
	p := url.Values{"param_shop": {shop}, "param_number": {n}}
	rows, err := s.ch.rows(ctx, `SELECT toString(toInt64(round(net_contribution*100))) AS base_cents FROM jst.v_shop_order_scm_panorama WHERE shop_id={shop:String} AND biz_order_no={number:String} LIMIT 2`, p)
	if err != nil {
		writeError(w, err)
		return
	}
	if len(rows) > 1 {
		platform.Error(w, 409, "订单贡献数据有多个来源，请核对")
		return
	}
	costs, err := paidCosts(ctx, s.db, shop, n)
	if err != nil {
		writeError(w, errUnavailable)
		return
	}
	if len(rows) == 0 && costs.Documents+costs.Pending == 0 {
		platform.Error(w, 404, "未找到订单贡献或实付分摊")
		return
	}
	var base, net *int64
	if len(rows) == 1 {
		var v *string
		if err = json.Unmarshal(rows[0]["base_cents"], &v); err != nil {
			writeError(w, errUnavailable)
			return
		}
		if v != nil {
			b, e := strconv.ParseInt(*v, 10, 64)
			if e != nil {
				writeError(w, errUnavailable)
				return
			}
			base = &b
			if costs.Pending == 0 {
				after := b - costs.Amount
				net = &after
			}
		}
	}
	platform.JSON(w, 200, map[string]any{"shop_id": shop, "online_order_no": n, "base_net_contribution_cents": base, "paid_costs": costs, "net_after_oa_paid_cents": net})
}
