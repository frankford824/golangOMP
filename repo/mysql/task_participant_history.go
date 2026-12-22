package mysqlrepo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"workflow/repo"
)

// Only historical event membership is cached. Current handlers, assignments,
// handovers, access rules and task state always come from the live list query.
type eventRoles uint64

const (
	recorded eventRoles = 1 << iota
	reviewed
	approved
	returned
	released
	customReviewed
	submitted
	uploaded
	postClose
	reopened
	assigned
	updated
	warehouse
	procurement
	cancelled
	restored
	previousDesigner
	claimed
	transferred
	delivery
	sourceFile
	reference
	defaultStyle
	productImage
	changedReference
	retouched
	planned
	deletedAsset
	handoverFrom
	handoverTo
	takenOver
	assignedAudit
	costUpdated
)

type taskEventMembers map[int64]eventRoles
type participantVersion struct{ sequence, moduleEvent, moduleCount, lastBinding, lastReference, referenceCount int64 }
type participantHistory struct {
	mu      sync.Mutex
	version map[int64]participantVersion
	tasks   map[int64]taskEventMembers
}

func (m taskEventMembers) add(id int64, roles eventRoles) {
	if id > 0 {
		m[id] |= roles | recorded
	}
}

// The actor who assigned a task is not the designer. A manager who changes
// review ownership is not the reviewer. Use the recorded participants.
func (m taskEventMembers) apply(event string, operator, previous, next int64, kind string, afterClose bool) {
	switch event {
	case "task.created", "task.assigned", "task.reassigned", "task.batch_assigned":
		m.add(previous, previousDesigner)
		m.add(next, previousDesigner)
		if event != "task.created" && operator != next {
			m.add(operator, assigned)
		}
	case "task.audit.transferred", "task.audit.reassigned":
		m.add(previous, reviewed|transferred)
		m.add(next, reviewed|transferred)
		if operator != previous && operator != next {
			m.add(operator, assignedAudit)
		}
	case "task.audit.released":
		m.add(previous, reviewed|released)
	case "task.audit.claimed":
		m.add(operator, reviewed|claimed)
	case "task.audit.handed_over":
		m.add(operator, reviewed|handoverFrom)
	case "task.audit.taken_over":
		m.add(operator, reviewed|takenOver)
	case "task.audit.approved":
		m.add(operator, reviewed|approved)
	case "task.audit.rejected", "task.audit.returned_to_design":
		m.add(operator, reviewed|returned)
	case "task.customization.reviewed":
		flags := reviewed | customReviewed
		switch kind {
		case "approved":
			flags |= approved
		case "return_to_designer":
			flags |= returned
		}
		m.add(operator, flags)
	case "task.closed":
		switch kind {
		case "design_audit":
			m.add(operator, reviewed|approved)
		case "retouch":
			m.add(operator, retouched)
		case "sku_planning":
			m.add(operator, planned)
		}
	case "task.design.submitted", "task.design_submitted":
		m.add(operator, submitted)
	case "task.asset.version.created", "task.asset.upload_session.completed", "task.audit.supplement_uploaded":
		flags := uploaded
		switch kind {
		case "preview", "design_thumb":
			return
		case "delivery":
			flags |= delivery
		case "source":
			flags |= sourceFile
		case "reference":
			flags |= reference
		case "default_style":
			flags |= defaultStyle
		case "erp_product_image":
			flags |= productImage
		}
		if afterClose {
			flags |= postClose
		}
		m.add(operator, flags)
	case "task.reference.replaced":
		m.add(operator, changedReference)
	case "task.reopened":
		m.add(operator, reopened)
	case "task.cancelled":
		m.add(operator, cancelled)
	case "task.restored":
		m.add(operator, restored)
	case "task.business_info.updated", "task.sku_item.updated", "task.cost_specification_updated":
		m.add(operator, updated)
	case "task.cost.updated", "cost_maintenance":
		m.add(operator, costUpdated)
	case "task.warehouse.received", "task.warehouse.completed", "task.warehouse.prepared", "task.warehouse.rejected":
		m.add(operator, warehouse)
	case "task.procurement.advanced", "task.procurement.updated":
		m.add(operator, procurement)
	}
}

