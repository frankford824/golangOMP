package office

import (
	"slices"
	"strings"
)

type orderAllocation struct {
	Number string `json:"online_order_no"`
	Amount *int64 `json:"amount_cents"`
}

// Recording payment is the confirmation. Zero is an explicit decision to assign
// none of the actual payment to that order. A missing amount is never zero.
func (p *payment) confirmAllocations(orders []FinanceOrder) bool {
	if len(p.Allocations) != len(orders) {
		return false
	}
	if len(orders) == 0 {
		return true
	}
	if p.Amount <= 0 || p.Amount > maxFinanceAmount {
		return false
	}
	remaining := p.Amount
	pending := make(map[string]bool, len(orders))
	for _, o := range orders {
		if !o.Matched || o.Number == "" || pending[o.Number] {
			return false
		}
		pending[o.Number] = true
	}
	for _, a := range p.Allocations {
		if !pending[a.Number] || a.Amount == nil || *a.Amount < 0 || *a.Amount > remaining {
			return false
		}
		remaining -= *a.Amount
		delete(pending, a.Number)
	}
	slices.SortFunc(p.Allocations, func(a, b orderAllocation) int { return strings.Compare(a.Number, b.Number) })
	return remaining == 0
}
