package orders

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"workflow/internal/oa/office"
	"workflow/internal/oa/platform"
)

const financeGlobalRole = `SELECT EXISTS(SELECT 1 FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id WHERE a.user_id=? AND a.scope_mode='global' AND r.code='super_admin' AND r.archived_at IS NULL)`

func NewFinanceLookup(db, source *sql.DB) office.FinanceOrderLookup {
	s := server{ch: sharedClient(), db: db}
	return func(ctx context.Context, actor platform.Actor, numbers []string, shop string) (map[string]office.FinanceOrder, error) {
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		if !allowed(actor) {
			return nil, office.ErrFinanceScope
		}
		if actor.SuperAdmin {
			err := source.QueryRowContext(ctx, financeGlobalRole, actor.ID).Scan(&actor.SuperAdmin)
			if err != nil {
				return nil, err
			}
		}
		p := url.Values{}
		p.Set("param_shop", shop)
		scope, err := s.orderScope(ctx, actor, p, false)
		if err != nil {
			return nil, err
		}
		if scope != scopeAllowed {
			return nil, office.ErrFinanceScope
		}
		if shop != "" {
			rows, err := s.ch.rows(ctx, "SELECT shop_id FROM jst.v_shops WHERE shop_id={shop:String} LIMIT 1", p)
			if err != nil {
				return nil, err
			}
			if len(rows) == 0 {
				return nil, office.ErrFinanceScope
			}
		}
		result := map[string]office.FinanceOrder{}
		if len(numbers) == 0 {
			return result, nil
		}
		keys := make([]string, len(numbers))
		for i, n := range numbers {
			key := fmt.Sprintf("n%d", i)
			keys[i] = "{" + key + ":String}"
			p.Set("param_"+key, n)
		}
		query := `SELECT DISTINCT o.online_order_no AS online_order_no,toString(o.order_id) AS order_id,o.shop_id AS shop_id,ifNull(s.shop_name,'') AS shop_name,o.platform AS platform,toString(o.order_time) AS order_time,o.status AS status,toBool(o.is_brush) AS is_brush,toString(o.payable_amount) AS payable_amount,toString(o.collected_amount) AS collected_amount,toInt64(round(coalesce(o.collected_amount,o.payable_amount)*100)) AS order_amount_cents FROM jst.v_orders o LEFT ANY JOIN jst.v_shops s ON s.shop_id=o.shop_id WHERE ({all:UInt8}=1 OR o.shop_id IN {shops:Array(String)}) AND o.online_order_no IN (` + strings.Join(keys, ",") + ") LIMIT 2 BY online_order_no SETTINGS output_format_json_quote_64bit_integers=0"
		rows, err := s.ch.rows(ctx, query, p)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			raw, err := json.Marshal(row)
			if err != nil {
				return nil, err
			}
			var l office.FinanceOrder
			if err = json.Unmarshal(raw, &l); err != nil {
				return nil, err
			}
			if _, exists := result[l.Number]; exists {
				result[l.Number] = office.FinanceOrder{Number: l.Number, Ambiguous: true}
				continue
			}
			l.Matched = true
			result[l.Number] = l
		}
		return result, nil
	}
}