// Module-only actions exist on older tasks and on cancellations. Never
// infer a user's role from a module simply entering or leaving a state.
func (m taskEventMembers) module(key, event string, actor, prev, next int64, src string) {
	switch event {
	case "task_cancelled", "forcibly_closed":
		m.add(actor, cancelled)
	case "asset_deleted_by_admin":
		m.add(actor, deletedAsset)
	case "submitted":
		if key == "customization" || key == "design" {
			m.add(actor, submitted)
		}
	case "claimed", "reassigned", "reassign", "pool_reassigned_by_admin":
		if key == "audit" && event == "claimed" {
			m.add(actor, reviewed|claimed)
			return
		}
		if key == "design" || key == "customization" || key == "retouch" {
			if event == "claimed" && next == 0 && src == "" {
				m.add(actor, previousDesigner)
				return
			}
			m.apply("task.assigned", actor, prev, next, "", false)
		}
	case "approved", "rejected":
		if key == "audit" {
			flags := reviewed
			if src == "customization_review" {
				flags |= customReviewed
			}
			if event == "approved" {
				flags |= approved
			} else {
				flags |= returned
			}
			m.add(actor, flags)
		} else if key == "warehouse" {
			m.add(actor, warehouse)
		}
	case "received", "completed":
		if key == "warehouse" {
			m.add(actor, warehouse)
		}
	}
}

// Read only the fields needed for classification. Exclude automatic
// warehouse releases, reconciliation jobs and automatically rendered files.
const eventMembershipSQL = `SELECT task_id,event_type,COALESCE(operator_id,0),
 COALESCE(CASE
 WHEN event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned') THEN JSON_VALUE(payload,'$.previous_designer_id' RETURNING SIGNED)
 WHEN event_type='task.audit.released' AND NOT JSON_CONTAINS_PATH(payload,'one','$.from_handler_id') THEN operator_id
 WHEN event_type IN ('task.audit.transferred','task.audit.reassigned','task.audit.released') THEN JSON_VALUE(payload,'$.from_handler_id' RETURNING SIGNED) END,0),
 COALESCE(CASE
 WHEN event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned') THEN JSON_VALUE(payload,'$.designer_id' RETURNING SIGNED)
 WHEN event_type IN ('task.audit.transferred','task.audit.reassigned') THEN JSON_VALUE(payload,'$.to_handler_id' RETURNING SIGNED) END,0),
 COALESCE(CASE
 WHEN event_type='task.closed' THEN JSON_VALUE(payload,'$.mode')
 WHEN event_type='task.customization.reviewed' THEN JSON_VALUE(payload,'$.customization_review_decision')
 WHEN event_type IN ('task.asset.version.created','task.asset.upload_session.completed','task.audit.supplement_uploaded') THEN JSON_VALUE(payload,'$.asset_type') END,''),
 CASE WHEN event_type IN ('task.asset.version.created','task.asset.upload_session.completed','task.audit.supplement_uploaded')
 THEN (COALESCE(JSON_VALUE(payload,'$.post_close_replacement'),'') IN ('true','1') OR COALESCE(JSON_VALUE(payload,'$.supplement_after_completed'),'') IN ('true','1')) ELSE 0 END
 FROM task_event_logs `
const membershipCondition = `event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned',
 'task.audit.transferred','task.audit.reassigned','task.audit.released','task.audit.claimed','task.audit.handed_over',
 'task.audit.taken_over','task.audit.approved','task.audit.returned_to_design','task.audit.rejected','task.closed',
 'task.customization.reviewed','task.design.submitted','task.design_submitted','task.asset.version.created',
 'task.asset.upload_session.completed','task.audit.supplement_uploaded','task.reference.replaced',
 'task.reopened','task.restored','task.cancelled','task.business_info.updated','task.sku_item.updated','task.cost_specification_updated',
 'task.warehouse.received','task.warehouse.completed','task.warehouse.prepared','task.warehouse.rejected',
 'task.procurement.advanced','task.procurement.updated','task.cost.updated','cost_maintenance')
 AND (event_type NOT IN ('task.asset.version.created','task.asset.upload_session.completed','task.audit.supplement_uploaded') OR (
    COALESCE(JSON_VALUE(payload,'$.derived_async'),'') NOT IN ('true','1')
    AND COALESCE(JSON_VALUE(payload,'$.asset_type'),'') NOT IN ('preview','design_thumb')
    AND JSON_VALUE(payload,'$.source_asset_id') IS NULL))
 AND (event_type NOT IN ('task.warehouse.received','task.warehouse.completed','task.warehouse.prepared','task.warehouse.rejected','task.closed')
   OR COALESCE(JSON_VALUE(payload,'$.auto_release'),'') NOT IN ('true','1'))
 AND (event_type NOT IN ('task.cost.updated','cost_maintenance','task.business_info.updated','task.sku_item.updated')
   OR COALESCE(JSON_VALUE(payload,'$.source'),'') IN ('','manual_single_row_correction'))`

