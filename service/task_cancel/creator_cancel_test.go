package task_cancel

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"workflow/domain"
	"workflow/repo"
)

func confirmed(t *domain.Task, actor domain.RequestActor) Request {
	return Request{Actor: actor, TaskID: t.ID, Reason: "客户撤单", ConfirmStarted: true, ExpectedWorkflowRevision: int64Ptr(t.WorkflowRevision), ExpectedHandlerID: int64Ptr(handlerID(t)), ExpectedStatus: t.TaskStatus}
}

type cancelInbox map[int64]int

func (n cancelInbox) CreateNotification(_ context.Context, _ repo.Tx, id int64, kind domain.NotificationType, payload json.RawMessage) (*domain.Notification, error) {
	if kind != domain.NotificationTypeTaskCancelled || !strings.Contains(string(payload), "客户撤单") {
		panic("wrong cancellation message")
	}
	n[id]++
	return nil, nil
}

func TestCreatorTerminationMatrix(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status domain.TaskStatus
		kind   domain.TaskType
		owner  int64
		module string
		state  domain.ModuleState
	}{
		{"design", domain.TaskStatusInProgress, domain.TaskTypeNewProductDevelopment, 262, domain.ModuleKeyDesign, domain.ModuleStateInProgress},
		{"assigned", domain.TaskStatusAssigned, domain.TaskTypeOriginalProductDevelopment, 262, domain.ModuleKeyDesign, domain.ModuleStatePendingClaim},
		{"retouch", domain.TaskStatusInProgress, domain.TaskTypeRetouchTask, 262, domain.ModuleKeyRetouch, domain.ModuleStateInProgress},
		{"custom", domain.TaskStatusBlocked, domain.TaskTypeCustomerCustomization, 262, domain.ModuleKeyCustomization, domain.ModuleStateSubmitted},
		{"review", domain.TaskStatusPendingAudit, domain.TaskTypeNewProductDevelopment, 270, domain.ModuleKeyAudit, domain.ModuleStateInProgress},
		{"unclaimed", domain.TaskStatusPendingAudit, domain.TaskTypeNewProductDevelopment, 0, domain.ModuleKeyAudit, domain.ModuleStatePendingClaim},
		{"legacy missing modules", domain.TaskStatusInProgress, domain.TaskTypeNewProductDevelopment, 0, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			task := &domain.Task{ID: 12664, TaskNo: "RW-TEST-11974", SKUCode: "SKU-KEEP", CreatorID: 319, DesignerID: int64Ptr(262), TaskType: tc.kind, TaskStatus: tc.status}
			if tc.owner != 0 {
				task.CurrentHandlerID = int64Ptr(tc.owner)
			}
			actor := terminateActor(319, domain.AccessScopeSelf)
			tasks := &cancelTaskRepoStub{task: task}
			modules := &cancelModuleRepoStub{}
			if tc.module != "" {
				modules.modules = []*domain.TaskModule{{ID: 1, TaskID: task.ID, ModuleKey: tc.module, State: tc.state, ClaimedBy: task.CurrentHandlerID}}
			}
			events := &cancelModuleEventRepoStub{}
			inbox := cancelInbox{}
			svc := NewService(tasks, modules, events, cancelTxRunnerStub{})
			svc.SetNotifications(inbox)
			if !CanTerminate(actor, task.AccessSubject(), task.TaskStatus) {
				t.Fatal("creator action missing")
			}
			req := confirmed(task, actor)
			req.ConfirmStarted = false
			if got := svc.Cancel(context.Background(), req); got.OK || got.DenyCode != ConfirmStartedRequired || tasks.updatedStatus != "" || len(inbox) > 0 || len(events.events) > 0 {
				t.Fatalf("first request: %+v", got)
			}
			req.Force = true
			if got := svc.Cancel(context.Background(), req); got.OK || got.DenyCode != domain.ErrCodePermissionDenied {
				t.Fatalf("force escalation: %+v", got)
			}
			req.Force = false
			req.ConfirmStarted = true
			if got := svc.Cancel(context.Background(), req); !got.OK {
				t.Fatalf("creator retry: %+v", got)
			}
			if task.TaskStatus != domain.TaskStatusCancelled || task.SKUCode != "SKU-KEEP" || task.TaskNo != "RW-TEST-11974" || inbox[262] != 1 || inbox[319] != 0 || inbox[270] != map[bool]int{true: 1}[tc.owner == 270] {
				t.Fatal(task, inbox)
			}
			if tc.module != "" {
				if len(events.events) != 1 || events.events[0].EventType != domain.ModuleEventTaskCancelled || *events.events[0].ToState != domain.ModuleStateForciblyClosed || *events.events[0].ActorID != 319 {
					t.Fatal(events.events)
				}
			}
			if got := svc.Cancel(context.Background(), req); got.OK || inbox[262] != 1 {
				t.Fatal("replayed termination", got, inbox)
			}
		})
	}
}

