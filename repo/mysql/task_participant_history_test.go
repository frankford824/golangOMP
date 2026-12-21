package mysqlrepo

import (
	"context"
	"fmt"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"workflow/domain"
	"workflow/repo"
)

func TestParticipantEventRoles(t *testing.T) {
	m := taskEventMembers{}
	m.apply("task.closed", 1, 0, 0, "design_audit", false)
	m.apply("task.closed", 2, 0, 0, "retouch", false)
	m.apply("task.closed", 3, 0, 0, "sku_planning", false)
	m.apply("task.reassigned", 99, 4, 5, "", false)
	m.apply("task.audit.released", 99, 6, 0, "", false)
	m.apply("task.audit.reassigned", 99, 7, 8, "", false)
	m.apply("task.design_submitted", 9, 0, 0, "", false)
	m.apply("task.design.submitted", 10, 0, 0, "", false)
	m.apply("task.audit.returned_to_design", 11, 0, 0, "", false)
	m.apply("task.closed", 99, 0, 0, "", false)
	m.apply("task.filing.triggered", 99, 0, 0, "", false)
	if len(m) != 12 || m[99] != recorded|assigned|assignedAudit {
		t.Fatal(m)
	}
	for id, want := range map[int64]eventRoles{1: recorded | reviewed | approved, 2: recorded | retouched, 3: recorded | planned, 4: recorded | previousDesigner, 5: recorded | previousDesigner, 6: recorded | reviewed | released, 7: recorded | reviewed | transferred, 8: recorded | reviewed | transferred, 9: recorded | submitted, 10: recorded | submitted, 11: recorded | reviewed | returned} {
		if m[id] != want {
			t.Errorf("%d got %d want %d", id, m[id], want)
		}
	}
}

