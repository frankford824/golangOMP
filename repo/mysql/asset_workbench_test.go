package mysqlrepo

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"workflow/domain"
	"workflow/repo"
)

func TestSearchClientMaterialsFiltersAndPaginatesInSQL(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	like := "%HSC11066%"
	mock.ExpectQuery("SELECT COUNT\\(\\*\\) FROM asset_workbench_client_materials").
		WithArgs(true, like, like, like, like).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(18337)))
	mock.ExpectQuery("SELECT id, asset_id, source_type, source_ref").
		WithArgs(true, like, like, like, like, 50, 50).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "asset_id", "source_type", "source_ref", "title", "description", "filename_snapshot", "mime_type_snapshot", "file_size_snapshot",
			"resource_group_id", "finalized_revision_id", "cover_revision_item_id", "enabled", "sort_order", "published_by", "updated_by", "published_at", "created_at", "updated_at",
		}))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	enabled := true
	items, total, err := workbenchRepo.SearchClientMaterials(context.Background(), repo.AssetWorkbenchClientMaterialFilter{
		Enabled: &enabled, Keyword: "HSC11066", Page: 2, PageSize: 50,
	})
	if err != nil {
		t.Fatalf("SearchClientMaterials() error = %v", err)
	}
	if total != 18337 || len(items) != 0 {
		t.Fatalf("SearchClientMaterials() total=%d items=%d, want 18337 and empty mocked page", total, len(items))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestGetUploadSessionForUpdateUsesRowLock(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchUploadSessionSelect() + ` WHERE session_id = ? FOR UPDATE`)).
		WithArgs("upload-session-1").
		WillReturnError(sql.ErrNoRows)
	mock.ExpectCommit()

	mysqlDB := New(db)
	workbenchRepo := NewAssetWorkbenchRepo(mysqlDB)
	if err := mysqlDB.RunInTx(context.Background(), func(tx repo.Tx) error {
		item, err := workbenchRepo.GetUploadSessionForUpdate(context.Background(), tx, "upload-session-1")
		if item != nil || !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("GetUploadSessionForUpdate() = (%+v, %v), want (nil, sql.ErrNoRows)", item, err)
		}
		return nil
	}); err != nil {
		t.Fatalf("RunInTx() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestReverseConfirmedSettlementBatchPreservesSnapshotsAndReleasesSources(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 8, 19, 2, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT EXISTS(
			SELECT 1
			FROM asset_workbench_settlement_adjustments
			WHERE batch_id = ?
		)`)).WithArgs(int64(8801)).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE asset_workbench_settlement_batches
		SET status = ?, cancelled_by = ?, cancelled_at = ?, cancel_reason = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND status = ?`)).
		WithArgs(domain.AssetWorkbenchBatchStatusCancelled, int64(1), now, "误确认", int64(8801), domain.AssetWorkbenchBatchStatusConfirmed).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE asset_workbench_submission_items
		SET settlement_status = ?, current_settlement_batch_id = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE current_settlement_batch_id = ? AND settlement_status = ?`)).
		WithArgs(domain.AssetWorkbenchSettlementStatusUnsettled, int64(8801), domain.AssetWorkbenchSettlementStatusSettled).
		WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE asset_workbench_settlement_supplements
		SET status = ?, linked_batch_id = NULL, updated_at = CURRENT_TIMESTAMP
		WHERE linked_batch_id = ? AND status = ?`)).
		WithArgs(domain.AssetWorkbenchSupplementStatusApproved, int64(8801), domain.AssetWorkbenchSupplementStatusSettled).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	mysqlDB := New(db)
	workbenchRepo := NewAssetWorkbenchRepo(mysqlDB)
	if err := mysqlDB.RunInTx(context.Background(), func(tx repo.Tx) error {
		hasAdjustments, err := workbenchRepo.HasSettlementBatchAdjustments(context.Background(), tx, 8801)
		if err != nil {
			return err
		}
		if hasAdjustments {
			t.Fatal("HasSettlementBatchAdjustments() = true, want false")
		}
		return workbenchRepo.ReverseConfirmedSettlementBatch(context.Background(), tx, 8801, 1, "误确认", now)
	}); err != nil {
		t.Fatalf("ReverseConfirmedSettlementBatch() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestLockPriceMatrixDimensionLocksParentDimensionBeforeExistingRules(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`
		INSERT INTO asset_workbench_price_matrix_dimensions (
			worker_type, job_grade, difficulty_class
		) VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE updated_at = updated_at`)).
		WithArgs("parttime", "J1", "A").
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectQuery(regexp.QuoteMeta(`
		SELECT id
		FROM asset_workbench_price_matrix_dimensions
		WHERE worker_type = ? AND job_grade = ? AND difficulty_class = ?
		FOR UPDATE`)).
		WithArgs("parttime", "J1", "A").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(1)))
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchPriceMatrixSelect()+`
		WHERE worker_type = ? AND job_grade = ? AND difficulty_class = ?
		ORDER BY effective_from ASC, id ASC
		FOR UPDATE`)).
		WithArgs("parttime", "J1", "A").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "worker_type", "job_grade", "difficulty_class", "unit_price", "effective_from", "effective_to", "enabled",
			"revision_no", "created_by", "remark", "created_at", "updated_at",
		}))
	mock.ExpectCommit()

	mysqlDB := New(db)
	workbenchRepo := NewAssetWorkbenchRepo(mysqlDB)
	if err := mysqlDB.RunInTx(context.Background(), func(tx repo.Tx) error {
		items, err := workbenchRepo.LockPriceMatrixDimension(context.Background(), tx, "parttime", "J1", "A")
		if err != nil {
			return err
		}
		if len(items) != 0 {
			t.Fatalf("items = %+v, want empty", items)
		}
		return nil
	}); err != nil {
		t.Fatalf("LockPriceMatrixDimension() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestLockSettleableItemsExcludesSupplementSubmissionItems(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchSubmissionItemSelect()+`
		WHERE business_month = ?
		  AND entry_kind = ?
		  AND pricing_status = ?
		  AND qc_status IN (?, ?)
		  AND settlement_status = ?
		  AND current_settlement_batch_id IS NULL
		ORDER BY payee_user_id ASC, id ASC
		FOR UPDATE`)).
		WithArgs(
			"2026-07",
			domain.AssetWorkbenchSubmissionEntryKindNormal,
			domain.AssetWorkbenchPricingStatusPriced,
			domain.AssetWorkbenchSubmissionStatusSubmitted,
			domain.AssetWorkbenchSubmissionStatusChecked,
			domain.AssetWorkbenchSettlementStatusUnsettled,
		).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	mock.ExpectCommit()

	mysqlDB := New(db)
	workbenchRepo := NewAssetWorkbenchRepo(mysqlDB)
	if err := mysqlDB.RunInTx(context.Background(), func(tx repo.Tx) error {
		items, err := workbenchRepo.LockSettleableItems(context.Background(), tx, "2026-07")
		if err != nil {
			return err
		}
		if len(items) != 0 {
			t.Fatalf("items = %+v, want empty", items)
		}
		return nil
	}); err != nil {
		t.Fatalf("LockSettleableItems() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestSetPriceMatrixEffectiveToUpdatesDate(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	closed := time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC)
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`
		UPDATE asset_workbench_price_matrix
		SET effective_to = ?, updated_at = NOW()
		WHERE id = ?`)).
		WithArgs(sql.NullTime{Time: closed, Valid: true}, int64(101)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchPriceMatrixSelect() + ` WHERE id = ?`)).
		WithArgs(int64(101)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "worker_type", "job_grade", "difficulty_class", "unit_price", "effective_from", "effective_to", "enabled",
			"revision_no", "created_by", "remark", "created_at", "updated_at",
		}).AddRow(int64(101), "parttime", "J1", "A", 12.5, now, closed, true, 1, int64(7), "", now, now))
	mock.ExpectCommit()

	mysqlDB := New(db)
	workbenchRepo := NewAssetWorkbenchRepo(mysqlDB)
	if err := mysqlDB.RunInTx(context.Background(), func(tx repo.Tx) error {
		item, err := workbenchRepo.SetPriceMatrixEffectiveTo(context.Background(), tx, 101, &closed)
		if err != nil {
			return err
		}
		if item.EffectiveTo == nil || !item.EffectiveTo.Equal(closed) {
			t.Fatalf("EffectiveTo = %+v, want %s", item.EffectiveTo, closed)
		}
		return nil
	}); err != nil {
		t.Fatalf("SetPriceMatrixEffectiveTo() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestAssetWorkbenchSubmissionOrderBySupportsFileAndTimeSorts(t *testing.T) {
	tests := []struct {
		name     string
		orderBy  string
		orderDir string
		want     string
	}{
		{
			name:     "file type desc",
			orderBy:  "file_type",
			orderDir: "desc",
			want:     "(SELECT MIN(LOWER(f.file_type)) FROM asset_workbench_submission_files f WHERE f.submission_id = s.id AND f.deleted_at IS NULL) DESC, s.submitted_at DESC, s.id DESC",
		},
		{
			name:     "filename asc alias",
			orderBy:  "filename",
			orderDir: "asc",
			want:     "(SELECT MIN(LOWER(COALESCE(NULLIF(f.display_name, ''), f.original_filename))) FROM asset_workbench_submission_files f WHERE f.submission_id = s.id AND f.deleted_at IS NULL) ASC, s.submitted_at DESC, s.id DESC",
		},
		{
			name:     "created at asc",
			orderBy:  "created_at",
			orderDir: "asc",
			want:     "s.created_at ASC, s.id ASC",
		},
		{
			name:     "default",
			orderBy:  "unknown",
			orderDir: "asc",
			want:     "s.submitted_at DESC, s.id DESC",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := assetWorkbenchSubmissionOrderBy(tt.orderBy, tt.orderDir); got != tt.want {
				t.Fatalf("assetWorkbenchSubmissionOrderBy(%q, %q) = %q, want %q", tt.orderBy, tt.orderDir, got, tt.want)
			}
		})
	}
}

func TestListEventsPagesIDsBeforeHydratingLightweightRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	defer db.Close()

	now := time.Date(2026, 7, 10, 11, 42, 37, 0, time.UTC)
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT COUNT(*) FROM asset_workbench_events e WHERE 1=1`)).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(int64(2)))
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT e.id FROM asset_workbench_events e WHERE 1=1
		ORDER BY e.id DESC
		LIMIT ? OFFSET ?`)).
		WithArgs(50, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(3902)).AddRow(int64(3901)))
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchEventListSelect(false)+`
		WHERE e.id IN (?,?)
		ORDER BY FIELD(e.id, ?,?)`)).
		WithArgs(int64(3902), int64(3901), int64(3902), int64(3901)).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "actor_user_id", "event_type", "entity_type", "entity_id",
			"before_json", "after_json", "reason", "created_at", "actor_username", "actor_display_name",
		}).
			AddRow(int64(3902), int64(302), domain.AssetWorkbenchEventFileMoved, domain.AssetWorkbenchEntitySubmissionFile, int64(564), nil, nil, "移动到 A 类", now, "test-admin", "测试管理员").
			AddRow(int64(3901), int64(302), domain.AssetWorkbenchEventItemRepriced, domain.AssetWorkbenchEntitySubmissionItem, int64(450), nil, nil, "移动后重新计价", now.Add(-time.Second), "test-admin", "测试管理员"))

	workbenchRepo := NewAssetWorkbenchRepo(New(db))
	items, total, err := workbenchRepo.ListEvents(context.Background(), repo.AssetWorkbenchEventFilter{Page: 1, PageSize: 50})
	if err != nil {
		t.Fatalf("ListEvents() error = %v", err)
	}
	if total != 2 || len(items) != 2 {
		t.Fatalf("ListEvents() total=%d items=%d, want 2", total, len(items))
	}
	if items[0].ID != 3902 || items[0].ActorDisplayName != "测试管理员" || len(items[0].Before) != 0 || len(items[0].After) != 0 {
		t.Fatalf("first event = %+v, want lightweight moved event with actor", items[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestDeletionTraceFiltersCountAndPageAndLinksFiles(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	start := time.Date(2026, 12, 3, 0, 0, 0, 0, time.FixedZone("Asia/Shanghai", 8*3600))
	end := start.AddDate(0, 0, 1)
	actor, cursor := int64(350), int64(200)
	where := "1=1 AND e.actor_user_id = ? AND ((e.event_type = 'item.voided' AND e.entity_type = 'submission_item') OR (e.event_type = 'file.deleted' AND e.entity_type = 'submission_file')) AND e.created_at >= ? AND e.created_at < ? AND e.id < ?"
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COUNT(*) FROM asset_workbench_events e WHERE "+where)).WithArgs(actor, start, end, cursor).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT e.id FROM asset_workbench_events e WHERE "+where+" ORDER BY e.id DESC LIMIT ? OFFSET ?")).WithArgs(actor, start, end, cursor, 100, 0).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(199))
	mock.ExpectQuery(regexp.QuoteMeta(assetWorkbenchEventListSelect(true)+" WHERE e.id IN (?) ORDER BY FIELD(e.id, ?)")).WithArgs(199, 199).WillReturnRows(sqlmock.NewRows([]string{"id", "actor", "event", "entity", "entity_id", "before", "after", "reason", "date", "account", "person", "work", "order", "file", "path", "dir", "voided_at", "submission_no", "difficulty_class", "business_month"}).AddRow(199, 350, "file.deleted", "submission_file", 88, nil, nil, "归档错误", start, "qa", "测试", 64, "AWF123", "海报.jpg", "套图/海报.jpg", "B类", "", "AW123", "B", "2026-11"))
	items, total, err := NewAssetWorkbenchRepo(New(db)).ListEvents(context.Background(), repo.AssetWorkbenchEventFilter{ActorID: &actor, DeletionsOnly: true, DayStart: &start, BeforeID: &cursor, PageSize: 100})
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("total=%d err=%v", total, err)
	}
	trace := items[0].DeletionTrace
	if trace == nil || trace.WorkID == nil || *trace.WorkID != 64 || trace.Filename != "海报.jpg" || trace.OrderNo != "AWF123" || items[0].Before != nil {
		t.Fatalf("unexpected event: %+v", items[0])
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
