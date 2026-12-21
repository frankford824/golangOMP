package task_cancel

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"time"
	"unicode/utf8"

	"workflow/domain"
	"workflow/repo"
	"workflow/service/permission"
)

const ConfirmStartedRequired = "task_creator_confirmation_required"

type cancellationNotifier interface {
	CreateNotification(context.Context, repo.Tx, int64, domain.NotificationType, json.RawMessage) (*domain.Notification, error)
}

type Service struct {
	tasks         repo.TaskRepo
	modules       repo.TaskModuleRepo
	events        repo.TaskModuleEventRepo
	txRunner      repo.TxRunner
	restore       *restoreDependencies
	notifications cancellationNotifier
}

func NewService(tasks repo.TaskRepo, modules repo.TaskModuleRepo, events repo.TaskModuleEventRepo, txRunner repo.TxRunner) *Service {
	return &Service{tasks: tasks, modules: modules, events: events, txRunner: txRunner}
}

func (s *Service) SetNotifications(n cancellationNotifier) { s.notifications = n }

type Request struct {
	Actor                    domain.RequestActor
	TaskID                   int64
	Reason                   string
	Force                    bool
	ConfirmStarted           bool
	ExpectedWorkflowRevision *int64
	ExpectedHandlerID        *int64
	ExpectedStatus           domain.TaskStatus
}

func terminal(status domain.TaskStatus) bool {
	return status == domain.TaskStatusCompleted || status == domain.TaskStatusCancelled || status == domain.TaskStatusArchived
}

func hasTerminateGrant(actor domain.RequestActor, t *domain.Task) bool {
	return actor.ID > 0 && t != nil && domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskTerminate, t.AccessSubject())
}

// CanTerminate is shared by the action projection and the write path. Being
// the requester, designer or current reviewer never confers creator rights.
func CanTerminate(actor domain.RequestActor, subject domain.TaskAccessSubject, status domain.TaskStatus) bool {
	if actor.ID <= 0 || terminal(status) || !domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskTerminate, subject) {
		return false
	}
	return actor.ID == subject.CreatorID || canForceTerminate(actor, subject)
}

func handlerID(t *domain.Task) int64 {
	if t.CurrentHandlerID != nil && *t.CurrentHandlerID > 0 {
		return *t.CurrentHandlerID
	}
	return 0
}

func started(t *domain.Task, modules []*domain.TaskModule) bool {
	// Old tasks can lack module rows or have already closed the design module.
	if t.TaskStatus != domain.TaskStatusDraft && t.TaskStatus != domain.TaskStatusPendingAssign {
		return true
	}
	if handlerID(t) > 0 || (t.DesignerID != nil && *t.DesignerID > 0) {
		return true
	}
	for _, m := range modules {
		if m == nil || m.ModuleKey == domain.ModuleKeyBasicInfo {
			continue
		}
		if (m.ClaimedBy != nil && *m.ClaimedBy > 0) || (!m.State.Terminal() && m.State != domain.ModuleStatePending && m.State != domain.ModuleStatePendingClaim) {
			return true
		}
	}
	return false
}

func staleTask() *domain.AppError {
	return domain.NewAppError(domain.ErrCodeInvalidStateTransition, "任务进度或负责人已变化，请刷新后重新确认。", nil)
}

