package service

import (
	"context"
	"errors"
	"strings"

	"workflow/domain"
	"workflow/repo"
)

type auditOwnershipRepo interface {
	auditV8TaskLockingRepo
	PendingAuditHandoverForUpdate(context.Context, repo.Tx, int64) (int64, error)
	SetAuditOwner(context.Context, repo.Tx, *domain.Task, *int64, int64, domain.ModuleEventType) error
}

type AuditOwnerChange struct {
	Action           string `json:"action" binding:"required,oneof=release reassign"`
	ExpectedRevision *int64 `json:"expected_workflow_revision" binding:"required,min=0"`
	ToAuditorID      int64  `json:"to_auditor_id" binding:"min=0"`
	Reason           string `json:"reason" binding:"max=512"`
}

func (s *auditV7Service) ClaimAudit(ctx context.Context, id int64) *domain.AppError {
	return s.changeAuditOwner(ctx, id, AuditOwnerChange{Action: "claim"})
}

func (s *auditV7Service) ChangeAuditOwner(ctx context.Context, id int64, p AuditOwnerChange) *domain.AppError {
	if (p.Action != "release" && p.Action != "reassign") || (p.Action == "reassign") != (p.ToAuditorID > 0) || p.ExpectedRevision == nil || *p.ExpectedRevision < 0 {
		return domain.NewAppError(domain.ErrCodeInvalidRequest, "请选择有效的审核操作和接手人。", nil)
	}
	return s.changeAuditOwner(ctx, id, p)
}

func auditOwnerConflict() *domain.AppError {
	return domain.NewAppError(domain.ErrCodeConflict, "审核人或任务状态已变化，请刷新后重试。", nil)
}

func (s *auditV7Service) changeAuditOwner(ctx context.Context, id int64, p AuditOwnerChange) *domain.AppError {
	actor, ok := domain.RequestActorFromContext(ctx)
	if !ok || actor.ID <= 0 {
		return domain.ErrUnauthorized
	}
	storage, ok := s.taskRepo.(auditOwnershipRepo)
	if !ok {
		return domain.NewAppError(domain.ErrCodeInternalError, "审核领取服务暂不可用。", nil)
	}
	p.Reason = strings.TrimSpace(p.Reason)
	denied := domain.NewAppError(domain.ErrCodePermissionDenied, "无权更改此任务的审核人。", nil)
	err := s.txRunner.RunInTx(ctx, func(tx repo.Tx) error {
		task, err := storage.GetByIDForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if task == nil {
			return repo.ErrNotFound
		}
		if task.TaskStatus != domain.TaskStatusPendingAudit || (p.Action != "claim" && task.WorkflowRevision != *p.ExpectedRevision) {
			return repo.ErrConflict
		}
		subject := task.AccessSubject()
		self := domain.OwnsAudit(actor.ID, task.CurrentHandlerID)
		var next *int64
		event := "task.audit.released"
		moduleEvent := domain.ModuleEventType("released")
		switch {
		case p.Action == "claim":
			if !domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskAudit, subject) {
				return denied
			}
			if !self && task.CurrentHandlerID != nil && *task.CurrentHandlerID > 0 {
				return repo.ErrConflict
			}
			next = &actor.ID
			event = domain.TaskEventAuditClaimed
			moduleEvent = domain.ModuleEventClaimed
		case p.Action == "release" && self && domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskAudit, subject):
			// The current reviewer may return their own work to the queue.
		default:
			if !domain.CanManageAuditOwner(actor, subject) {
				return denied
			}
			if p.Reason == "" {
				return domain.ErrReasonRequired
			}
			if p.Action == "reassign" {
				if domain.OwnsAudit(p.ToAuditorID, task.CurrentHandlerID) {
					return repo.ErrConflict
				}
				if appErr := s.authorizeV8AuditTarget(ctx, task, p.ToAuditorID, false); appErr != nil {
					return appErr
				}
				next = &p.ToAuditorID
				event = "task.audit.reassigned"
				moduleEvent = domain.ModuleEventReassigned
			}
		}
		pending, err := storage.PendingAuditHandoverForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if pending != 0 {
			if p.Action == "claim" || !domain.CanManageAuditOwner(actor, subject) {
				return repo.ErrConflict
			}
			handovers, ok := s.auditV7Repo.(auditV8HandoverLockingRepo)
			if !ok {
				return repo.ErrConflict
			}
			changed, err := handovers.CASUpdateHandoverStatus(ctx, tx, pending, domain.HandoverStatusPendingTakeover, domain.HandoverStatusCancelled)
			if err != nil {
				return err
			}
			if !changed {
				return repo.ErrConflict
			}
		}
		if p.Action == "claim" && self {
			return nil
		}
		if p.Action == "release" && task.CurrentHandlerID == nil && pending == 0 {
			return repo.ErrConflict
		}
		if err := storage.SetAuditOwner(ctx, tx, task, next, actor.ID, moduleEvent); err != nil {
			return err
		}
		_, err = s.taskEventRepo.Append(ctx, tx, id, event, &actor.ID, taskTransitionEventPayload(task, task.TaskStatus, task.TaskStatus, task.CurrentHandlerID, next, map[string]interface{}{"reason": p.Reason, "to_auditor_id": next, "handover_id": pending, "workflow_revision": task.WorkflowRevision + 1}))
		return err
	})
	if err == nil {
		return nil
	}
	if errors.Is(err, repo.ErrConflict) {
		return auditOwnerConflict()
	}
	if errors.Is(err, repo.ErrNotFound) {
		return domain.ErrNotFound
	}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return infraError("change audit owner", err)
}

func requireAuditOwner(actorID int64, handler *int64) *domain.AppError {
	if !domain.OwnsAudit(actorID, handler) {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "只有当前审核人可以操作，请刷新任务并确认领取状态。", map[string]interface{}{"deny_code": "audit_requires_current_handler"})
	}
	return nil
}
