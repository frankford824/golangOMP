package assetworkbench

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"workflow/domain"
	"workflow/repo"
)

type performanceRepo struct {
	settlementReportRepo
	facts                 []repo.AssetWorkbenchPerformanceFact
	from, until           time.Time
	firstMonth, lastMonth string
	err                   error
}

func (r *performanceRepo) ReadPerformanceFacts(_ context.Context, from, until time.Time, firstMonth, lastMonth string) ([]repo.AssetWorkbenchPerformanceFact, error) {
	r.from, r.until = from, until
	r.firstMonth, r.lastMonth = firstMonth, lastMonth
	return r.facts, r.err
}

func TestPerformanceDashboardCalendarsWeightsAndGrossPay(t *testing.T) {
	r := &performanceRepo{}
	r.difficulties = []*domain.AssetWorkbenchDifficultyClass{
		{Code: "A", DifficultyCoefficient: 2.25, Enabled: true},
		{Code: "D", DifficultyCoefficient: 2.25, Enabled: true},
		{Code: "B", DifficultyCoefficient: .8, Enabled: true},
	}
	r.facts = []repo.AssetWorkbenchPerformanceFact{
		{PayeeID: 8, BusinessMonth: "2026-02", WorkTime: time.Date(2026, 1, 31, 16, 1, 0, 0, time.UTC), DifficultyClass: "D", PageCount: 5, AmountUnits: 123400},
		{PayeeID: 8, BusinessMonth: "2026-02", WorkDate: "2026-02-01", DifficultyClass: "B", PageCount: 2, AmountUnits: 30000},
		{PayeeID: 8, BusinessMonth: "2026-02", WorkDate: "2026-02-28", DifficultyClass: "A+小夜灯", PageCount: 3, AmountUnits: 100000},
		{PayeeID: 8, BusinessMonth: "2026-02", ErrorCount: 4},
		{PayeeID: 8, BusinessMonth: "2026-01", WorkDate: "2026-01-31", DifficultyClass: "A", PageCount: 1},
		{PayeeID: 8, BusinessMonth: "2026-03", WorkDate: "2026-02-01", DifficultyClass: "B", PageCount: 4},
	}
	s := NewService(Config{}, WithRepository(r, assetWorkbenchTestTxRunner{}))
	s.nowFn = func() time.Time { return time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC) }
	manager := domain.RequestActor{Roles: []domain.Role{domain.RoleAssetSettlement}}
	data, err := s.PerformanceDashboard(context.Background(), manager, "2026-02-01", "2026-02-03")
	if err != nil || len(data.Daily) != 2 || len(data.Monthly) != 2 || !data.CanViewPay {
		t.Fatalf("data=%+v error=%v", data, err)
	}
	if r.from.Format(time.DateOnly) != "2026-01-31" || r.until.Format(time.DateOnly) != "2026-02-04" ||
		r.firstMonth != "2026-01" || r.lastMonth != "2026-02" {
		t.Fatalf("unexpected query bounds %+v", r)
	}
	day, month := data.Daily[0], data.Monthly[0]
	if day.Period != "2026-02-01" || day.PageCount != 11 || day.WorkIndex != 3.85 || day.GrossAmount != nil ||
		month.WorkIndex != 6.55 || month.AdvancedIndex != 5.75 || month.ItemCount != 3 || month.PageCount != 10 ||
		month.ErrorCount != 4 || month.GrossAmount == nil || *month.GrossAmount != 25.34 || month.CategoryAmount["D"] != 12.34 {
		t.Fatalf("unexpected day=%+v month=%+v", day, month)
	}
	manager.EffectiveAccess = &domain.EffectiveAccess{Permissions: []domain.PermissionCode{domain.PermissionAssetManage}}
	limited, err := s.PerformanceDashboard(context.Background(), manager, "2026-02-01", "2026-02-03")
	raw, _ := json.Marshal(limited)
	if err != nil || limited.CanViewPay || strings.Contains(string(raw), "amount") {
		t.Fatalf("manager received salary amounts: %s, %v", raw, err)
	}
}

func TestPerformanceDashboardRejectsInvalidInputAndReadFailure(t *testing.T) {
	r := &performanceRepo{err: errors.New("database unavailable")}
	s := NewService(Config{}, WithRepository(r, assetWorkbenchTestTxRunner{}))
	s.nowFn = func() time.Time { return time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC) }
	for _, test := range []struct {
		role           domain.Role
		from, to, code string
	}{
		{domain.RoleAssetSubmitter, "2026-10-01", "2026-10-02", domain.ErrCodePermissionDenied},
		{domain.RoleAssetManager, "", "2026-10-02", domain.ErrCodeInvalidRequest},
		{domain.RoleAssetManager, "2026-10-31", "2026-10-02", domain.ErrCodeInvalidRequest},
		{domain.RoleAssetManager, "2026-10-01", "2026-11-02", domain.ErrCodeInvalidRequest},
		{domain.RoleAssetSettlement, "2026-08-31", "2026-10-31", domain.ErrCodeInternalError},
	} {
		_, err := s.PerformanceDashboard(context.Background(), domain.RequestActor{Roles: []domain.Role{test.role}}, test.from, test.to)
		if err == nil || err.Code != test.code {
			t.Fatalf("case %+v returned %v", test, err)
		}
	}
	if r.firstMonth != "2026-07" {
		t.Fatalf("comparison month for August 31 = %s", r.firstMonth)
	}
}
