package office

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/xuri/excelize/v2"
	"workflow/internal/oa/platform"
)

func TestFinanceCategoryDefaultsAndFinal(t *testing.T) {
	tp := template{DefaultL1: "仓储费用", DefaultL2: "仓储耗材"}
	a := application{Amount: 10000}
	if e := a.normalizeWithTemplate(tp); e != "" || a.L2 != "仓储耗材" {
		t.Fatal(e, a)
	}
	mixed := application{Items: []expenseLine{{Amount: 4000, OccurredOn: "2020-01-01"}, {Category: "样品运费", Amount: 6000, OccurredOn: "2020-01-01"}}}
	if e := mixed.normalizeWithTemplate(tp); e != "" || mixed.Items[1].L1 != "运费" || mixed.Items[0].L1 != "仓储费用" {
		t.Fatal(e, mixed)
	}
	approved := int64(8000)
	doc := document{application: mixed, State: "approved", ApprovedAmount: &approved}
	book := categoryBook{totals: map[financeCategory]*categoryTotal{}}
	if e := book.add(doc); e != nil || book.pending != 8000 || book.paid != 0 || book.posted[pendingReduction].Amount != -2000 || book.posted[financeCategory{"运费", "样品运费"}].Amount != 6000 {
		t.Fatal(e, book)
	}
	key := doc.application.replayKey()
	var entry history
	cat := financeCategory{"管理费用", "快递费"}
	doc.reclassify(cat, &entry)
	if entry.CategoryChange == nil || len(entry.CategoryChange.Before) != 2 || entry.CategoryChange.After != cat {
		t.Fatal(entry)
	}
	if projected := doc.visible(platform.Actor{}, false); projected.L2 != cat.L2 || doc.submissionReplayKey() != key {
		t.Fatal("final category damaged submission snapshot")
	}
	doc.State = "paid"
	doc.Payment = &payment{Amount: approved}
	book = categoryBook{totals: map[financeCategory]*categoryTotal{}}
	if e := book.add(doc); e != nil || book.paid != 8000 || book.pending != 0 || len(book.posted) != 1 || book.posted[cat].Count != 1 || book.posted[cat].Amount != 8000 {
		t.Fatal(e, book)
	}
}
func TestClassificationDecisionReplayAndScope(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := office{db: db}
	d := document{ID: "fixture", State: "waiting", Version: 2, StepVersion: 2, Applicant: 9, Route: []int64{8}, PendingApprovers: []int64{8}, ApprovalSteps: []approvalStep{{Mode: "AND", Approvers: []int64{8}}}, application: application{Amount: 100, financeCategory: financeCategory{"运费", "样品运费"}}}
	actor := platform.Actor{ID: 8}
	action := func(doc document, op, raw string, expect int, write bool) document {
		mock.ExpectBegin()
		if op == "decision" {
			mock.ExpectQuery("SELECT version FROM oa_office_org_managers").WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(1))
		}
		mock.ExpectQuery("SELECT payload FROM oa_office_documents").WillReturnRows(sqlmock.NewRows([]string{"p"}).AddRow(jsonData(doc)))
		if write {
			if op == "payment" {
				mock.ExpectQuery("SELECT owner_id,document_id FROM oa_office_files").WillReturnRows(sqlmock.NewRows([]string{"owner", "doc"}).AddRow(actor.ID, doc.ID))
			}
			mock.ExpectExec("DELETE FROM oa_office_document_coding").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("INSERT INTO oa_office_document_coding").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("UPDATE oa_office_documents SET").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("INSERT INTO oa_office_document_events").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec("INSERT INTO oa_office_notifications").WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectCommit()
		} else {
			mock.ExpectRollback()
		}
		w := httptest.NewRecorder()
		req := platform.WithActor(httptest.NewRequest("POST", "/", strings.NewReader(raw)), actor)
		req.SetPathValue("id", doc.ID)
		req.SetPathValue("operation", op)
		app.mutateDocument(w, req)
		if w.Code != expect {
			t.Fatalf("%s: %d want %d: %s", op, w.Code, expect, w.Body.String())
		}
		var out struct{ Data document }
		if expect == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
				t.Fatal(err)
			}
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
		return out.Data
	}
	approve := `{"decision":"approve","version":2,"current":0,"l2_category":"仓储耗材"}`
	action(d, "decision", `{"decision":"return","version":2,"current":0,"l2_category":"仓储耗材"}`, 400, false)
	action(d, "decision", `{"decision":"approve","version":1,"current":0,"l2_category":"仓储耗材"}`, 409, false)
	action(d, "decision", `{"decision":"approve","version":2,"current":0,"l1_category":"采购成本","l2_category":"仓储耗材"}`, 400, false)
	result := action(d, "decision", approve, 200, true)
	if result.L1 != "仓储费用" || result.State != "approved" || result.History[0].CategoryChange == nil {
		t.Fatal(result)
	}
	// Server-only replay map is suppressed in HTTP responses.
	i, c := 2, 0
	key := d.decisionKey(financeDecision{financeCategory: financeCategory{"仓储费用", "仓储耗材"}, Decision: "approve", Version: &i, Current: &c}, actor.ID)
	result.DecisionRequests = map[string]bool{key: true}
	action(result, "decision", approve, 200, false)
	pay := `{"amount_cents":100,"date":"2026-01-01","bank_reference":"ref","receipt":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","l2_category":"房租"}`
	actor = platform.Actor{ID: 7, SuperAdmin: true}
	action(result, "payment", pay, 403, false)
	actor.Actions = map[string]bool{"finance.pay": true}
	paid := action(result, "payment", pay, 200, true)
	if paid.L2 != "房租" || paid.History[len(paid.History)-1].CategoryChange.Before[0].L2 != "仓储耗材" {
		t.Fatal(paid)
	}
	action(paid, "payment", pay, 200, false)
}
func TestCategoryReportHTTPAndWorkbook(t *testing.T) {
	db, mock, e := sqlmock.New()
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	app := office{db: db, source: db}
	a := int64(8000)
	d := document{ID: "fixture", State: "approved", ApprovedAmount: &a, application: application{Amount: 10000, Items: []expenseLine{{Category: "快递费", Amount: 6000}, {Category: "仓储耗材", Amount: 4000}}}}
	for _, exp := range []bool{false, true} {
		path := "summary"
		if exp {
			path = "export"
		}
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/oa-api/finance/reports/"+path+"?from=2026-12-01&to=2026-12-08", nil)
		app.categoryReport(w, platform.WithActor(r, platform.Actor{ID: 227, Actions: map[string]bool{"finance.templates": true}}))
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
		mock.ExpectQuery("SELECT EXISTS").WithArgs(int64(17)).WillReturnRows(sqlmock.NewRows([]string{"global"}).AddRow(0))
		w = httptest.NewRecorder()
		app.categoryReport(w, platform.WithActor(r, platform.Actor{ID: 17, SuperAdmin: true}))
		if w.Code != 403 {
			t.Fatal(w.Code)
		}
		mock.ExpectQuery("SELECT EXISTS").WithArgs(int64(1)).WillReturnRows(sqlmock.NewRows([]string{"global"}).AddRow(1))
		mock.ExpectQuery("WITH extracted").WillReturnRows(sqlmock.NewRows([]string{"p"}).AddRow(jsonData(d)))
		w = httptest.NewRecorder()
		app.categoryReport(w, platform.WithActor(r, platform.Actor{ID: 1, SuperAdmin: true}))
		if w.Code != 200 {
			t.Fatal(w.Code)
		}
		if exp {
			x, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer x.Close()
			rows, err := x.GetRows("明细")
			if err != nil || len(rows) != 4 || rows[3][9] != "核减待归类" || rows[3][16] != "-20" {
				t.Fatal(rows, err)
			}
		} else {
			var body struct {
				Data struct {
					Total   int64            `json:"total_amount_cents"`
					Pending int64            `json:"pending_amount_cents"`
					Paid    int64            `json:"paid_amount_cents"`
					N       int              `json:"document_count"`
					Groups  []postedCategory `json:"by_category"`
				}
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || body.Data.Total != 8000 || body.Data.Paid != 0 || body.Data.Pending != 8000 || body.Data.N != 1 || len(body.Data.Groups) != 3 {
				t.Fatalf("%+v %v", body, err)
			}
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Read-only production probe. No credentials or report data are printed.
func TestFormalV12Report(t *testing.T) {
	if os.Getenv("OA_V12_READ_PROBE") != "1" {
		t.Skip("formal OA read probe")
	}
	db, e := sql.Open("mysql", os.Getenv("OA_EXTENSION_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	src, e := sql.Open("mysql", os.Getenv("OA_SOURCE_DSN"))
	if e != nil {
		t.Fatal(e)
	}
	defer src.Close()
	id, e := strconv.ParseInt(os.Getenv("OA_V12_ADMIN_ID"), 10, 64)
	if e != nil || id <= 0 {
		t.Fatal("expected verified system administrator ID")
	}
	app := office{db: db, source: src}
	for _, path := range []string{"summary", "export"} {
		req := platform.WithActor(httptest.NewRequest(http.MethodGet, "/oa-api/finance/reports/"+path+"?from=2026-01-01&to=2026-12-08", nil), platform.Actor{ID: id, SuperAdmin: true})
		w := httptest.NewRecorder()
		app.categoryReport(w, req)
		if w.Code != 200 {
			t.Fatalf("%s %d", path, w.Code)
		}
		if path == "summary" {
			var resp struct{ Data map[string]json.RawMessage }
			if json.Unmarshal(w.Body.Bytes(), &resp) != nil {
				t.Fatal("invalid summary")
			}
			for _, key := range strings.Fields("total_amount_cents paid_amount_cents pending_amount_cents document_count by_category") {
				if resp.Data[key] == nil {
					t.Fatal(key)
				}
			}
		} else {
			book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			book.Close()
		}
	}
}
func TestTemplateDefaultsPutAndGet(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := office{db: db}
	mux := http.NewServeMux()
	app.mountFinance(mux)
	actor := platform.Actor{ID: 1, SuperAdmin: true}
	route := func(method, url, payload string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, platform.WithActor(httptest.NewRequest(method, url, strings.NewReader(payload)), actor))
		return w
	}
	prior := template{ID: "test", Name: "报销", Type: "报销", Evidence: "凭证", Channels: []string{"bank"}, Nodes: []string{"manager"}, Version: 1, DefaultL1: "运费", DefaultL2: "样品运费"}
	for _, tc := range []struct {
		fields string
		want   financeCategory
	}{
		{`,"default_l2_category":"仓储耗材"`, financeCategory{"仓储费用", "仓储耗材"}},
		{"", financeCategory{"运费", "样品运费"}},
		{`,"default_l1_category":"","default_l2_category":""`, financeCategory{}},
	} {
		input := `{"name":"报销","type":"报销","channels":["bank"],"evidence":"凭证","nodes":["manager"],"version":1,"publish":true` + tc.fields + "}"
		next := prior
		next.DefaultL1, next.DefaultL2 = tc.want.L1, tc.want.L2
		next.Version = 2
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT version FROM oa_office_org_managers").WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow(1))
		mock.ExpectExec("INSERT INTO oa_office_templates").WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectQuery("SELECT version,COALESCE").WillReturnRows(sqlmock.NewRows([]string{"v", "p"}).AddRow(1, jsonData(prior)))
		mock.ExpectExec("INSERT INTO oa_office_template_versions").WithArgs("test", 2, int64(1), jsonData(next)).WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec("UPDATE oa_office_templates SET version").WithArgs(2, jsonData(next), "test").WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectCommit()
		if w := route("PUT", "/oa-api/finance/templates/test", input); w.Code != 200 {
			t.Fatalf("PUT %d %s", w.Code, w.Body.String())
		}
		mock.ExpectQuery("SELECT published FROM oa_office_templates").WillReturnRows(sqlmock.NewRows([]string{"payload"}).AddRow(jsonData(next)))
		w := route("GET", "/oa-api/finance/templates", "")
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"default_l2_category":"`+tc.want.L2+`"`) {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	if w := route("PUT", "/oa-api/finance/templates/test", `{"default_l1_category":"采购成本","default_l2_category":"仓储耗材"}`); w.Code != 400 {
		t.Fatal(w.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
