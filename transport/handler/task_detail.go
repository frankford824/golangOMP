package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"workflow/domain"
	"workflow/service/task_aggregator"
	"workflow/service/task_cancel"
)

type TaskDetailHandler struct {
	r3Svc      *task_aggregator.DetailService
	restoreSvc *task_cancel.Service
}

func NewTaskDetailHandler(r3Svc *task_aggregator.DetailService) *TaskDetailHandler {
	return &TaskDetailHandler{r3Svc: r3Svc}
}

func (h *TaskDetailHandler) SetTaskRestoreService(svc *task_cancel.Service) {
	h.restoreSvc = svc
}

// GetByTaskID handles GET /v1/tasks/:id/detail
// 返回 V1.1-A1 fast-path 5 段 schema(task / task_detail / modules / events / reference_file_refs).
func (h *TaskDetailHandler) GetByTaskID(c *gin.Context) {
	taskID, err := parseID(c)
	if err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "invalid task id", nil))
		return
	}
	if h.r3Svc == nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, "task detail aggregate service not configured", nil))
		return
	}
	aggregate, err := h.r3Svc.Get(c.Request.Context(), taskID)
	if err != nil {
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			respondError(c, appErr)
			return
		}
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, err.Error(), nil))
		return
	}
	if aggregate == nil {
		respondError(c, domain.ErrNotFound)
		return
	}
	var detail *task_aggregator.Detail = aggregate
	if detail.Task != nil {
		detail.Task.WorkflowContractVersion = 2
		detail.Task.AllowedActions = v8AllowedTaskActions(
			requestActor(c),
			detail.Task.TaskType,
			detail.Task.TaskStatus,
			detail.Task.AccessSubject(),
		)
		if task_cancel.IsRestoreCandidate(detail.Task.TaskStatus) {
			modules := make([]*domain.TaskModule, 0, len(detail.Modules))
			for _, item := range detail.Modules {
				modules = append(modules, item.TaskModule)
			}
			if h.restoreSvc.CanRestoreTask(c.Request.Context(), detail.Task, requestActor(c), modules) {
				detail.Task.AllowedActions = append(detail.Task.AllowedActions, "task.restore")
			}
		}
	}
	respondOK(c, detail)
}
