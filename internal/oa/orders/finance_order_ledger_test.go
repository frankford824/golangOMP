package orders

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"
	"workflow/internal/oa/platform"
)

func TestFormalPaidOrderLedger(t *testing.T) {
	if os.Getenv("OA_FINANCE_PROBE") != "1" {
		t.Skip("requires formal OA")
	}
	ctx := context.Background()
	db, e := sql.Open("mysql", os.Getenv("OA_EXTENSION_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	source, e := sql.Open("mysql", os.Getenv("OA_SOURCE_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer source.Close()
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	key := make([]byte, 16)
	if _, e = rand.Read(key); e != nil {
		t.Fatal(e)
	}
	id := hex.EncodeToString(key)
	const shop = "allocation-test"
	for _, n := range []string{"a", "b"} {
		if _, e = tx.Exec("INSERT INTO oa_office_document_orders(document_id,online_order_no,order_id,shop_id,platform,link_purpose,is_brush) VALUES(?,?,?,?,'fixture','general',0)", id, id+n, n, shop); e != nil {
			t.Fatal(e)
		}
	}
	payload := map[string]any{"payment": map[string]any{"amount_cents": 80, "order_allocations": []map[string]any{{"online_order_no": id + "a", "amount_cents": 65}, {"online_order_no": id + "b", "amount_cents": 15}}}}
	raw, _ := json.Marshal(payload)
	if _, e = tx.Exec("INSERT INTO oa_office_documents(id,request_id,applicant,state,payload) VALUES(?,?,1,'approved',?)", id, id, raw); e != nil {
		t.Fatal(e)
	}
	a, e := paidCosts(ctx, tx, shop, id+"a")
	if e != nil || a.Amount != 0 || a.Documents != 0 {
		t.Fatalf("approved %v %+v", e, a)
	}
	if _, e = tx.Exec("UPDATE oa_office_documents SET state='paid' WHERE id=?", id); e != nil {
		t.Fatal(e)
	}
	for i, n := range []string{"a", "b"} {
		a, e = paidCosts(ctx, tx, shop, id+n)
		if e != nil || a.Amount != []int64{65, 15}[i] || a.Documents != 1 || a.Pending != 0 {
			t.Fatalf("paid %v %+v", e, a)
		}
	}
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	a, e = paidCosts(ctx, db, shop, id+"a")
	if e != nil || a.Documents != 0 {
		t.Fatal("fixture persisted")
	}
	ch := newClient()
	rows, e := ch.rows(ctx, "SELECT shop_id,biz_order_no FROM jst.v_shop_order_scm_panorama WHERE biz_order_no!='' AND net_contribution IS NOT NULL LIMIT 1", nil)
	if e != nil || len(rows) != 1 {
		t.Fatalf("source fixture %v", e)
	}
	var num, store string
	_ = json.Unmarshal(rows[0]["shop_id"], &store)
	_ = json.Unmarshal(rows[0]["biz_order_no"], &num)
	var actor platform.Actor
	e = source.QueryRow("SELECT a.user_id FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id JOIN users u ON u.id=a.user_id WHERE scope_mode='global' AND r.code='super_admin' AND r.archived_at IS NULL AND u.status='active' LIMIT 1").Scan(&actor.ID)
	if e != nil {
		t.Fatal(e)
	}
	actor.SuperAdmin = true
	s := server{db: db, source: source, ch: ch}
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/oa-api/orders/ledger", nil)
	q := req.URL.Query()
	q.Set("shop_id", store)
	q.Set("online_order_no", num)
	req.URL.RawQuery = q.Encode()
	s.read(w, platform.WithActor(req, actor), "ledger")
	var out struct {
		Data struct {
			Base  *int64         `json:"base_net_contribution_cents"`
			Net   *int64         `json:"net_after_oa_paid_cents"`
			Costs paidOrderCosts `json:"paid_costs"`
		}
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Data.Base == nil || out.Data.Net == nil || *out.Data.Base-out.Data.Costs.Amount != *out.Data.Net {
		t.Fatalf("single order profit status %d", w.Code)
	}
}