const moduleMembershipSQL = `SELECT m.task_id,m.module_key,e.event_type,COALESCE(e.actor_id,0),
 COALESCE(JSON_VALUE(e.payload,'$.previous_designer_id' RETURNING SIGNED),0),
 COALESCE(JSON_VALUE(e.payload,'$.designer_id' RETURNING SIGNED),0),
 COALESCE(JSON_VALUE(e.payload,'$.source'),'')
 FROM task_module_events e JOIN task_modules m ON m.id=e.task_module_id
 WHERE e.event_type IN ('task_cancelled','forcibly_closed','asset_deleted_by_admin','submitted',
 'claimed','reassigned','reassign','pool_reassigned_by_admin','approved','rejected','received','completed')
 AND COALESCE(JSON_VALUE(e.payload,'$.source'),'') IN ('','task_assign','task_unassign','customization_review')
 AND COALESCE(JSON_VALUE(e.payload,'$.auto_release'),'') NOT IN ('true','1')`

// Initial references have no asset upload event on the task itself. Only a
// bound, completed upload proves authorship. The old binding table uses a
// different collation from asset_storage_refs. Convert the binding side.
const referenceMembershipSQL = `SELECT links.task_id, u.created_by FROM (
 SELECT task_id,ref_id COLLATE utf8mb4_0900_ai_ci AS ref_id FROM task_reference_asset_bindings %s
 UNION ALL
 SELECT task_id,ref_id COLLATE utf8mb4_0900_ai_ci FROM reference_file_refs %s
) links
 JOIN asset_storage_refs r ON r.ref_id=links.ref_id
 JOIN upload_requests u ON u.request_id=r.upload_request_id AND u.created_by=r.owner_id
 WHERE r.owner_type='task_create_reference' AND r.status='recorded' AND r.is_placeholder=0
 AND u.status='bound' AND u.session_status='completed'`

