package task_cancel

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"strings"
	"unicode/utf8"

	"workflow/domain"
	"workflow/repo"
)

type restoreWorkflow interface {
	ListGroupsForUpdate(context.Context, repo.Tx, int64) ([]domain.TaskAssetGroup, error)
	ExpectedResourceGroupCountForUpdate(context.Context, repo.Tx, int64, domain.TaskType) (int64, error)
	CancelPendingAuditHandoversForRestore(context.Context, repo.Tx, int64) error
	ResetCustomizationReadyForSubmit(context.Context, repo.Tx, int64) error
	CASTaskStatus(context.Context, repo.Tx, int64, int64, domain.TaskStatus, domain.TaskStatus, bool) (int64, error)
}

type restoreUserReader interface {
	GetByIDInTx(context.Context, repo.Tx, int64) (*domain.User, error)
}

type restoreAccessReader interface {
	EffectiveAccessInTx(context.Context, repo.Tx, int64) (*domain.EffectiveAccess, error)
}

type restoreModuleRepo interface {
	ListByTaskForUpdate(context.Context, repo.Tx, int64) ([]*domain.TaskModule, error)
	UpdateStateCAS(context.Context, repo.Tx, int64, string, domain.ModuleState, domain.ModuleState, bool, json.RawMessage) (bool, error)
}

type restoreEventRepo interface {
	TaskTerminationEvents(context.Context, int64) ([]*domain.TaskModuleEvent, error)
	TaskTerminationEventsInTx(context.Context, repo.Tx, int64) ([]*domain.TaskModuleEvent, error)
}

type taskLocker interface {
	GetByIDForUpdate(context.Context, repo.Tx, int64) (*domain.Task, error)
}

type restoreDependencies struct {
	workflow restoreWorkflow
	history  repo.TaskEventRepo
	users    restoreUserReader
	access   restoreAccessReader
}

func (s *Service) EnableRestore(workflow restoreWorkflow, history repo.TaskEventRepo, users restoreUserReader, access restoreAccessReader) {
	s.restore = &restoreDependencies{workflow: workflow, history: history, users: users, access: access}
}

type RestoreRequest struct {
	Reason                   string `json:"reason"`
	ExpectedWorkflowRevision *int64 `json:"expected_workflow_revision"`
}

type moduleRestore struct {
	module *domain.TaskModule
	state  domain.ModuleState
}

func restorePlan(task *domain.Task, actor domain.RequestActor, modules []*domain.TaskModule, events []*domain.TaskModuleEvent) ([]moduleRestore, *domain.AppError) {
	if task == nil || !IsRestoreCandidate(task.TaskStatus) || !task.TaskType.RequiresDesign() {
		return nil, domain.NewAppError(domain.ErrCodeInvalidStateTransition, "只有已终止或终止后归档的设计、修图任务可以恢复。", nil)
	}
	subject := task.AccessSubject()
	if actor.ID <= 0 || !domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskTerminate, subject) {
		return nil, domain.NewAppError(domain.ErrCodePermissionDenied, "当前账号没有恢复此任务的权限。", nil)
	}
	missingHistory := func() *domain.AppError {
		return domain.NewAppError(domain.ErrCodeInvalidStateTransition, "此任务缺少完整的终止记录，请联系管理员核对。", nil)
	}
	latest := make(map[int64]*domain.TaskModuleEvent)
	for _, event := range events {
		if event.EventType != domain.ModuleEventTaskCancelled && event.EventType != domain.ModuleEventForciblyClosed && event.EventType != domain.ModuleEventReopened {
			continue
		}
		if latest[event.TaskModuleID] == nil || latest[event.TaskModuleID].ID < event.ID {
			latest[event.TaskModuleID] = event
		}
	}
	var plan []moduleRestore
	operator := int64(0)
	var wasForced bool
	hasDesign := false
	designKey := restoreDesignKey(task)
	for _, module := range modules {
		// Completed tasks also reach Archived. For archived rows require a
		// coherent cancellation across every module, not a past event alone.
		if task.TaskStatus == domain.TaskStatusArchived && module.State != domain.ModuleStateClosedByAdmin && module.State != domain.ModuleStateForciblyClosed {
			return nil, missingHistory()
		}
		if module.State != domain.ModuleStateClosedByAdmin && module.State != domain.ModuleStateForciblyClosed {
			continue
		}
		event := latest[module.ID]
		forced := module.State == domain.ModuleStateClosedByAdmin
		expected := domain.ModuleEventTaskCancelled
		if forced {
			expected = domain.ModuleEventForciblyClosed
		}
		if event == nil || event.EventType != expected || event.ActorID == nil || *event.ActorID <= 0 ||
			event.FromState == nil || event.FromState.Terminal() || event.ToState == nil || *event.ToState != module.State {
			return nil, missingHistory()
		}
		if operator != 0 && (operator != *event.ActorID || forced != wasForced) {
			return nil, missingHistory()
		}
		operator, wasForced = *event.ActorID, forced
		hasDesign = hasDesign || module.ModuleKey == designKey
		plan = append(plan, moduleRestore{module, *event.FromState})
	}
	if !hasDesign {
		return nil, missingHistory()
	}
	if (wasForced && !canForceTerminate(actor, subject)) || (!wasForced && actor.ID != operator) {
		return nil, domain.NewAppError(domain.ErrCodePermissionDenied, "本人终止的任务由本人恢复，强制终止的任务由有权限的管理员恢复。", nil)
	}
	return plan, nil
}

