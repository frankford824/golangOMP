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
	m.apply("task.closed", 1, 0, 0, "design_audit")
	m.apply("task.closed", 2, 0, 0, "retouch")
	m.apply("task.closed", 3, 0, 0, "sku_planning")
	m.apply("task.reassigned", 99, 4, 5, "")
	m.apply("task.audit.released", 99, 6, 0, "")
	m.apply("task.audit.reassigned", 99, 7, 8, "")
	m.apply("task.design_submitted", 9, 0, 0, "")
	m.apply("task.design.submitted", 10, 0, 0, "")
	m.apply("task.audit.returned_to_design", 11, 0, 0, "")
	m.apply("task.closed", 99, 0, 0, "")
	m.apply("task.filing.triggered", 99, 0, 0, "")
	if len(m) != 11 || m[99] != 0 {
		t.Fatal(m)
	}
	for id, want := range map[int64]eventRoles{1: recorded | reviewed | approved, 2: recorded, 3: recorded, 4: recorded, 5: recorded, 6: recorded | reviewed | released, 7: recorded | reviewed, 8: recorded | reviewed, 9: recorded, 10: recorded, 11: recorded | reviewed | returned} {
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
		rows := sqlmock.NewRows([]string{"task_id", "last_sequence"}).AddRow(1, a)
		if a < 3 {
			rows.AddRow(2, 1)
		}
		mock.ExpectQuery("SELECT t.id, COALESCE").WillReturnRows(rows)
	}
	rows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"task_id", "event_type", "operator", "prev", "next", "mode"})
	}
	versions(1)
	mock.ExpectQuery("FROM task_event_logs FORCE INDEX").WillReturnRows(rows().AddRow(1, "task.audit.claimed", 7, 0, 0, "").AddRow(2, "task.assigned", 99, 0, 8, ""))
	mock.ExpectCommit()
	old, err := r.eventSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	versions(1)
	mock.ExpectCommit()
	id := int64(7)
	ids, err := r.matchingEvents(ctx, repo.TaskListFilter{TaskListSelection: domain.TaskListSelection{PersonID: &id, PersonRole: "audit_history"}})
	if err != nil || len(ids) != 1 || ids[0] != 1 {
		t.Fatal(ids, err)
	}
	versions(2)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnError(fmt.Errorf("interrupted"))
	mock.ExpectRollback()
	if _, err = r.eventSnapshot(ctx); err == nil {
		t.Fatal("failed reads cannot return stale results")
	}
	versions(2)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnRows(rows().AddRow(1, "task.audit.claimed", 7, 0, 0, "").AddRow(1, "task.closed", 7, 0, 0, "design_audit"))
	mock.ExpectCommit()
	latest, err := r.eventSnapshot(ctx)
	if err != nil || old[1][7]&approved != 0 || latest[1][7]&approved == 0 || latest[2][8] != recorded {
		t.Fatal(old, latest, err)
	}
	versions(3)
	mock.ExpectQuery("FROM task_event_logs WHERE task_id IN").WithArgs(1).WillReturnRows(rows())
	mock.ExpectCommit()
	latest, err = r.eventSnapshot(ctx)
	if err != nil || latest[2] != nil || latest[1] != nil {
		t.Fatal(latest, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