func TestCreatorTerminationRejectsStaleOrUnauthorizedRequests(t *testing.T) {
	task := &domain.Task{ID: 12664, CreatorID: 319, RequesterID: int64Ptr(201), DesignerID: int64Ptr(262), CurrentHandlerID: int64Ptr(262), TaskType: domain.TaskTypeNewProductDevelopment, TaskStatus: domain.TaskStatusInProgress, OwnerDepartmentID: int64Ptr(6)}
	actor := terminateActor(319, domain.AccessScopeSelf)
	for _, user := range []domain.RequestActor{
		terminateActor(201, domain.AccessScopeGlobal), terminateActor(262, domain.AccessScopeSelf), terminateActor(100, domain.AccessScopeGlobal),
		{ID: 319, Roles: []domain.Role{domain.RoleSuperAdmin}},
		terminateActorWithSubject(319, domain.AccessScopeSelectedOrg, domain.AccessScopeSubject{SubjectType: domain.AccessSubjectDepartment, SubjectID: 17}),
		adminTerminator(terminateActorWithSubject(100, domain.AccessScopeSelectedOrg, domain.AccessScopeSubject{SubjectType: domain.AccessSubjectDepartment, SubjectID: 17}), "department_admin"),
	} {
		for _, status := range []domain.TaskStatus{domain.TaskStatusInProgress, domain.TaskStatusPendingAssign} {
			task.TaskStatus = status
			if CanTerminate(user, task.AccessSubject(), status) {
				t.Fatalf("action granted to %d", user.ID)
			}
			for _, force := range []bool{false, true} {
				req := confirmed(task, user)
				req.Force = force
				req.ConfirmStarted = !force
				if err := checkCancelPermission(req, task, nil); err == nil {
					t.Fatalf("unauthorized %+v", req)
				}
			}
		}
	}
	task.TaskStatus = domain.TaskStatusInProgress
	requests := []Request{}
	for _, modify := range []func(*Request){
		func(r *Request) { r.ExpectedStatus = domain.TaskStatusAssigned },
		func(r *Request) { r.ExpectedHandlerID = int64Ptr(77) },
		func(r *Request) { r.ExpectedWorkflowRevision = int64Ptr(42) },
		func(r *Request) { r.ExpectedWorkflowRevision = nil },
		func(r *Request) { r.ExpectedHandlerID = nil },
		func(r *Request) { r.ExpectedStatus = "" },
		func(r *Request) { r.Force = true },
		func(r *Request) { r.Reason = "  " },
		func(r *Request) { r.Reason = strings.Repeat("字", 501) },
	} {
		req := confirmed(task, actor)
		modify(&req)
		requests = append(requests, req)
	}
	tasks := &cancelTaskRepoStub{task: task}
	svc := NewService(tasks, &cancelModuleRepoStub{}, &cancelModuleEventRepoStub{}, cancelTxRunnerStub{})
	for _, req := range requests {
		if result := svc.Cancel(context.Background(), req); result.OK || tasks.updatedStatus != "" {
			t.Fatal("invalid request accepted", req)
		}
	}
	for _, state := range []domain.TaskStatus{domain.TaskStatusCompleted, domain.TaskStatusCancelled, domain.TaskStatusArchived} {
		task.TaskStatus = state
		for _, a := range []domain.RequestActor{actor, adminTerminator(terminateActor(44, domain.AccessScopeGlobal), "super_admin")} {
			if CanTerminate(a, task.AccessSubject(), state) {
				t.Fatal(state)
			}
			if d := svc.Cancel(context.Background(), Request{TaskID: task.ID, Reason: "客户撤单", Actor: a, Force: a.ID != 319}); d.OK || d.DenyCode != domain.ErrCodeInvalidStateTransition {
				t.Fatal(state, d)
			}
		}
	}
}

type changedCancelTask struct {
	*cancelTaskRepoStub
	locked *domain.Task
}

func (r *changedCancelTask) GetByIDForUpdate(context.Context, repo.Tx, int64) (*domain.Task, error) {
	return r.locked, nil
}

