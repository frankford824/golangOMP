package orders

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"workflow/internal/oa/platform"
)

const shopBoundary = "({all:UInt8}=1 OR shop_id IN {shops:Array(String)}) AND ({shop:String}='' OR shop_id={shop:String})"
const personBoundary = "({all:UInt8}=1 OR primary_person_id={person:String})"
const orderPublic = "shop_id,shop_name,platform,biz_order_no,primary_order_id,order_time,pay_time,ship_time,order_status,lifecycle_stage,primary_person_id,payable_amount,rep_product_name,sold_line_count,sold_sku_ids,atom_sku_count,atom_sku_ids,has_bom_exploded,has_shortage_sku,shortage_sku_count,min_domestic_net_qty,can_transfer_from_shein,can_transfer_from_sixian,worst_action_tag,order_type,jst_order_count,is_split_group,is_merged_member,real_qty,collected_amount,freight_amount,discount_amount,item_pay_total"
const orderPrivate = ",net_contribution,supplier_names,open_po_count,open_po_ids,latest_po_ids,latest_po_statuses,latest_po_tracking_nos,settled_time,last_fund_time,cost_verified_total,cost_reference_total,cost_tier_summary,alipay_receipt_amount,alipay_fee_commission,alipay_fee_service,alipay_fee_marketing,alipay_fee_logistics,alipay_fee_total,alipay_refund_net,alipay_small_pay_amount,alipay_penalty_amount,erp_refund_confirmed,net_margin_rate,is_loss_order,has_penalty,is_overdue_unsettled,has_missing_cost,has_refund_diff,in_transit,ledger_store_id,ledger_mapping_status,order_ledger_period,order_period_state,order_period_computed_at,alipay_enabled,balance_check_ok,latest_closed_period,current_open_period,has_freight_bill,has_ad_detail,has_brushing_bill,has_dropship_bill,ledger_period_revenue,ledger_period_refund,ledger_period_platform_fee,ledger_period_goods_cost,ledger_period_freight,ledger_period_ad_fee,ledger_period_net_profit"
const linePublic = "shop_id,platform,biz_order_no,order_id,sub_order_id,order_time,pay_time,ship_time,order_status,shop_item_id,sold_sku_id,sold_product_name,sold_qty,line_pay_amount,explode_source,atom_sku_id,atom_sku_name,atom_vc_name,atom_sku_class,atom_qty,allocated_gmv,main_qty,order_lock,domestic_net_qty,shein_wh_orderable,sixian_wh_orderable,real_turnover_days_7d,action_tag,is_shortage_sku,order_type,order_payable_amount,order_collected_amount,order_freight_amount,order_discount_amount,unit_price,line_amount,is_gift"
const linePrivate = ",allocated_cost,toString(effective_supplier_id) AS effective_supplier_id,effective_supplier_name,last_purchase_price,avg_lead_days_180d,open_po_count,open_po_qty,open_po_ids,toString(latest_po_id) AS latest_po_id,latest_po_date,latest_po_status,latest_po_purchaser,latest_po_item_qty,latest_po_item_price,latest_po_total_amount,latest_po_in_qty,latest_po_on_road_qty,latest_po_logistics_company,latest_po_tracking_no,toString(latest_io_id) AS latest_io_id,latest_io_date,latest_io_price,latest_io_audit_status,unit_cost,line_cost_amount,cost_source,cost_tier"
const listingPublic = "shop_id,shop_name,platform,shop_item_id,sold_sku_id,sold_product_name,explode_source,atom_sku_id,atom_sku_name,atom_vc_name,action_tag,is_shortage_sku,order_count_7d,order_count_30d,sold_qty_7d,atom_qty_7d,gmv_7d,gmv_30d,main_qty,order_lock,domestic_net_qty,shein_wh_orderable,sixian_wh_orderable,real_turnover_days_7d"
const listingPrivate = ",gross_profit_30d,gross_margin_pct_30d,toString(effective_supplier_id) AS effective_supplier_id,effective_supplier_name,last_purchase_price,open_po_count,open_po_qty,open_po_ids,toString(latest_po_id) AS latest_po_id,latest_po_date,latest_po_status,latest_po_purchaser,latest_po_tracking_no,toString(latest_io_id) AS latest_io_id,latest_io_date"
const listingFilter = " AND ({shortage:UInt8}=0 OR is_shortage_sku=1) AND ({listing:String}='' OR shop_item_id={listing:String}) AND ({q:String}='' OR shop_item_id={q:String} OR positionCaseInsensitiveUTF8(sold_sku_id,{q:String})>0 OR positionCaseInsensitiveUTF8(atom_sku_id,{q:String})>0 OR positionCaseInsensitiveUTF8(sold_product_name,{q:String})>0)"
const scmPageSQL = " LIMIT {limit:UInt32} OFFSET {offset:UInt32}"

