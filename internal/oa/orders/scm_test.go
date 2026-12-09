package orders

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
	"workflow/internal/oa/platform"
)

func TestSCMScopedRead(t *testing.T) {
	ch := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sql, _ := io.ReadAll(r.Body)
		if strings.HasPrefix(string(sql), personScope) {
			io.WriteString(w, `{"data":[{"shop_id":"s1","person_id":"p1"}]}`)
			return
		}
		if !strings.Contains(string(sql), "primary_person_id={person:String}") || strings.Contains(string(sql), "gross_profit") || strings.Contains(string(sql), "open_po_ids") || r.URL.Query().Get("param_all") != "0" || r.URL.Query().Get("param_shops") != "['s1']" || r.URL.Query().Get("param_person") != "p1" {
			t.Error("unexpected scoped query or projection")
		}
		io.WriteString(w, `{"data":[{"atom_sku_id":"A"},{"atom_sku_id":"B"}]}`)
	}))
	defer ch.Close()
	employee := 1
	actor := platform.Actor{ID: 7, EmployeeNo: &employee, Roles: []string{"operations"}}
	s := server{ch: useEndpoint(t, ch)}
	for _, tc := range []struct {
		name, path string
		status     int
	}{{"shop-skus", "?limit=1&filter_people=0", 200}, {"shop-skus", "?shop_id=s2", 403}, {"overview", "", 403}, {"purchase-orders", "?sku=A", 403}, {"freshness", "?limit=0", 400}} {
		w := httptest.NewRecorder()
		s.readSCM(w, httptest.NewRequest("GET", "/oa-api/scm/"+tc.name+tc.path, nil), actor, false, tc.name, scmReports[tc.name])
		if w.Code != tc.status {
			t.Fatalf("%s: got %d want %d", tc.name, w.Code, tc.status)
		}
		if tc.status == 200 && !strings.Contains(w.Body.String(), `"has_more":true`) {
			t.Fatal(w.Body.String())
		}
	}
}