func TestCancelRechecksOwnerStateAndScopeUnderLock(t *testing.T) {
	for _, change := range []func(*domain.Task){
		func(t *domain.Task) { t.CreatorID = 301 },
		func(t *domain.Task) { t.CurrentHandlerID = int64Ptr(202) },
		func(t *domain.Task) { t.OwnerDepartmentID = int64Ptr(2) },
		func(t *domain.Task) { t.TaskStatus = domain.TaskStatusCompleted },
		func(t *domain.Task) { t.WorkflowRevision++ },
	} {
		task := &domain.Task{ID: 7, TaskStatus: domain.TaskStatusInProgress, CreatorID: 319, CurrentHandlerID: int64Ptr(262), OwnerDepartmentID: int64Ptr(6)}
		locked := *task
		change(&locked)
		tasks := &changedCancelTask{&cancelTaskRepoStub{task: task}, &locked}
		actor := terminateActorWithSubject(319, domain.AccessScopeSelectedOrg, domain.AccessScopeSubject{SubjectType: domain.AccessSubjectDepartment, SubjectID: 6})
		ev := &cancelModuleEventRepoStub{}
		svc := NewService(tasks, &cancelModuleRepoStub{}, ev, cancelTxRunnerStub{})
		svc.EnableRestore(&restoreWorkflowStub{task: &locked}, &restoreHistoryStub{}, nil, nil)
		if got := svc.Cancel(context.Background(), confirmed(task, actor)); got.OK || tasks.updatedStatus != "" || len(ev.events) > 0 {
			t.Fatal(got)
		}
	}
}

func TestCreatorCancellationAllowsNormalRestoreWithoutAdminForce(t *testing.T) {
	task := &domain.Task{ID: 9, TaskNo: "T-9", SKUCode: "SKU-9", TaskStatus: domain.TaskStatusInProgress, TaskType: domain.TaskTypeNewProductDevelopment, CreatorID: 319, DesignerID: int64Ptr(262), CurrentHandlerID: int64Ptr(262)}
	actor := terminateActor(319, domain.AccessScopeSelf)
	m := &domain.TaskModule{TaskID: 9, ID: 2, ModuleKey: domain.ModuleKeyDesign, State: domain.ModuleStateInProgress}
	modules := &cancelModuleRepoStub{modules: []*domain.TaskModule{m}}
	ev := &cancelModuleEventRepoStub{}
	svc := NewService(&cancelTaskRepoStub{task: task}, modules, ev, cancelTxRunnerStub{})
	if got := svc.Cancel(context.Background(), confirmed(task, actor)); !got.OK {
		t.Fatal(got)
	}
	m.State = modules.closedState
	if !CanRestore(task, actor, modules.modules, ev.events) || CanRestore(task, terminateActor(262, domain.AccessScopeGlobal), modules.modules, ev.events) {
		t.Fatal("restore leaked to non-operator or is missing for creator")
	}
}

func TestTerminationUsesTheGrantForThisTypeAndRole(t *testing.T) {
	task := &domain.Task{ID: 91, TaskStatus: domain.TaskStatusInProgress, CreatorID: 319, OwnerDepartmentID: int64Ptr(6), TaskType: domain.TaskTypeNewProductDevelopment}
	owner := terminateActor(319, domain.AccessScopeSelf)
	owner.EffectiveAccess.Sources[0].TaskTypes = []string{"retouch_task"}
	if CanTerminate(owner, task.AccessSubject(), task.TaskStatus) {
		t.Fatal("type-restricted creator may not cancel other types")
	}
	mixed := terminateActor(10, domain.AccessScopeGlobal)
	mixed.EffectiveAccess.Assignments = append(mixed.EffectiveAccess.Assignments, domain.AccessAssignment{RoleID: 2, RoleCode: "department_admin", ScopeMode: domain.AccessScopeSelectedOrg, Subjects: []domain.AccessScopeSubject{{SubjectType: domain.AccessSubjectDepartment, SubjectID: 9}}})
	mixed.EffectiveAccess.Sources = append(mixed.EffectiveAccess.Sources, domain.EffectiveAccessNote{RoleID: 2, RoleCode: "department_admin", Permission: domain.PermissionTaskTerminate})
	if CanTerminate(mixed, task.AccessSubject(), task.TaskStatus) {
		t.Fatal("a global operations grant cannot extend an admin grant outside its department")
	}
	if d := checkCancelPermission(Request{Actor: mixed, Force: true}, task, nil); d == nil {
		t.Fatal("mixed grants authorized force")
	}
}
