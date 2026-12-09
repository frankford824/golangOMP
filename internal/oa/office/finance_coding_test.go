package office

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"workflow/internal/oa/platform"
)

func TestFinanceCodingContracts(t *testing.T) {
	seen := map[string]bool{}
	for _, g := range financeCategories {
		for _, l := range g.L2 {
			if seen[l] {
				t.Fatal("duplicate category")
			}
			seen[l] = true
		}
	}
	if len(seen) != 35 || len(financeCategories) != 6 {
		t.Fatal("dictionary size")
	}
	for _, tc := range []struct {
		l1, l2, legacy string
		ok             bool
	}{
		{"", "仓储耗材", "", true}, {"采购成本", "仓储耗材", "", false}, {"", "", "仓储费用 / 仓储耗材", true}, {"", "", " / 仓储耗材", false}, {"", "", "采购成本 / 仓储耗材", false}, {"", "", "旧模板科目", true}, {"", "仓储耗材", "样品运费", false}, {"", "", "仓储费用 / 仓储耗材 /", false},
	} {
		c := financeCategory{tc.l1, tc.l2}
		if c.normalize(tc.legacy) != tc.ok {
			t.Fatalf("category %+v", tc)
		}
	}
	a := application{Amount: 100, Extra: map[string]string{"一级科目": "仓储费用", "二级科目": "仓储耗材", "关联订单明细": "untrusted"}, Orders: []FinanceOrder{{Number: "test", Matched: true, ShopID: "untrusted"}}}
	if issue := a.normalizeExpenseLines(); issue != "" || a.L1 != "仓储费用" || a.Orders[0].Matched || a.Extra["关联订单明细"] != "" {
		t.Fatalf("normalize: %s", issue)
	}
	key := a.replayKey()
	app := office{orderLookup: func(context.Context, platform.Actor, []string, string) (map[string]FinanceOrder, error) {
		return map[string]FinanceOrder{"test": {Number: "test", ShopID: "verified", Matched: true}}, nil
	}}
	if !app.verifyLinks(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), &a, template{OrderLinkMode: "required"}) || a.Orders[0].ShopID != "verified" || a.replayKey() != key {
		t.Fatal("server verification / replay")
	}
	a.Orders = nil
	if app.verifyLinks(httptest.NewRecorder(), httptest.NewRequest("POST", "/", nil), &a, template{OrderLinkMode: "required"}) {
		t.Fatal("empty required reference")
	}
	b := categoryBook{totals: map[financeCategory]*categoryTotal{}}
	err := b.add(document{application: application{Amount: 100, Items: []expenseLine{{Category: "仓储费用 / 仓储耗材", Amount: 25}, {Category: "仓储耗材", Amount: 35}, {Category: "样品运费", Amount: 40}}}})
	g := b.totals[financeCategory{"仓储费用", "仓储耗材"}]
	if err != nil || b.amount != 100 || g == nil || g.Amount != 60 || g.Documents != 1 || g.Lines != 2 {
		t.Fatal("cross-category totals")
	}
	if capitalRMB(100010005) != "壹佰万零壹佰元零伍分" {
		t.Fatal(capitalRMB(100010005))
	}
}

func TestFinanceFormalCoding(t *testing.T) {
	if os.Getenv("OA_FINANCE_PROBE") != "1" {
		t.Skip("requires formal OA connection")
	}
	db, err := sql.Open("mysql", os.Getenv("OA_EXTENSION_DSN"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	if err = CheckSchema(ctx, db); err != nil {
		t.Fatal(err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	d := document{ID: identifier(), State: "waiting", Applicant: 123, application: application{Amount: 135, Items: []expenseLine{{financeCategory: financeCategory{"仓储费用", "仓储耗材"}, Amount: 35}, {financeCategory: financeCategory{"运费", "样品运费"}, Amount: 100}}, Orders: []FinanceOrder{{Number: "probe-" + identifier(), ShopID: "fixture", Purpose: "general", Matched: true}}}}
	_, err = tx.Exec("INSERT INTO oa_office_documents(id,applicant,request_id,state,payload) VALUES(?,?,?,?,?)", d.ID, d.Applicant, d.ID, d.State, jsonData(d))
	if err != nil {
		t.Fatal(err)
	}
	if err = saveFinanceCoding(ctx, tx, d); err != nil {
		t.Fatal(err)
	}
	if err = saveFinanceCoding(ctx, tx, d); err != nil {
		t.Fatal(err)
	}
	var lines, sum int
	if err = tx.QueryRow("SELECT COUNT(*),SUM(amount_cents) FROM oa_office_document_coding WHERE document_id=?", d.ID).Scan(&lines, &sum); err != nil || lines != 2 || sum != 135 {
		t.Fatalf("coding: %v/%d/%d", err, lines, sum)
	}
	if err = addDuplicateRisks(ctx, tx, platform.Actor{ID: 124}, "", d.Orders); err != nil || !d.Orders[0].Duplicate || len(d.Orders[0].Documents) != 0 {
		t.Fatalf("redacted duplicate %v", err)
	}
	if err = addDuplicateRisks(ctx, tx, platform.Actor{ID: d.Applicant}, "", d.Orders); err != nil || len(d.Orders[0].Documents) != 1 {
		t.Fatalf("visible duplicate %v", err)
	}
	raw, err := scanDocument(tx.QueryRow("SELECT "+documentWithRisk("d")+" FROM oa_office_documents d WHERE id=?", d.ID))
	if err != nil || raw.ID != d.ID || raw.DuplicateOrderRisk {
		t.Fatalf("list payload: %v", err)
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT COUNT(*) FROM oa_office_documents WHERE id=?", d.ID).Scan(&lines); err != nil || lines != 0 {
		t.Fatal("rollback")
	}
	app := office{db: db}
	for _, path := range []string{"counts", "summary", "export"} {
		req := platform.WithActor(httptest.NewRequest("GET", "/oa-api/finance/reports/"+path+"?from=2026-01-01&to=2026-12-08", nil), platform.Actor{ID: 123, Actions: map[string]bool{"finance.report": true}})
		w := httptest.NewRecorder()
		if path == "counts" {
			app.financeCounts(w, req)
		} else {
			app.categoryReport(w, req)
		}
		if w.Code != 200 {
			t.Fatalf("%s status %d", path, w.Code)
		}
		if path == "export" && !strings.HasPrefix(w.Body.String(), "PK") {
			t.Fatal("invalid workbook")
		}
		if path != "export" && !json.Valid(w.Body.Bytes()) {
			t.Fatal("invalid json")
		}
	}
}
