package task_cancel

import (
	"context"
	"encoding/json"
	"testing"

	"workflow/domain"
	"workflow/repo"
)

func TestRestoreUsesRecordedOperatorAndScopedAdminGrant(t *testing.T) {
	task := &domain.Task{ID: 7, CreatorID: 20, TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: domain.TaskStatusCancelled, OwnerDepartmentID: int64Ptr(3)}
	from, to := domain.ModuleStatePendingClaim, domain.ModuleStateForciblyClosed
	module := &domain.TaskModule{ID: 10, ModuleKey: domain.ModuleKeyDesign, State: to}
	event := &domain.TaskModuleEvent{ID: 1, TaskModuleID: module.ID, ActorID: int64Ptr(42), EventType: domain.ModuleEventTaskCancelled, FromState: &from, ToState: &to}
	modules, events := []*domain.TaskModule{module}, []*domain.TaskModuleEvent{event}
	terminator := terminateActor(42, domain.AccessScopeGlobal)
	creator := terminateActor(20, domain.AccessScopeGlobal)
	if !CanRestore(task, terminator, modules, events) || CanRestore(task, creator, modules, events) || CanRestore(task, terminator, modules, nil) {
		t.Fatal("normal restoration must require the recorded operator and intact evidence")
	}

	to = domain.ModuleStateClosedByAdmin
	module.State, event.EventType = to, domain.ModuleEventForciblyClosed
	if CanRestore(task, terminator, modules, events) {
		t.Fatal("a normal terminate grant must not restore a forced cancellation")
	}
	admin := terminateActorWithSubject(52, domain.AccessScopeSelectedOrg, domain.AccessScopeSubject{SubjectType: domain.AccessSubjectDepartment, SubjectID: 3})
	admin.EffectiveAccess.Assignments[0].RoleCode = "department_admin"
	admin.EffectiveAccess.Sources[0].RoleCode = "department_admin"
	if !CanRestore(task, admin, modules, events) {
		t.Fatal("authorized department administrator must be able to restore forced cancellation")
	}
	task.OwnerDepartmentID = int64Ptr(4)
	if CanRestore(task, admin, modules, events) {
		t.Fatal("administrator's grant must cover the task's department")
	}
}

type restoreTaskStub struct {
	repo.TaskRepo
	task    *domain.Task
	handler *int64
}

func (s *restoreTaskStub) UpdateDesigner(_ context.Context, _ repo.Tx, _ int64, designer *int64) error {
	s.task.DesignerID = designer
	return nil
}

func (s *restoreTaskStub) GetByIDForUpdate(context.Context, repo.Tx, int64) (*domain.Task, error) {
	return s.task, nil
}
func (s *restoreTaskStub) UpdateHandler(_ context.Context, _ repo.Tx, _ int64, handler *int64) error {
	s.handler = handler
	return nil
}

type restoreModuleStub struct {
	repo.TaskModuleRepo
	module *domain.TaskModule
}

func (s *restoreModuleStub) ListByTaskForUpdate(context.Context, repo.Tx, int64) ([]*domain.TaskModule, error) {
	return []*domain.TaskModule{s.module}, nil
}
func (s *restoreModuleStub) UpdateStateCAS(_ context.Context, _ repo.Tx, _ int64, _ string, from, to domain.ModuleState, _ bool, _ json.RawMessage) (bool, error) {
	if s.module.State != from {
		return false, nil
	}
	s.module.State, s.module.TerminalAt = to, nil
	return true, nil
}
func (s *restoreModuleStub) PoolReassign(_ context.Context, _ repo.Tx, _ int64, _ string, code string) error {
	s.module.PoolTeamCode, s.module.ClaimedBy = &code, nil
	return nil
}

func (s *restoreModuleStub) Reassign(_ context.Context, _ repo.Tx, _ int64, _ string, id int64, _ string, _ json.RawMessage) error {
	s.module.ClaimedBy = &id
	return nil
}

type restoreDesignerStub struct {
	user   *domain.User
	access *domain.EffectiveAccess
}

func (s restoreDesignerStub) GetByIDInTx(context.Context, repo.Tx, int64) (*domain.User, error) {
	return s.user, nil
}
func (s restoreDesignerStub) EffectiveAccessInTx(context.Context, repo.Tx, int64) (*domain.EffectiveAccess, error) {
	return s.access, nil
}

type restoreWorkflowStub struct {
	task *domain.Task
}

func (s *restoreWorkflowStub) CASTaskStatus(_ context.Context, _ repo.Tx, _ int64, revision int64, before, after domain.TaskStatus, _ bool) (int64, error) {
	if s.task.TaskStatus != before || s.task.WorkflowRevision != revision {
		return 0, repo.ErrConflict
	}
	s.task.TaskStatus, s.task.WorkflowRevision = after, revision+1
	return revision + 1, nil
}
func (*restoreWorkflowStub) ListGroupsForUpdate(context.Context, repo.Tx, int64) ([]domain.TaskAssetGroup, error) {
	return []domain.TaskAssetGroup{{ID: 91}}, nil
}
func (*restoreWorkflowStub) ExpectedResourceGroupCountForUpdate(context.Context, repo.Tx, int64, domain.TaskType) (int64, error) {
	return 1, nil
}
func (*restoreWorkflowStub) CancelPendingAuditHandoversForRestore(context.Context, repo.Tx, int64) error {
	return nil
}
func (*restoreWorkflowStub) ResetCustomizationReadyForSubmit(context.Context, repo.Tx, int64) error {
	return nil
}

