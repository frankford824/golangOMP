package orders

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"workflow/internal/oa/platform"
)

func TestSCMOrderFallbackScope(t *testing.T) {
	n := 0
	ch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		sql := string(raw)
		if strings.HasPrefix(sql, personScope) {
			io.WriteString(w, `{"data":[{"shop_id":"s1","person_id":"p1"}]}`)
			return
		}
		for _, bad := range []string{"allocated_cost", "latest_po_item_price", "effective_supplier_name"} {
			if strings.Contains(sql, bad) {
				t.Errorf("unexpected field %s", bad)
			}
		}
		if r.URL.Query().Get("param_shop") != "s1" || r.URL.Query().Get("param_person") != "p1" || !strings.Contains(sql, "primary_person_id={person:String}") {
			t.Error("missing server-side scope")
		}
		if strings.Contains(sql, "FROM jst.v_order_scm_detail_live") {
			n++
			if !strings.Contains(sql, "FROM jst.v_order_panorama") {
				t.Error("missing live ownership check")
			}
		}
		io.WriteString(w, `{"data":[]}`)
	}))
	defer ch.Close()
	employee := 42
	a := platform.Actor{ID: 9, EmployeeNo: &employee, Actions: map[string]bool{"orders.view": true}}
	s := server{ch: useEndpoint(t, ch)}
	for _, tc := range []struct {
		name, q string
		status  int
		calls   int
	}{{"order-detail", "?shop_id=s1&biz_order_no=01", 200, 1}, {"order-detail", "?shop_id=s1&biz_order_no=01&offset=12", 200, 1}, {"order-detail", "?shop_id=s2&biz_order_no=01", 403, 1}, {"order-detail", "?shop_id=s1", 400, 1}, {"purchase-order-detail", "?po_id=1", 403, 1}} {
		w := httptest.NewRecorder()
		s.readOrderChain(w, httptest.NewRequest("GET", "/"+tc.name+tc.q, nil), a, false, tc.name)
		if w.Code != tc.status || n != tc.calls {
			t.Fatalf("%s status=%d live calls=%d", tc.q, w.Code, n)
		}
	}
}

