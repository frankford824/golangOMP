package mysqlrepo

import (
	"database/sql"
	"os"
	"strings"
	"testing"
)

func TestTaskListOrderByHonorsSortToken(t *testing.T) {
	cases := []struct {
		name  string
		token string
		want  string
	}{
		{"empty defaults to business updated desc", "", "business_updated_at DESC, t.id DESC"},
		{"updated_at ascending", "updated_at", "business_updated_at ASC, t.id DESC"},
		{"updated_at descending", "-updated_at", "business_updated_at DESC, t.id DESC"},
		{"created_at ascending", "created_at", "t.created_at ASC, t.id DESC"},
		{"created_at descending", "-created_at", "t.created_at DESC, t.id DESC"},
		{"due_at maps to deadline", "due_at", "t.deadline_at ASC, t.id DESC"},
		{"due_at descending", "-due_at", "t.deadline_at DESC, t.id DESC"},
		{"task_no ascending", "task_no", "t.task_no ASC, t.id DESC"},
		{"unknown token is coerced to business updated desc", "; DROP TABLE tasks", "business_updated_at DESC, t.id DESC"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := taskListOrderBy(tc.token)
			if got != tc.want {
				t.Fatalf("taskListOrderBy(%q) = %q, want %q", tc.token, got, tc.want)
			}
			// Guard against injection: only whitelisted column identifiers may appear.
			if strings.ContainsAny(got, ";()'\"") {
				t.Fatalf("taskListOrderBy(%q) produced unsafe clause %q", tc.token, got)
			}
		})
	}
}

// Synthetic rows only: this regression does not depend on database fixtures.
const taskActivityFixture = `WITH tasks(id,created_at) AS (
 SELECT 1,10 UNION ALL SELECT 2,20 UNION ALL SELECT 3,30 UNION ALL SELECT 4,40
), task_event_logs(task_id,sequence,event_type,created_at,payload) AS (
 SELECT 1,1,'task.closed',50,JSON_OBJECT()
 UNION ALL SELECT 1,2,'task.filing.triggered',99,JSON_OBJECT('source','create')
 UNION ALL SELECT 1,3,'task.erp_image.auto_synced',100,JSON_OBJECT()
 UNION ALL SELECT 1,4,'task.cost.updated',101,JSON_OBJECT('source','cost_sync_ack')
 UNION ALL SELECT 2,1,'task.filing.readback_confirmed',103,JSON_OBJECT()
 UNION ALL SELECT 3,1,'task.cost.updated',60,JSON_OBJECT('source','cost_sync_local')
 UNION ALL SELECT 3,2,'task.cost.updated',104,JSON_OBJECT('source','cost_sync_agree')
) SELECT t.id,` + taskListBusinessTimeSQL + ` AS business_updated_at FROM tasks t ORDER BY business_updated_at DESC,t.id DESC`

func TestTaskListBusinessTimeMySQL(t *testing.T) {
	dsn := os.Getenv("TEST_MYSQL_DSN")
	if dsn == "" {
		t.Skip("requires MySQL 8")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.QueryContext(t.Context(), taskActivityFixture)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for _, want := range [][2]int{{3, 60}, {1, 50}, {4, 40}, {2, 20}} {
		var got [2]int
		if !rows.Next() {
			t.Fatalf("missing %v: %v", want, rows.Err())
		}
		if err := rows.Scan(&got[0], &got[1]); err != nil || got != want {
			t.Fatalf("got %v, want %v: %v", got, want, err)
		}
	}
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("unexpected rows or error: %v", rows.Err())
	}
}