func checkCancelPermission(req Request, t *domain.Task, modules []*domain.TaskModule) *domain.AppError {
	if !hasTerminateGrant(req.Actor, t) {
		return domain.NewAppError(domain.DenyModuleActionRoleDenied, "当前账号不能终止此任务。", nil)
	}
	if terminal(t.TaskStatus) {
		return domain.NewAppError(domain.ErrCodeInvalidStateTransition, "任务已经结束，不能再次终止。", nil)
	}
	if !CanTerminate(req.Actor, t.AccessSubject(), t.TaskStatus) {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "只有创建人或有权限的管理员可以终止任务。", nil)
	}
	if req.Force && !canForceTerminate(req.Actor, t.AccessSubject()) {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "强制终止需要管理员权限。", nil)
	}
	if req.ConfirmStarted && req.Actor.ID != t.CreatorID {
		return domain.NewAppError(domain.ErrCodePermissionDenied, "只有创建人可以确认终止自己的任务。", nil)
	}
	if req.ConfirmStarted && (req.ExpectedWorkflowRevision == nil || req.ExpectedHandlerID == nil || req.ExpectedStatus == "") {
		return domain.NewAppError(domain.ErrCodeInvalidRequest, "缺少任务进度，请刷新后重新确认。", nil)
	}
	if (req.ExpectedWorkflowRevision != nil && *req.ExpectedWorkflowRevision != t.WorkflowRevision) ||
		(req.ExpectedHandlerID != nil && *req.ExpectedHandlerID != handlerID(t)) ||
		(req.ExpectedStatus != "" && req.ExpectedStatus != t.TaskStatus) {
		return staleTask()
	}
	if req.Force || req.ConfirmStarted || !started(t, modules) {
		return nil
	}
	if req.Actor.ID == t.CreatorID {
		return domain.NewAppError(ConfirmStartedRequired, "任务已开始处理，请再次确认是否终止。", nil)
	}
	return domain.NewAppError("task_already_claimed", "任务已开始处理，请确认是否强制终止。", nil)
}

func (s *Service) Cancel(ctx context.Context, req Request) permission.Decision {
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		return permission.Deny(domain.ErrCodeReasonRequired, "请填写终止原因。")
	}
	if utf8.RuneCountInString(req.Reason) > 500 || (req.Force && req.ConfirmStarted) {
		return permission.Deny(domain.ErrCodeInvalidRequest, "请检查终止原因和确认方式。")
	}
	task, err := s.tasks.GetByID(ctx, req.TaskID)
	if err != nil {
		return permission.Deny(domain.ErrCodeInternalError, "读取任务失败，请稍后重试。")
	}
	if task == nil {
		return permission.Deny("task_not_found", "任务不存在。")
	}
	if denied := checkCancelPermission(req, task, nil); denied != nil {
		return permission.Deny(denied.Code, denied.Message)
	}
	modules, err := s.modules.ListByTask(ctx, req.TaskID)
	if err != nil {
		return permission.Deny(domain.ErrCodeInternalError, "读取任务进度失败，请稍后重试。")
	}
	if denied := checkCancelPermission(req, task, modules); denied != nil {
		return permission.Deny(denied.Code, denied.Message)
	}

	target := domain.ModuleStateForciblyClosed
	event := domain.ModuleEventTaskCancelled
	if req.Force {
		target = domain.ModuleStateClosedByAdmin
		event = domain.ModuleEventForciblyClosed
	}
	err = s.txRunner.RunInTx(ctx, func(tx repo.Tx) error {
		original := *task
		if s.restore != nil {
			locker, ok := s.tasks.(taskLocker)
			if !ok {
				return errors.New("task locking unavailable")
			}
			current, err := locker.GetByIDForUpdate(ctx, tx, req.TaskID)
			if err != nil {
				return err
			}
			if current == nil || current.TaskStatus != original.TaskStatus || current.WorkflowRevision != original.WorkflowRevision ||
				handlerID(current) != handlerID(&original) || current.CreatorID != original.CreatorID {
				return staleTask()
			}
			original = *current
			if denied := checkCancelPermission(req, current, nil); denied != nil {
				return denied
			}
			if _, err := s.restore.workflow.CASTaskStatus(ctx, tx, req.TaskID, original.WorkflowRevision, original.TaskStatus, domain.TaskStatusCancelled, true); err != nil {
				return err
			}
			if original.TaskStatus == domain.TaskStatusPendingAudit || original.PendingAuditHandover {
				if err := s.restore.workflow.CancelPendingAuditHandoversForRestore(ctx, tx, req.TaskID); err != nil {
					return err
				}
			}
		}
		// UpdateStatus also refreshes the search document. No asset or SKU rows
		// are removed, and all prior history remains append-only.
		if err := s.tasks.UpdateStatus(ctx, tx, req.TaskID, domain.TaskStatusCancelled); err != nil {
			return err
		}
		before, err := s.modules.CloseOpenModules(ctx, tx, req.TaskID, target)
		if err != nil {
			return err
		}
		if denied := checkCancelPermission(req, &original, before); denied != nil {
			return denied
		}
		for _, m := range before {
			if m == nil || m.State.Terminal() {
				continue
			}
			from := m.State
			if _, err := s.events.Insert(ctx, tx, &domain.TaskModuleEvent{
				TaskModuleID: m.ID, EventType: event, FromState: &from, ToState: &target, ActorID: &req.Actor.ID,
				ActorSnapshot: mustJSON(map[string]interface{}{"user_id": req.Actor.ID, "username": req.Actor.Username, "team": req.Actor.Team}),
				Payload:       mustJSON(map[string]interface{}{"reason": req.Reason, "force": req.Force}),
			}); err != nil {
				return err
			}
		}
		if s.restore != nil && s.restore.history != nil {
			_, err = s.restore.history.Append(ctx, tx, req.TaskID, domain.TaskEventCancelled, &req.Actor.ID, map[string]interface{}{
				"from_task_status": original.TaskStatus, "to_task_status": domain.TaskStatusCancelled, "from_handler_id": original.CurrentHandlerID,
				"designer_id": original.DesignerID, "reason": req.Reason, "force": req.Force,
				"cancelled_at": time.Now().UTC(), "confirmed_started": req.ConfirmStarted, "workflow_revision": original.WorkflowRevision + 1,
			})
			if err != nil {
				return err
			}
		}
		return s.notifyCancellation(ctx, tx, req, &original, before)
	})
	if errors.Is(err, repo.ErrConflict) {
		return permission.Deny(domain.ErrCodeInvalidStateTransition, staleTask().Message)
	}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return permission.Deny(appErr.Code, appErr.Message)
	}
	if err != nil {
		log.Printf("cancel task %d failed: %v", req.TaskID, err)
		return permission.Deny(domain.ErrCodeInternalError, "终止未完成，请刷新任务后重试。")
	}
	return permission.Allow()
}

