package orders

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"workflow/internal/oa/platform"
)

// SQL identifiers and projections are fixed here. Request values only enter ClickHouse as typed parameters.
type scmReport struct {
	view, fields, where, order string
	needsSKU, needsPeriod      bool
}

var scmReports = map[string]scmReport{
	"order-timeline":     {view: "v_order_timeline", fields: "shop_id,biz_order_no,event_time,event_seq,source_kind,event_code,event_title,event_detail,toString(amount_delta) AS amount_delta,toString(account_balance_after) AS account_balance_after,ref_id", where: "shop_id={shop:String} AND biz_order_no={biz:String}", order: "event_time,event_seq,source_kind,ref_id"},
	"alipay-flows":       {view: "v_alipay_flows", fields: "shop_id,account_log_id,trans_dt,direction,toString(trans_amount) AS trans_amount,toString(balance) AS balance,type,biz_code,biz_desc,trans_memo,bill_source,alipay_order_no,merchant_order_no,biz_order_no,fund_bucket,is_penalty", where: "shop_id={shop:String} AND biz_order_no={biz:String}", order: "trans_dt,account_log_id"},
	"shop-fund-snapshot": {view: "v_shop_fund_snapshot", fields: "shop_id,alipay_enabled,toString(available_balance) AS available_balance,toString(freeze_amount) AS freeze_amount,toString(total_balance) AS total_balance,toString(bail_balance) AS bail_balance,toString(escrow_in_transit_orders) AS escrow_in_transit_orders,toString(escrow_in_transit_amount) AS escrow_in_transit_amount,balance_updated_at,balance_check_ok,latest_closed_period,current_open_period,current_period_state,has_freight_bill,has_ad_detail,has_brushing_bill,has_dropship_bill,toString(penalty_orders_30d) AS penalty_orders_30d,toString(overdue_unsettled_30d) AS overdue_unsettled_30d,toString(loss_orders_30d) AS loss_orders_30d,toString(missing_cost_lines_30d) AS missing_cost_lines_30d", where: "shop_id={shop:String}", order: "shop_id"},

	"purchase-order-list": {
		view:   "v_scm_purchase_order",
		fields: "toString(v_scm_purchase_order.po_id) AS po_id,po_type,item_type,status,po_date,toString(v_scm_purchase_order.seller_id) AS seller_id,seller_name,purchaser_name,creator_name,wms_name,item_count,toString(total_qty) AS total_qty,toString(total_amount) AS total_amount,toString(in_qty) AS in_qty,toString(on_road_qty) AS on_road_qty,logistics_company,l_id,remark,modify_date",
		where:  "po_date>=toDateTime({start:String},'Asia/Shanghai') AND po_date<toDateTime({end:String},'Asia/Shanghai') AND ({status:String}='' OR status={status:String}) AND ({seller:Int64}=0 OR v_scm_purchase_order.seller_id={seller:Int64}) AND ({po:Int64}=0 OR v_scm_purchase_order.po_id={po:Int64}) AND ({q:String}='' OR toString(v_scm_purchase_order.po_id)={q:String} OR positionCaseInsensitiveUTF8(seller_name,{q:String})>0 OR positionCaseInsensitiveUTF8(l_id,{q:String})>0) AND ({purchaser:String}='' OR purchaser_name={purchaser:String})", order: "po_date DESC,v_scm_purchase_order.po_id DESC", needsPeriod: true,
	},
	"purchase-order-items": {
		view:   "v_scm_purchase_order_item",
		fields: "toString(v_scm_purchase_order_item.poi_id) AS poi_id,toString(v_scm_purchase_order_item.po_id) AS po_id,sku_id,sku_name,properties_value,toString(qty) AS qty,toString(cost_price) AS cost_price,toString(cost_amount) AS cost_amount,wms_name,item_remark",
		where:  "v_scm_purchase_order_item.po_id={po:Int64}", order: "v_scm_purchase_order_item.poi_id",
	},
	"purchase-inouts": {
		view:   "v_scm_purchase_inout",
		fields: "toString(v_scm_purchase_inout.io_id) AS io_id,inout_type,io_status,io_date,toString(v_scm_purchase_inout.po_id) AS po_id,seller_name,purchaser_name,wh_name,wms_name,finance_audit_status,finance_audit_date,item_count,toString(total_qty) AS total_qty,toString(total_cost_amount) AS total_cost_amount,toString(total_writeoff_amount) AS total_writeoff_amount,toString(total_remain_cost_amount) AS total_remain_cost_amount,remark",
		where:  "v_scm_purchase_inout.po_id={po:Int64}", order: "io_date DESC,v_scm_purchase_inout.io_id DESC",
	},
	"purchase-inout-items": {
		view:   "v_scm_purchase_inout_item",
		fields: "toString(v_scm_purchase_inout_item.ioi_id) AS ioi_id,toString(v_scm_purchase_inout_item.io_id) AS io_id,toString(v_scm_purchase_inout_item.po_id) AS po_id,inout_type,io_date,seller_name,purchaser_name,wms_name,sku_id,sku_name,toString(qty) AS qty,toString(remain_qty) AS remain_qty,toString(write_off_qty) AS write_off_qty,toString(currency_price) AS currency_price,toString(sku_cost_price) AS sku_cost_price,toString(cost_amount) AS cost_amount,toString(write_off_amount) AS write_off_amount,toString(remain_cost_amount) AS remain_cost_amount,finance_audit_status,aging_days",
		where:  "({io:Int64}=0 OR v_scm_purchase_inout_item.io_id={io:Int64}) AND ({sku:String}='' OR sku_id={sku:String})", order: "io_date DESC,v_scm_purchase_inout_item.ioi_id DESC,v_scm_purchase_inout_item.io_id",
	},
	"overview":        {view: "v_scm_dashboard_overview", fields: "metric_group,bucket_key,sku_count,order_row_count,gmv_30d,cost_30d,gross_profit_30d,inventory_value_cny,open_po_amount_cny,linked_gmv_30d,linked_gmv_pct_30d,refreshed_at", order: "metric_group,bucket_key"},
	"skus":            {view: "v_sku_360", fields: "sku_id,i_id,sku_name,vc_name,sku_class,action_tag,real_direct_qty_7d,real_combine_qty_7d,real_kit_qty_7d,real_total_qty_7d,real_total_qty_30d,real_gmv_30d,real_cost_30d,real_gross_profit_30d,real_gross_margin_pct_30d,main_qty,order_lock,domestic_net_qty,shein_wh_orderable,sixian_wh_orderable,foil_wh_qty,all_wh_total_qty,open_po_count,open_po_qty,open_po_ids,effective_supplier_id,effective_supplier_name,last_purchase_price,avg_purchase_price_90d,price_change_pct_vs_90d,avg_lead_days_180d,inventory_value_cny,real_turnover_days_7d,kit_count,combine_parent_count,synced_at,refreshed_at", where: "({q:String}='' OR positionCaseInsensitiveUTF8(sku_id,{q:String})>0 OR positionCaseInsensitiveUTF8(sku_name,{q:String})>0) AND ({tag:String}='' OR action_tag={tag:String})", order: "real_gmv_30d DESC,sku_id"},
	"suppliers":       {view: "v_supplier_360", fields: "supplier_id,supplier_name,group_name,pay_method,purchased_skus_365d,purchase_amount_90d,purchase_amount_365d,return_rate_90d_pct,avg_lead_days_180d,open_po_count,open_po_qty,open_po_amount,last_in_date,linked_sku_count,active_sold_skus_30d,inventory_value_cny,downstream_gmv_30d,downstream_cost_30d,downstream_gross_profit_30d,downstream_margin_pct_30d,urgent_shortage_skus,overstock_skus,refreshed_at", where: "({q:String}='' OR positionCaseInsensitiveUTF8(supplier_name,{q:String})>0) AND ({active:UInt8}=0 OR downstream_gmv_30d>0 OR purchase_amount_90d>0)", order: "downstream_gmv_30d DESC,supplier_id"},
	"shop-skus":       {view: "v_scm_shop_sku_30d", fields: "shop_id,platform,primary_person_id,atom_sku_id,sku_name,action_tag,qty_7d,qty_30d,gmv_7d,gmv_30d,order_count_30d,main_qty,domestic_net_qty,shein_wh_orderable,sixian_wh_orderable,open_po_qty,real_turnover_days_7d,refreshed_at", where: "({all:UInt8}=1 OR (shop_id IN {shops:Array(String)} AND primary_person_id={person:String})) AND ({shop:String}='' OR shop_id={shop:String}) AND ({tag:String}='' OR action_tag={tag:String}) AND ({q:String}='' OR positionCaseInsensitiveUTF8(atom_sku_id,{q:String})>0 OR positionCaseInsensitiveUTF8(sku_name,{q:String})>0)", order: "gmv_30d DESC,atom_sku_id,shop_id,primary_person_id,platform"},
	"freshness":       {view: "v_scm_freshness", fields: "domain,generation,published_at", order: "domain"},
	"warehouses":      {view: "v_scm_wh_inventory", fields: "sku_id,wms_co_id,wms_co_name,qty,order_lock,order_able,purchase_qty,in_qty,allocate_qty,defective_qty,synced_at", where: "sku_id={sku:String}", order: "qty DESC,wms_co_id", needsSKU: true},
	"purchase-orders": {view: "v_scm_open_po_line", fields: "sku_id,po_id,po_type,po_date,status,seller_id,seller_name,purchaser_name,wms_name,order_qty,in_qty,remain_qty,cost_price,cost_amount,open_days", where: "({sku:String}='' OR sku_id={sku:String}) AND ({supplier:Int64}=0 OR seller_id={supplier:Int64})", order: "open_days DESC,po_id,sku_id,wms_name"},
	"bom":             {view: "v_scm_manufacture_bom", fields: "parent_sku_id,parent_name,component_sku_id,component_name,rm_qty,unit_price,synced_at", where: "(component_sku_id={sku:String} OR parent_sku_id={sku:String}) AND parent_enabled!=0", order: "parent_sku_id,component_sku_id", needsSKU: true},
	"combinations":    {view: "v_scm_combine_sku_item", fields: "combine_sku_id,src_sku_id,src_name,per_unit,enabled,synced_at", where: "src_sku_id={sku:String} OR combine_sku_id={sku:String}", order: "combine_sku_id,src_sku_id", needsSKU: true},
	"bottlenecks":     {view: "v_scm_kit_bottleneck", fields: "sku_id,sku_name,kit_count,demand_7d_total,main_qty,domestic_net_qty,purchase_qty,turnover_days_7d,supplier_name,synced_at", order: "kit_count DESC,sku_id"},
	"allocations":     {view: "v_scm_allocate", fields: "io_id,direction,io_date,link_io_id,status,wms_co_id,wms_co_name,warehouse,link_warehouse,total_qty,total_sku_ids,total_amount,synced_at", where: "io_date>=toDateTime({start:String},'Asia/Shanghai') AND io_date<toDateTime({end:String},'Asia/Shanghai')", order: "io_date DESC,io_id,direction,wms_co_id", needsPeriod: true},
	"exploded-lines":  {view: "v_order_line_bom_exploded", fields: "order_id,sub_order_id,shop_id,platform,order_time,sold_sku_id,atom_sku_id,atom_qty,allocated_gmv,allocated_cost,explode_source", where: "order_time>=toDateTime({start:String},'Asia/Shanghai') AND order_time<toDateTime({end:String},'Asia/Shanghai') AND ({sku:String}='' OR atom_sku_id={sku:String}) AND ({shop:String}='' OR shop_id={shop:String})", order: "order_time DESC,order_id,sub_order_id,atom_sku_id,explode_source", needsPeriod: true},
}

