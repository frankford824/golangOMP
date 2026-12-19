package service

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"workflow/domain"
	"workflow/repo"
)

type erpCostReadRepoStub struct {
	inventoryWatermark time.Time
	feedPages          func(repo.ERPCostFeedPageQuery) []domain.ERPCostSKU
	batchItems         []domain.ERPCostSKU
	batchWatermark     time.Time
	changeWatermark    int64
	changePages        func(repo.ERPCostChangePageQuery) []domain.ERPCostChange
}

func (s *erpCostReadRepoStub) InventoryWatermark(context.Context) (time.Time, error) {
	return s.inventoryWatermark, nil
}

func (s *erpCostReadRepoStub) ListInventoryCosts(_ context.Context, query repo.ERPCostFeedPageQuery) ([]domain.ERPCostSKU, error) {
	if s.feedPages == nil {
		return []domain.ERPCostSKU{}, nil
	}
	return s.feedPages(query), nil
}

func (s *erpCostReadRepoStub) BatchInventoryCosts(context.Context, []string) ([]domain.ERPCostSKU, time.Time, error) {
	return append([]domain.ERPCostSKU(nil), s.batchItems...), s.batchWatermark, nil
}

func (s *erpCostReadRepoStub) CostChangeWatermark(context.Context) (int64, error) {
	return s.changeWatermark, nil
}

func (s *erpCostReadRepoStub) ListCostChanges(_ context.Context, query repo.ERPCostChangePageQuery) ([]domain.ERPCostChange, error) {
	if s.changePages == nil {
		return []domain.ERPCostChange{}, nil
	}
	return s.changePages(query), nil
}

type historyCostProviderStub struct{ periods []domain.JSTHistoryCostPeriod }

func (s historyCostProviderStub) QueryHistoryCosts(_ context.Context, query domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error) {
	wanted := make(map[string]struct{}, len(query.SKUIDs))
	for _, skuID := range query.SKUIDs {
		wanted[skuID] = struct{}{}
	}
	periods := make([]domain.JSTHistoryCostPeriod, 0)
	for _, period := range s.periods {
		if _, ok := wanted[period.SKUID]; ok {
			periods = append(periods, period)
		}
	}
	return &domain.JSTHistoryCostResponse{Periods: periods}, nil
}

func TestERPCostFeedKeepsWatermarkAcrossSignedCursorPages(t *testing.T) {
	watermark := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	t1 := watermark.Add(-2 * time.Hour)
	t2 := watermark.Add(-time.Hour)
	cost1, cost2, cost3 := "5.3", "6.2500", "7"
	page := 0
	repoStub := &erpCostReadRepoStub{
		inventoryWatermark: watermark,
		feedPages: func(query repo.ERPCostFeedPageQuery) []domain.ERPCostSKU {
			if !query.Watermark.Equal(watermark) {
				t.Fatalf("watermark = %s, want %s", query.Watermark, watermark)
			}
			page++
			if page == 1 {
				if query.LastSKUID != "" {
					t.Fatalf("first page last sku = %q", query.LastSKUID)
				}
				return []domain.ERPCostSKU{
					{SKUID: "SKU-1", CostPrice: &cost1, ModifiedAt: t1},
					{SKUID: "SKU-2", CostPrice: &cost2, ModifiedAt: t2},
					{SKUID: "SKU-3", CostPrice: &cost3, ModifiedAt: watermark},
				}
			}
			if query.LastSKUID != "SKU-2" || !query.LastModifiedAt.Equal(t2) {
				t.Fatalf("cursor position = %s/%s", query.LastModifiedAt, query.LastSKUID)
			}
			return []domain.ERPCostSKU{{SKUID: "SKU-3", CostPrice: &cost3, ModifiedAt: watermark}}
		},
	}
	svc := NewERPCostAPIService(repoStub, nil, "cost-secret")
	first, appErr := svc.Feed(context.Background(), "2026-08-26T00:00:00Z", "", 2)
	if appErr != nil {
		t.Fatalf("first Feed() appErr = %+v", appErr)
	}
	if len(first.Data) != 2 || first.NextCursor == "" || *first.Data[0].CostPrice != "5.3000" {
		t.Fatalf("first result = %+v", first)
	}
	second, appErr := svc.Feed(context.Background(), "2026-08-26T00:00:00Z", first.NextCursor, 2)
	if appErr != nil {
		t.Fatalf("second Feed() appErr = %+v", appErr)
	}
	if len(second.Data) != 1 || second.Data[0].SKUID != "SKU-3" || second.NextCursor != "" {
		t.Fatalf("second result = %+v", second)
	}
	if first.SnapshotVersion != second.SnapshotVersion {
		t.Fatalf("snapshot changed across pages: %s != %s", first.SnapshotVersion, second.SnapshotVersion)
	}
}