func chainParams(name string, q url.Values) (url.Values, int, bool) {
	report := scmReport{needsPeriod: name == "shop-orders"}
	p, n, ok := scmParams(name, report, q)
	if !ok {
		return nil, 0, false
	}
	for key, param := range map[string]string{"biz_order_no": "biz", "shop_item_id": "listing", "person_id": "selected_person"} {
		value := strings.TrimSpace(q.Get(key))
		if len(value) > 180 {
			return nil, 0, false
		}
		p.Set("param_"+param, value)
	}
	for key, param := range map[string]string{"only_shortage": "shortage", "only_unshipped": "unshipped", "only_shein": "shein", "only_sixian": "sixian"} {
		val := q.Get(key)
		if val == "" {
			val = "0"
		}
		if val != "0" && val != "1" {
			return nil, 0, false
		}
		p.Set("param_"+param, val)
	}
	if name == "order-detail" && (p.Get("param_shop") == "" || p.Get("param_biz") == "") {
		return nil, 0, false
	}
	if name == "purchase-order-detail" {
		id, e := strconv.ParseInt(q.Get("po_id"), 10, 64)
		if e != nil || id <= 0 {
			return nil, 0, false
		}
		p.Set("param_po", strconv.FormatInt(id, 10))
	}
	return p, n, true
}

