package orders

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"testing"

	"workflow/internal/oa/platform"
)

func TestFormalFinanceOrderLookup(t *testing.T) {
	if os.Getenv("OA_FINANCE_PROBE") != "1" {
		t.Skip("requires authorized OA read")
	}
	ctx := context.Background()
	source, e := sql.Open("mysql", os.Getenv("OA_SOURCE_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer source.Close()
	db, e := sql.Open("mysql", os.Getenv("OA_EXTENSION_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var actor platform.Actor
	e = source.QueryRowContext(ctx, "SELECT a.user_id FROM auth_user_role_assignments a JOIN auth_roles r ON r.id=a.role_id JOIN users u ON a.user_id=u.id WHERE a.scope_mode='global' AND r.code='super_admin' AND r.archived_at IS NULL AND u.status='active' LIMIT 1").Scan(&actor.ID)
	if e != nil {
		t.Fatal(e)
	}
	actor.SuperAdmin = true
	rows, e := newClient().rows(ctx, "SELECT online_order_no,shop_id FROM jst.v_orders WHERE online_order_no!='' AND shop_id!='' LIMIT 1", nil)
	if e != nil || len(rows) != 1 {
		t.Fatalf("real fixture: %v", e)
	}
	var n, shop string
	if json.Unmarshal(rows[0]["online_order_no"], &n) != nil || json.Unmarshal(rows[0]["shop_id"], &shop) != nil {
		t.Fatal("invalid source identifiers")
	}
	result, e := NewFinanceLookup(db, source)(ctx, actor, []string{n, "OA-NONEXISTENT-FINANCE-PROBE"}, shop)
	if e != nil || !result[n].Matched || result[n].ShopID != shop || result["OA-NONEXISTENT-FINANCE-PROBE"].Matched {
		t.Fatalf("exact lookup %v matched=%t ambiguous=%t", e, result[n].Matched, result[n].Ambiguous)
	}
}
