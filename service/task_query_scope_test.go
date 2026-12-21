package service

import (
	"context"
	"reflect"
	"testing"

	"workflow/domain"
	"workflow/repo"
)

type taskFilterOptionsScopeRepo struct {
	repo.TaskRepo
	filter repo.TaskListFilter
}

func (r *taskFilterOptionsScopeRepo) ListFilterOptions(_ context.Context, filter repo.TaskListFilter) (*domain.TaskFilterOptions, error) {
	r.filter = filter
	return &domain.TaskFilterOptions{}, nil
}

func TestMainTaskReadScopeUsesExplicitStableOrganizationIDs(t *testing.T) {
	departmentID := int64(31)
	teamID := int64(42)
	roleID := int64(7)
	actor := domain.RequestActor{
		ID:           99,
		DepartmentID: &departmentID,
		TeamID:       &teamID,
		EffectiveAccess: &domain.EffectiveAccess{
			Permissions: []domain.PermissionCode{domain.PermissionTaskView},
			Assignments: []domain.AccessAssignment{
				{RoleID: roleID, ScopeMode: domain.AccessScopeSelf},
				{RoleID: roleID, ScopeMode: domain.AccessScopeOwnDepartment},
				{RoleID: roleID, ScopeMode: domain.AccessScopeOwnTeam},
			},
			Sources: []domain.EffectiveAccessNote{{RoleID: roleID, Permission: domain.PermissionTaskView}},
		},
	}

	scope := mainTaskReadScope(domain.WithRequestActor(context.Background(), actor))
	if scope.ViewAll {
		t.Fatal("ViewAll = true, want false")
	}
	if !reflect.DeepEqual(scope.UserIDs, []int64{actor.ID}) {
		t.Fatalf("UserIDs = %v", scope.UserIDs)
	}
	if !reflect.DeepEqual(scope.DepartmentIDs, []int64{departmentID}) {
		t.Fatalf("DepartmentIDs = %v", scope.DepartmentIDs)
	}
	if !reflect.DeepEqual(scope.TeamIDs, []int64{teamID}) {
		t.Fatalf("TeamIDs = %v", scope.TeamIDs)
	}
}

func TestMainTaskReadScopeFailsClosedWithoutExplicitTaskView(t *testing.T) {
	actor := domain.RequestActor{ID: 99, Roles: []domain.Role{domain.RoleAdmin}}
	scope := mainTaskReadScope(domain.WithRequestActor(context.Background(), actor))
	if scope.ViewAll || len(scope.UserIDs) != 0 || len(scope.DepartmentIDs) != 0 || len(scope.TeamIDs) != 0 {
		t.Fatalf("scope unexpectedly grants access: %+v", scope)
	}
}

func TestListFilterOptionsUsesSameStableScopeAsTaskList(t *testing.T) {
	departmentID := int64(31)
	teamID := int64(42)
	roleID := int64(7)
	actor := domain.RequestActor{
		ID:           99,
		DepartmentID: &departmentID,
		TeamID:       &teamID,
		EffectiveAccess: &domain.EffectiveAccess{
			Permissions: []domain.PermissionCode{domain.PermissionTaskView},
			Assignments: []domain.AccessAssignment{
				{RoleID: roleID, ScopeMode: domain.AccessScopeSelf},
				{RoleID: roleID, ScopeMode: domain.AccessScopeOwnDepartment},
				{RoleID: roleID, ScopeMode: domain.AccessScopeOwnTeam},
			},
			Sources: []domain.EffectiveAccessNote{{RoleID: roleID, Permission: domain.PermissionTaskView}},
		},
	}
	repository := &taskFilterOptionsScopeRepo{}
	svc := &taskService{taskRepo: repository}

	options, appErr := svc.ListFilterOptions(domain.WithRequestActor(context.Background(), actor))
	if appErr != nil {
		t.Fatalf("ListFilterOptions() error = %+v", appErr)
	}
	if options == nil || options.Creators == nil || options.Designers == nil || options.Auditors == nil || options.OwnerDepartments == nil || options.OwnerTeams == nil {
		t.Fatalf("ListFilterOptions() did not normalize arrays: %+v", options)
	}
	if repository.filter.ScopeViewAll {
		t.Fatal("ScopeViewAll = true, want false")
	}
	if !reflect.DeepEqual(repository.filter.ScopeUserIDs, []int64{actor.ID}) {
		t.Fatalf("ScopeUserIDs = %v", repository.filter.ScopeUserIDs)
	}
	if !reflect.DeepEqual(repository.filter.ScopeDepartmentIDs, []int64{departmentID}) {
		t.Fatalf("ScopeDepartmentIDs = %v", repository.filter.ScopeDepartmentIDs)
	}
	if !reflect.DeepEqual(repository.filter.ScopeTeamIDs, []int64{teamID}) {
		t.Fatalf("ScopeTeamIDs = %v", repository.filter.ScopeTeamIDs)
	}
}