func (s *Service) notifyCancellation(ctx context.Context, tx repo.Tx, req Request, t *domain.Task, modules []*domain.TaskModule) error {
	if s.notifications == nil {
		return nil
	}
	recipients := map[int64]bool{}
	add := func(id *int64) {
		if id != nil && *id > 0 && *id != req.Actor.ID {
			recipients[*id] = true
		}
	}
	add(t.DesignerID)
	add(t.CurrentHandlerID)
	// A legacy task can have a module assignee only. Do not notify a stale
	// reviewer after release or handover, or a designer replaced on the task.
	if (t.DesignerID == nil || *t.DesignerID <= 0) && handlerID(t) == 0 && t.TaskStatus != domain.TaskStatusPendingAudit {
		for _, m := range modules {
			if m != nil && !m.State.Terminal() && (m.ModuleKey == domain.ModuleKeyDesign || m.ModuleKey == domain.ModuleKeyRetouch || m.ModuleKey == domain.ModuleKeyCustomization) {
				add(m.ClaimedBy)
			}
		}
	}
	if len(recipients) == 0 {
		return nil
	}
	name := req.Actor.Username
	if s.restore != nil && s.restore.users != nil {
		user, err := s.restore.users.GetByIDInTx(ctx, tx, req.Actor.ID)
		if err != nil {
			return err
		}
		if user != nil && user.ID == req.Actor.ID && strings.TrimSpace(user.DisplayName) != "" {
			name = user.DisplayName
		}
	}
	payload := mustJSON(map[string]interface{}{"task_id": req.TaskID, "task_no": t.TaskNo, "cancel_reason": req.Reason, "cancelled_by": req.Actor.ID, "cancelled_by_name": name})
	for id := range recipients {
		if _, err := s.notifications.CreateNotification(ctx, tx, id, domain.NotificationTypeTaskCancelled, payload); err != nil {
			return err
		}
	}
	return nil
}

func mustJSON(v interface{}) json.RawMessage { raw, _ := json.Marshal(v); return raw }