// Use the scoped terminate grant from an administrator assignment itself.
func canForceTerminate(actor domain.RequestActor, subject domain.TaskAccessSubject) bool {
	if actor.ID <= 0 || actor.EffectiveAccess == nil {
		return false
	}
	effective := *actor.EffectiveAccess
	effective.Sources = nil
	for _, source := range actor.EffectiveAccess.Sources {
		switch source.RoleCode {
		case "super_admin", "department_admin":
			effective.Sources = append(effective.Sources, source)
		}
	}
	actor.EffectiveAccess = &effective
	return domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskTerminate, subject)
}

func restoreDesignKey(task *domain.Task) string {
	if task.WorkflowLane() == domain.WorkflowLaneCustomization {
		return domain.ModuleKeyCustomization
	}
	if task.TaskType == domain.TaskTypeRetouchTask {
		return domain.ModuleKeyRetouch
	}
	return domain.ModuleKeyDesign
}

func CanRestore(task *domain.Task, actor domain.RequestActor, modules []*domain.TaskModule, events []*domain.TaskModuleEvent) bool {
	_, err := restorePlan(task, actor, modules, events)
	return err == nil
}

func IsRestoreCandidate(status domain.TaskStatus) bool {
	return status == domain.TaskStatusCancelled || status == domain.TaskStatusArchived
}

func (s *Service) CanRestoreTask(ctx context.Context, task *domain.Task, actor domain.RequestActor, modules []*domain.TaskModule) bool {
	if s == nil || s.restore == nil || task == nil || !IsRestoreCandidate(task.TaskStatus) ||
		!task.TaskType.RequiresDesign() || !hasTerminateGrant(actor, task) {
		return false
	}
	designClosed := false
	for _, module := range modules {
		if module.ModuleKey == restoreDesignKey(task) {
			designClosed = module.State == domain.ModuleStateClosedByAdmin || module.State == domain.ModuleStateForciblyClosed
			break
		}
	}
	if !designClosed {
		return false
	}
	events, ok := s.events.(restoreEventRepo)
	if !ok {
		return false
	}
	history, err := events.TaskTerminationEvents(ctx, task.ID)
	if err != nil {
		log.Printf("read termination history for task %d: %v", task.ID, err)
		return false
	}
	return CanRestore(task, actor, modules, history)
}