func TestERPCostBatchQueryPreservesInputOrderAndMissingIDs(t *testing.T) {
	watermark := time.Date(2026, 8, 27, 12, 0, 0, 0, time.UTC)
	costA, costB := "1.2", "2.3456"
	svc := NewERPCostAPIService(&erpCostReadRepoStub{
		batchWatermark: watermark,
		batchItems: []domain.ERPCostSKU{
			{SKUID: "SKU-A", CostPrice: &costA, ModifiedAt: watermark},
			{SKUID: "sku-b", CostPrice: &costB, ModifiedAt: watermark},
		},
	}, nil, "cost-secret")
	result, appErr := svc.BatchQuery(context.Background(), []string{"SKU-B", "MISSING", "SKU-A", "SKU-B"})
	if appErr != nil {
		t.Fatalf("BatchQuery() appErr = %+v", appErr)
	}
	if len(result.Data) != 2 || result.Data[0].SKUID != "sku-b" || result.Data[1].SKUID != "SKU-A" {
		t.Fatalf("data order = %+v", result.Data)
	}
	if len(result.MissingSKUIDs) != 1 || result.MissingSKUIDs[0] != "MISSING" {
		t.Fatalf("missing = %+v", result.MissingSKUIDs)
	}
	if *result.Data[1].CostPrice != "1.2000" {
		t.Fatalf("cost precision = %q", *result.Data[1].CostPrice)
	}
}

func TestERPCostHistorySelectsEffectivePeriodPerWarehouse(t *testing.T) {
	costOld, costNew, costOther := "4.5", "5.3619", "6"
	svc := NewERPCostAPIService(&erpCostReadRepoStub{}, historyCostProviderStub{periods: []domain.JSTHistoryCostPeriod{
		{WMSCoID: "1", SKUID: "COMBO-1", CostPrice: &costOld, BeginDate: "2026-01-01", EndDate: "2026-05-31"},
		{WMSCoID: "1", SKUID: "COMBO-1", CostPrice: &costNew, BeginDate: "2026-06-01"},
		{WMSCoID: "2", SKUID: "COMBO-1", CostPrice: &costOther, BeginDate: "2026-01-01"},
	}}, "cost-secret")
	result, appErr := svc.History(context.Background(), []string{"COMBO-1", "MISSING"}, "2026-08-27", nil)
	if appErr != nil {
		t.Fatalf("History() appErr = %+v", appErr)
	}
	if len(result.Data) != 2 || *result.Data[0].CostPrice != "5.3619" || *result.Data[1].CostPrice != "6.0000" {
		t.Fatalf("history data = %+v", result.Data)
	}
	if len(result.MissingSKUIDs) != 1 || result.MissingSKUIDs[0] != "MISSING" {
		t.Fatalf("missing = %+v", result.MissingSKUIDs)
	}
}

func TestERPCostChangesKeepsIDWatermarkAndFourDecimals(t *testing.T) {
	changedAt := time.Date(2026, 8, 27, 13, 0, 0, 0, time.UTC)
	oldCost, newCost := "5", "5.3619"
	page := 0
	svc := NewERPCostAPIService(&erpCostReadRepoStub{
		changeWatermark: 12,
		changePages: func(query repo.ERPCostChangePageQuery) []domain.ERPCostChange {
			if query.WatermarkID != 12 {
				t.Fatalf("watermark id = %d", query.WatermarkID)
			}
			page++
			if page == 1 {
				return []domain.ERPCostChange{
					{ID: 10, SKUID: "SKU-1", OldCostPrice: &oldCost, NewCostPrice: &newCost, ChangedAt: changedAt},
					{ID: 11, SKUID: "SKU-2", OldCostPrice: &oldCost, NewCostPrice: &newCost, ChangedAt: changedAt},
				}
			}
			if query.LastID != 10 {
				t.Fatalf("last id = %d, want 10", query.LastID)
			}
			return []domain.ERPCostChange{{ID: 11, SKUID: "SKU-2", OldCostPrice: &oldCost, NewCostPrice: &newCost, ChangedAt: changedAt}}
		},
	}, nil, "cost-secret")
	first, appErr := svc.Changes(context.Background(), "2026-08-27T00:00:00Z", "", 1)
	if appErr != nil {
		t.Fatalf("first Changes() appErr = %+v", appErr)
	}
	if len(first.Data) != 1 || first.NextCursor == "" || *first.Data[0].OldCostPrice != "5.0000" {
		t.Fatalf("first result = %+v", first)
	}
	second, appErr := svc.Changes(context.Background(), "2026-08-27T00:00:00Z", first.NextCursor, 1)
	if appErr != nil {
		t.Fatalf("second Changes() appErr = %+v", appErr)
	}
	if len(second.Data) != 1 || second.Data[0].ID != 11 || second.SnapshotVersion != first.SnapshotVersion {
		t.Fatalf("second result = %+v", second)
	}
}

