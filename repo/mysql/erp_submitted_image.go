package mysqlrepo

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"workflow/repo"
)

// Enqueue only this submission. Use a bound time like ClaimTaskERPOutbox:
// the driver location for DATETIME may differ from the MySQL server clock.
func (r *TaskResourceGroupRepo) EnqueueSubmittedERPImages(ctx context.Context, tx repo.Tx, taskID int64) error {
	_, err := Unwrap(tx).ExecContext(ctx, `
 INSERT INTO task_erp_outbox(task_id,task_sku_item_id,job_type,dedupe_key,payload_json,next_retry_at)
 SELECT g.task_id,g.task_sku_item_id,'task_image_sync',CONCAT('submitted_image:',g.id,':',v.id),
 JSON_OBJECT('stage','submitted','task_id',g.task_id,'group_id',g.id,'revision_id',v.id),
 TIMESTAMPADD(SECOND,3*(ROW_NUMBER() OVER (ORDER BY g.id)-1),CAST(? AS DATETIME))
 FROM task_asset_groups g JOIN task_asset_group_revisions v ON v.id=g.working_revision_id AND v.group_id=g.id
 WHERE g.task_id=? AND g.scope_kind IN ('sku','task') AND g.migration_incomplete=0
 AND v.status='submitted' AND v.source_stage='design' AND v.source_task_asset_id IS NOT NULL
 ON DUPLICATE KEY UPDATE dedupe_key=task_erp_outbox.dedupe_key`, time.Now().UTC(), taskID)
	return err
}

const submittedERPQuery = `
 SELECT COALESCE(NULLIF(si.sku_code,''),NULLIF(t.primary_sku_code,''),t.sku_code,''),s.id,
 COALESCE((SELECT MAX(p.id) FROM task_assets p
 WHERE p.task_id=t.id AND p.source_asset_version_id=s.id AND p.asset_type='preview'
 AND (COALESCE(p.scope_sku_code,'')='' OR BINARY p.scope_sku_code=BINARY COALESCE(NULLIF(si.sku_code,''),NULLIF(t.primary_sku_code,''),t.sku_code))
 AND p.upload_status='uploaded' AND p.deleted_at IS NULL AND p.cleaned_at IS NULL
 AND p.access_revoked_at IS NULL AND p.object_deleted_at IS NULL AND p.binding_state NOT IN ('staged','discarded')),0)
 FROM tasks t JOIN task_asset_groups g ON g.task_id=t.id
 JOIN task_asset_group_revisions v ON v.id=g.working_revision_id AND v.group_id=g.id
 JOIN task_assets s ON s.id=v.source_task_asset_id AND s.task_id=t.id
 LEFT JOIN task_sku_items si ON si.task_id=t.id AND si.id=g.task_sku_item_id
 WHERE t.id=? AND g.id=? AND v.id=? AND t.task_status='PendingAudit'
 AND t.task_type IN ('new_product_development','original_product_development')
 AND t.business_lane='normal' AND t.customization_required=0
 AND v.status='submitted' AND v.source_stage='design' AND g.migration_incomplete=0
 AND s.asset_type='source' AND s.binding_state='bound' AND s.deleted_at IS NULL
 AND s.cleaned_at IS NULL AND s.access_revoked_at IS NULL AND s.object_deleted_at IS NULL
 AND ((g.scope_kind='sku' AND si.sku_code<>'' AND BINARY s.scope_sku_code=BINARY si.sku_code)
   OR (g.scope_kind='task' AND g.task_sku_item_id IS NULL
   AND (COALESCE(s.scope_sku_code,'')='' OR BINARY s.scope_sku_code=BINARY COALESCE(NULLIF(t.primary_sku_code,''),t.sku_code))))`

type submittedImageQueryer interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readSubmittedERPImage(ctx context.Context, q submittedImageQueryer, job repo.SubmittedImageJob, lock bool) (repo.SubmittedImage, error) {
	var out repo.SubmittedImage
	suffix := ""
	if lock {
		suffix = " FOR UPDATE"
	}
	err := q.QueryRowContext(ctx, submittedERPQuery+suffix, job.TaskID, job.GroupID, job.RevisionID).Scan(&out.SKU, &out.SourceID, &out.PreviewID)
	if err == sql.ErrNoRows {
		return repo.SubmittedImage{}, nil
	}
	if err != nil || out.SKU == "" {
		return out, err
	}
	var total, eligible, manual int
	err = q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(image_required=1),0), COALESCE(MAX(image_selection_mode='manual' OR image_source IN ('manual','erp_product_image')),0)
 FROM erp_product_sync_records WHERE task_id=? AND sku_code=?`+suffix, job.TaskID, out.SKU).Scan(&total, &eligible, &manual)
	if err != nil {
		return out, err
	}
	if total == 0 {
		return out, errors.New("submitted SKU projection not ready")
	}
	if total != 1 || eligible != 1 || manual != 0 {
		return repo.SubmittedImage{}, nil
	}
	return out, nil
}

func (r *erpProductImageRepo) SubmittedImage(ctx context.Context, j repo.SubmittedImageJob) (repo.SubmittedImage, error) {
	return readSubmittedERPImage(ctx, r.db.db, j, false)
}
func (r *erpProductImageRepo) WithSubmittedImage(ctx context.Context, j repo.SubmittedImageJob, want repo.SubmittedImage, write func(context.Context)) error {
	return r.db.RunInTx(ctx, func(tx repo.Tx) error {
		actual, err := readSubmittedERPImage(ctx, Unwrap(tx), j, true)
		if err != nil {
			return err
		}
		if actual != want || actual.PreviewID <= 0 {
			return repo.ErrConflict
		}
		var id int64
		if err := Unwrap(tx).QueryRowContext(ctx, `SELECT id FROM task_assets WHERE id=? AND source_asset_version_id=? AND task_id=? AND deleted_at IS NULL AND cleaned_at IS NULL AND access_revoked_at IS NULL AND object_deleted_at IS NULL FOR UPDATE`, want.PreviewID, want.SourceID, j.TaskID).Scan(&id); err != nil {
			return err
		}
		write(ctx)
		return nil
	})
}
