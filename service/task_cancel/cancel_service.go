package task_cancel

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"workflow/domain"
	"workflow/repo"
	"workflow/service/permission"
)

type Service struct {
	tasks    repo.TaskRepo
	modules  repo.TaskModuleRepo
	events   repo.TaskModuleEventRepo
	txRunner repo.TxRunner
	restore  *restoreDependencies
}

func NewService(tasks repo.TaskRepo, modules repo.TaskModuleRepo, events repo.TaskModuleEventRepo, txRunner repo.TxRunner) *Service {
	return &Service{tasks: tasks, modules: modules, events: events, txRunner: txRunner}
}

type Request struct {
	Actor  domain.RequestActor
	TaskID int64
	Reason string
	Force  bool
}

func (s *Service) Cancel(ctx context.Context, req Request) permission.Decision {
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		return permission.Deny(domain.ErrCodeReasonRequired, "reason is required")
	}
	task, err := s.tasks.GetByID(ctx, req.TaskID)
	if err != nil {
		return permission.Deny(domain.ErrCodeInternalError, err.Error())
	}
	if task == nil {
		return permission.Deny("task_not_found", "task not found")
	}
	if !canCancel(req.Actor, task) {
		return permission.Deny(domain.DenyModuleActionRoleDenied, "actor cannot cancel task")
	}
	modules, err := s.modules.ListByTask(ctx, req.TaskID)
	if err != nil {
		return permission.Deny(domain.ErrCodeInternalError, err.Error())
	}
	if err := checkCancelPermission(req, task, modules); err != nil {
		return permission.Deny(err.Code, err.Message)
	}
	targetTaskStatus := domain.TaskStatusCancelled
	targetModuleState := domain.ModuleStateForciblyClosed
	eventType := domain.ModuleEventTaskCancelled
	if req.Force {
		targetModuleState = domain.ModuleStateClosedByAdmin
		eventType = domain.ModuleEventForciblyClosed
	}
	err = s.txRunner.RunInTx(ctx, func(tx repo.Tx) error {
		current := task
		if locker, ok := s.tasks.(taskLocker); ok && s.restore != nil {
			var err error
			current, err = locker.GetByIDForUpdate(ctx, tx, req.TaskID)
			if err != nil {
				return err
			}
			if current == nil || current.TaskStatus != task.TaskStatus || current.WorkflowRevision != task.WorkflowRevision ||
				current.TaskStatus == domain.TaskStatusCancelled || current.TaskStatus == domain.TaskStatusCompleted || current.TaskStatus == domain.TaskStatusArchived {
				return repo.ErrConflict
			}
			if err := checkCancelPermission(req, current, nil); err != nil {
				return err
			}
			if _, err := s.restore.workflow.CASTaskStatus(ctx, tx, req.TaskID, current.WorkflowRevision, current.TaskStatus, targetTaskStatus, false); err != nil {
				return err
			}
		}
		if err := s.taskRepoUpdateStatus(ctx, tx, req.TaskID, targetTaskStatus); err != nil {
			return err
		}
		before, err := s.modules.CloseOpenModules(ctx, tx, req.TaskID, targetModuleState)
		if err != nil {
			return err
		}
		if err := checkCancelPermission(req, current, before); err != nil {
			return err
		}
		for _, m := range before {
			if m.State.Terminal() {
				continue
			}
			from := m.State
			to := targetModuleState
			if _, err := s.events.Insert(ctx, tx, &domain.TaskModuleEvent{
				TaskModuleID:  m.ID,
				EventType:     eventType,
				FromState:     &from,
				ToState:       &to,
				ActorID:       &req.Actor.ID,
				ActorSnapshot: mustJSON(map[string]interface{}{"user_id": req.Actor.ID, "username": req.Actor.Username, "team": req.Actor.Team}),
				Payload:       mustJSON(map[string]interface{}{"reason": req.Reason, "force": req.Force}),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if errors.Is(err, repo.ErrConflict) {
		return permission.Deny(domain.ErrCodeInvalidStateTransition, "任务状态已变化，请刷新后再试。")
	}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return permission.Deny(appErr.Code, appErr.Message)
	}
	if err != nil {
		return permission.Deny(domain.ErrCodeInternalError, err.Error())
	}
	return permission.Allow()
}

func (s *Service) taskRepoUpdateStatus(ctx context.Context, tx repo.Tx, taskID int64, status domain.TaskStatus) error {
	return s.tasks.UpdateStatus(ctx, tx, taskID, status)
}

func canCancel(actor domain.RequestActor, task *domain.Task) bool {
	return actor.ID > 0 && domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskTerminate, task.AccessSubject())
}

func checkCancelPermission(req Request, task *domain.Task, modules []*domain.TaskModule) *domain.AppError {
	if !canCancel(req.Actor, task) {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "actor cannot cancel task", nil)
	}
	if !req.Force && !anyClaimed(modules) {
		return nil
	}
	if !canForceTerminate(req.Actor, task.AccessSubject()) {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "任务已开始处理，请联系有权限的管理员终止。", nil)
	}
	if !req.Force {
		return domain.NewAppError("task_already_claimed", "task has already been claimed", nil)
	}
	return nil
}

func mustJSON(v interface{}) json.RawMessage {
	raw, _ := json.Marshal(v)
	return raw
}

func anyClaimed(modules []*domain.TaskModule) bool {
	for _, module := range modules {
		if module.ModuleKey != domain.ModuleKeyBasicInfo && module.State != domain.ModuleStatePendingClaim &&
			module.State != domain.ModuleStatePending && !module.State.Terminal() {
			return true
		}
	}
	return false
}
