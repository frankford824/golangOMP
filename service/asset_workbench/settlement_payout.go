package assetworkbench

import (
	"context"
	"strings"

	"workflow/domain"
)

// Generation can succeed before the payout details are complete. These
// warnings are transient and must not be stored in the batch or audit event.
type GeneratedSettlementBatch struct {
	*domain.AssetWorkbenchSettlementBatch
	IncompletePayees []SettlementPayoutIssue `json:"incomplete_payees,omitempty"`
}

type SettlementPayoutIssue struct {
	PayeeUserID   int64    `json:"payee_user_id"`
	PersonnelNo   string   `json:"personnel_no"`
	PayeeName     string   `json:"payee_name,omitempty"`
	MissingFields []string `json:"missing_fields"`
}

// Only the three payout fields block confirmation. Never return the document
// number, payment account, or the profile itself in a validation response.
func payoutIssue(id int64, profile *domain.AssetWorkbenchProfile) *SettlementPayoutIssue {
	if profile == nil {
		profile = &domain.AssetWorkbenchProfile{}
	}
	var missing []string
	name := strings.TrimSpace(profile.RealName)
	if name == "" {
		missing = append(missing, "real_name")
	}
	if profile.IDCard == nil || strings.TrimSpace(*profile.IDCard) == "" {
		missing = append(missing, "id_card")
	}
	if strings.TrimSpace(profile.AlipayAccount) == "" {
		missing = append(missing, "alipay_account")
	}
	if len(missing) == 0 {
		return nil
	}
	return &SettlementPayoutIssue{
		PayeeUserID: id, PersonnelNo: payrollPersonnelNo(id, profile), PayeeName: name, MissingFields: missing,
	}
}

func (s *Service) fillPayoutIssueNames(ctx context.Context, issues []SettlementPayoutIssue) {
	if s.userRepo == nil {
		return
	}
	for i := range issues {
		if issues[i].PayeeName != "" {
			continue
		}
		// A display name is a label only. It cannot substitute for a legal name.
		if user, err := s.userRepo.GetByID(ctx, issues[i].PayeeUserID); err == nil && user != nil {
			issues[i].PayeeName = strings.TrimSpace(user.DisplayName)
		}
	}
}