func TestERPCostHistoryOpeningMarkerPreservesSourceBoundary(t *testing.T) {
	opening, later := "14.24", "17.3500"
	svc := NewERPCostAPIService(&erpCostReadRepoStub{}, historyCostProviderStub{periods: []domain.JSTHistoryCostPeriod{
		{WMSCoID: "10562500", SKUID: "PACK", CostPrice: &opening, BeginDate: "开始", EndDate: "2026-08-16"},
		{WMSCoID: "10562500", SKUID: "PACK", CostPrice: &later, BeginDate: "2026-08-17", EndDate: "2026-10-19"},
	}}, "cost-secret")
	for _, day := range []string{"2026-08-01", "2026-08-16"} {
		result, appErr := svc.History(context.Background(), []string{"PACK"}, day, []int64{10562500})
		if appErr != nil || len(result.Data) != 1 || len(result.MissingSKUIDs) != 0 {
			t.Fatalf("opening day %s: result=%+v error=%+v", day, result, appErr)
		}
		if result.Data[0].BeginDate != "开始" || *result.Data[0].CostPrice != "14.2400" {
			t.Fatalf("opening boundary/price lost: %+v", result.Data[0])
		}
	}
	result, appErr := svc.History(context.Background(), []string{"PACK"}, "2026-08-17", nil)
	if appErr != nil || len(result.Data) != 1 || *result.Data[0].CostPrice != "17.3500" {
		t.Fatalf("dated interval must supersede opening: %+v error=%+v", result, appErr)
	}
	result, appErr = svc.History(context.Background(), []string{"PACK"}, "2026-10-20", nil)
	if appErr != nil || len(result.Data) != 0 || len(result.MissingSKUIDs) != 1 {
		t.Fatalf("expired history must stay missing: %+v error=%+v", result, appErr)
	}
}

func TestERPCostHistoryUnknownBoundaryDoesNotBecomeOpening(t *testing.T) {
	day := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	for _, period := range []domain.JSTHistoryCostPeriod{
		{SKUID: "PACK", BeginDate: "未知", EndDate: "2026-08-31"},
		{SKUID: "PACK", BeginDate: "开始", EndDate: "未知"},
		{SKUID: "PACK", BeginDate: "2026-08-10", EndDate: "2026-08-31"},
	} {
		if historyPeriodContains(period, day) {
			t.Fatalf("invalid/noncovering boundary accepted: %+v", period)
		}
	}
}

type historyFallbackTrapProvider struct{}

func (historyFallbackTrapProvider) QueryHistoryCosts(_ context.Context, q domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error) {
	if q.IsUseItemSKUCostPrice || len(q.WMSCoIDs) > 0 {
		current := "999.0000"
		return &domain.JSTHistoryCostResponse{Periods: []domain.JSTHistoryCostPeriod{{SKUID: q.SKUIDs[0], WMSCoID: "10562500", CostPrice: &current, BeginDate: "开始"}}}, nil
	}
	return &domain.JSTHistoryCostResponse{Periods: []domain.JSTHistoryCostPeriod{}}, nil
}
func TestERPCostHistoryNeverSynthesizesCurrentCatalogPrice(t *testing.T) {
	svc := NewERPCostAPIService(&erpCostReadRepoStub{}, historyFallbackTrapProvider{}, "cost-secret")
	for _, companies := range [][]int64{nil, {10562500}} {
		result, err := svc.History(context.Background(), []string{"NO-HISTORY"}, "2026-08-01", companies)
		if err != nil || len(result.Data) != 0 || len(result.MissingSKUIDs) != 1 {
			t.Fatalf("current-price fallback leaked into history: result=%+v err=%+v", result, err)
		}
	}
}

func TestERPCostHistoryFiltersCompanyAfterReadingActualHistory(t *testing.T) {
	a, b := "14.24", "99.99"
	svc := NewERPCostAPIService(&erpCostReadRepoStub{}, historyCostProviderStub{periods: []domain.JSTHistoryCostPeriod{
		{WMSCoID: "10562500", SKUID: "PACK", CostPrice: &a, BeginDate: "开始", EndDate: "2026-08-31"},
		{WMSCoID: "200", SKUID: "PACK", CostPrice: &b, BeginDate: "开始", EndDate: "2026-08-31"},
	}}, "secret")
	for _, tc := range []struct {
		companies []int64
		count     int
	}{{[]int64{10562500}, 1}, {[]int64{200}, 1}, {[]int64{300}, 0}, {nil, 2}} {
		r, err := svc.History(context.Background(), []string{"PACK"}, "2026-08-02", tc.companies)
		if err != nil || len(r.Data) != tc.count {
			t.Fatalf("scope=%v result=%+v error=%+v", tc.companies, r, err)
		}
		for _, item := range r.Data {
			if len(tc.companies) > 0 && item.WMSCoID != strconv.FormatInt(tc.companies[0], 10) {
				t.Fatal("cross-company price")
			}
		}
	}
}

