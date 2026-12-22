package service

import (
	"context"
	"sort"
	"strings"

	"workflow/domain"
	"workflow/repo"
)

func (s *taskService) listTasks(ctx context.Context, filter TaskFilter) ([]*domain.TaskListItem, domain.PaginationMeta, *domain.AppError) {
	normalized, appErr := normalizeTaskFilter(filter)
	if appErr != nil {
		return nil, domain.PaginationMeta{}, appErr
	}

	repoFilter := taskFilterToRepoTaskListFilter(normalized, normalized.Page, normalized.PageSize, mainTaskReadScope(ctx))
	items, total, err := s.taskRepo.List(ctx, repoFilter)
	if err != nil {
		return nil, domain.PaginationMeta{}, infraError("list tasks", err)
	}
	items = hydrateTaskListItems(items)
	return items, buildPaginationMeta(normalized.Page, normalized.PageSize, total), nil
}

func (s *taskService) TaskNodeCounts(ctx context.Context, filter TaskFilter) (map[string]int64, *domain.AppError) {
	normalized, appErr := normalizeTaskFilter(filter)
	if appErr != nil {
		return nil, appErr
	}
	counter, ok := s.taskRepo.(interface {
		TaskNodeCounts(context.Context, repo.TaskListFilter) (map[string]int64, error)
	})
	if !ok {
		return nil, domain.NewAppError(domain.ErrCodeInternalError, "task node counts unavailable", nil)
	}
	counts, err := counter.TaskNodeCounts(ctx, taskFilterToRepoTaskListFilter(normalized, 1, 1, mainTaskReadScope(ctx)))
	if err != nil {
		return nil, infraError("count task nodes", err)
	}
	return counts, nil
}

func mainTaskReadScope(ctx context.Context) *DataScope {
	actor, ok := domain.RequestActorFromContext(ctx)
	if !ok {
		// Internal callers and repository-focused tests do not carry an HTTP
		// identity. Public routes always inject an effective-access actor.
		return &DataScope{ViewAll: true}
	}
	access := domain.ResourceGroupAccessFilterForActor(actor, domain.PermissionTaskView)
	scope := &DataScope{ViewAll: access.Global}
	if access.Self && actor.ID > 0 {
		scope.UserIDs = []int64{actor.ID}
	}
	scope.DepartmentIDs = append([]int64(nil), access.DepartmentIDs...)
	scope.TeamIDs = append([]int64(nil), access.TeamIDs...)
	return scope
}

func normalizeTaskFilter(filter TaskFilter) (TaskFilter, *domain.AppError) {
	invalid := func(msg string) (TaskFilter, *domain.AppError) {
		return TaskFilter{}, domain.NewAppError(domain.ErrCodeInvalidRequest, msg, nil)
	}
	if filter.PersonID == nil && filter.PersonRole != "" {
		return invalid("请先选择人员。")
	}
	if filter.PersonID != nil {
		if *filter.PersonID <= 0 {
			return invalid("人员无效。")
		}
		switch filter.PersonRole {
		case "":
			filter.PersonRole = "related"
		case "related", "handler", "creator", "designer", "auditor", "audit_history", "approved", "returned", "released", "handover_from", "handover_to", "custom_review", "submitted", "uploaded", "post_close", "reopened", "assigned", "updated", "warehouse", "procurement", "cancelled", "restored":
		default:
			return invalid("人员范围无效。")
		}
		differentPerson := func(id *int64) bool { return id != nil && *id != *filter.PersonID }
		switch filter.PersonRole {
		case "creator":
			if differentPerson(filter.CreatorID) {
				return invalid("两个创建人条件不能指定不同人员。")
			}
		case "designer":
			if differentPerson(filter.DesignerID) {
				return invalid("两个设计师条件不能指定不同人员。")
			}
		case "handler", "auditor":
			if differentPerson(filter.AuditorID) {
				return invalid("当前审核人与当前处理人必须一致。")
			}
			if filter.AuditState == domain.TaskAuditUnclaimed || filter.AuditState == domain.TaskAuditHandover {
				return invalid("待领取和交班待接手的任务没有当前审核人。")
			}
		}
	}
	if filter.DesignerEmpty != nil && *filter.DesignerEmpty && (filter.DesignerID != nil || filter.PersonRole == "designer") {
		return invalid("未指派任务不能同时指定设计师。")
	}
	if len(filter.Nodes) > 0 {
		if len(filter.Statuses) > 0 || filter.AuditState != "" || filter.AuditorID != nil {
			return invalid("精确节点不能与旧版状态条件混用。")
		}
		for _, node := range filter.Nodes {
			switch node {
			case "Draft", "PendingAssign", "Assigned", "design", "retouch", "unclaimed", "claimed", "handover", "Completed", "Archived", "Cancelled", "Blocked", "other":
			default:
				return invalid("任务节点无效。")
			}
		}
	}
	if filter.AuditorID != nil {
		if *filter.AuditorID <= 0 || (filter.AuditState != "" && filter.AuditState != domain.TaskAuditClaimed) {
			return TaskFilter{}, domain.NewAppError(domain.ErrCodeInvalidRequest, "请选择审核中的有效审核人。", nil)
		}
		filter.AuditState = domain.TaskAuditClaimed
	}
	switch filter.AuditState {
	case "":
		return filter, nil
	case domain.TaskAuditUnclaimed, domain.TaskAuditClaimed, domain.TaskAuditHandover:
		if len(filter.Statuses) > 0 && !containsTaskStatus(filter.Statuses, domain.TaskStatusPendingAudit) {
			return TaskFilter{}, domain.NewAppError(domain.ErrCodeInvalidRequest, "审核筛选仅适用于审核节点。", nil)
		}
		filter.Statuses = []domain.TaskStatus{domain.TaskStatusPendingAudit}
	default:
		return TaskFilter{}, domain.NewAppError(domain.ErrCodeInvalidRequest, "审核领取状态无效。", nil)
	}
	return filter, nil
}