type restoreHistoryStub struct {
	repo.TaskEventRepo
	events []string
}

func (s *restoreHistoryStub) Append(_ context.Context, _ repo.Tx, _ int64, event string, _ *int64, _ interface{}) (*domain.TaskEvent, error) {
	s.events = append(s.events, event)
	return nil, nil
}

type restoreModuleEventsStub struct {
	cancelModuleEventRepoStub
}

func (s *restoreModuleEventsStub) TaskTerminationEvents(context.Context, int64) ([]*domain.TaskModuleEvent, error) {
	return s.events, nil
}
func (s *restoreModuleEventsStub) TaskTerminationEventsInTx(context.Context, repo.Tx, int64) ([]*domain.TaskModuleEvent, error) {
	return s.events, nil
}

func TestRestoreUnassignedTaskKeepsOriginalIdentityAndRejectsReplay(t *testing.T) {
	for _, status := range []domain.TaskStatus{domain.TaskStatusCancelled, domain.TaskStatusArchived} {
		t.Run(string(status), func(t *testing.T) {
			task := &domain.Task{ID: 7, CreatorID: 20, TaskNo: "RW-007", SKUCode: "CGK000700", TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: status, WorkflowRevision: 3}
			from, to := domain.ModuleStatePendingClaim, domain.ModuleStateForciblyClosed
			owner := terminateActor(20, domain.AccessScopeGlobal)
			module := &domain.TaskModule{ID: 9, ModuleKey: domain.ModuleKeyDesign, State: to}
			events := &restoreModuleEventsStub{}
			events.events = []*domain.TaskModuleEvent{{ID: 1, TaskModuleID: module.ID, ActorID: &owner.ID, EventType: domain.ModuleEventTaskCancelled, FromState: &from, ToState: &to}}
			history := &restoreHistoryStub{}
			svc := NewService(&restoreTaskStub{task: task}, &restoreModuleStub{module: module}, events, cancelTxRunnerStub{})
			svc.EnableRestore(&restoreWorkflowStub{task: task}, history, nil, nil)

			req := RestoreRequest{Reason: "继续制作", ExpectedWorkflowRevision: int64Ptr(3)}
			result, err := svc.Restore(context.Background(), task.ID, owner, req)
			if err != nil || result.TaskStatus != domain.TaskStatusPendingAssign || result.WorkflowRevision != 4 {
				t.Fatalf("restore result = %+v, error = %v", result, err)
			}
			if task.TaskNo != "RW-007" || task.SKUCode != "CGK000700" || module.State != domain.ModuleStatePendingClaim || module.PoolTeamCode == nil || len(history.events) != 1 {
				t.Fatalf("unexpected restored task, module or history: %+v %+v %+v", task, module, history.events)
			}
			if _, err := svc.Restore(context.Background(), task.ID, owner, req); err == nil || len(history.events) != 1 {
				t.Fatal("a repeated request must not restore or audit twice")
			}
		})
	}
}

func TestRestoreAssignedTaskReinstatesEligibleDesignerInsteadOfAuditHandler(t *testing.T) {
	task := &domain.Task{ID: 7, CreatorID: 20, TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: domain.TaskStatusCancelled, WorkflowRevision: 0, DesignerID: int64Ptr(60), CurrentHandlerID: int64Ptr(70)}
	from, to := domain.ModuleStateInProgress, domain.ModuleStateClosedByAdmin
	admin := terminateActor(42, domain.AccessScopeGlobal)
	admin.EffectiveAccess.Sources[0].RoleCode = "super_admin"
	designer := terminateActor(60, domain.AccessScopeGlobal)
	designer.EffectiveAccess.Permissions[0] = domain.PermissionTaskUploadSource
	designer.EffectiveAccess.Sources[0].Permission = domain.PermissionTaskUploadSource
	designer.EffectiveAccess.Permissions = append(designer.EffectiveAccess.Permissions, domain.PermissionTaskView)
	viewGrant := designer.EffectiveAccess.Sources[0]
	viewGrant.Permission = domain.PermissionTaskView
	designer.EffectiveAccess.Sources = append(designer.EffectiveAccess.Sources, viewGrant)
	identity := restoreDesignerStub{user: &domain.User{ID: 60, Status: domain.UserStatusActive}, access: designer.EffectiveAccess}
	module := &domain.TaskModule{ID: 9, ModuleKey: domain.ModuleKeyDesign, State: to}
	modules := &restoreModuleStub{module: module}
	tasks := &restoreTaskStub{task: task}
	events := &restoreModuleEventsStub{}
	events.events = []*domain.TaskModuleEvent{{ID: 1, TaskModuleID: module.ID, ActorID: &admin.ID, EventType: domain.ModuleEventForciblyClosed, FromState: &from, ToState: &to}}
	svc := NewService(tasks, modules, events, cancelTxRunnerStub{})
	svc.EnableRestore(&restoreWorkflowStub{task: task}, &restoreHistoryStub{}, identity, identity)
	result, err := svc.Restore(context.Background(), task.ID, admin, RestoreRequest{Reason: "继续制作", ExpectedWorkflowRevision: int64Ptr(0)})
	if err != nil || result.TaskStatus != domain.TaskStatusInProgress || result.WorkflowRevision != 1 {
		t.Fatalf("restore: result=%+v error=%v", result, err)
	}
	if tasks.handler == nil || *tasks.handler != 60 || module.ClaimedBy == nil || *module.ClaimedBy != 60 {
		t.Fatal("workflow and design module must be assigned back to the eligible designer")
	}
}