func TestParticipantHistoryRefreshIsAtomic(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := &taskRepo{db: New(db)}
	ctx := context.Background()
	versions := func(a int) {
		mock.ExpectBegin()
		rows := sqlmock.NewRows([]string{"task_id", "last_sequence", "last_module", "n", "binding", "reference", "ref_count"}).AddRow(1, a, 0, 0, 0, 0, 0)
		if a < 3 {
			rows.AddRow(2, 1, 0, 0, 0, 0, 0)
		}
		mock.ExpectQuery("SELECT t.id, COALESCE").WillReturnRows(rows)
	}
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"task_id", "event_type", "operator", "prev", "next", "mode", "post"})
	}
	versions(1)
	mock.ExpectQuery("FROM task_event_logs FORCE INDEX").WillReturnRows(rows().AddRow(1, "task.audit.claimed", 7, 0, 0, "", false).AddRow(2, "task.assigned", 99, 0, 8, "", false))
	mock.ExpectQuery("FROM task_module_events").WillReturnRows(rows())
	mock.ExpectQuery("SELECT links.task_id").WillReturnRows(sqlmock.NewRows([]string{"task_id", "created_by"}))
	mock.ExpectCommit()
	old, err := r.eventSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	versions(1)
	mock.ExpectCommit()
	id := int64(7)
	ids, err := r.matchingEvents(ctx, repo.TaskListFilter{TaskListSelection: domain.TaskListSelection{PersonID: &id, PersonRole: "audit_history"}})
	if err != nil || len(ids.ids) != 1 || ids.ids[0] != 1 {
		t.Fatal(ids, err)
	}
	versions(2)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnError(fmt.Errorf("interrupted"))
	mock.ExpectRollback()
	if _, err = r.eventSnapshot(ctx); err == nil {
		t.Fatal("failed reads cannot return stale results")
	}
	versions(2)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnRows(rows().AddRow(1, "task.audit.claimed", 7, 0, 0, "", false).AddRow(1, "task.closed", 7, 0, 0, "design_audit", false))
	mock.ExpectQuery("FROM task_module_events").WillReturnRows(rows())
	mock.ExpectQuery("SELECT links.task_id").WillReturnRows(sqlmock.NewRows([]string{"task_id", "created_by"}))
	mock.ExpectCommit()
	latest, err := r.eventSnapshot(ctx)
	if err != nil || old[1][7]&approved != 0 || latest[1][7]&approved == 0 || latest[2][8] != recorded|previousDesigner {
		t.Fatal(old, latest, err)
	}
	versions(3)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnRows(rows())
	mock.ExpectQuery("FROM task_module_events").WillReturnRows(rows())
	mock.ExpectQuery("SELECT links.task_id").WillReturnRows(sqlmock.NewRows([]string{"task_id", "created_by"}))
	mock.ExpectCommit()
	latest, err = r.eventSnapshot(ctx)
	if err != nil || latest[2] != nil || latest[1] != nil {
		t.Fatal(latest, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestLegacyReviewAndManualParticipation(t *testing.T) {
	m := taskEventMembers{}
	m.apply("task.customization.reviewed", 7, 0, 0, "return_to_designer", false)
	m.apply("task.customization.reviewed", 7, 0, 0, "approved", false)
	m.module("audit", "approved", 7, 0, 0, "customization_review")
	m.apply("task.asset.version.created", 7, 0, 0, "delivery", true)
	m.apply("task.asset.upload_session.completed", 7, 0, 0, "delivery", true)
	m.apply("task.reopened", 7, 0, 0, "", false)
	m.apply("task.asset.version.created", 8, 0, 0, "design_thumb", false)
	m.apply("task.asset.version.created", 9, 0, 0, "preview", false)
	m.apply("task.asset.upload_session.created", 10, 0, 0, "source", false)
	m.apply("task.filing.triggered", 11, 0, 0, "", false)
	m.apply("task.asset.upload_session.cancelled", 12, 0, 0, "source", false)
	m.apply("task.audit.rejected", 13, 0, 0, "", false)
	m.apply("task.customization.reviewed", 14, 0, 0, "unknown", false)
	if len(m) != 3 || m[7] != recorded|customReviewed|reviewed|approved|returned|uploaded|delivery|postClose|reopened || m[13] != recorded|reviewed|returned || m[14] != recorded|reviewed|customReviewed {
		t.Fatal(m)
	}
	for _, role := range []string{"custom_review", "approved", "returned", "post_close", "reopened"} {
		reasons := matchReasons(&domain.TaskListItem{}, 7, role, m[7])
		if len(reasons) != 1 || reasons[0] != role {
			t.Fatalf("%s: %v", role, reasons)
		}
	}
}

func TestTaskMatchOnlyExposesSelectedPeopleAndCombinesMultipleRoles(t *testing.T) {
	id := int64(7)
	other := int64(8)
	item := &domain.TaskListItem{ID: 19, CreatorID: id, DesignerID: &id, CurrentHandlerID: &other, TaskStatus: domain.TaskStatusPendingAudit}
	r := &taskRepo{}
	f := repo.TaskListFilter{TaskListSelection: domain.TaskListSelection{PersonID: &id, PersonRole: "submitted"}, CreatorID: &id, DesignerID: &id, CurrentHandlerID: &other}
	if err := r.addTaskMatchReasons(context.Background(), f, []*domain.TaskListItem{item}, map[int64]eventRoles{19: submitted | reviewed | approved}); err != nil {
		t.Fatal(err)
	}
	if len(item.PersonMatches) != 2 || fmt.Sprint(item.PersonMatches[0].Reasons) != "[submitted creator designer]" || fmt.Sprint(item.PersonMatches[1].Reasons) != "[auditor]" {
		t.Fatalf("wrong roles: %+v", item.PersonMatches)
	}
	blank := &domain.TaskListItem{CreatorID: id}
	if err := r.addTaskMatchReasons(context.Background(), repo.TaskListFilter{}, []*domain.TaskListItem{blank}, nil); err != nil || blank.PersonMatches != nil {
		t.Fatal(err, blank.PersonMatches)
	}
	for _, role := range []string{"approved", "returned", "handover_from", "handover_to"} {
		if rr := matchReasons(item, id, role, 0); len(rr) != 1 || rr[0] != role {
			t.Errorf("record-only match %s: %v", role, rr)
		}
	}
}

func TestModuleOnlyChangeRefreshesParticipantSnapshot(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	r := &taskRepo{db: New(db)}
	r.history.version = map[int64]participantVersion{6: {sequence: 22}}
	r.history.tasks = map[int64]taskEventMembers{6: {8: recorded}}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT t.id, COALESCE").WillReturnRows(sqlmock.NewRows([]string{"id", "seq", "mid", "n", "binding", "ref", "refCount"}).AddRow(6, 22, 44, 1, 0, 0, 0))
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(6).WillReturnRows(sqlmock.NewRows([]string{"id", "event", "op", "prev", "next", "mode", "post"}))
	mock.ExpectQuery("FROM task_module_events").WithArgs(6).WillReturnRows(sqlmock.NewRows([]string{"id", "key", "event", "actor", "prev", "next", "source"}).AddRow(6, "design", "task_cancelled", 7, 0, 0, ""))
	mock.ExpectQuery("SELECT links.task_id").WithArgs(6, 6).WillReturnRows(sqlmock.NewRows([]string{"id", "creator"}).AddRow(6, 17).AddRow(6, 17))
	mock.ExpectCommit()
	got, err := r.eventSnapshot(context.Background())
	if err != nil || len(got[6]) != 2 || got[6][7] != recorded|cancelled || got[6][17] != recorded|uploaded|reference {
		t.Fatalf("%v, %v", got, err)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
