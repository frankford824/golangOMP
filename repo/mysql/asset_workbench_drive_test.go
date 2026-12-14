package mysqlrepo

import (
	"context"
	"database/sql/driver"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/go-sql-driver/mysql"

	"workflow/repo"
)

func TestDriveListFilesWithoutOrderListsDirectoryByUploadTime(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
		switch expectedSQL {
		case "drive-list-files-count", "drive-list-files-select":
			if strings.Contains(actualSQL, "i.order_no = ?") {
				return fmt.Errorf("DriveListFiles should not filter order_no when omitted:\n%s", actualSQL)
			}
			if expectedSQL == "drive-list-files-select" && !strings.Contains(actualSQL, "ORDER BY f.created_at DESC, f.id DESC") {
				return fmt.Errorf("DriveListFiles should sort directory files by upload time:\n%s", actualSQL)
			}
			if expectedSQL == "drive-list-files-select" && !strings.Contains(actualSQL, "s.submitter_user_id = i.payee_user_id THEN 'client_supplement'") {
				return fmt.Errorf("DriveListFiles should classify client supplement uploads:\n%s", actualSQL)
			}
		}
		return nil
	})))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 7, 3, 8, 0, 0, 0, time.UTC)
	mock.ExpectQuery("drive-list-files-count").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(1)))
	mock.ExpectQuery("drive-list-files-select").
		WithArgs(60, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "submission_id", "submission_item_id", "submission_no", "owner_user_id",
			"owner_name", "owner_username", "owner_worker_type",
			"upload_directory_id", "upload_directory_name", "difficulty_class", "order_no",
			"original_filename", "display_name", "relative_path", "upload_batch_id", "is_folder_upload",
			"file_type", "mime_type", "file_size", "preview_status",
			"qc_status", "pricing_status", "settlement_status", "page_count",
			"gross_amount", "business_month", "operation_source", "supplement_date", "created_at",
		}).AddRow(
			int64(42), int64(11), int64(21), "SUB-001", int64(7),
			"张三", "zhangsan", "parttime",
			int64(3), "挂布", "A", "AWF20260703080000ABCDEF12",
			"sample.jpg", "sample.jpg", "folder/sample.jpg", "batch-1", true,
			"jpg", "image/jpeg", int64(1024), "ready",
			"passed", "priced", "pending", 1,
			12.5, "2026-07", "client_supplement", "2026-06-26", now,
		))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	items, total, err := workbenchRepo.DriveListFiles(context.Background(), repo.AssetWorkbenchDriveFilter{Page: 1, PageSize: 60})
	if err != nil {
		t.Fatalf("DriveListFiles() error = %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].ID != 42 || items[0].OwnerWorkerType != "parttime" || items[0].OperationSource != "client_supplement" || items[0].SupplementDate != "2026-06-26" {
		t.Fatalf("DriveListFiles() total=%d items=%+v, want one file 42", total, items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestDriveListFilesAppliesUploadOverviewFilters(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
		switch expectedSQL {
		case "drive-list-files-count", "drive-list-files-select":
			checks := []string{
				"f.owner_user_id = ?",
				"p.worker_type = ?",
				"sup.supplement_date = ?",
				"sup.submission_item_id = i.id",
				"AND (f.upload_directory_id IN (?, ?) OR f.upload_directory_id IS NULL)",
				"f.original_filename LIKE ?",
				"COALESCE(p.real_name, '') LIKE ?",
				"COALESCE(u.display_name, '') LIKE ?",
				"COALESCE(u.username, '') LIKE ?",
				"f.created_at >= ?",
				"f.created_at <= ?",
				"LEFT JOIN users u ON u.id = f.owner_user_id",
				"LEFT JOIN asset_workbench_profiles p ON p.user_id = f.owner_user_id",
				"i.entry_kind = 'supplement'",
			}
			for _, check := range checks {
				if !strings.Contains(actualSQL, check) {
					return fmt.Errorf("DriveListFiles query missing %q:\n%s", check, actualSQL)
				}
			}
		}
		return nil
	})))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	ownerID := int64(7)
	createdFrom := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	createdTo := time.Date(2026, 7, 3, 23, 59, 59, 0, time.UTC)
	args := []driver.Value{ownerID, int64(31), int64(32), "parttime", "2026-06-26",
		"%张三%", "%张三%", "%张三%", createdFrom, createdTo}
	for range 11 {
		args = append(args, "%海报%")
	}
	mock.ExpectQuery("drive-list-files-count").
		WithArgs(args...).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))
	mock.ExpectQuery("drive-list-files-select").
		WithArgs(append(args, 25, 25)...).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "submission_id", "submission_item_id", "submission_no", "owner_user_id",
			"owner_name", "owner_username", "owner_worker_type",
			"upload_directory_id", "upload_directory_name", "difficulty_class", "order_no",
			"original_filename", "display_name", "relative_path", "upload_batch_id", "is_folder_upload",
			"file_type", "mime_type", "file_size", "preview_status",
			"qc_status", "pricing_status", "settlement_status", "page_count",
			"gross_amount", "business_month", "operation_source", "supplement_date", "created_at",
		}))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	_, total, err := workbenchRepo.DriveListFiles(context.Background(), repo.AssetWorkbenchDriveFilter{
		OwnerUserID:        &ownerID,
		UploadDirectoryIDs: []int64{31, 32},
		Unassigned:         true,
		Keyword:            " 海报 ",
		OwnerKeyword:       " 张三 ",
		WorkerType:         "parttime",
		SupplementDate:     "2026-06-26",
		OperationSource:    "supplement",
		CreatedFrom:        &createdFrom,
		CreatedTo:          &createdTo,
		Page:               2,
		PageSize:           25,
	})
	if err != nil {
		t.Fatalf("DriveListFiles() error = %v", err)
	}
	if total != 0 {
		t.Fatalf("total = %d, want 0", total)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestDriveExportFilesDoesNotPaginate(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(_, actual string) error {
		for _, match := range []string{"sup.supplement_date = ?", "p.worker_type = ?", "f.created_at >= ?", "f.created_at <= ?", "ORDER BY f.created_at DESC, f.id DESC"} {
			if !strings.Contains(actual, match) {
				return fmt.Errorf("export SQL is missing %s", match)
			}
		}
		if strings.Contains(actual, "LIMIT") || strings.Contains(actual, "OFFSET") {
			return fmt.Errorf("export SQL must be unpaginated")
		}
		return nil
	})))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 11, 24, 23, 59, 59, 0, time.UTC)
	rows := sqlmock.NewRows([]string{
		"id", "submission_id", "submission_item_id", "submission_no", "owner_user_id",
		"owner_name", "owner_username", "owner_worker_type",
		"upload_directory_id", "upload_directory_name", "difficulty_class", "order_no",
		"original_filename", "display_name", "relative_path", "upload_batch_id", "is_folder_upload",
		"file_type", "mime_type", "file_size", "preview_status", "qc_status", "pricing_status",
		"settlement_status", "page_count", "gross_amount", "business_month", "operation_source", "supplement_date", "created_at",
	})
	const count = 22404
	for id := 1; id <= count; id++ {
		rows.AddRow(id, 2, id, "SUB-001", 7, "张三", "sample", "parttime", 3, "C类", "C", "ORDER",
			"sample.jpg", "sample.jpg", "", "", false, "jpg", "image/jpeg", 1024, "ready",
			"passed", "priced", "unsettled", 1, 0.4, "2026-11", "admin_supplement", "2026-10-27", from)
	}
	mock.ExpectQuery("export").WithArgs("parttime", "2026-10-27", from, to).WillReturnRows(rows)
	records, err := NewAssetWorkbenchRepo(New(db)).DriveExportFiles(context.Background(), repo.AssetWorkbenchDriveFilter{
		WorkerType: "parttime", SupplementDate: "2026-10-27", CreatedFrom: &from, CreatedTo: &to, Page: 449, PageSize: 50,
	})
	if err != nil || len(records) != count || records[count-1].OwnerWorkerType != "parttime" {
		t.Fatalf("export returned %d files, err=%v", len(records), err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDriveOperationSourceClause(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "normal", value: "normal_upload", want: "COALESCE(i.entry_kind, '') <> 'supplement'"},
		{name: "all supplements", value: "supplement", want: "i.entry_kind = 'supplement'"},
		{name: "client supplement", value: "client_supplement", want: "s.submitter_user_id = i.payee_user_id"},
		{name: "admin supplement", value: "admin_supplement", want: "s.submitter_user_id <> i.payee_user_id"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := driveOperationSourceClause(tt.value); !strings.Contains(got, tt.want) {
				t.Fatalf("driveOperationSourceClause(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestDriveListFilesAppliesUploadOverviewSort(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
		if expectedSQL == "drive-list-files-select" && !strings.Contains(actualSQL, "ORDER BY owner_name ASC, f.created_at DESC, f.id DESC") {
			return fmt.Errorf("DriveListFiles query missing owner sort:\n%s", actualSQL)
		}
		return nil
	})))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	mock.ExpectQuery("drive-list-files-count").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(0)))
	mock.ExpectQuery("drive-list-files-select").
		WithArgs(50, 0).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "submission_id", "submission_item_id", "submission_no", "owner_user_id",
			"owner_name", "owner_username", "owner_worker_type",
			"upload_directory_id", "upload_directory_name", "difficulty_class", "order_no",
			"original_filename", "display_name", "relative_path", "upload_batch_id", "is_folder_upload",
			"file_type", "mime_type", "file_size", "preview_status",
			"qc_status", "pricing_status", "settlement_status", "page_count",
			"gross_amount", "business_month", "operation_source", "supplement_date", "created_at",
		}))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	_, _, err = workbenchRepo.DriveListFiles(context.Background(), repo.AssetWorkbenchDriveFilter{
		SortBy:   "owner",
		SortDir:  "asc",
		Page:     1,
		PageSize: 50,
	})
	if err != nil {
		t.Fatalf("DriveListFiles() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestUpdateSubmissionFileDisplayName(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 7, 3, 8, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE asset_workbench_submission_files").
		WithArgs("夏季主视觉", int64(42)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery("SELECT id, submission_id, submission_item_id").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "submission_id", "submission_item_id", "upload_session_id", "owner_user_id",
			"upload_directory_id", "upload_directory_name", "upload_directory_prefix", "upload_directory_difficulty_class",
			"upload_batch_id", "relative_path", "display_name", "is_folder_upload", "object_key", "preview_key",
			"preview_status", "preview_attempts", "preview_error", "preview_next_retry_at", "preview_worker_id", "preview_lease_expires_at",
			"original_filename", "file_ext", "file_type", "mime_type", "file_size", "file_hash", "sort_order", "created_at", "updated_at",
			"deleted_at", "deleted_by", "delete_reason",
		}).AddRow(
			int64(42), int64(11), int64(21), nil, int64(7),
			int64(3), "挂布", "uploads/gb", "A",
			"batch-1", "folder/source.psd", "夏季主视觉", true, "object-key", "preview-key",
			"ready", 0, "", nil, "", nil,
			"source.psd", ".psd", "psd", "image/vnd.adobe.photoshop", int64(1024), "hash", 1, now, now,
			nil, nil, "",
		))
	mock.ExpectCommit()

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	updated, err := workbenchRepo.UpdateSubmissionFileDisplayName(context.Background(), &MySQLTx{tx: tx}, 42, "夏季主视觉")
	if err != nil {
		t.Fatalf("UpdateSubmissionFileDisplayName() error = %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit tx: %v", err)
	}
	if updated.DisplayName != "夏季主视觉" || updated.OriginalFilename != "source.psd" {
		t.Fatalf("updated = %+v", updated)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestDriveOrderFileSearchKeepsDigitsAndScope(t *testing.T) {
	owner := int64(7)
	for _, keyword := range []string{"5127642470127003603", "5127642470127003603-1.psd", "261210-520324411021797", "00001234567890123456789"} {
		filter := repo.AssetWorkbenchDriveFilter{Keyword: keyword, OwnerUserID: &owner, UploadDirectoryIDs: []int64{12, 15}}
		base, args := buildDriveSearchBase(filter, driveUsesFullText(keyword))
		if strings.Contains(base, "MATCH(") || args[0] != "%"+keyword+"%" {
			t.Fatalf("expected intact literal identifier %q, got %v", keyword, args)
		}
		for _, clause := range []string{"f.original_filename LIKE ?", "f.display_name LIKE ?", "f.relative_path LIKE ?", "i.order_no LIKE ?", "f.owner_user_id = ?", "f.upload_directory_id IN (?, ?)", "i.voided_at IS NULL", "f.deleted_at IS NULL"} {
			if !strings.Contains(base, clause) {
				t.Fatalf("missing %q in %s", clause, base)
			}
		}
	}
}

func TestDriveSearchRetriesFullTextErrorsOnCountOrPage(t *testing.T) {
	for _, onPage := range []bool{false, true} {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		count := mock.ExpectQuery("SELECT COUNT.*MATCH")
		failure := &mysql.MySQLError{Number: 188, Message: "FTS query exceeds result cache limit"}
		if onPage {
			count.WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
			mock.ExpectQuery("SELECT f.id,.*MATCH").WillReturnError(failure)
		} else {
			count.WillReturnError(failure)
		}
		mock.ExpectQuery("SELECT COUNT.*original_filename LIKE").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
		_, total, err := NewAssetWorkbenchRepo(New(db)).DriveSearchFiles(context.Background(), repo.AssetWorkbenchDriveFilter{Keyword: "海报"})
		if err != nil || total != 0 {
			t.Fatalf("page failure=%v: total=%d err=%v", onPage, total, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildDriveSearchBaseUsesFullTextWhenPreferred(t *testing.T) {
	base, args := buildDriveSearchBase(repo.AssetWorkbenchDriveFilter{Keyword: "海报"}, true)

	if !strings.Contains(base, "hits JOIN asset_workbench_submission_files f ON f.id = hits.id") || !strings.Contains(base, "UNION DISTINCT") {
		t.Fatalf("drive search base should anchor fulltext branches through an id union: %s", base)
	}
	if !strings.Contains(base, "MATCH(f.original_filename, f.display_name, f.relative_path, f.file_type, f.mime_type, f.upload_directory_name) AGAINST (? IN BOOLEAN MODE)") {
		t.Fatalf("drive search base should use file fulltext: %s", base)
	}
	if !strings.Contains(base, "MATCH(i.order_no, i.template_name_snapshot, i.category_snapshot, i.difficulty_class) AGAINST (? IN BOOLEAN MODE)") {
		t.Fatalf("drive search base should use item fulltext: %s", base)
	}
	if !strings.Contains(base, "MATCH(s.submission_no, s.notes) AGAINST (? IN BOOLEAN MODE)") {
		t.Fatalf("drive search base should use submission fulltext: %s", base)
	}
	if len(args) != 3 || args[0] != "+海报*" || args[1] != "+海报*" || args[2] != "+海报*" {
		t.Fatalf("args = %#v, want three fulltext args", args)
	}
}

func TestBuildDriveSearchBaseKeepsUploadOverviewFiltersOnFullTextPath(t *testing.T) {
	ownerID := int64(7)
	firstDir, secondDir := int64(33), int64(35)
	createdFrom := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	createdTo := time.Date(2026, 7, 3, 23, 59, 59, 0, time.UTC)
	base, args := buildDriveSearchBase(repo.AssetWorkbenchDriveFilter{
		OwnerUserID:        &ownerID,
		UploadDirectoryIDs: []int64{firstDir, secondDir},
		Keyword:            "海报",
		OwnerKeyword:       "张三",
		CreatedFrom:        &createdFrom,
		CreatedTo:          &createdTo,
	}, true)

	checks := []string{
		"hits JOIN asset_workbench_submission_files f ON f.id = hits.id",
		"f.owner_user_id = ?",
		"f.upload_directory_id IN (?, ?)",
		"COALESCE(p.real_name, '') LIKE ?",
		"f.created_at >= ?",
		"f.created_at <= ?",
		"MATCH(f.original_filename, f.display_name, f.relative_path, f.file_type, f.mime_type, f.upload_directory_name) AGAINST (? IN BOOLEAN MODE)",
		"MATCH(i.order_no, i.template_name_snapshot, i.category_snapshot, i.difficulty_class) AGAINST (? IN BOOLEAN MODE)",
		"MATCH(s.submission_no, s.notes) AGAINST (? IN BOOLEAN MODE)",
	}
	for _, check := range checks {
		if !strings.Contains(base, check) {
			t.Fatalf("drive search base missing %q:\n%s", check, base)
		}
	}
	wantArgs := []interface{}{
		"+海报*", "+海报*", "+海报*", ownerID, firstDir, secondDir, "%张三%", "%张三%", "%张三%", createdFrom, createdTo,
	}
	if len(args) != len(wantArgs) {
		t.Fatalf("args len = %d (%#v), want %d", len(args), args, len(wantArgs))
	}
	for i := range wantArgs {
		if args[i] != wantArgs[i] {
			t.Fatalf("args[%d] = %#v, want %#v; args=%#v", i, args[i], wantArgs[i], args)
		}
	}
}

func TestBuildDriveSearchBaseFallbackUsesContainsLike(t *testing.T) {
	base, args := buildDriveSearchBase(repo.AssetWorkbenchDriveFilter{Keyword: "海报"}, false)

	if strings.Contains(base, "MATCH(") {
		t.Fatalf("fallback drive search should not use fulltext: %s", base)
	}
	for _, column := range []string{"f.original_filename", "f.display_name", "f.relative_path", "i.order_no", "s.submission_no", "p.real_name", "u.display_name", "u.username"} {
		if !strings.Contains(base, column+" LIKE ?") {
			t.Fatalf("missing contains filter on %s", column)
		}
	}
	if len(args) != 8 {
		t.Fatalf("args = %#v, want eight LIKE args", args)
	}
	for i, arg := range args {
		if arg != "%海报%" {
			t.Fatalf("args[%d] = %#v, want LIKE keyword", i, arg)
		}
	}
}

func TestDriveLocateFileFiltersVoidedItems(t *testing.T) {
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherFunc(func(expectedSQL, actualSQL string) error {
		switch expectedSQL {
		case "drive-locate-file":
			if !strings.Contains(actualSQL, "i.id = f.submission_item_id AND i.voided_at IS NULL") {
				return fmt.Errorf("DriveLocateFile query does not filter voided items:\n%s", actualSQL)
			}
		case "drive-locate-page":
			if !strings.Contains(actualSQL, "f.upload_directory_id = ?") || !strings.Contains(actualSQL, "f.created_at > ? OR (f.created_at = ? AND f.id > ?)") {
				return fmt.Errorf("DriveLocateFile page query does not count the current directory rank:\n%s", actualSQL)
			}
		default:
			return nil
		}
		return nil
	})))
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 7, 3, 8, 0, 0, 0, time.UTC)
	mock.ExpectQuery("drive-locate-file").
		WithArgs(int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "submission_id", "submission_item_id", "submission_no", "owner_user_id",
			"owner_name", "owner_username", "owner_worker_type",
			"upload_directory_id", "upload_directory_name", "difficulty_class", "order_no",
			"original_filename", "display_name", "relative_path", "upload_batch_id", "is_folder_upload",
			"file_type", "mime_type", "file_size", "preview_status",
			"qc_status", "pricing_status", "settlement_status", "page_count",
			"gross_amount", "business_month", "operation_source", "supplement_date", "created_at",
		}).AddRow(
			int64(42), int64(11), int64(21), "SUB-001", int64(7),
			"张三", "zhangsan", "parttime",
			int64(3), "挂布", "A", "ORDER-001",
			"sample.jpg", "sample.jpg", "folder/sample.jpg", "batch-1", true,
			"jpg", "image/jpeg", int64(1024), "ready",
			"passed", "priced", "pending", 1,
			12.5, "2026-07", "normal_upload", "", now,
		))
	mock.ExpectQuery("drive-locate-page").
		WithArgs(int64(3), now, now, int64(42)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(120)))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	file, err := workbenchRepo.DriveLocateFile(context.Background(), repo.AssetWorkbenchDriveFilter{}, 42)
	if err != nil {
		t.Fatalf("DriveLocateFile() error = %v", err)
	}
	if file.ID != 42 || file.OrderNo != "ORDER-001" {
		t.Fatalf("DriveLocateFile() = %+v, want file 42 ORDER-001", file)
	}
	if file.LocatePage != 3 || file.LocatePageSize != 60 {
		t.Fatalf("locate page = %d/%d, want 3/60", file.LocatePage, file.LocatePageSize)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}