type historyQueryFunc func(domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error)

func (f historyQueryFunc) QueryHistoryCosts(_ context.Context, q domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error) {
	return f(q)
}

func TestERPCostHistoryIsolatesDeletedAndRechecksAfterExpiry(t *testing.T) {
	deleted := true
	var batches []string
	price := "17.50"
	provider := historyQueryFunc(func(q domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error) {
		if q.GetWay != "all" || q.IsUseItemSKUCostPrice || len(q.WMSCoIDs) != 0 {
			t.Fatalf("unsafe query: %+v", q)
		}
		batches = append(batches, strings.Join(q.SKUIDs, ","))
		response := &domain.JSTHistoryCostResponse{}
		for _, id := range q.SKUIDs {
			if id == "B" && deleted {
				return nil, &erpBridgeOpenWebError{Code: 10015, Message: "该商品已经被删除，请刷新后重试！"}
			}
			if id != "NO-HISTORY" {
				response.Periods = append(response.Periods, domain.JSTHistoryCostPeriod{
					SKUID: id, WMSCoID: "101", BeginDate: "2026-01-01", CostPrice: &price,
				})
			}
		}
		return response, nil
	})
	svc := NewERPCostAPIService(nil, provider, "secret").(*erpCostAPIService)
	ids := []string{"A", "B", "C", "NO-HISTORY"}
	r, err := svc.History(context.Background(), ids, "2026-10-01", []int64{101})
	if err != nil || len(r.Data) != 2 || r.Data[0].SKUID != "A" || r.Data[1].SKUID != "C" ||
		*r.Data[0].CostPrice != "17.5000" || strings.Join(r.MissingSKUIDs, ",") != "B,NO-HISTORY" {
		t.Fatalf("mixed batch: %+v, %v", r, err)
	}
	if got := strings.Join(batches, "|"); got != "A,B,C,NO-HISTORY|A,B|A|B|C,NO-HISTORY" {
		t.Fatalf("unexpected isolation queries %s", got)
	}
	batches = nil
	r, err = svc.History(context.Background(), []string{"B"}, "2026-10-02", nil)
	if err != nil || len(r.Data) != 0 || strings.Join(r.MissingSKUIDs, ",") != "B" || len(batches) != 0 {
		t.Fatalf("repeat: %+v, %v, queries %v", r, err, batches)
	}
	r, err = svc.History(context.Background(), ids, "2026-10-03", []int64{102})
	if err != nil || len(r.Data) != 0 || len(r.MissingSKUIDs) != 4 || strings.Join(batches, "|") != "A,C,NO-HISTORY" {
		t.Fatalf("warehouse scope: %+v, %v, queries %v", r, err, batches)
	}
	deleted = false
	svc.deletedUntil["B"] = time.Now().Add(-time.Second)
	r, err = svc.History(context.Background(), []string{"B"}, "2026-10-03", nil)
	if err != nil || len(r.Data) != 1 || len(r.MissingSKUIDs) != 0 {
		t.Fatalf("restored: %+v, %v", r, err)
	}
}

func TestERPCostHistoryDoesNotHideOtherFailures(t *testing.T) {
	for _, failure := range []*erpBridgeOpenWebError{
		{Code: 10015, Message: "字段 ShortName 必须是最大长度为 40 的字符串。"},
		{Code: 200, Message: "调用频次超过限制!", Retryable: true},
		{Code: 1234, Message: "该商品已经被删除，请刷新后重试！"},
	} {
		calls := 0
		svc := NewERPCostAPIService(nil, historyQueryFunc(func(q domain.JSTHistoryCostQuery) (*domain.JSTHistoryCostResponse, error) {
			calls++
			if len(q.SKUIDs) > 1 {
				return nil, &erpBridgeOpenWebError{Code: 10015, Message: "该商品已经被删除，请刷新后重试！"}
			}
			if q.SKUIDs[0] == "A" {
				return &domain.JSTHistoryCostResponse{}, nil
			}
			return nil, failure
		}), "secret")
		for _, ids := range [][]string{{"A", "B"}, {"B"}} {
			r, err := svc.History(context.Background(), ids, "2026-10-03", nil)
			if r != nil || err == nil || err.Code != "erp_upstream_failure" || err.Details.(map[string]interface{})["retryable"] != failure.Retryable {
				t.Fatalf("failure %+v: %+v, %+v", failure, r, err)
			}
		}
		if calls != 4 {
			t.Fatalf("unexpected retries or cached failure: %d", calls)
		}
	}
}
