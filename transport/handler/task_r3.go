package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"workflow/domain"
	r3module "workflow/service/module_action"
	"workflow/service/task_cancel"
)

type moduleClaimReq struct {
	ConfirmPoolTeamCode string `json:"confirm_pool_team_code"`
}

type taskCancelReq struct {
	Reason                   string            `json:"reason" binding:"required"`
	Force                    bool              `json:"force"`
	ConfirmStarted           bool              `json:"confirm_started"`
	ExpectedWorkflowRevision *int64            `json:"expected_workflow_revision"`
	ExpectedHandlerID        *int64            `json:"expected_handler_id"`
	ExpectedStatus           domain.TaskStatus `json:"expected_status"`
}

func (h *TaskHandler) ModuleClaim(c *gin.Context) {
	if h.claimSvc == nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, "R3 claim service is not configured", nil))
		return
	}
	taskID, err := parseID(c)
	if err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "invalid task id", nil))
		return
	}
	var req moduleClaimReq
	_ = c.ShouldBindJSON(&req)
	actor, _ := domain.RequestActorFromContext(c.Request.Context())
	dec := h.claimSvc.Claim(c.Request.Context(), actor, taskID, c.Param("module_key"), req.ConfirmPoolTeamCode)
	if !dec.OK {
		respondModuleDecision(c, dec.DenyCode, dec.Message)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": gin.H{"task_id": taskID, "module_key": c.Param("module_key"), "action": "claimed"}})
}

func (h *TaskHandler) ModuleAction(c *gin.Context) {
	if h.moduleSvc == nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, "R3 module service is not configured", nil))
		return
	}
	taskID, err := parseID(c)
	if err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "invalid task id", nil))
		return
	}
	var raw json.RawMessage
	_ = c.ShouldBindJSON(&raw)
	actor, _ := domain.RequestActorFromContext(c.Request.Context())
	dec := h.moduleSvc.Apply(c.Request.Context(), r3module.ActionRequest{
		Actor: actor, TaskID: taskID, ModuleKey: c.Param("module_key"), Action: c.Param("action"), Payload: raw,
	})
	if !dec.OK {
		respondModuleDecision(c, dec.DenyCode, dec.Message)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": gin.H{"task_id": taskID, "module_key": c.Param("module_key"), "action": c.Param("action")}})
}

func (h *TaskHandler) CancelR3(c *gin.Context) {
	if h.cancelSvc == nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, "R3 cancel service is not configured", nil))
		return
	}
	taskID, err := parseID(c)
	if err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "invalid task id", nil))
		return
	}
	var req taskCancelReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, err.Error(), nil))
		return
	}
	actor, _ := domain.RequestActorFromContext(c.Request.Context())
	dec := h.cancelSvc.Cancel(c.Request.Context(), task_cancel.Request{
		Actor: actor, TaskID: taskID, Reason: req.Reason, Force: req.Force, ConfirmStarted: req.ConfirmStarted,
		ExpectedWorkflowRevision: req.ExpectedWorkflowRevision, ExpectedHandlerID: req.ExpectedHandlerID, ExpectedStatus: req.ExpectedStatus,
	})
	if !dec.OK {
		respondModuleDecision(c, dec.DenyCode, dec.Message)
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"data": gin.H{"task_id": taskID, "cancelled": true, "force": req.Force}})
}

func (h *TaskHandler) RestoreCancelledTask(c *gin.Context) {
	taskID, err := parseID(c)
	if err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "invalid task id", nil))
		return
	}
	var request task_cancel.RestoreRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInvalidRequest, "请填写恢复原因。", nil))
		return
	}
	if h.cancelSvc == nil {
		respondError(c, domain.NewAppError(domain.ErrCodeInternalError, "任务恢复暂不可用。", nil))
		return
	}
	result, appErr := h.cancelSvc.Restore(c.Request.Context(), taskID, requestActor(c), request)
	if appErr != nil {
		respondError(c, appErr)
		return
	}
	respondOK(c, domain.RestoreTaskResult{TaskStatus: result.TaskStatus, WorkflowRevision: result.WorkflowRevision})
}

func respondModuleDecision(c *gin.Context, code, message string) {
	status := http.StatusForbidden
	switch code {
	case domain.DenyModuleClaimConflict, domain.ErrCodeInvalidStateTransition, "task_already_claimed", task_cancel.ConfirmStartedRequired:
		status = http.StatusConflict
	case "task_not_found":
		status = http.StatusNotFound
	case domain.ErrCodeReasonRequired, domain.ErrCodeInvalidRequest:
		status = http.StatusBadRequest
	case domain.ErrCodeInternalError:
		status = http.StatusInternalServerError
	}
	if message == "" {
		message = code
	}
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message, "trace_id": c.GetString("trace_id")}})
}