func TestAuditFiltersRequireCurrentAuditAndKeepViewScope(t *testing.T) {
	id := int64(71)
	filter, err := normalizeTaskFilter(TaskFilter{AuditorID: &id})
	if err != nil || filter.AuditState != domain.TaskAuditClaimed || !reflect.DeepEqual(filter.Statuses, []domain.TaskStatus{domain.TaskStatusPendingAudit}) {
		t.Fatalf("unexpected reviewer filter: %+v, %v", filter, err)
	}
	query := taskFilterToRepoTaskListFilter(filter, 3, 20, &DataScope{TeamIDs: []int64{12}})
	if query.CurrentHandlerID == nil || *query.CurrentHandlerID != id || query.DesignerID != nil ||
		!reflect.DeepEqual(query.ScopeTeamIDs, []int64{12}) || query.Page != 3 {
		t.Fatalf("reviewer, scope or pagination lost: %+v", query)
	}
	for _, bad := range []TaskFilter{
		{AuditState: "other"},
		{AuditState: domain.TaskAuditHandover, AuditorID: &id},
		{AuditState: domain.TaskAuditUnclaimed, AuditorID: &id},
		{AuditState: domain.TaskAuditClaimed, TaskQueryFilterDefinition: domain.TaskQueryFilterDefinition{Statuses: []domain.TaskStatus{domain.TaskStatusCompleted}}},
	} {
		if _, err := normalizeTaskFilter(bad); err == nil || err.Code != domain.ErrCodeInvalidRequest {
			t.Errorf("invalid audit combination accepted: %+v", bad)
		}
	}
}

func TestTaskSelectionRejectsAmbiguousFilters(t *testing.T) {
	id := int64(92)
	empty := true
	valid, err := normalizeTaskFilter(TaskFilter{TaskListSelection: domain.TaskListSelection{PersonID: &id, Nodes: []string{"design", "claimed"}}})
	if err != nil || valid.PersonRole != "related" {
		t.Fatalf("%+v %v", valid, err)
	}
	for _, f := range []TaskFilter{
		{TaskListSelection: domain.TaskListSelection{PersonRole: "handler"}},
		{TaskListSelection: domain.TaskListSelection{PersonRole: "bad", PersonID: &id}},
		{TaskListSelection: domain.TaskListSelection{Nodes: []string{"bad"}}},
		{TaskListSelection: valid.TaskListSelection, AuditorID: &id},
		{TaskListSelection: valid.TaskListSelection, AuditState: domain.TaskAuditClaimed},
		{DesignerEmpty: &empty, DesignerID: &id},
		{TaskListSelection: domain.TaskListSelection{PersonRole: "auditor", PersonID: &id}, AuditState: domain.TaskAuditHandover},
		{TaskListSelection: domain.TaskListSelection{PersonRole: "creator", PersonID: &id}, CreatorID: new(int64)},
	} {
		if _, e := normalizeTaskFilter(f); e == nil || e.Code != domain.ErrCodeInvalidRequest {
			t.Errorf("accepted %+v", f)
		}
	}
}

func TestPersonActionFiltersKeepTaskScope(t *testing.T) {
	id := int64(7)
	for _, role := range []string{"custom_review", "submitted", "uploaded", "post_close", "reopened", "assigned", "updated", "warehouse", "procurement", "cancelled", "restored"} {
		f, err := normalizeTaskFilter(TaskFilter{TaskListSelection: domain.TaskListSelection{PersonID: &id, PersonRole: role, Nodes: []string{"design", "claimed"}}})
		if err != nil {
			t.Fatal(role, err)
		}
		rf := taskFilterToRepoTaskListFilter(f, 2, 20, &DataScope{UserIDs: []int64{17}})
		if rf.PersonRole != role || rf.ScopeViewAll || !reflect.DeepEqual(rf.ScopeUserIDs, []int64{17}) || rf.PersonID == nil || *rf.PersonID != 7 || len(rf.Nodes) != 2 {
			t.Fatal(role, rf)
		}
	}
}