func TestSCMFormalReads(t *testing.T) {
	if os.Getenv("OA_SCM_READ_PROBE") != "1" {
		t.Skip("requires authorized ClickHouse connection")
	}
	s := server{ch: newClient()}
	samples, err := s.ch.rows(context.Background(), "SELECT sku_id FROM jst.v_scm_open_po_line LIMIT 1", nil)
	if err != nil || len(samples) == 0 {
		t.Fatalf("SKU fixture: %v", err)
	}
	var sku string
	if err := json.Unmarshal(samples[0]["sku_id"], &sku); err != nil {
		t.Fatal(err)
	}
	day := time.Now().In(beijing)
	fixtures := map[string]string{}
	for name, query := range map[string]string{
		"bom":            "SELECT component_sku_id AS sku FROM jst.v_scm_manufacture_bom WHERE parent_enabled!=0 LIMIT 1",
		"exploded-lines": "SELECT atom_sku_id AS sku FROM jst.v_order_line_bom_exploded WHERE order_time>=toDateTime({start:String},'Asia/Shanghai') AND order_time<toDateTime({end:String},'Asia/Shanghai') AND atom_sku_id!='' LIMIT 1",
	} {
		params := url.Values{"param_start": {day.AddDate(0, 0, -1).Format(time.DateOnly) + " 00:00:00"}, "param_end": {day.AddDate(0, 0, 1).Format(time.DateOnly) + " 00:00:00"}}
		rows, err := s.ch.rows(context.Background(), query, params)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) > 0 {
			var value string
			if err = json.Unmarshal(rows[0]["sku"], &value); err != nil {
				t.Fatal(err)
			}
			fixtures[name] = value
		}
	}
	linked, err := s.ch.rows(context.Background(), `SELECT toString(po_id) AS po, toString(io_id) AS io, sku_id AS sku,
 toString(toDate(assumeNotNull(po_date),'Asia/Shanghai')) AS day FROM jst.v_scm_purchase_inout_item
 WHERE po_id>0 AND io_id>0 AND sku_id!='' AND po_date IS NOT NULL AND io_date IS NOT NULL
 AND po_id IN (SELECT po_id FROM jst.v_scm_purchase_order) AND po_id IN (SELECT po_id FROM jst.v_scm_purchase_order_item)
 AND (io_id,assumeNotNull(po_id)) IN (SELECT io_id,assumeNotNull(po_id) FROM jst.v_scm_purchase_inout WHERE po_id>0)
 ORDER BY io_date DESC LIMIT 1`, nil)
	if err != nil || len(linked) != 1 {
		t.Fatalf("linked PO fixture: %v", err)
	}
	var po, ioID, purchaseSKU, poDay string
	for key, dst := range map[string]*string{"po": &po, "io": &ioID, "sku": &purchaseSKU, "day": &poDay} {
		if err = json.Unmarshal(linked[0][key], dst); err != nil {
			t.Fatal(err)
		}
	}
	finance, err := s.ch.rows(context.Background(), `SELECT shop_id,biz_order_no FROM jst.v_alipay_flows
 WHERE trans_dt>=today()-7 AND biz_order_no!='' AND shop_id IN (SELECT shop_id FROM jst.v_shop_fund_snapshot WHERE latest_closed_period!='')
 AND (shop_id,biz_order_no) IN (SELECT shop_id,biz_order_no FROM jst.v_order_timeline WHERE event_time>=today()-7)
 ORDER BY trans_dt DESC LIMIT 1`, nil)
	if err != nil || len(finance) != 1 {
		t.Fatalf("finance fixture: %v", err)
	}
	var shop, biz string
	if err = json.Unmarshal(finance[0]["shop_id"], &shop); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(finance[0]["biz_order_no"], &biz); err != nil {
		t.Fatal(err)
	}
	for name, report := range scmReports {
		t.Run(name, func(t *testing.T) {
			v := url.Values{"limit": {"1"}, "sku": {sku}, "from": {day.AddDate(0, 0, -1).Format(time.DateOnly)}, "to": {day.Format(time.DateOnly)}}
			if value := fixtures[name]; value != "" {
				v.Set("sku", value)
			}
			switch name {
			case "purchase-order-list", "purchase-order-items", "purchase-inouts":
				v.Set("po_id", po)
				v.Set("from", poDay)
				v.Set("to", poDay)
			case "order-timeline", "alipay-flows", "shop-fund-snapshot":
				v.Set("shop_id", shop)
				v.Set("biz_order_no", biz)
			case "purchase-inout-items":
				v.Set("io_id", ioID)
				v.Set("sku", purchaseSKU)
			}
			w := httptest.NewRecorder()
			s.readSCM(w, httptest.NewRequest("GET", "/oa-api/scm/"+name+"?"+v.Encode(), nil), platform.Actor{ID: 1, SuperAdmin: true}, true, name, report)
			if w.Code != 200 {
				t.Fatalf("response: %d %s", w.Code, w.Body.String())
			}
			var payload struct{ Data struct{ Rows []row } }
			if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil || payload.Data.Rows == nil {
				t.Fatalf("invalid response: %v", err)
			}
			if name == "purchase-order-list" || name == "purchase-order-items" || name == "purchase-inouts" || name == "purchase-inout-items" {
				if len(payload.Data.Rows) != 1 || string(payload.Data.Rows[0]["po_id"]) != strconv.Quote(po) {
					t.Fatal("purchase chain did not return selected PO")
				}
			}
			if name == "order-timeline" || name == "alipay-flows" || name == "shop-fund-snapshot" {
				if len(payload.Data.Rows) != 1 || string(payload.Data.Rows[0]["shop_id"]) != strconv.Quote(shop) {
					t.Fatal("wrong finance shop")
				}
				if name != "shop-fund-snapshot" && string(payload.Data.Rows[0]["biz_order_no"]) != strconv.Quote(biz) {
					t.Fatal("wrong finance order")
				}
				if name == "shop-fund-snapshot" {
					var period string
					if err := json.Unmarshal(payload.Data.Rows[0]["latest_closed_period"], &period); err != nil {
						t.Fatal(err)
					}
					month, err := time.Parse("2006-01", period)
					if err != nil {
						t.Fatal(err)
					}
					source := server{ch: s.ch, cache: map[string]cached{}, active: map[string]*flight{}}
					r := httptest.NewRequest("GET", "/oa-api/orders/ledger?"+url.Values{"shop_id": {shop}, "from": {month.Format(time.DateOnly)}, "to": {month.AddDate(0, 1, -1).Format(time.DateOnly)}}.Encode(), nil)
					res := httptest.NewRecorder()
					source.read(res, platform.WithActor(r, platform.Actor{ID: 1, SuperAdmin: true}), "ledger")
					var ledger struct{ Data result }
					if res.Code != 200 || json.Unmarshal(res.Body.Bytes(), &ledger) != nil || len(ledger.Data.Rows) == 0 || string(ledger.Data.Rows[0]["period"]) != strconv.Quote(period) {
						t.Fatalf("ledger regression: status %d", res.Code)
					}
					t.Logf("existing ledger %s rows=%d", period, len(ledger.Data.Rows))
				}
			}
			t.Logf("warehouse query OK, rows=%d", len(payload.Data.Rows))
		})
	}
}

func TestSCMPurchaseReadGuards(t *testing.T) {
	for _, name := range []string{"purchase-order-list", "purchase-order-items", "purchase-inouts", "purchase-inout-items"} {
		s := server{}
		report := scmReports[name]
		for _, tc := range []struct {
			global bool
			query  string
			want   int
		}{{false, "?po_id=1&sku=x", 403}, {true, "", 400}, {true, "?po_id=-1&io_id=-1", 400}} {
			w := httptest.NewRecorder()
			s.readSCM(w, httptest.NewRequest("GET", "/oa-api/scm/"+name+tc.query, nil), platform.Actor{ID: 42, Actions: map[string]bool{"orders.view": true}}, tc.global, name, report)
			if w.Code != tc.want {
				t.Errorf("%s: got %d want %d", name, w.Code, tc.want)
			}
		}
	}
}

func TestSCMFinanceGuards(t *testing.T) {
	s := server{}
	for _, name := range []string{"order-timeline", "alipay-flows", "shop-fund-snapshot"} {
		for _, tc := range []struct {
			global bool
			query  string
			want   int
		}{{false, "?shop_id=s&biz_order_no=x", 403}, {true, "?biz_order_no=x", 400}} {
			w := httptest.NewRecorder()
			s.readSCM(w, httptest.NewRequest("GET", "/"+name+tc.query, nil), platform.Actor{ID: 7, Roles: []string{"operations"}}, tc.global, name, scmReports[name])
			if w.Code != tc.want {
				t.Fatal(name, w.Code)
			}
		}
		if name != "shop-fund-snapshot" {
			if _, _, ok := scmParams(name, scmReports[name], url.Values{"shop_id": {"s"}}); ok {
				t.Fatal("missing order filter", name)
			}
		}
	}
}
