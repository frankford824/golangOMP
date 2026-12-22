package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"workflow/domain"
	"workflow/repo"
	"workflow/service/task_cancel"
)

type noLegacyModules struct{ repo.TaskModuleRepo }

func (noLegacyModules) ListByTask(context.Context, int64) ([]*domain.TaskModule, error) {
	return nil, nil
}
func (noLegacyModules) CloseOpenModules(context.Context, repo.Tx, int64, domain.ModuleState) ([]*domain.TaskModule, error) {
	return nil, nil
}

// Reproduce a creator cancelling a job assigned to somebody else, including
// an older job at revision zero without a module row.
func TestCancelR3CreatorConfirmationAndReplay(t *testing.T) {
	designer := int64(262)
	task := &domain.Task{ID: 12664, CreatorID: 319, DesignerID: &designer, CurrentHandlerID: &designer, TaskStatus: domain.TaskStatusInProgress, TaskType: domain.TaskTypeNewProductDevelopment}
	svc := task_cancel.NewService(&routeTaskRepo{tasks: map[int64]*domain.Task{12664: task}}, noLegacyModules{}, nil, routeTxRunner{})
	h := &TaskHandler{cancelSvc: svc}
	actor := domain.RequestActor{ID: 319, EffectiveAccess: &domain.EffectiveAccess{
		UserID: 319, Permissions: []domain.PermissionCode{domain.PermissionTaskTerminate},
		Assignments: []domain.AccessAssignment{{UserID: 319, RoleID: 8, RoleCode: "operations", ScopeMode: domain.AccessScopeSelf}},
		Sources:     []domain.EffectiveAccessNote{{RoleID: 8, RoleCode: "operations", Permission: domain.PermissionTaskTerminate}},
	}}
	call := func(payload string, status int, contains string) {
		t.Helper()
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "id", Value: "12664"}}
		c.Request = httptest.NewRequest(http.MethodPost, "/v1/tasks/12664/cancel", strings.NewReader(payload)).WithContext(domain.WithRequestActor(context.Background(), actor))
		c.Request.Header.Set("Content-Type", "application/json")
		h.CancelR3(c)
		if w.Code != status || !strings.Contains(w.Body.String(), contains) {
			t.Fatalf("status %d: %s", w.Code, w.Body.String())
		}
	}
	call(`{"reason":"1","force":false}`, 409, "task_creator_confirmation_required")
	call(`{"reason":"1","force":true}`, 403, "PERMISSION_DENIED")
	call(`{"reason":"1","confirm_started":true}`, 400, "INVALID_REQUEST")
	call(`{"reason":"1","confirm_started":true,"expected_status":"InProgress","expected_handler_id":88,"expected_workflow_revision":0}`, 409, "INVALID_STATE_TRANSITION")
	if task.TaskStatus != domain.TaskStatusInProgress {
		t.Fatal(task.TaskStatus)
	}
	const confirmation = `{"reason":"1","force":false,"confirm_started":true,"expected_status":"InProgress","expected_handler_id":262,"expected_workflow_revision":0}`
	call(confirmation, 202, `"force":false`)
	if task.TaskStatus != domain.TaskStatusCancelled {
		t.Fatal(task.TaskStatus)
	}
	call(confirmation, 409, "INVALID_STATE_TRANSITION")
}