func (s *Service) Restore(ctx context.Context, taskID int64, actor domain.RequestActor, request RestoreRequest) (domain.RestoreTaskResult, *domain.AppError) {
	var result domain.RestoreTaskResult
	request.Reason = strings.TrimSpace(request.Reason)
	if request.Reason == "" || utf8.RuneCountInString(request.Reason) > 500 || request.ExpectedWorkflowRevision == nil || *request.ExpectedWorkflowRevision < 0 {
		return result, domain.NewAppError(domain.ErrCodeInvalidRequest, "请填写 1–500 字的恢复原因并核对任务版本。", nil)
	}
	locker, lockOK := s.tasks.(taskLocker)
	modules, moduleOK := s.modules.(restoreModuleRepo)
	eventsRepo, eventsOK := s.events.(restoreEventRepo)
	if s.restore == nil || !lockOK || !moduleOK || !eventsOK {
		return result, domain.NewAppError(domain.ErrCodeInternalError, "任务恢复暂不可用。", nil)
	}
	err := s.txRunner.RunInTx(ctx, func(tx repo.Tx) error {
		task, err := locker.GetByIDForUpdate(ctx, tx, taskID)
		if err != nil {
			return err
		}
		if task == nil {
			return domain.ErrNotFound
		}
		if !hasTerminateGrant(actor, task) {
			return domain.NewAppError(domain.ErrCodePermissionDenied, "当前账号没有恢复此任务的权限。", nil)
		}
		if !IsRestoreCandidate(task.TaskStatus) || task.WorkflowRevision != *request.ExpectedWorkflowRevision {
			return repo.ErrConflict
		}
		locked, err := modules.ListByTaskForUpdate(ctx, tx, taskID)
		if err != nil {
			return err
		}
		events, err := eventsRepo.TaskTerminationEventsInTx(ctx, tx, taskID)
		if err != nil {
			return err
		}
		plan, appErr := restorePlan(task, actor, locked, events)
		if appErr != nil {
			return appErr
		}
		groups, err := s.restore.workflow.ListGroupsForUpdate(ctx, tx, taskID)
		if err != nil {
			return err
		}
		expected, err := s.restore.workflow.ExpectedResourceGroupCountForUpdate(ctx, tx, taskID, task.TaskType)
		if err != nil {
			return err
		}
		if len(groups) == 0 || int64(len(groups)) != expected {
			return domain.NewAppError(domain.ErrCodeInvalidStateTransition, "此任务的资源组不完整，请联系管理员核对。", nil)
		}
		for _, group := range groups {
			if group.MigrationIncomplete {
				return domain.NewAppError(domain.ErrCodeInvalidStateTransition, "此任务的历史资源尚未迁移完成，请联系管理员核对。", nil)
			}
		}
		designer, err := s.eligibleDesigner(ctx, tx, task)
		if err != nil {
			return err
		}
		status := domain.TaskStatusPendingAssign
		if designer != nil {
			status = domain.TaskStatusInProgress
		}
		revision, err := s.restore.workflow.CASTaskStatus(ctx, tx, taskID, task.WorkflowRevision, task.TaskStatus, status, true)
		if err != nil {
			return err
		}
		if designer == nil && task.DesignerID != nil {
			if err := s.tasks.UpdateDesigner(ctx, tx, taskID, nil); err != nil {
				return err
			}
		}
		if task.TaskType.RequiresAudit() {
			if err := s.restore.workflow.CancelPendingAuditHandoversForRestore(ctx, tx, taskID); err != nil {
				return err
			}
		}
		designKey := restoreDesignKey(task)
		for _, item := range plan {
			next := item.state
			if item.module.ModuleKey == designKey {
				switch {
				case designer == nil:
					next = domain.ModuleStatePendingClaim
				case next != domain.ModuleStateSubmitted || item.module.ModuleKey != domain.ModuleKeyCustomization:
					next = domain.ModuleStateInProgress
				}
			}
			if item.module.ModuleKey == domain.ModuleKeyAudit {
				next = domain.ModuleStatePendingClaim
			}
			customizationReset := designer == nil && item.module.ModuleKey == domain.ModuleKeyCustomization && item.state == domain.ModuleStateSubmitted
			restoredState := next
			if customizationReset {
				restoredState = domain.ModuleStateSubmitted
			}
			updated, err := modules.UpdateStateCAS(ctx, tx, taskID, item.module.ModuleKey, item.module.State, restoredState, false, nil)
			if err != nil {
				return err
			}
			if !updated {
				return repo.ErrConflict
			}
			if customizationReset {
				if err := s.restore.workflow.ResetCustomizationReadyForSubmit(ctx, tx, taskID); err != nil {
					return err
				}
			}
			if next == domain.ModuleStatePendingClaim {
				if err := s.modules.PoolReassign(ctx, tx, taskID, item.module.ModuleKey, restorePoolTeam(item.module)); err != nil {
					return err
				}
			}
			if item.module.ModuleKey == designKey && designer != nil && next == domain.ModuleStateInProgress {
				if err := s.modules.Reassign(ctx, tx, taskID, item.module.ModuleKey, *designer, valueOrEmpty(item.module.ClaimedTeamCode, item.module.PoolTeamCode), mustJSON(map[string]interface{}{"user_id": *designer})); err != nil {
					return err
				}
			}
			if _, err := s.events.Insert(ctx, tx, &domain.TaskModuleEvent{
				TaskModuleID: item.module.ID, EventType: domain.ModuleEventReopened, FromState: &item.module.State,
				ToState: &next, ActorID: &actor.ID, Payload: mustJSON(map[string]interface{}{"reason": request.Reason}),
			}); err != nil {
				return err
			}
		}
		// UpdateHandler also refreshes the task search projection in this transaction.
		if err := s.tasks.UpdateHandler(ctx, tx, taskID, designer); err != nil {
			return err
		}
		if _, err := s.restore.history.Append(ctx, tx, taskID, domain.TaskEventRestored, &actor.ID, map[string]interface{}{
			"reason": request.Reason, "previous_task_status": task.TaskStatus, "task_status": status, "workflow_revision": revision,
		}); err != nil {
			return err
		}
		result = domain.RestoreTaskResult{TaskStatus: status, WorkflowRevision: revision}
		return nil
	})
	if err == nil {
		return result, nil
	}
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return domain.RestoreTaskResult{}, appErr
	}
	if errors.Is(err, repo.ErrConflict) {
		return domain.RestoreTaskResult{}, domain.NewAppError(domain.ErrCodeInvalidStateTransition, "任务状态已变化，请刷新后再试。", nil)
	}
	log.Printf("restore task %d failed: %v", taskID, err)
	return domain.RestoreTaskResult{}, domain.NewAppError(domain.ErrCodeInternalError, "恢复任务失败，请稍后重试。", nil)
}