func (s *server) readOrderChain(w http.ResponseWriter, r *http.Request, a platform.Actor, global bool, name string) {
	w.Header().Set("Cache-Control", "private, no-store")
	if a.ID <= 0 || !global && (name == "purchase-order-detail" || !allowed(a)) {
		platform.Error(w, 403, "无此供应链数据权限")
		return
	}
	p, limit, ok := chainParams(name, r.URL.Query())
	src := r.URL.Query().Get("source")
	if !ok || src != "" && (name != "order-detail" || src != "live" && src != "snapshot") {
		platform.Error(w, 400, "请检查订单标识、日期、筛选条件及分页")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if name == "purchase-order-detail" {
		s.fullPO(ctx, w, p)
		return
	}
	a.SuperAdmin = global
	state, err := s.orderScope(ctx, a, p, !global)
	if err != nil {
		writeError(w, err)
		return
	}
	if state == scopeForbidden {
		platform.Error(w, 403, "店铺超出可见范围")
		return
	}
	if state == scopeUnassigned {
		platform.JSON(w, 200, map[string]any{"rows": []row{}, "has_more": false, "scope_state": "unassigned"})
		return
	}
	var rows []row
	origin := "snapshot"
	switch name {
	case "shop-orders":
		fields := orderPublic
		if global {
			fields += orderPrivate
		}
		query := "SELECT " + fields + ",refreshed_at FROM jst.v_shop_order_scm_panorama WHERE " + shopBoundary + " AND " + personBoundary + `
 AND order_time>=toDateTime({start:String},'Asia/Shanghai') AND order_time<toDateTime({end:String},'Asia/Shanghai')
 AND ({selected_person:String}='' OR primary_person_id={selected_person:String})
 AND ({shortage:UInt8}=0 OR has_shortage_sku=1) AND ({unshipped:UInt8}=0 OR order_status IN ('WaitConfirm','Delivering','Question','WaitPay'))
 AND ({shein:UInt8}=0 OR can_transfer_from_shein=1) AND ({sixian:UInt8}=0 OR can_transfer_from_sixian=1)
 AND ({q:String}='' OR positionCaseInsensitiveUTF8(biz_order_no,{q:String})>0 OR positionCaseInsensitiveUTF8(atom_sku_ids,{q:String})>0 OR positionCaseInsensitiveUTF8(rep_product_name,{q:String})>0)
 ORDER BY order_time DESC,biz_order_no DESC,shop_id` + scmPageSQL
		rows, err = s.ch.rows(ctx, query, p)
	case "order-detail":
		fields := linePublic
		if global {
			fields += linePrivate
		}
		where := " WHERE shop_id={shop:String} AND biz_order_no={biz:String} AND " + shopBoundary
		order := " ORDER BY is_shortage_sku DESC,allocated_gmv DESC,sub_order_id,atom_sku_id,explode_source" + scmPageSQL
		if src != "live" {
			rows, err = s.ch.rows(ctx, "SELECT "+fields+",shop_name,lifecycle_stage,primary_person_id,refreshed_at FROM jst.v_shop_order_scm_lines"+where+" AND "+personBoundary+order, p)
		}
		if src == "live" || src == "" && p.Get("param_offset") == "0" && err == nil && len(rows) == 0 {
			origin = "live"
			if !global {
				// Once SCM has published an order, its line-level ownership wins even when live was explicitly requested.
				where += ` AND (
					(shop_id,biz_order_no,sub_order_id) IN (SELECT shop_id,biz_order_no,sub_order_id FROM jst.v_shop_order_scm_lines
						WHERE shop_id={shop:String} AND biz_order_no={biz:String} AND primary_person_id={person:String})
					OR ((shop_id,biz_order_no) NOT IN (SELECT shop_id,biz_order_no FROM jst.v_shop_order_scm_lines
						WHERE shop_id={shop:String} AND biz_order_no={biz:String})
					AND (shop_id,biz_order_no) IN (SELECT shop_id,biz_order_no FROM jst.v_order_panorama
						WHERE shop_id={shop:String} AND biz_order_no={biz:String} AND primary_person_id={person:String})))`
			}
			rows, err = s.ch.rows(ctx, "SELECT "+fields+" FROM jst.v_order_scm_detail_live"+where+order, p)
		}
	case "listing-links":
		query := "SELECT " + listingPublic + listingPrivate + ",refreshed_at FROM jst.v_shop_listing_scm_30d WHERE " + shopBoundary + listingFilter
		if !global {
			// Whole-shop listing totals have no person dimension. Compute this employee's totals from their own lines.
			query = `SELECT shop_id,any(shop_name) AS shop_name,platform,shop_item_id,sold_sku_id,any(sold_product_name) AS sold_product_name,
   explode_source,atom_sku_id,any(atom_sku_name) AS atom_sku_name,any(atom_vc_name) AS atom_vc_name,any(action_tag) AS action_tag,
   max(is_shortage_sku) AS is_shortage_sku,uniqExactIf(biz_order_no,recent) AS order_count_7d,uniqExact(biz_order_no) AS order_count_30d,
   sumIf(sold_qty,recent) AS sold_qty_7d,sumIf(atom_qty,recent) AS atom_qty_7d,sumIf(allocated_gmv,recent) AS gmv_7d,sum(allocated_gmv) AS gmv_30d,
   any(main_qty) AS main_qty,any(order_lock) AS order_lock,any(domestic_net_qty) AS domestic_net_qty,any(shein_wh_orderable) AS shein_wh_orderable,
   any(sixian_wh_orderable) AS sixian_wh_orderable,any(real_turnover_days_7d) AS real_turnover_days_7d,max(refreshed_at) AS refreshed_at
   FROM (SELECT *, order_time>=refreshed_at-INTERVAL 7 DAY AS recent FROM jst.v_shop_order_scm_lines WHERE ` + shopBoundary + " AND " + personBoundary + listingFilter + ` AND order_time>=refreshed_at-INTERVAL 30 DAY)
   GROUP BY shop_id,platform,shop_item_id,sold_sku_id,explode_source,atom_sku_id`
		}
		rows, err = s.ch.rows(ctx, query+" ORDER BY gmv_30d DESC,atom_sku_id,shop_id,shop_item_id,sold_sku_id,explode_source,platform"+scmPageSQL, p)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	platform.JSON(w, 200, map[string]any{"rows": rows, "has_more": more, "source": origin})
}

func (s *server) fullPO(ctx context.Context, w http.ResponseWriter, p url.Values) {
	var group sync.WaitGroup
	var errs [3]error
	var sections [3][]row
	for i, name := range []string{"purchase-order-list", "purchase-order-items", "purchase-inouts"} {
		group.Add(1)
		go func() {
			defer group.Done()
			report := scmReports[name]
			fields := report.fields
			if i == 0 {
				fields += ",sub_type,term"
			}
			query := "SELECT " + fields + ",count() OVER () AS _row_count FROM jst." + report.view + " WHERE " + report.view + ".po_id={po:Int64} ORDER BY " + report.order
			rows, err := s.ch.rows(ctx, query, p)
			if err != nil {
				errs[i] = err
				return
			}
			if len(rows) > 0 {
				count, e := strconv.Atoi(strings.Trim(string(rows[0]["_row_count"]), "\""))
				if e != nil || count != len(rows) {
					errs[i] = errUnavailable
					return
				}
			}
			for _, r := range rows {
				delete(r, "_row_count")
			}
			sections[i] = rows

		}()
	}
	group.Wait()
	if err := errors.Join(errs[:]...); err != nil {
		writeError(w, err)
		return
	}
	if len(sections[0]) == 0 {
		platform.Error(w, 404, "采购单不存在")
		return
	}
	platform.JSON(w, 200, map[string]any{"header": sections[0][0], "items": sections[1], "inouts": sections[2]})
}
