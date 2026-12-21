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
type eventRoles uint8

const (
	recorded eventRoles = 1 << iota
	reviewed
	approved
	returned
	released
)

type taskEventMembers map[int64]eventRoles
type participantHistory struct {
	mu       sync.Mutex
	sequence map[int64]int64
	tasks    map[int64]taskEventMembers
}

func (m taskEventMembers) add(id int64, roles eventRoles) {
	if id > 0 {
		m[id] |= roles | recorded
	}
}

func (m taskEventMembers) apply(event string, operator, previous, next int64, mode string) {
	switch event {
	case "task.created", "task.assigned", "task.reassigned", "task.batch_assigned":
		m.add(previous, recorded)
		m.add(next, recorded)
	case "task.audit.transferred", "task.audit.reassigned":
		m.add(previous, reviewed)
		m.add(next, reviewed)
	case "task.audit.released":
		m.add(previous, reviewed|released)
	case "task.audit.claimed", "task.audit.handed_over", "task.audit.taken_over":
		m.add(operator, reviewed)
	case "task.audit.approved":
		m.add(operator, reviewed|approved)
	case "task.audit.returned_to_design":
		m.add(operator, reviewed|returned)
	case "task.closed":
		switch mode {
		case "design_audit":
			m.add(operator, reviewed|approved)
		case "retouch", "sku_planning":
			m.add(operator, recorded)
		}
	case "task.design.submitted", "task.design_submitted", "task.asset.version.created":
		m.add(operator, recorded)
	}
}

// Only decode JSON for events whose actor cannot be inferred from operator_id.
// A manager releasing another person's work is not the former reviewer.
const eventMembershipSQL = `SELECT task_id,event_type,COALESCE(operator_id,0),
 COALESCE(CASE
 WHEN event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned') THEN JSON_VALUE(payload,'$.previous_designer_id' RETURNING SIGNED)
 WHEN event_type='task.audit.released' AND NOT JSON_CONTAINS_PATH(payload,'one','$.from_handler_id') THEN operator_id
 WHEN event_type IN ('task.audit.transferred','task.audit.reassigned','task.audit.released') THEN JSON_VALUE(payload,'$.from_handler_id' RETURNING SIGNED) END,0),
 COALESCE(CASE
 WHEN event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned') THEN JSON_VALUE(payload,'$.designer_id' RETURNING SIGNED)
 WHEN event_type IN ('task.audit.transferred','task.audit.reassigned') THEN JSON_VALUE(payload,'$.to_handler_id' RETURNING SIGNED) END,0),
 COALESCE(CASE WHEN event_type='task.closed' THEN JSON_VALUE(payload,'$.mode') END,'')
 FROM task_event_logs `
const membershipCondition = `event_type IN ('task.created','task.assigned','task.reassigned','task.batch_assigned',
 'task.audit.transferred','task.audit.reassigned','task.audit.released','task.audit.claimed','task.audit.handed_over',
 'task.audit.taken_over','task.audit.approved','task.audit.returned_to_design','task.closed',
 'task.design.submitted','task.design_submitted','task.asset.version.created')`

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
	rows, err := tx.QueryContext(ctx, "SELECT t.id, COALESCE(s.last_sequence,-1) FROM tasks t LEFT JOIN task_event_sequences s ON s.task_id=t.id")
	if err != nil {
		return nil, err
	}
	seq := make(map[int64]int64, len(h.sequence))
	tasks := make(map[int64]taskEventMembers, len(h.tasks))
	var changed []interface{}
	for rows.Next() {
		var task, version int64
		if err := rows.Scan(&task, &version); err != nil {
			rows.Close()
			return nil, err
		}
		seq[task] = version
		if old, ok := h.sequence[task]; ok && version == old && version >= 0 {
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
		if h.sequence == nil || len(changed) > 1000 {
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
			if err := rows.Scan(&id, &event, &operator, &previous, &next, &mode); err != nil {
				rows.Close()
				return nil, err
			}
			if tasks[id] == nil {
				tasks[id] = make(taskEventMembers)
			}
			tasks[id].apply(event, operator, previous, next, mode)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	h.sequence, h.tasks = seq, tasks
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

func (r *taskRepo) matchingEvents(ctx context.Context, f repo.TaskListFilter) ([]int64, error) {
	if f.PersonID == nil {
		return nil, nil
	}
	role := map[string]eventRoles{"related": recorded, "audit_history": reviewed, "approved": approved, "returned": returned, "released": released}[f.PersonRole]
	if role == 0 {
		return nil, nil
	}
	snapshot, err := r.eventSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	var ids []int64
	for task, people := range snapshot {
		if people[*f.PersonID]&role != 0 {
			ids = append(ids, task)
		}
	}
	return ids, nil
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
