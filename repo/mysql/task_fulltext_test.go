package mysqlrepo

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"

	"workflow/repo"
)

func TestTaskListPastedTitleUsesLiteralDocument(t *testing.T) {
	for _, name := range []string{"润蝶/常规海报/新年单挂布/中号/30*150cm", "海报／100%_棉／30×150cm"} {
		spec, err := buildTaskListQuerySpecWithOptions(repo.TaskListFilter{Keyword: name, ScopeUserIDs: []int64{42}}, nil, taskListQueryBuildOptions{UseSearchDocumentKeyword: true})
		if err != nil {
			t.Fatal(err)
		}
		if spec.usesFullText || strings.Contains(spec.whereSQL, "MATCH(") || !strings.Contains(spec.whereSQL, "INSTR(search_text, ?) > 0") || !strings.Contains(spec.whereSQL, "t.current_handler_id IN (?)") || !reflect.DeepEqual(spec.args, []interface{}{name, int64(42), int64(42), int64(42)}) {
			t.Fatalf("unexpected literal search: %+v", spec)
		}
	}
}

func TestTaskListFullTextFallback(t *testing.T) {
	key := mysqlSchemaCacheKey{kind: "table", table: "task_search_documents"}
	old, hadOld := mysqlSchemaPresenceCache.Load(key)
	storeMySQLSchemaPresenceCache(key, true)
	t.Cleanup(func() {
		if hadOld {
			mysqlSchemaPresenceCache.Store(key, old)
		} else {
			mysqlSchemaPresenceCache.Delete(key)
		}
	})
	for _, tc := range []struct {
		name        string
		code        uint16
		pageFailure bool
		retry       bool
	}{
		{"count cache overflow", 188, false, true},
		{"page cache overflow", 188, true, true},
		{"missing index", 1191, false, true},
		{"other database error", 1054, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			filter := repo.TaskListFilter{Keyword: "2027金羊纳福", Page: 2, PageSize: 10, ScopeDepartmentIDs: []int64{6}}
			ftErr := &mysql.MySQLError{Number: tc.code, Message: "test query failure"}
			count := mock.ExpectQuery(`SELECT COUNT\(\*\).*MATCH\(search_text\).*t.owner_department_id IN`).WithArgs(`"2027金羊纳福"`, 6)
			if tc.pageFailure {
				count.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(24))
				mock.ExpectQuery(`SELECT t.id, t.task_no.*MATCH\(search_text\).*t.owner_department_id IN.*LIMIT \? OFFSET \?`).WithArgs(`"2027金羊纳福"`, 6, 10, 10).WillReturnError(ftErr)
			} else {
				count.WillReturnError(ftErr)
			}
			if tc.retry {
				mock.ExpectQuery(`SELECT COUNT\(\*\).*INSTR\(search_text, \?\).*t.owner_department_id IN`).WithArgs(filter.Keyword, 6).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(11))
				mock.ExpectQuery(`SELECT t.id, t.task_no.*INSTR\(search_text, \?\).*t.owner_department_id IN.*LIMIT \? OFFSET \?`).WithArgs(filter.Keyword, 6, 10, 10).WillReturnRows(newTaskListItemSQLMockRow(t))
				mock.ExpectQuery("SELECT id, task_id, sequence_no, sku_code").WithArgs(100).WillReturnRows(newTaskListSKUItemSQLMockRows())
			}
			items, total, err := NewTaskRepo(New(db)).List(context.Background(), filter)
			if tc.retry {
				if err != nil || total != 11 || len(items) != 1 || len(items[0].SKUItems) != 2 {
					t.Fatalf("items=%d total=%d err=%v", len(items), total, err)
				}
			} else if !errors.Is(err, ftErr) {
				t.Fatalf("original error lost: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