func TestCanRestoreArchivedRequiresProvenTerminationOfAllModules(t *testing.T) {
	task := &domain.Task{ID: 19, CreatorID: 42, TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: domain.TaskStatusArchived}
	actor := terminateActor(42, domain.AccessScopeSelf)
	from, to := domain.ModuleStatePendingClaim, domain.ModuleStateForciblyClosed
	basic := &domain.TaskModule{ID: 1, ModuleKey: domain.ModuleKeyBasicInfo, State: to}
	design := &domain.TaskModule{ID: 2, ModuleKey: domain.ModuleKeyDesign, State: to}
	modules := []*domain.TaskModule{basic, design}
	events := []*domain.TaskModuleEvent{
		{ID: 7, TaskModuleID: 1, EventType: domain.ModuleEventTaskCancelled, ActorID: &actor.ID, FromState: &from, ToState: &to},
		{ID: 8, TaskModuleID: 2, EventType: domain.ModuleEventTaskCancelled, ActorID: &actor.ID, FromState: &from, ToState: &to},
	}
	if !CanRestore(task, actor, modules, events) {
		t.Fatal("archived termination with complete evidence must be eligible")
	}
	if CanRestore(task, actor, modules, events[:1]) {
		t.Fatal("missing design termination evidence must deny restore")
	}
	basic.State = domain.ModuleStateCompleted
	if CanRestore(task, actor, modules, events) {
		t.Fatal("archived completed workflow must never restore via termination")
	}
	basic.State = to
	events = append(events, &domain.TaskModuleEvent{ID: 9, TaskModuleID: 2, EventType: domain.ModuleEventReopened})
	if CanRestore(task, actor, modules, events) {
		t.Fatal("later restoration makes stale termination evidence ineligible")
	}
}

func TestRestoreDesignerWithoutScopedReadAccessReturnsToAssignment(t *testing.T) {
	task := &domain.Task{ID: 7, CreatorID: 20, TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: domain.TaskStatusCancelled, WorkflowRevision: 3, DesignerID: int64Ptr(60)}
	admin := terminateActor(42, domain.AccessScopeGlobal)
	admin.EffectiveAccess.Sources[0].RoleCode = "super_admin"
	from, to := domain.ModuleStateInProgress, domain.ModuleStateClosedByAdmin
	module := &domain.TaskModule{ID: 9, ModuleKey: domain.ModuleKeyDesign, State: to, ClaimedBy: int64Ptr(60)}
	events := &restoreModuleEventsStub{}
	events.events = []*domain.TaskModuleEvent{{ID: 1, TaskModuleID: module.ID, ActorID: &admin.ID, EventType: domain.ModuleEventForciblyClosed, FromState: &from, ToState: &to}}
	uploadOnly := terminateActor(60, domain.AccessScopeGlobal)
	uploadOnly.EffectiveAccess.Permissions[0] = domain.PermissionTaskUploadSource
	uploadOnly.EffectiveAccess.Sources[0].Permission = domain.PermissionTaskUploadSource
	identity := restoreDesignerStub{user: &domain.User{ID: 60, Status: domain.UserStatusActive}, access: uploadOnly.EffectiveAccess}
	svc := NewService(&restoreTaskStub{task: task}, &restoreModuleStub{module: module}, events, cancelTxRunnerStub{})
	svc.EnableRestore(&restoreWorkflowStub{task: task}, &restoreHistoryStub{}, identity, identity)
	got, err := svc.Restore(context.Background(), task.ID, admin, RestoreRequest{Reason: "继续制作", ExpectedWorkflowRevision: int64Ptr(3)})
	if err != nil || got.TaskStatus != domain.TaskStatusPendingAssign || task.DesignerID != nil || module.ClaimedBy != nil {
		t.Fatalf("read-ineligible designer should be cleared: %+v, %v, task=%+v, module=%+v", got, err, task, module)
	}
}