func (s *Service) eligibleDesigner(ctx context.Context, tx repo.Tx, task *domain.Task) (*int64, error) {
	if task.DesignerID == nil || *task.DesignerID <= 0 {
		return nil, nil
	}
	user, err := s.restore.users.GetByIDInTx(ctx, tx, *task.DesignerID)
	if err != nil || user == nil || user.Status != domain.UserStatusActive {
		return nil, err
	}
	access, err := s.restore.access.EffectiveAccessInTx(ctx, tx, user.ID)
	if err != nil {
		return nil, err
	}
	actor := domain.RequestActor{ID: user.ID, DepartmentID: user.DepartmentID, TeamID: user.TeamID, EffectiveAccess: access}
	subject := task.AccessSubject()
	subject.CurrentHandlerID = task.DesignerID
	if !domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskView, subject) ||
		!domain.EffectiveAccessAllowsTask(actor, domain.PermissionTaskUploadSource, subject) {
		return nil, nil
	}
	return task.DesignerID, nil
}

func valueOrEmpty(values ...*string) string {
	for _, value := range values {
		if value != nil && *value != "" {
			return *value
		}
	}
	return ""
}

func restorePoolTeam(module *domain.TaskModule) string {
	if team := valueOrEmpty(module.PoolTeamCode); team != "" {
		return team
	}
	switch module.ModuleKey {
	case domain.ModuleKeyCustomization:
		return domain.TeamCustomizationArt
	case domain.ModuleKeyRetouch:
		return domain.TeamDesignRetouch
	case domain.ModuleKeyAudit:
		return domain.TeamAuditStandard
	default:
		return domain.TeamDesignStandard
	}
}
