package office

import (
	"github.com/DATA-DOG/go-sqlmock"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"workflow/internal/oa/platform"
)

func TestConfirmedPaymentAllocations(t *testing.T) {
	cent := func(n int64) *int64 { return &n }
	orders := []FinanceOrder{{Number: "A", Matched: true}, {Number: "B", Matched: true}}
	cases := []struct {
		name  string
		rows  []orderAllocation
		valid bool
	}{
		{"reduced 100 to 80", []orderAllocation{{"B", cent(15)}, {"A", cent(65)}}, true},
		{"explicit zero", []orderAllocation{{"A", cent(80)}, {"B", cent(0)}}, true},
		{"missing order", []orderAllocation{{"A", cent(80)}}, false},
		{"original unreduced total", []orderAllocation{{"A", cent(80)}, {"B", cent(20)}}, false},
		{"duplicate", []orderAllocation{{"A", cent(70)}, {"A", cent(10)}}, false},
		{"wrong order", []orderAllocation{{"A", cent(80)}, {"C", cent(0)}}, false},
		{"negative", []orderAllocation{{"A", cent(81)}, {"B", cent(-1)}}, false},
		{"missing amount", []orderAllocation{{"A", cent(80)}, {"B", nil}}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := payment{Amount: 80, Allocations: tc.rows}
			if p.confirmAllocations(orders) != tc.valid {
				t.Fatal("unexpected confirmation")
			}
			if tc.valid && p.Allocations[0].Number != "A" {
				t.Fatal("unstable payment replay")
			}
		})
	}
}

func TestPaidAllocationReplayDoesNotPostAgain(t *testing.T) {
	first, second := int64(65), int64(15)
	posted := payment{Amount: 80, Date: "2026-12-01", Receipt: "r", BankReference: "ref", Allocations: []orderAllocation{{"A", &first}, {"B", &second}}}
	doc := document{ID: "paid-fixture", State: "paid", Applicant: 2, Payment: &posted, application: application{Amount: 100, Orders: []FinanceOrder{{Number: "A", Matched: true}, {Number: "B", Matched: true}}}}
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	app := office{db: db}
	mux := http.NewServeMux()
	app.mountFinance(mux)
	for _, tc := range []struct {
		a, b int64
		want int
	}{{65, 15, 200}, {60, 20, 409}, {65, 35, 400}} {
		retry := posted
		retry.Allocations = []orderAllocation{{"B", &tc.b}, {"A", &tc.a}}
		mock.ExpectBegin()
		mock.ExpectQuery("SELECT payload FROM oa_office_documents").WithArgs(doc.ID).WillReturnRows(sqlmock.NewRows([]string{"payload"}).AddRow(jsonData(doc)))
		mock.ExpectRollback()
		req := httptest.NewRequest("POST", "/oa-api/finance/documents/"+doc.ID+"/payment", strings.NewReader(jsonData(retry)))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, platform.WithActor(req, platform.Actor{ID: 3, Actions: map[string]bool{"finance.pay": true}}))
		if w.Code != tc.want {
			t.Fatalf("replay status %d expected %d", w.Code, tc.want)
		}
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
