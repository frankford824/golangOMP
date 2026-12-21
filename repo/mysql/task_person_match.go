package mysqlrepo

import (
	"context"
	"slices"

	"workflow/domain"
	"workflow/repo"
)

// Names and details about other participants are intentionally omitted.
// Keep only the evidence for the selected role, in stable display order.
func matchReasons(t *domain.TaskListItem, person int64, role string, flags eventRoles) []string {
	var out []string
	seen := map[string]bool{}
	add := func(reason string) {
		if !seen[reason] {
			out = append(out, reason)
			seen[reason] = true
		}
	}
	matches := func(id *int64) bool { return id != nil && *id == person }
	all := role == "related"
	current := matches(t.CurrentHandlerID)
	designer := matches(t.DesignerID)
	active := t.TaskStatus != domain.TaskStatusCompleted && t.TaskStatus != domain.TaskStatusCancelled && t.TaskStatus != domain.TaskStatusArchived
	if (all || role == "creator") && t.CreatorID == person {
		add("creator")
	}
	if all && matches(t.RequesterID) && t.CreatorID != person {
		add("requester")
	}
	if (all || role == "designer") && designer {
		add("designer")
	}
	if role == "handler" {
		add("handler")
	}
	if (all || role == "auditor") && current && t.TaskStatus == domain.TaskStatusPendingAudit {
		add("auditor")
	} else if all && current && (!designer || !active) {
		if active {
			add("handler")
		} else {
			add("past_handler")
		}
	}
	// These filters also match older relational rows without event logs.
	if role == "handover_from" || role == "handover_to" || role == "approved" || role == "returned" {
		add(role)
	}
	if !all {
		switch role {
		case "audit_history":
			flags &= approved | returned | claimed | released | transferred | customReviewed | handoverFrom | takenOver | reviewed
		case "uploaded":
			flags &= uploaded | delivery | sourceFile | reference | defaultStyle | productImage | postClose
		default:
			flags &= historicalRoles[role]
		}
	}
	if flags&customReviewed != 0 {
		add("custom_review")
	}
	if flags&approved != 0 {
		add("approved")
	}
	if flags&returned != 0 {
		add("returned")
	}
	if flags&submitted != 0 {
		add("submitted")
	}
	if flags&postClose != 0 {
		add("post_close")
	}
	if flags&uploaded != 0 {
		if flags&(delivery|sourceFile|reference|defaultStyle|productImage) == 0 {
			add("uploaded")
		}
		if flags&delivery != 0 {
			add("delivery")
		}
		if flags&sourceFile != 0 {
			add("source")
		}
		if flags&reference != 0 {
			add("reference")
		}
		if flags&defaultStyle != 0 {
			add("style")
		}
		if flags&productImage != 0 {
			add("product_image")
		}
	}
	for _, x := range []struct {
		mask eventRoles
		name string
	}{
		{reopened, "reopened"}, {restored, "restored"}, {cancelled, "cancelled"},
		{released, "released"}, {handoverFrom, "handover_from"}, {takenOver, "taken_over"}, {handoverTo, "handover_to"},
		{transferred, "audit_transfer"}, {assignedAudit, "assigned_audit"}, {assigned, "assigned"},
		{retouched, "retouched"}, {planned, "planned"}, {warehouse, "warehouse"}, {procurement, "procurement"},
		{updated, "updated"}, {changedReference, "changed_reference"}, {costUpdated, "cost_updated"}, {deletedAsset, "deleted_asset"},
	} {
		if flags&x.mask != 0 {
			add(x.name)
		}
	}
	if !designer && flags&previousDesigner != 0 {
		add("past_designer")
	}
	if flags&claimed != 0 && flags&(approved|returned) == 0 {
		add("claimed")
	}
	if flags&reviewed != 0 && flags&(approved|returned|claimed|released|transferred|customReviewed|handoverFrom|takenOver) == 0 {
		add("audit_history")
	}
	return out
}

// Older decisions and handovers may exist only in relational records.
// Load these once, for the already-authorized page, not once per card.
func (r *taskRepo) pageHistory(ctx context.Context, ids []int64, person int64, flags map[int64]eventRoles) error {
	clause, args := buildInt64InClause("task_id", ids)
	q := "SELECT task_id, action FROM audit_records WHERE " + clause + " AND auditor_id=? UNION ALL " +
		"SELECT task_id, CASE WHEN from_auditor_id=? THEN 'handover' WHEN status='taken_over' THEN 'takeover' ELSE 'recipient' END FROM audit_handovers WHERE " + clause + " AND (from_auditor_id=? OR to_auditor_id=?)"
	params := append(append([]interface{}{}, args...), person, person)
	params = append(params, args...)
	params = append(params, person, person)
	ctx, cancel := mysqlReadQueryContext(ctx)
	defer cancel()
	rows, err := r.db.db.QueryContext(ctx, q, params...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var action string
		if err := rows.Scan(&id, &action); err != nil {
			return err
		}
		switch action {
		case "recipient":
			flags[id] |= handoverTo
		case "approve":
			flags[id] |= reviewed | approved
		case "reject":
			flags[id] |= reviewed | returned
		case "claim":
			flags[id] |= reviewed | claimed
		case "handover":
			flags[id] |= reviewed | handoverFrom
		case "takeover":
			flags[id] |= reviewed | takenOver
		default:
			flags[id] |= reviewed
		}
	}
	return rows.Err()
}

func (r *taskRepo) addTaskMatchReasons(ctx context.Context, f repo.TaskListFilter, items []*domain.TaskListItem, flags map[int64]eventRoles) error {
	if len(items) == 0 || (f.PersonID == nil && f.CreatorID == nil && f.CurrentHandlerID == nil && f.DesignerID == nil) {
		return nil
	}
	if f.PersonID != nil && (f.PersonRole == "related" || f.PersonRole == "audit_history") {
		if flags == nil {
			flags = make(map[int64]eventRoles)
		}
		ids := make([]int64, len(items))
		for i, t := range items {
			ids[i] = t.ID
		}
		if err := r.pageHistory(ctx, ids, *f.PersonID, flags); err != nil {
			return err
		}
	}
	for _, t := range items {
		add := func(id *int64, role string) {
			if id == nil || *id <= 0 {
				return
			}
			reasons := matchReasons(t, *id, role, flags[t.ID])
			if len(reasons) == 0 {
				return
			}
			for i, m := range t.PersonMatches {
				if m.PersonID != *id {
					continue
				}
				for _, reason := range reasons {
					if !slices.Contains(t.PersonMatches[i].Reasons, reason) {
						t.PersonMatches[i].Reasons = append(t.PersonMatches[i].Reasons, reason)
					}
				}
				return
			}
			t.PersonMatches = append(t.PersonMatches, domain.TaskPersonMatch{PersonID: *id, Reasons: reasons})
		}
		add(f.PersonID, f.PersonRole)
		add(f.CreatorID, "creator")
		add(f.DesignerID, "designer")
		add(f.CurrentHandlerID, "auditor")
	}
	return nil
}
