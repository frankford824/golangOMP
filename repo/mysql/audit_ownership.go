package mysqlrepo

import (
	"context"
	"database/sql"
	"workflow/domain"
	"workflow/repo"
)

// All ownership writes lock the task first, then its outstanding handover.
func (r *taskRepo) PendingAuditHandoverForUpdate(ctx context.Context, tx repo.Tx, id int64) (int64, error) {
	var pending int64
	err := Unwrap(tx).QueryRowContext(ctx, "SELECT id FROM audit_handovers WHERE task_id=? AND status='pending_takeover' ORDER BY id DESC LIMIT 1 FOR UPDATE", id).Scan(&pending)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return pending, err
}

func (r *taskRepo) SetAuditOwner(ctx context.Context, tx repo.Tx, task *domain.Task, owner *int64, actor int64, event domain.ModuleEventType) error {
	result, err := Unwrap(tx).ExecContext(ctx, `UPDATE tasks SET current_handler_id=?, workflow_revision=workflow_revision+1
 WHERE id=? AND task_status='PendingAudit' AND workflow_revision=? AND current_handler_id <=> ?`, owner, task.ID, task.WorkflowRevision, task.CurrentHandlerID)
	if err != nil {
		return err
	}
	if n, err := result.RowsAffected(); err != nil {
		return err
	} else if n != 1 {
		return repo.ErrConflict
	}
	state := domain.ModuleStatePendingClaim
	if owner != nil {
		state = domain.ModuleStateInProgress
	}
	return syncAuditModule(ctx, tx, task.ID, state, owner, &actor, event)
}

// PendingAudit is authoritative. Older tasks can have a pending, pending_claim
// or missing module. Keep module identity, data and past events intact.
func syncAuditModule(ctx context.Context, tx repo.Tx, id int64, state domain.ModuleState, owner, actor *int64, event domain.ModuleEventType) error {
	db := Unwrap(tx)
	var moduleID int64
	var from domain.ModuleState
	err := db.QueryRowContext(ctx, "SELECT id,state FROM task_modules WHERE task_id=? AND module_key='audit' FOR UPDATE", id).Scan(&moduleID, &from)
	if err == sql.ErrNoRows {
		res, err := db.ExecContext(ctx, "INSERT INTO task_modules(task_id,module_key,state,pool_team_code) VALUES (?, 'audit', 'pending', ?)", id, domain.TeamAuditStandard)
		if err != nil {
			return err
		}
		moduleID, err = res.LastInsertId()
		if err != nil {
			return err
		}
		from = domain.ModuleStatePending
	} else if err != nil {
		return err
	}
	_, err = db.ExecContext(ctx, `UPDATE task_modules SET state=?,pool_team_code=COALESCE(pool_team_code,?),
 claimed_by=?,claimed_at=IF(? IS NULL,NULL,NOW()),claimed_team_code=IF(? IS NULL,NULL,pool_team_code),
 actor_org_snapshot=NULL, terminal_at=IF(? IN ('approved','rejected'),NOW(),NULL),
 data=JSON_REMOVE(data,'$.backfill_placeholder') WHERE id=?`, state, domain.TeamAuditStandard, owner, owner, owner, state, moduleID)
	if err != nil {
		return err
	}
	_, err = (&taskModuleEventRepo{}).Insert(ctx, tx, &domain.TaskModuleEvent{TaskModuleID: moduleID, TaskID: id, ModuleKey: domain.ModuleKeyAudit, FromState: &from, ToState: &state, EventType: event, ActorID: actor})
	return err
}