func MountSCM(mux *http.ServeMux, db, source *sql.DB) {
	s := &server{ch: sharedClient(), db: db}
	names := []string{"shop-orders", "order-detail", "purchase-order-detail", "listing-links"}
	for name := range scmReports {
		names = append(names, name)
	}
	for _, name := range names {
		mux.HandleFunc("GET /oa-api/scm/"+name, func(w http.ResponseWriter, r *http.Request) {
			actor := platform.ActorFrom(r)
			global := false
			if actor.SuperAdmin && actor.ID > 0 {
				err := source.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id WHERE a.user_id=? AND a.scope_mode='global' AND r.code='super_admin' AND r.archived_at IS NULL)`, actor.ID).Scan(&global)
				if err != nil {
					writeError(w, err)
					return
				}
			}
			if report, ok := scmReports[name]; ok {
				s.readSCM(w, r, actor, global, name, report)
			} else {
				s.readOrderChain(w, r, actor, global, name)
			}
		})
	}
}

func scmParams(name string, report scmReport, q url.Values) (url.Values, int, bool) {
	p := url.Values{}
	for _, key := range []string{"q", "tag", "sku", "shop_id"} {
		v := strings.TrimSpace(q.Get(key))
		if len(v) > 180 {
			return nil, 0, false
		}
		k := key
		if k == "shop_id" {
			k = "shop"
		}
		p.Set("param_"+k, v)
	}
	parse := func(key string, def, min, max int64) (int64, bool) {
		v := q.Get(key)
		if v == "" {
			return def, true
		}
		n, e := strconv.ParseInt(v, 10, 64)
		return n, e == nil && n >= min && n <= max
	}
	limit, lok := parse("limit", 50, 1, 200)
	offset, ook := parse("offset", 0, 0, 10000)
	supplier, sok := parse("supplier_id", 0, 1, 1<<63-1)
	active, aok := parse("only_active", 0, 0, 1)
	if !lok || !ook || !sok || !aok {
		return nil, 0, false
	}
	sku := p.Get("param_sku")
	if report.needsSKU && sku == "" || name == "purchase-orders" && sku == "" && supplier == 0 || name == "exploded-lines" && sku == "" && p.Get("param_shop") == "" {
		return nil, 0, false
	}
	switch name {
	case "purchase-order-list", "purchase-order-items", "purchase-inouts", "purchase-inout-items":
		po, validPO := parse("po_id", 0, 1, 1<<63-1)
		ioID, validIO := parse("io_id", 0, 1, 1<<63-1)
		seller, validSeller := parse("seller_id", 0, 1, 1<<63-1)
		status := strings.TrimSpace(q.Get("status"))
		if !validPO || !validIO || !validSeller || len(status) > 180 {
			return nil, 0, false
		}
		if (name == "purchase-order-items" || name == "purchase-inouts") && po == 0 {
			return nil, 0, false
		}
		if name == "purchase-inout-items" && ioID == 0 && sku == "" {
			return nil, 0, false
		}
		p.Set("param_po", strconv.FormatInt(po, 10))
		p.Set("param_io", strconv.FormatInt(ioID, 10))
		p.Set("param_seller", strconv.FormatInt(seller, 10))
		purchaser := strings.TrimSpace(q.Get("purchaser_name"))
		if len(purchaser) > 180 {
			return nil, 0, false
		}
		p.Set("param_purchaser", purchaser)
		p.Set("param_status", status)
	}
	if name == "order-timeline" || name == "alipay-flows" || name == "shop-fund-snapshot" {
		biz := strings.TrimSpace(q.Get("biz_order_no"))
		if p.Get("param_shop") == "" || len(biz) > 180 || (name != "shop-fund-snapshot" && biz == "") {
			return nil, 0, false
		}
		p.Set("param_biz", biz)
	}
	if report.needsPeriod {
		start, e := time.ParseInLocation(time.DateOnly, q.Get("from"), beijing)
		end, f := time.ParseInLocation(time.DateOnly, q.Get("to"), beijing)
		if e != nil || f != nil || end.Before(start) || end.Sub(start) > 30*24*time.Hour {
			return nil, 0, false
		}
		p.Set("param_start", start.Format("2006-01-02 15:04:05"))
		p.Set("param_end", end.AddDate(0, 0, 1).Format("2006-01-02 15:04:05"))
	}
	for k, v := range map[string]int64{"limit": limit + 1, "offset": offset, "supplier": supplier, "active": active} {
		p.Set("param_"+k, strconv.FormatInt(v, 10))
	}
	return p, int(limit), true
}

func (s *server) readSCM(w http.ResponseWriter, r *http.Request, actor platform.Actor, global bool, name string, report scmReport) {
	w.Header().Set("Cache-Control", "private, no-store")
	if actor.ID <= 0 || !global && (!allowed(actor) || (name != "shop-skus" && name != "freshness")) {
		platform.Error(w, 403, "无此供应链数据权限")
		return
	}
	p, limit, ok := scmParams(name, report, r.URL.Query())
	if !ok {
		platform.Error(w, 400, "请检查查询范围、过滤条件及分页")
		return
	}
	fields := report.fields
	if name == "shop-skus" {
		actor.SuperAdmin = global
		state, err := s.orderScope(r.Context(), actor, p, !global)
		if err != nil {
			writeError(w, err)
			return
		}
		if state == scopeForbidden {
			platform.Error(w, 403, "店铺超出可见范围")
			return
		}
		if state == scopeUnassigned {
			platform.JSON(w, 200, map[string]any{"rows": []row{}, "has_more": false})
			return
		}
		if global {
			fields += ",cost_30d,gross_profit_30d,gross_margin_pct_30d,open_po_ids,effective_supplier_name"
		}
	}
	query := "SELECT " + fields + " FROM jst." + report.view
	if report.where != "" {
		query += " WHERE " + report.where
	}

	query += " ORDER BY " + report.order + " LIMIT {limit:UInt32} OFFSET {offset:UInt32}"
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	rows, err := s.ch.rows(ctx, query, p)
	if err != nil {
		writeError(w, err)
		return
	}
	more := len(rows) > limit
	if more {
		rows = rows[:limit]
	}
	platform.JSON(w, 200, map[string]any{"rows": rows, "has_more": more})
}