func TestSCMFormalOrderChain(t *testing.T) {
	if os.Getenv("OA_SCM_READ_PROBE") != "1" {
		t.Skip("requires authorized ClickHouse connection")
	}
	real := newClient()
	fixtures, err := real.rows(context.Background(), `SELECT shop_id,biz_order_no,shop_item_id,atom_sku_id,toString(latest_po_id) AS po,primary_person_id,toString(toDate(order_time,'Asia/Shanghai')) AS day FROM jst.v_shop_order_scm_lines WHERE latest_po_id>0 AND shop_item_id!='' AND primary_person_id!='' AND latest_po_id IN (SELECT po_id FROM jst.v_scm_purchase_order_item) AND latest_po_id IN (SELECT po_id FROM jst.v_scm_purchase_inout WHERE po_id>0) ORDER BY order_time DESC LIMIT 1`, nil)
	if err != nil || len(fixtures) != 1 {
		t.Fatalf("order fixture: %v", err)
	}
	f := map[string]string{}
	for k, v := range fixtures[0] {
		var val string
		if err := json.Unmarshal(v, &val); err != nil {
			t.Fatal(err)
		}
		f[k] = val
	}
	// Substitute just the identity-to-shop resolution. All business queries execute against the real views.
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.HasPrefix(string(b), personScope) {
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"person_id": f["primary_person_id"], "shop_id": f["shop_id"]}}})
			return
		}
		resp, e := real.request(r.Context(), string(b), r.URL.Query())
		if e != nil {
			http.Error(w, e.Error(), 503)
			return
		}
		w.Write(resp)
	}))
	defer relay.Close()
	scoped := server{ch: useEndpoint(t, relay)}
	employee := 42
	a := platform.Actor{ID: 9, EmployeeNo: &employee, Actions: map[string]bool{"orders.view": true}}
	for _, global := range []bool{true, false} {
		s := &scoped
		if global {
			s = &server{ch: real}
		}
		for _, tc := range []struct{ name, source string }{{"shop-orders", ""}, {"order-detail", "snapshot"}, {"order-detail", "live"}, {"listing-links", ""}, {"purchase-order-detail", ""}} {
			if !global && tc.name == "purchase-order-detail" {
				continue
			}
			p := url.Values{"shop_id": {f["shop_id"]}, "biz_order_no": {f["biz_order_no"]}, "from": {f["day"]}, "to": {f["day"]}, "shop_item_id": {f["shop_item_id"]}, "po_id": {f["po"]}, "limit": {"50"}, "source": {tc.source}}
			if tc.name == "listing-links" {
				p.Set("q", f["atom_sku_id"])
			}
			if tc.name == "shop-orders" {
				p.Set("q", f["biz_order_no"])
			}
			w := httptest.NewRecorder()
			s.readOrderChain(w, httptest.NewRequest("GET", "/"+tc.name+"?"+p.Encode(), nil), a, global, tc.name)
			var payload struct {
				Data struct {
					Source        string
					Rows          []row
					Header        row
					Items, Inouts []row
				}
			}
			if e := json.Unmarshal(w.Body.Bytes(), &payload); e != nil || w.Code != 200 {
				t.Fatalf("%s/%s global=%t status=%d: %s", tc.name, tc.source, global, w.Code, w.Body.String())
			}
			data := payload.Data
			if tc.name == "purchase-order-detail" {
				if string(data.Header["po_id"]) != string(fixtures[0]["po"]) || len(data.Items) == 0 || len(data.Inouts) == 0 {
					t.Fatal("PO header or items mismatch")
				}
				for _, records := range [][]row{data.Items, data.Inouts} {
					for _, record := range records {
						if string(record["po_id"]) != string(data.Header["po_id"]) {
							t.Fatal("unrelated PO row")
						}
					}
				}
				t.Logf("PO items=%d receipts=%d", len(data.Items), len(data.Inouts))
				continue
			}
			if len(data.Rows) == 0 || tc.source != "" && data.Source != tc.source {
				t.Fatalf("%s/%s global=%t no matching rows", tc.name, tc.source, global)
			}
			t.Logf("%s/%s global=%t fields=%d", tc.name, data.Source, global, len(data.Rows[0]))
			matched := false
			for _, record := range data.Rows {
				if tc.name == "order-detail" && string(record["latest_po_id"]) == string(fixtures[0]["po"]) {
					matched = true
				}
				if tc.name == "listing-links" && string(record["atom_sku_id"]) == string(fixtures[0]["atom_sku_id"]) && string(record["shop_item_id"]) == string(fixtures[0]["shop_item_id"]) {
					matched = true
				}
				if string(record["shop_id"]) != string(fixtures[0]["shop_id"]) {
					t.Fatal("wrong shop")
				}
				if tc.name != "listing-links" && string(record["biz_order_no"]) != string(fixtures[0]["biz_order_no"]) {
					t.Fatal("wrong order")
				}
				var common, private []string
				switch tc.name {
				case "shop-orders":
					common = strings.Split("order_type,jst_order_count,is_split_group,is_merged_member,real_qty,collected_amount,freight_amount,discount_amount,item_pay_total", ",")
					private = strings.Split("settled_time,last_fund_time,cost_verified_total,cost_reference_total,cost_tier_summary,alipay_receipt_amount,alipay_fee_commission,alipay_fee_service,alipay_fee_marketing,alipay_fee_logistics,alipay_fee_total,alipay_refund_net,alipay_small_pay_amount,alipay_penalty_amount,erp_refund_confirmed,net_margin_rate,is_loss_order,has_penalty,is_overdue_unsettled,has_missing_cost,has_refund_diff,in_transit,ledger_store_id,ledger_mapping_status,order_ledger_period,order_period_state,order_period_computed_at,alipay_enabled,balance_check_ok,latest_closed_period,current_open_period,has_freight_bill,has_ad_detail,has_brushing_bill,has_dropship_bill,ledger_period_revenue,ledger_period_refund,ledger_period_platform_fee,ledger_period_goods_cost,ledger_period_freight,ledger_period_ad_fee,ledger_period_net_profit", ",")
				case "order-detail":
					common = strings.Split("order_type,order_payable_amount,order_collected_amount,order_freight_amount,order_discount_amount,unit_price,line_amount,is_gift", ",")
					private = strings.Split("unit_cost,line_cost_amount,cost_source,cost_tier", ",")
				}
				for _, key := range common {
					if _, ok := record[key]; !ok {
						t.Fatal("missing order field", key)
					}
				}
				for _, key := range private {
					if _, ok := record[key]; ok != global {
						t.Fatal("incorrect visibility", key)
					}
				}
				if !global {
					for _, key := range []string{"net_contribution", "allocated_cost", "gross_profit_30d", "latest_po_id", "latest_io_price"} {
						if _, ok := record[key]; ok {
							t.Fatalf("unexpected %s", key)
						}
					}
				}
			}
			if (tc.name == "listing-links" || global && tc.name == "order-detail") && !matched {
				t.Fatal("missing linked item or purchase order")
			}
			t.Logf("%s/%s global=%t rows=%d", tc.name, data.Source, global, len(data.Rows))
		}
	}
}
