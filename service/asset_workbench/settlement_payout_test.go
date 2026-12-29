package assetworkbench

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"workflow/domain"
	"workflow/repo"
)

type payoutBatchRepo struct {
	settlementBatchRepo
	profiles map[int64]*domain.AssetWorkbenchProfile
	readErr  error
}

func (r *payoutBatchRepo) GetProfileByUserID(_ context.Context, id int64) (*domain.AssetWorkbenchProfile, error) {
	if r.readErr != nil {
		return nil, r.readErr
	}
	p, ok := r.profiles[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return p, nil
}

type payoutNames struct{ repo.UserRepo }

func (payoutNames) GetByID(_ context.Context, id int64) (*domain.User, error) {
	if id == 7 {
		return &domain.User{DisplayName: "外包同事"}, nil
	}
	return nil, sql.ErrNoRows
}

func TestPayoutIssuesWarnOnGenerationAndRecheckBeforeConfirm(t *testing.T) {
	ctx := context.Background()
	actor := domain.RequestActor{ID: 1, Roles: []domain.Role{domain.RoleAssetSettlement}}
	number, card, blank := "J83", "private-document", " "
	r := &payoutBatchRepo{profiles: map[int64]*domain.AssetWorkbenchProfile{
		7:  {UserID: 7, RealName: " ", IDCard: &card, AlipayAccount: " "},
		9:  {UserID: 9, RealName: "同事甲", PersonnelNo: &number, IDCard: &blank, AlipayAccount: "private-account"},
		11: {UserID: 11, RealName: "资料完整", IDCard: &card, AlipayAccount: "private-account"},
	}}
	for i, id := range []int64{11, 9, 7, 9} {
		r.items = append(r.items, &domain.AssetWorkbenchSubmissionItem{
			ID: int64(i + 10), PayeeUserID: id, DifficultyClass: "A", PageCount: 1, GrossAmount: 10,
			WorkerTypeSnapshot: "fulltime", JobGradeSnapshot: "P1", BusinessMonth: "2026-06",
		})
	}
	r.supplements = []*domain.AssetWorkbenchSettlementSupplement{
		{ID: 21, PayeeUserID: 7, BusinessMonth: "2026-06", PageCount: 1, GrossAmount: 5},
		{ID: 22, PayeeUserID: 8, BusinessMonth: "2026-06", PageCount: 1, GrossAmount: 5},
	}
	s := NewService(Config{}, WithRepository(r, assetWorkbenchTestTxRunner{}), WithUserRepository(payoutNames{}))
	if _, err := s.GenerateSettlementBatch(ctx, domain.RequestActor{}, "2026-06"); err == nil || err.Code != domain.ErrCodePermissionDenied {
		t.Fatal("unauthorized generation")
	}
	batch, err := s.GenerateSettlementBatch(ctx, actor, "2026-06")
	if err != nil {
		t.Fatal(err)
	}
	want := []SettlementPayoutIssue{
		{PayeeUserID: 7, PayeeName: "外包同事", PersonnelNo: "7", MissingFields: []string{"real_name", "alipay_account"}},
		{PayeeUserID: 8, PersonnelNo: "8", MissingFields: []string{"real_name", "id_card", "alipay_account"}},
		{PayeeUserID: 9, PayeeName: "同事甲", PersonnelNo: "J83", MissingFields: []string{"id_card"}},
	}
	if !reflect.DeepEqual(batch.IncompletePayees, want) || batch.ID != 8801 || batch.Status != "generated" {
		t.Fatalf("generated batch: %+v", batch)
	}
	raw, _ := json.Marshal(batch)
	if !strings.Contains(string(raw), `"batch_no":`) || !strings.Contains(string(raw), `"incomplete_payees":`) || strings.Contains(string(raw), "private-") {
		t.Fatal("unexpected batch envelope or exposed payout details")
	}
	if denied := s.ConfirmSettlementBatch(ctx, domain.RequestActor{}, batch.ID); denied == nil || denied.Code != domain.ErrCodePermissionDenied || denied.Details != nil {
		t.Fatal("unauthorized caller received payout information")
	}
	for _, remaining := range [][]SettlementPayoutIssue{want, want[1:]} {
		blocked := s.ConfirmSettlementBatch(ctx, actor, batch.ID)
		if blocked == nil || blocked.Code != domain.ErrCodeInvalidStateTransition {
			t.Fatalf("expected confirmation to be blocked, got %v", blocked)
		}
		details := blocked.Details.(map[string]interface{})
		raw, _ := json.Marshal(blocked)
		if !reflect.DeepEqual(details["incomplete_payees"], remaining) || details["batch_id"] != batch.ID ||
			details["payee_user_id"] != remaining[0].PayeeUserID || strings.Contains(string(raw), "private-") {
			t.Fatalf("unexpected blocked batch details: %s", raw)
		}
		if r.frozenBatchID != 0 || r.confirmedBatchID != 0 || len(r.events) != 1 {
			t.Fatal("blocked confirmation must have no side effects")
		}
		r.profiles[7] = r.profiles[11]
	}
	r.profiles[8] = r.profiles[11]
	r.profiles[9].IDCard = &card
	if err := s.ConfirmSettlementBatch(ctx, actor, batch.ID); err != nil || r.frozenBatchID != batch.ID || r.confirmedBatchID != batch.ID {
		t.Fatalf("corrected profiles did not allow original batch to confirm: %v", err)
	}
}

func TestPayoutProfileReadFailureIsNotAMissingField(t *testing.T) {
	r := &payoutBatchRepo{readErr: errors.New("unavailable")}
	s := NewService(Config{}, WithRepository(r, assetWorkbenchTestTxRunner{}))
	err := s.ConfirmSettlementBatch(context.Background(), domain.RequestActor{Roles: []domain.Role{domain.RoleAssetSettlement}}, 8801)
	if err == nil || err.Code != domain.ErrCodeInternalError || r.frozenBatchID != 0 || r.confirmedBatchID != 0 {
		t.Fatalf("unexpected read failure: %v", err)
	}
}