func taskFilterToRepoTaskListFilter(filter TaskFilter, page, pageSize int, scope *DataScope) repo.TaskListFilter {
	repoFilter := repo.TaskListFilter{
		TaskListSelection:         filter.TaskListSelection,
		TaskQueryFilterDefinition: filter.TaskQueryFilterDefinition,
		CreatorID:                 filter.CreatorID,
		MineActorID:               filter.MineActorID,
		AuditState:                filter.AuditState,
		CurrentHandlerID:          filter.AuditorID,
		DesignerID:                filter.DesignerID,
		DesignerEmpty:             filter.DesignerEmpty,
		Overdue:                   filter.Overdue,
		OperationalBucket:         filter.OperationalBucket,
		CreatedFrom:               filter.CreatedFrom,
		CreatedTo:                 filter.CreatedTo,
		Keyword:                   filter.Keyword,
		NameOnly:                  filter.NameOnly,
		Sort:                      filter.Sort,
		Page:                      page,
		PageSize:                  pageSize,
	}
	return applyTaskOrgVisibilityScope(repoFilter, scope)
}

func hydrateTaskListItems(items []*domain.TaskListItem) []*domain.TaskListItem {
	if items == nil {
		return []*domain.TaskListItem{}
	}
	for _, item := range items {
		if item == nil {
			continue
		}
		applyTaskListItemReadModelOrgOwnership(item)
		if selection := buildTaskProductSelectionSummaryFromListItem(item); selection != nil {
			item.ProductSelection = selection
		}
	}
	return items
}

func matchesTaskFilter(item *domain.TaskListItem, filter TaskFilter) bool {
	if item == nil {
		return false
	}
	if len(filter.Statuses) > 0 && !containsTaskStatus(filter.Statuses, item.TaskStatus) {
		return false
	}
	if len(filter.Priorities) > 0 && !containsTaskPriority(filter.Priorities, item.Priority) {
		return false
	}
	if len(filter.TaskTypes) > 0 && !containsTaskType(filter.TaskTypes, item.TaskType) {
		return false
	}
	if len(filter.SourceModes) > 0 && !containsTaskSourceMode(filter.SourceModes, item.SourceMode) {
		return false
	}
	if len(filter.BusinessLanes) > 0 && !containsBusinessLane(filter.BusinessLanes, item.BusinessLane) {
		return false
	}
	if len(filter.OwnerDepartments) > 0 && !containsTaskOwnerDepartment(filter.OwnerDepartments, item.OwnerDepartment) {
		return false
	}
	if len(filter.OwnerOrgTeams) > 0 && !containsTaskOwnerOrgTeam(filter.OwnerOrgTeams, item.OwnerOrgTeam) {
		return false
	}
	if filter.DesignerEmpty != nil && *filter.DesignerEmpty {
		if item.DesignerID != nil && *item.DesignerID > 0 {
			return false
		}
	}
	if filter.CreatedFrom != nil && item.CreatedAt.Before(*filter.CreatedFrom) {
		return false
	}
	if filter.CreatedTo != nil && item.CreatedAt.After(*filter.CreatedTo) {
		return false
	}
	return true
}

func containsTaskOwnerDepartment(values []string, target string) bool {
	for _, value := range values {
		if domain.OrgDepartmentsEquivalent(value, target) || strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func containsTaskOwnerOrgTeam(values []string, target string) bool {
	for _, value := range values {
		if domain.OrgTeamsEquivalent(value, target) || strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func paginateTaskListItems(items []*domain.TaskListItem, page, pageSize int) ([]*domain.TaskListItem, domain.PaginationMeta) {
	pagination := buildPaginationMeta(page, pageSize, int64(len(items)))
	start := (pagination.Page - 1) * pagination.PageSize
	if start > len(items) {
		start = len(items)
	}
	end := start + pagination.PageSize
	if end > len(items) {
		end = len(items)
	}
	pageItems := make([]*domain.TaskListItem, 0, end-start)
	pageItems = append(pageItems, items[start:end]...)
	return pageItems, pagination
}

func sortTaskListItems(items []*domain.TaskListItem) {
	sort.Slice(items, func(i, j int) bool {
		if items[i].UpdatedAt.Equal(items[j].UpdatedAt) {
			return items[i].ID > items[j].ID
		}
		return items[i].UpdatedAt.After(items[j].UpdatedAt)
	})
}

func containsTaskPriority(values []domain.TaskPriority, want domain.TaskPriority) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsTaskStatus(values []domain.TaskStatus, want domain.TaskStatus) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsTaskType(values []domain.TaskType, want domain.TaskType) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsTaskSourceMode(values []domain.TaskSourceMode, want domain.TaskSourceMode) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func containsBusinessLane(values []domain.TaskBusinessLane, want domain.TaskBusinessLane) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
