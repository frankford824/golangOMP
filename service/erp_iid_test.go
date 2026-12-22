package service

import (
	"context"
	"testing"

	"workflow/domain"
)

func TestERPIIDPaginationMatchesNormalizedFilter(t *testing.T) {
	svc := &erpBridgeService{productRepo: &erpBridgeProductRepoStub{}}
	for _, tc := range []struct{ size, want int }{{0, 50}, {100, 100}, {101, 101}, {160, 160}, {200, 200}, {201, 200}} {
		result, err := svc.ListIIDs(context.Background(), domain.ERPIIDListFilter{Page: 2, PageSize: tc.size})
		if err != nil {
			t.Fatal(err)
		}
		if result.Pagination.PageSize != tc.want || result.NormalizedFilters.PageSize != tc.want || result.Pagination.Page != 2 {
			t.Fatalf("requested %d: got %+v", tc.size, result)
		}
	}
}
