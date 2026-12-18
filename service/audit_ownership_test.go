package service

import (
	"context"
	"sync"
	"testing"
	"workflow/domain"
	"workflow/repo"
)

func (r *prdTaskRepo) PendingAuditHandoverForUpdate(context.Context, repo.Tx, int64) (int64, error) {
	return 0, nil
}
func (r *prdTaskRepo) SetAuditOwner(_ context.Context, _ repo.Tx, task *domain.Task, owner *int64, _ int64, _ domain.ModuleEventType) error {
	r.tasks[task.ID].CurrentHandlerID = owner
	r.tasks[task.ID].WorkflowRevision++
	return nil
}

type auditSerialRunner struct{ mu sync.Mutex }

func (r *auditSerialRunner) RunInTx(ctx context.Context, fn func(repo.Tx) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return step04TxRunner{}.RunInTx(ctx, fn)
}

type pendingAuditRepo struct{ *prdTaskRepo }

func (r pendingAuditRepo) PendingAuditHandoverForUpdate(context.Context, repo.Tx, int64) (int64, error) {
	return 99, nil
}

func TestConcurrentAuditClaimAndRelease(t *testing.T) {
	task := auditHandoverTask(1, "RW", 1, domain.TaskStatusPendingAudit)
	task.WorkflowRevision = 1
	task.CurrentHandlerID = nil
	data := &prdTaskRepo{tasks: map[int64]*domain.Task{1: task}}
	events := &prdTaskEventRepo{}
	svc := NewAuditV7Service(data, &auditV7RepoStub{}, events, prdCodeRuleService{}, &auditSerialRunner{})
	ctx := func(id int64) context.Context { return auditHandoverTestActorContext(id, domain.RoleAuditA) }
	start := make(chan struct{})
	results := make(chan *domain.AppError, 16)
	for i := int64(1); i <= 16; i++ {
		go func(id int64) { <-start; results <- svc.ClaimAudit(ctx(id), 1) }(i)
	}
	close(start)
	conflicts := 0
	for i := 0; i < 16; i++ {
		if err := <-results; err != nil {
			if err.Code != domain.ErrCodeConflict {
				t.Fatal(err)
			}
			conflicts++
		}
	}
	if conflicts != 15 || len(events.events) != 1 || task.CurrentHandlerID == nil || task.WorkflowRevision != 2 {
		t.Fatalf("conflicts=%d events=%v task=%+v", conflicts, events.events, task)
	}
	owner := *task.CurrentHandlerID
	if err := svc.ClaimAudit(ctx(owner), 1); err != nil || len(events.events) != 1 {
		t.Fatal("duplicate claim", err)
	}
	release := AuditOwnerChange{Action: "release", ExpectedRevision: int64Ptr(2)}
	if err := svc.ChangeAuditOwner(ctx(20), 1, release); err == nil || err.Code != domain.ErrCodePermissionDenied {
		t.Fatal("released by peer", err)
	}
	if err := svc.ChangeAuditOwner(ctx(owner), 1, release); err != nil || task.CurrentHandlerID != nil {
		t.Fatal("release", err)
	}
	if err := svc.ClaimAudit(ctx(21), 1); err != nil {
		t.Fatal(err)
	}
	if err := svc.ChangeAuditOwner(ctx(owner), 1, release); err == nil || err.Code != domain.ErrCodeConflict || *task.CurrentHandlerID != 21 {
		t.Fatal("stale release", err)
	}
	task.CurrentHandlerID = nil
	pending := NewAuditV7Service(pendingAuditRepo{data}, &auditV7RepoStub{}, events, prdCodeRuleService{}, step04TxRunner{})
	if err := pending.ClaimAudit(ctx(22), 1); err == nil || err.Code != domain.ErrCodeConflict || task.CurrentHandlerID != nil {
		t.Fatal("stole handover", err)
	}
}
func TestAdminAuditReassign(t *testing.T) {
	task := auditHandoverTask(1, "RW", 2, domain.TaskStatusPendingAudit)
	task.WorkflowRevision = 4
	users := newIdentityUserRepo()
	users.users[3] = &domain.User{ID: 3, Status: domain.UserStatusActive}
	data := &prdTaskRepo{tasks: map[int64]*domain.Task{1: task}}
	events := &prdTaskEventRepo{}
	svc := NewAuditV7Service(data, &auditV7RepoStub{}, events, prdCodeRuleService{}, step04TxRunner{}, WithAuditV7ScopeUserRepo(users), WithAuditV8EffectiveAccessResolver(auditV8AccessResolverStub{byUser: map[int64]*domain.EffectiveAccess{3: auditV8EffectiveAccess(3, 99, domain.AccessScopeSelf)}}))
	access := auditV8EffectiveAccess(5, 88, domain.AccessScopeGlobal)
	access.Permissions = append(access.Permissions, domain.PermissionTaskAssign)
	access.Sources = append(access.Sources, domain.EffectiveAccessNote{RoleID: 88, Permission: domain.PermissionTaskAssign})
	ctx := domain.WithRequestActor(context.Background(), domain.RequestActor{ID: 5, EffectiveAccess: access})
	req := AuditOwnerChange{Action: "reassign", ExpectedRevision: int64Ptr(4), ToAuditorID: 3, Reason: "换班"}
	if err := svc.ChangeAuditOwner(ctx, 1, req); err == nil {
		t.Fatal("non-admin assigned")
	}
	access.Sources[len(access.Sources)-1].RoleCode = "super_admin"
	if err := svc.ChangeAuditOwner(ctx, 1, req); err != nil || *task.CurrentHandlerID != 3 || len(events.events) != 1 {
		t.Fatal("reassign", err)
	}
	if err := svc.ChangeAuditOwner(ctx, 1, AuditOwnerChange{Action: "release", ExpectedRevision: int64Ptr(5), Reason: "退回公池"}); err != nil || task.CurrentHandlerID != nil {
		t.Fatal("admin release", err)
	}
}
func TestAuditUploadRequiresOwner(t *testing.T) {
	ctx := taskAssetMutationTestContext()
	task := &domain.Task{ID: 1, TaskStatus: domain.TaskStatusPendingAudit}
	for _, owner := range []*int64{nil, int64Ptr(9)} {
		task.CurrentHandlerID = owner
		for _, kind := range []domain.TaskAssetType{domain.TaskAssetTypeDelivery, domain.TaskAssetTypeSource, domain.TaskAssetTypeDefaultStyle} {
			if err := authorizeV8TaskAssetMutation(ctx, task, kind); err == nil {
				t.Fatal("unauthorized upload", kind)
			}
		}
	}
}