// Task event appends and last_sequence updates share a transaction. Read both
// under one snapshot and never publish a partial refresh, even on cancellation.
func (r *taskRepo) eventSnapshot(ctx context.Context) (map[int64]taskEventMembers, error) {
	h := &r.history
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	tx, err := r.db.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT t.id, COALESCE(s.last_sequence,-1),COALESCE(v.last_event,0),COALESCE(v.n,0),
 COALESCE(b.last_id,0),COALESCE(f.last_id,0),COALESCE(f.n,0)+COALESCE(b.n,0)
 FROM tasks t LEFT JOIN task_event_sequences s ON s.task_id=t.id
 LEFT JOIN (SELECT m.task_id,MAX(e.id) last_event,COUNT(*) n FROM task_modules m
 JOIN task_module_events e ON e.task_module_id=m.id GROUP BY m.task_id) v ON v.task_id=t.id
 LEFT JOIN (SELECT task_id,MAX(id) last_id,COUNT(*) n FROM task_reference_asset_bindings GROUP BY task_id) b ON b.task_id=t.id
 LEFT JOIN (SELECT task_id,MAX(id) last_id,COUNT(*) n FROM reference_file_refs GROUP BY task_id) f ON f.task_id=t.id`)
	if err != nil {
		return nil, err
	}
	seq := make(map[int64]participantVersion, len(h.version))
	tasks := make(map[int64]taskEventMembers, len(h.tasks))
	var changed []interface{}
	for rows.Next() {
		var task int64
		var version participantVersion
		if err := rows.Scan(&task, &version.sequence, &version.moduleEvent, &version.moduleCount, &version.lastBinding, &version.lastReference, &version.referenceCount); err != nil {
			rows.Close()
			return nil, err
		}
		seq[task] = version
		if old, ok := h.version[task]; ok && version == old && version.sequence >= 0 {
			tasks[task] = h.tasks[task]
		} else {
			changed = append(changed, task)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(changed) > 0 {
		query := eventMembershipSQL
		if h.version == nil || len(changed) > 1000 {
			// Avoid hundreds of thousands of random secondary-index lookups on first load.
			query += "FORCE INDEX (PRIMARY) WHERE " + membershipCondition
			changed = nil
			tasks = make(map[int64]taskEventMembers, len(seq))
		} else {
			query += "WHERE task_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(changed)), ",") + ") AND " + membershipCondition
		}
		rows, err = tx.QueryContext(ctx, query, changed...)
		if err != nil {
			return nil, fmt.Errorf("task participant events: %w", err)
		}
		for rows.Next() {
			var id, operator, previous, next int64
			var event, mode string
			var afterClose bool
			if err := rows.Scan(&id, &event, &operator, &previous, &next, &mode, &afterClose); err != nil {
				rows.Close()
				return nil, err
			}
			if tasks[id] == nil {
				tasks[id] = make(taskEventMembers)
			}
			tasks[id].apply(event, operator, previous, next, mode, afterClose)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		query = moduleMembershipSQL
		if len(changed) > 0 {
			query += " AND m.task_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(changed)), ",") + ")"
		}
		rows, err = tx.QueryContext(ctx, query, changed...)
		if err != nil {
			return nil, fmt.Errorf("task module participants: %w", err)
		}
		for rows.Next() {
			var task, actor, prev, next int64
			var key, event, source string
			if err := rows.Scan(&task, &key, &event, &actor, &prev, &next, &source); err != nil {
				rows.Close()
				return nil, err
			}
			if tasks[task] == nil {
				tasks[task] = make(taskEventMembers)
			}
			tasks[task].module(key, event, actor, prev, next, source)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

		restriction := ""
		if len(changed) > 0 {
			restriction = "WHERE task_id IN (" + strings.TrimSuffix(strings.Repeat("?,", len(changed)), ",") + ")"
		}
		rows, err = tx.QueryContext(ctx, fmt.Sprintf(referenceMembershipSQL, restriction, restriction), append(changed, changed...)...)
		if err != nil {
			return nil, fmt.Errorf("task reference participants: %w", err)
		}
		for rows.Next() {
			var id, actor int64
			if err := rows.Scan(&id, &actor); err != nil {
				rows.Close()
				return nil, err
			}
			if tasks[id] == nil {
				tasks[id] = make(taskEventMembers)
			}
			tasks[id].add(actor, uploaded|reference)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}

	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	h.version, h.tasks = seq, tasks
	return tasks, nil
}

func WarmTaskParticipants(ctx context.Context, taskRepository repo.TaskRepo) error {
	r, ok := taskRepository.(*taskRepo)
	if !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	_, err := r.eventSnapshot(ctx)
	return err
}

var historicalRoles = map[string]eventRoles{
	"related": recorded, "audit_history": reviewed, "approved": approved, "returned": returned, "released": released,
	"custom_review": customReviewed, "submitted": submitted, "uploaded": uploaded, "post_close": postClose,
	"reopened": reopened, "assigned": assigned | assignedAudit, "updated": updated | changedReference | costUpdated | deletedAsset,
	"warehouse": warehouse, "procurement": procurement, "cancelled": cancelled, "restored": restored,
}

type eventMatches struct {
	ids     []int64
	reasons map[int64]eventRoles
}

func (r *taskRepo) matchingEvents(ctx context.Context, f repo.TaskListFilter) (eventMatches, error) {
	var result eventMatches
	role := historicalRoles[f.PersonRole]
	if f.PersonID == nil || role == 0 {
		return result, nil
	}
	snapshot, err := r.eventSnapshot(ctx)
	if err != nil {
		return result, err
	}
	result.reasons = make(map[int64]eventRoles)
	for task, people := range snapshot {
		if flags := people[*f.PersonID]; flags&role != 0 {
			result.ids = append(result.ids, task)
			result.reasons[task] = flags
		}
	}
	return result, nil
}

func (r *taskRepo) participantPairs(ctx context.Context) (string, error) {
	snapshot, err := r.eventSnapshot(ctx)
	if err != nil {
		return "", err
	}
	pairs := make([][2]int64, 0, len(snapshot))
	for task, people := range snapshot {
		for person := range people {
			pairs = append(pairs, [2]int64{task, person})
		}
	}
	raw, err := json.Marshal(pairs)
	return string(raw), err
}
