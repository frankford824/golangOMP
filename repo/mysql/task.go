package mysqlrepo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"workflow/domain"
	"workflow/repo"
)

type taskRepo struct {
	db      *DB
	history participantHistory
}

func NewTaskRepo(db *DB) repo.TaskRepo { return &taskRepo{db: db} }

func (r *taskRepo) EnqueueTaskCreateFiling(ctx context.Context, taskID, actorID int64) error {
	if taskID <= 0 {
		return fmt.Errorf("task_id must be positive")
	}
	_, err := r.db.db.ExecContext(ctx, `
		INSERT INTO task_erp_outbox (task_id, job_type, dedupe_key, payload_json)
		VALUES (?, 'task_filing', ?, JSON_OBJECT(
			'task_id', ?, 'operator_id', ?, 'source', 'task_create'
		))
		ON DUPLICATE KEY UPDATE
			status = IF(status = 'succeeded' OR alert_status='stopped', status, 'pending'),
			next_retry_at = IF(status = 'succeeded' OR alert_status='stopped', next_retry_at, NULL),
			lease_token = IF(status = 'succeeded' OR alert_status='stopped', lease_token, NULL),
			lease_until = IF(status = 'succeeded' OR alert_status='stopped', lease_until, NULL)`,
		taskID, fmt.Sprintf("task_filing:create:%d", taskID), taskID, actorID)
	return err
}

func (r *taskRepo) Create(ctx context.Context, tx repo.Tx, task *domain.Task, detail *domain.TaskDetail) (int64, error) {
	sqlTx := Unwrap(tx)
	filingStatus := detail.FilingStatus
	if !filingStatus.Valid() {
		if detail.FiledAt != nil {
			filingStatus = domain.FilingStatusFiled
		} else {
			filingStatus = domain.FilingStatusNotFiled
		}
	}

	res, err := sqlTx.ExecContext(ctx, `
		INSERT INTO tasks
		  (task_no, source_mode, product_id, sku_code, product_name_snapshot,
		   task_type, operator_group_id, owner_team, owner_department, owner_department_id, owner_org_team, owner_team_id, creator_id, requester_id, designer_id, current_handler_id,
		   task_status, priority, deadline_at, need_outsource, is_outsource, business_lane, customization_required, customization_source_type,
		   last_customization_operator_id, warehouse_reject_reason, warehouse_reject_category,
		   is_batch_task, batch_item_count, batch_mode, primary_sku_code, sku_generation_status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.TaskNo,
		string(task.SourceMode),
		toNullInt64(task.ProductID),
		task.SKUCode,
		task.ProductNameSnapshot,
		string(task.TaskType),
		toNullInt64(task.OperatorGroupID),
		task.OwnerTeam,
		sql.NullString{String: task.OwnerDepartment, Valid: strings.TrimSpace(task.OwnerDepartment) != ""},
		toNullInt64(task.OwnerDepartmentID),
		sql.NullString{String: task.OwnerOrgTeam, Valid: strings.TrimSpace(task.OwnerOrgTeam) != ""},
		toNullInt64(task.OwnerTeamID),
		task.CreatorID,
		toNullInt64(task.RequesterID),
		toNullInt64(task.DesignerID),
		toNullInt64(task.CurrentHandlerID),
		string(task.TaskStatus),
		string(task.Priority),
		toNullTime(task.DeadlineAt),
		task.NeedOutsource,
		task.IsOutsource,
		string(domain.NormalizeTaskBusinessLane(task.BusinessLane, task.CustomizationRequired)),
		task.CustomizationRequired,
		string(task.CustomizationSourceType),
		toNullInt64(task.LastCustomizationOperatorID),
		task.WarehouseRejectReason,
		task.WarehouseRejectCategory,
		task.IsBatchTask,
		task.BatchItemCount,
		string(task.BatchMode),
		task.PrimarySKUCode,
		string(task.SKUGenerationStatus),
	)
	if err != nil {
		return 0, fmt.Errorf("insert task: %w", err)
	}
	taskID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id (task): %w", err)
	}

	_, err = sqlTx.ExecContext(ctx, `
		INSERT INTO task_details
		  (task_id, demand_text, copy_text, style_keywords, remark, note, risk_flags_json,
		   category, category_id, category_code, category_name,
		   source_product_id, source_product_name, source_search_entry_code, source_match_type, source_match_rule,
		   matched_category_code, matched_search_entry_code, matched_mapping_rule_json, product_selection_snapshot_json,
		   change_request, design_requirement, set_mode_hint, product_short_name, material_mode, material_other,
			   cost_price_mode, base_sale_price, product_channel, sku_code_type, reference_images_json, reference_file_refs_json, reference_link,
		   spec_text, material, size_text, craft_text,
		   width, height, area, quantity, process,
		   procurement_price, cost_price, estimated_cost, cost_rule_id, cost_rule_name, cost_rule_source,
		   matched_rule_version, prefill_source, prefill_at,
		   requires_manual_review, manual_cost_override, manual_cost_override_reason, override_actor, override_at, filing_status, filing_error_message, filed_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		taskID,
		detail.DemandText,
		detail.CopyText,
		detail.StyleKeywords,
		detail.Remark,
		detail.Note,
		detail.RiskFlagsJSON,
		detail.Category,
		toNullInt64(detail.CategoryID),
		detail.CategoryCode,
		detail.CategoryName,
		toNullInt64(detail.SourceProductID),
		detail.SourceProductName,
		detail.SourceSearchEntryCode,
		detail.SourceMatchType,
		detail.SourceMatchRule,
		detail.MatchedCategoryCode,
		detail.MatchedSearchEntryCode,
		detail.MatchedMappingRuleJSON,
		detail.ProductSelectionSnapshotJSON,
		detail.ChangeRequest,
		detail.DesignRequirement,
		detail.SetModeHint,
		detail.ProductShortName,
		detail.MaterialMode,
		detail.MaterialOther,
		detail.CostPriceMode,
		toNullFloat64(detail.BaseSalePrice),
		detail.ProductChannel,
		string(detail.SKUCodeType),
		detail.ReferenceImagesJSON,
		detail.ReferenceFileRefsJSON,
		detail.ReferenceLink,
		detail.SpecText,
		detail.Material,
		detail.SizeText,
		detail.CraftText,
		toNullFloat64(detail.Width),
		toNullFloat64(detail.Height),
		toNullFloat64(detail.Area),
		toNullInt64(detail.Quantity),
		detail.Process,
		toNullFloat64(detail.ProcurementPrice),
		toNullFloat64(detail.CostPrice),
		toNullFloat64(detail.EstimatedCost),
		toNullInt64(detail.CostRuleID),
		detail.CostRuleName,
		detail.CostRuleSource,
		toNullInt(detail.MatchedRuleVersion),
		detail.PrefillSource,
		toNullTime(detail.PrefillAt),
		detail.RequiresManualReview,
		detail.ManualCostOverride,
		detail.ManualCostOverrideReason,
		detail.OverrideActor,
		toNullTime(detail.OverrideAt),
		string(filingStatus),
		detail.FilingErrorMessage,
		toNullTime(detail.FiledAt),
	)
	if err != nil {
		return 0, fmt.Errorf("insert task_detail: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, taskID); err != nil {
		return 0, err
	}
	return taskID, nil
}

func (r *taskRepo) CreateSKUItems(ctx context.Context, tx repo.Tx, items []*domain.TaskSKUItem) error {
	if len(items) == 0 {
		return nil
	}
	sqlTx := Unwrap(tx)
	stmt, err := sqlTx.PrepareContext(ctx, `
		INSERT INTO task_sku_items
		  (task_id, sequence_no, sku_code, sku_status, sku_origin, product_id, erp_product_id,
			   product_name_snapshot, product_i_id, product_short_name, category_code, material_mode,
			   cost_price_mode, quantity, base_sale_price, cost_price, estimated_cost, cost_rule_id, cost_rule_name,
		   cost_rule_source, matched_rule_version, prefill_source, prefill_at, requires_manual_review,
		   manual_cost_override, manual_cost_override_reason, override_actor, override_at,
			   design_requirement, set_mode_hint, variant_json, reference_file_refs_json, dedupe_key, sku_code_type)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("prepare insert task_sku_items: %w", err)
	}
	defer stmt.Close()

	for _, item := range items {
		if item == nil {
			continue
		}
		res, err := stmt.ExecContext(
			ctx,
			item.TaskID,
			item.SequenceNo,
			item.SKUCode,
			string(item.SKUStatus),
			firstNonEmptyString(item.SKUOrigin, "native"),
			toNullInt64(item.ProductID),
			toNullStringPtr(item.ERPProductID),
			item.ProductNameSnapshot,
			item.ProductIID,
			item.ProductShortName,
			item.CategoryCode,
			item.MaterialMode,
			item.CostPriceMode,
			toNullInt64(item.Quantity),
			toNullFloat64(item.BaseSalePrice),
			toNullFloat64(item.CostPrice),
			toNullFloat64(item.EstimatedCost),
			toNullInt64(item.CostRuleID),
			item.CostRuleName,
			item.CostRuleSource,
			toNullInt(item.MatchedRuleVersion),
			item.PrefillSource,
			toNullTime(item.PrefillAt),
			item.RequiresManualReview,
			item.ManualCostOverride,
			item.ManualCostOverrideReason,
			item.OverrideActor,
			toNullTime(item.OverrideAt),
			item.DesignRequirement,
			item.SetModeHint,
			toNullJSONString(item.VariantJSON),
			marshalReferenceFileRefs(item.ReferenceFileRefs),
			item.DedupeKey,
			string(item.SKUCodeType),
		)
		if err != nil {
			return fmt.Errorf("insert task_sku_item: %w", err)
		}
		if id, err := res.LastInsertId(); err == nil {
			item.ID = id
		}
	}
	return nil
}

func (r *taskRepo) GetByID(ctx context.Context, id int64) (*domain.Task, error) {
	row := r.db.db.QueryRowContext(ctx, `
		SELECT id, task_no, source_mode, product_id, sku_code, product_name_snapshot,
		       task_type, operator_group_id, owner_team, owner_department, owner_org_team, owner_department_id, owner_team_id, creator_id, requester_id, designer_id, current_handler_id,
		       task_status, workflow_revision, priority, deadline_at, need_outsource, is_outsource, COALESCE(business_lane, ''), customization_required, customization_source_type,
		       last_customization_operator_id, warehouse_reject_reason, warehouse_reject_category,
		       is_batch_task, batch_item_count, batch_mode, primary_sku_code, sku_generation_status,
		       created_at, updated_at, (t.task_status='PendingAudit' AND `+taskPendingHandoverSQL+`)
		FROM tasks t WHERE id = ?`, id)
	return scanTask(row)
}

// GetByIDForUpdate returns one task while holding its row lock for the caller's
// transaction. Upload completion uses it to revalidate terminal task state
// before replacing a current resource.
func (r *taskRepo) GetByIDForUpdate(ctx context.Context, tx repo.Tx, id int64) (*domain.Task, error) {
	row := Unwrap(tx).QueryRowContext(ctx, `
		SELECT id, task_no, source_mode, product_id, sku_code, product_name_snapshot,
		       task_type, operator_group_id, owner_team, owner_department, owner_org_team, owner_department_id, owner_team_id, creator_id, requester_id, designer_id, current_handler_id,
		       task_status, workflow_revision, priority, deadline_at, need_outsource, is_outsource, COALESCE(business_lane, ''), customization_required, customization_source_type,
		       last_customization_operator_id, warehouse_reject_reason, warehouse_reject_category,
		       is_batch_task, batch_item_count, batch_mode, primary_sku_code, sku_generation_status,
		       created_at, updated_at, (t.task_status='PendingAudit' AND `+taskPendingHandoverSQL+`)
		FROM tasks t WHERE id = ? FOR UPDATE`, id)
	return scanTask(row)
}

func (r *taskRepo) GetDetailByTaskID(ctx context.Context, taskID int64) (*domain.TaskDetail, error) {
	row := r.db.db.QueryRowContext(ctx, `
		SELECT id, task_id, demand_text, copy_text, style_keywords, remark, COALESCE(note, ''), risk_flags_json,
		       category, category_id, category_code, category_name,
		       source_product_id, source_product_name, source_search_entry_code, source_match_type, source_match_rule,
		       matched_category_code, matched_search_entry_code, matched_mapping_rule_json, product_selection_snapshot_json,
		       change_request, design_requirement, COALESCE(set_mode_hint, 0), product_short_name, material_mode, material_other,
			       cost_price_mode, base_sale_price, product_channel, COALESCE(sku_code_type, ''), reference_images_json, COALESCE(reference_file_refs_json, ''), reference_link,
		       spec_text, material, size_text, craft_text,
		       width, height, area, quantity, process,
		       procurement_price, cost_price, estimated_cost, cost_rule_id, cost_rule_name, cost_rule_source,
		       matched_rule_version, prefill_source, prefill_at,
		       requires_manual_review, manual_cost_override, manual_cost_override_reason, override_actor, override_at,
		       filing_status, COALESCE(filing_error_message, ''), COALESCE(filing_trigger_source, ''),
		       last_filing_attempt_at, last_filed_at, COALESCE(erp_sync_required, 0), COALESCE(erp_sync_version, 0),
		       COALESCE(last_filing_payload_hash, ''), COALESCE(last_filing_payload_json, ''), filed_at, created_at, updated_at
		FROM task_details WHERE task_id = ?`, taskID)

	var detail domain.TaskDetail
	var categoryID, sourceProductID, costRuleID, matchedRuleVersion sql.NullInt64
	var quantity sql.NullInt64
	var procurementPrice, costPrice, width, height, area, estimatedCost, baseSalePrice sql.NullFloat64
	var prefillAt, overrideAt, filedAt, lastFilingAttemptAt, lastFiledAt sql.NullTime
	var erpSyncRequired sql.NullBool
	var erpSyncVersion sql.NullInt64
	err := row.Scan(
		&detail.ID, &detail.TaskID, &detail.DemandText, &detail.CopyText, &detail.StyleKeywords,
		&detail.Remark, &detail.Note, &detail.RiskFlagsJSON, &detail.Category, &categoryID, &detail.CategoryCode, &detail.CategoryName,
		&sourceProductID, &detail.SourceProductName, &detail.SourceSearchEntryCode, &detail.SourceMatchType, &detail.SourceMatchRule,
		&detail.MatchedCategoryCode, &detail.MatchedSearchEntryCode, &detail.MatchedMappingRuleJSON, &detail.ProductSelectionSnapshotJSON,
		&detail.ChangeRequest, &detail.DesignRequirement, &detail.SetModeHint, &detail.ProductShortName, &detail.MaterialMode, &detail.MaterialOther,
		&detail.CostPriceMode, &baseSalePrice, &detail.ProductChannel, &detail.SKUCodeType, &detail.ReferenceImagesJSON, &detail.ReferenceFileRefsJSON, &detail.ReferenceLink,
		&detail.SpecText,
		&detail.Material, &detail.SizeText, &detail.CraftText,
		&width, &height, &area, &quantity, &detail.Process,
		&procurementPrice, &costPrice, &estimatedCost, &costRuleID, &detail.CostRuleName, &detail.CostRuleSource,
		&matchedRuleVersion, &detail.PrefillSource, &prefillAt,
		&detail.RequiresManualReview, &detail.ManualCostOverride, &detail.ManualCostOverrideReason, &detail.OverrideActor, &overrideAt,
		&detail.FilingStatus, &detail.FilingErrorMessage, &detail.FilingTriggerSource,
		&lastFilingAttemptAt, &lastFiledAt, &erpSyncRequired, &erpSyncVersion,
		&detail.LastFilingPayloadHash, &detail.LastFilingPayloadJSON, &filedAt, &detail.CreatedAt, &detail.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan task_detail: %w", err)
	}
	detail.CategoryID = fromNullInt64(categoryID)
	detail.SourceProductID = fromNullInt64(sourceProductID)
	detail.BaseSalePrice = fromNullFloat64(baseSalePrice)
	detail.Width = fromNullFloat64(width)
	detail.Height = fromNullFloat64(height)
	detail.Area = fromNullFloat64(area)
	detail.Quantity = fromNullInt64(quantity)
	detail.ProcurementPrice = fromNullFloat64(procurementPrice)
	detail.CostPrice = fromNullFloat64(costPrice)
	detail.EstimatedCost = fromNullFloat64(estimatedCost)
	detail.CostRuleID = fromNullInt64(costRuleID)
	detail.MatchedRuleVersion = fromNullInt(matchedRuleVersion)
	detail.PrefillAt = fromNullTime(prefillAt)
	detail.OverrideAt = fromNullTime(overrideAt)
	detail.LastFilingAttemptAt = fromNullTime(lastFilingAttemptAt)
	detail.LastFiledAt = fromNullTime(lastFiledAt)
	if erpSyncRequired.Valid {
		detail.ERPSyncRequired = erpSyncRequired.Bool
	}
	if erpSyncVersion.Valid {
		detail.ERPSyncVersion = erpSyncVersion.Int64
	}
	detail.FiledAt = fromNullTime(filedAt)
	if !detail.SKUCodeType.Valid() {
		detail.SKUCodeType = domain.TaskSKUCodeTypeRegular
	}
	if !detail.FilingStatus.Valid() {
		if detail.FiledAt != nil {
			detail.FilingStatus = domain.FilingStatusFiled
		} else {
			detail.FilingStatus = domain.FilingStatusNotFiled
		}
	}
	return &detail, nil
}

func (r *taskRepo) GetSKUItemBySKUCode(ctx context.Context, skuCode string) (*domain.TaskSKUItem, error) {
	row := r.db.db.QueryRowContext(ctx, `
		SELECT id, task_id, sequence_no, sku_code, sku_status, product_id, erp_product_id,
		       filing_status, erp_sync_status, erp_sync_required, erp_sync_version, last_filed_at, COALESCE(filing_error_message, ''),
		       product_name_snapshot, product_short_name, category_code, material_mode,
		       cost_price_mode, quantity, base_sale_price, cost_price, estimated_cost, cost_rule_id, cost_rule_name,
		       cost_rule_source, matched_rule_version, prefill_source, prefill_at, requires_manual_review,
		       manual_cost_override, manual_cost_override_reason, override_actor, override_at,
			       design_requirement, COALESCE(set_mode_hint, 0), variant_json, COALESCE(reference_file_refs_json, ''),
			       dedupe_key, COALESCE(sku_code_type, ''), created_at, updated_at
		FROM task_sku_items
		WHERE sku_code = ?`, skuCode)
	item, err := scanTaskSKUItem(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get task_sku_item by sku_code: %w", err)
	}
	return item, nil
}

func (r *taskRepo) ListSKUItemsByTaskID(ctx context.Context, taskID int64) ([]*domain.TaskSKUItem, error) {
	rows, err := r.db.db.QueryContext(ctx, `
		SELECT id, task_id, sequence_no, sku_code, sku_status, product_id, erp_product_id,
		       filing_status, erp_sync_status, erp_sync_required, erp_sync_version, last_filed_at, COALESCE(filing_error_message, ''),
		       product_name_snapshot, product_short_name, category_code, material_mode,
		       cost_price_mode, quantity, base_sale_price, cost_price, estimated_cost, cost_rule_id, cost_rule_name,
		       cost_rule_source, matched_rule_version, prefill_source, prefill_at, requires_manual_review,
		       manual_cost_override, manual_cost_override_reason, override_actor, override_at,
		       design_requirement, COALESCE(set_mode_hint, 0), variant_json, COALESCE(reference_file_refs_json, ''),
			       dedupe_key, COALESCE(sku_code_type, ''), created_at, updated_at
		FROM task_sku_items
		WHERE task_id = ?
		ORDER BY sequence_no ASC, id ASC`, taskID)
	if err != nil {
		return nil, fmt.Errorf("list task_sku_items: %w", err)
	}
	defer rows.Close()

	items := make([]*domain.TaskSKUItem, 0)
	for rows.Next() {
		item, err := scanTaskSKUItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate task_sku_items: %w", err)
	}
	return items, nil
}

func (r *taskRepo) UpdateSKUItemsFilingProjection(ctx context.Context, tx repo.Tx, taskID int64, filingStatus domain.FilingStatus, syncRequired bool, syncVersion int64, lastFiledAt *time.Time, errorMessage string) error {
	sqlTx := Unwrap(tx)
	skuStatus := domain.TaskSKUStatusGenerated
	switch filingStatus {
	case domain.FilingStatusFiled:
		skuStatus = domain.TaskSKUStatusFiled
	case domain.FilingStatusFilingFailed:
		skuStatus = domain.TaskSKUStatusFilingFailed
	}
	_, err := sqlTx.ExecContext(ctx, `
		UPDATE task_sku_items
		SET sku_status = ?,
		    filing_status = ?,
		    erp_sync_status = ?,
		    erp_sync_required = ?,
		    erp_sync_version = ?,
		    last_filed_at = ?,
		    filing_error_message = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE task_id = ?`,
		string(skuStatus),
		string(filingStatus),
		string(filingStatus),
		syncRequired,
		syncVersion,
		toNullTime(lastFiledAt),
		errorMessage,
		taskID,
	)
	if err != nil {
		return fmt.Errorf("update task_sku_items filing projection: %w", err)
	}
	return nil
}

func (r *taskRepo) UpdateSKUItemFilingProjection(ctx context.Context, tx repo.Tx, taskID, skuItemID int64, filingStatus domain.FilingStatus, syncRequired bool, syncVersion int64, lastFiledAt *time.Time, errorMessage string) error {
	sqlTx := Unwrap(tx)
	skuStatus := domain.TaskSKUStatusGenerated
	switch filingStatus {
	case domain.FilingStatusFiled:
		skuStatus = domain.TaskSKUStatusFiled
	case domain.FilingStatusFilingFailed:
		skuStatus = domain.TaskSKUStatusFilingFailed
	}
	_, err := sqlTx.ExecContext(ctx, `
		UPDATE task_sku_items
		SET sku_status = ?,
		    filing_status = ?,
		    erp_sync_status = ?,
		    erp_sync_required = ?,
		    erp_sync_version = ?,
		    last_filed_at = ?,
		    filing_error_message = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE task_id = ? AND id = ?`,
		string(skuStatus),
		string(filingStatus),
		string(filingStatus),
		syncRequired,
		syncVersion,
		toNullTime(lastFiledAt),
		errorMessage,
		taskID,
		skuItemID,
	)
	if err != nil {
		return fmt.Errorf("update task_sku_item filing projection: %w", err)
	}
	return nil
}

func (r *taskRepo) UpdateSKUItemCostInfo(ctx context.Context, tx repo.Tx, item *domain.TaskSKUItem) error {
	if item == nil {
		return fmt.Errorf("update task_sku_item cost info: item is nil")
	}
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx, `
			UPDATE task_sku_items
			SET product_name_snapshot = ?,
			    product_short_name = ?,
			    category_code = ?,
			    material_mode = ?,
			    cost_price_mode = ?,
			    quantity = ?,
			    base_sale_price = ?,
			    design_requirement = ?,
			    cost_price = ?,
			    estimated_cost = ?,
			    cost_rule_id = ?,
		    cost_rule_name = ?,
		    cost_rule_source = ?,
		    matched_rule_version = ?,
		    prefill_source = ?,
		    prefill_at = ?,
		    requires_manual_review = ?,
		    manual_cost_override = ?,
		    manual_cost_override_reason = ?,
		    override_actor = ?,
		    override_at = ?,
		    erp_sync_required = 1,
		    erp_sync_version = erp_sync_version + 1,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND task_id = ?`,
		item.ProductNameSnapshot,
		item.ProductShortName,
		item.CategoryCode,
		item.MaterialMode,
		item.CostPriceMode,
		toNullInt64(item.Quantity),
		toNullFloat64(item.BaseSalePrice),
		item.DesignRequirement,
		toNullFloat64(item.CostPrice),
		toNullFloat64(item.EstimatedCost),
		toNullInt64(item.CostRuleID),
		item.CostRuleName,
		item.CostRuleSource,
		toNullInt(item.MatchedRuleVersion),
		item.PrefillSource,
		toNullTime(item.PrefillAt),
		item.RequiresManualReview,
		item.ManualCostOverride,
		item.ManualCostOverrideReason,
		item.OverrideActor,
		toNullTime(item.OverrideAt),
		item.ID,
		item.TaskID,
	)
	if err != nil {
		return fmt.Errorf("update task_sku_item cost info: %w", err)
	}
	return nil
}

// Keep both index columns in ORDER BY: MySQL can then stop its reverse
// (task_id, sequence) scan as soon as it finds a qualifying event.
const taskListBusinessTimeSQL = `COALESCE((SELECT activity_event.created_at
     FROM task_event_logs activity_event
    WHERE activity_event.task_id = t.id
      AND activity_event.event_type NOT IN
          ('task.filing.triggered','task.filing.readback_confirmed',
           'task.erp_image.auto_synced','task.erp_image.auto_sync_failed','task.erp_image.awaiting_upload')
      AND NOT (activity_event.event_type='task.cost.updated' AND
            COALESCE(JSON_VALUE(activity_event.payload,'$.source'),'') IN ('cost_sync_ack','cost_sync_agree'))
    ORDER BY activity_event.task_id DESC, activity_event.sequence DESC
    LIMIT 1), t.created_at)`

// A handover clears current_handler_id until the recipient accepts it.
const taskPendingHandoverSQL = `EXISTS (
	SELECT 1 FROM audit_handovers ah_pending
	WHERE ah_pending.task_id = t.id AND ah_pending.status = 'pending_takeover'
)`

func (r *taskRepo) List(ctx context.Context, filter repo.TaskListFilter) ([]*domain.TaskListItem, int64, error) {
	matches, err := r.matchingEvents(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	opts := taskListQueryBuildOptions{
		EventTaskIDs:             matches.ids,
		UseSearchDocumentKeyword: !filter.NameOnly && taskListSearchDocumentKeywordSupported(filter.Keyword) && taskSearchDocumentsTableExists(ctx, r.db.db),
	}
	spec, err := buildTaskListQuerySpecWithOptions(filter, nil, opts)
	if err != nil {
		return nil, 0, err
	}
	items, total, err := r.queryTaskListPage(ctx, filter, spec)
	if err != nil && spec.usesFullText && ctx.Err() == nil &&
		(isMySQLFullTextCacheLimit(err) || isMySQLFullTextIndexMissing(err)) {
		// Rebuild both queries once. The failed page and a successful full-text
		// count may otherwise describe different result sets.
		opts.LiteralDocumentKeyword = true
		spec, err = buildTaskListQuerySpecWithOptions(filter, nil, opts)
		if err != nil {
			return nil, 0, err
		}
		items, total, err = r.queryTaskListPage(ctx, filter, spec)
	}
	if err != nil {
		return nil, 0, err
	}
	if err := r.addTaskMatchReasons(ctx, filter, items, matches.reasons); err != nil {
		return nil, 0, err
	}
	if err := r.hydrateTaskListSKUItems(ctx, items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (r *taskRepo) queryTaskListPage(ctx context.Context, filter repo.TaskListFilter, spec taskListQuerySpec) ([]*domain.TaskListItem, int64, error) {
	countQuery := fmt.Sprintf(`SELECT COUNT(*) %s WHERE %s`, spec.countFromSQL, spec.whereSQL)
	var total int64
	countCtx, cancelCount := mysqlReadQueryContext(ctx)
	if err := r.db.db.QueryRowContext(countCtx, countQuery, spec.args...).Scan(&total); err != nil {
		cancelCount()
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}
	cancelCount()

	page, pageSize := normalizePage(filter.Page, filter.PageSize)
	offset := (page - 1) * pageSize

	query := fmt.Sprintf(`
		SELECT t.id, t.task_no, t.product_id, t.sku_code, t.product_name_snapshot,
		       t.task_type, t.source_mode, t.owner_team, COALESCE(t.owner_department, ''), COALESCE(t.owner_org_team, ''), t.owner_department_id, t.owner_team_id, t.workflow_revision, t.priority, t.creator_id, t.requester_id, t.designer_id, t.current_handler_id,
		       COALESCE(requester_user.display_name, requester_user.username, ''), COALESCE(creator_user.display_name, creator_user.username, ''), COALESCE(designer_user.display_name, designer_user.username, ''), COALESCE(handler_user.display_name, handler_user.username, ''),
		       t.task_status, t.created_at,
		       `+taskListBusinessTimeSQL+` AS business_updated_at,
		       t.deadline_at, COALESCE(t.business_lane, ''), t.customization_required,
		       t.is_batch_task, t.batch_item_count, t.batch_mode, COALESCE(t.primary_sku_code, ''), COALESCE(td.sku_code_type, ''),
		       td.category, td.category_code, td.category_name,
		       td.source_product_id, td.source_product_name, td.source_search_entry_code, td.source_match_type, td.source_match_rule,
		       td.matched_category_code, td.matched_search_entry_code, td.product_selection_snapshot_json,
		       td.spec_text, td.material, td.size_text, td.craft_text,
		       td.cost_price, td.estimated_cost, td.cost_rule_id, td.cost_rule_name, td.cost_rule_source,
		       td.matched_rule_version, td.prefill_source, td.prefill_at,
		       td.requires_manual_review, td.manual_cost_override, td.manual_cost_override_reason, td.override_actor, td.override_at,
		       td.filing_status, COALESCE(td.filing_error_message, ''), COALESCE(td.filing_trigger_source, ''),
		       td.last_filing_attempt_at, td.last_filed_at, COALESCE(td.erp_sync_required, 0), COALESCE(td.erp_sync_version, 0),
		       COALESCE(td.last_filing_payload_hash, ''), COALESCE(td.last_filing_payload_json, ''), td.filed_at,
		       CASE WHEN t.task_status <> 'PendingAudit' THEN ''
		            WHEN t.current_handler_id > 0 THEN 'claimed'
		            WHEN `+taskPendingHandoverSQL+` THEN 'handover'
		            ELSE 'unclaimed' END AS audit_state
		%s
		%s
		WHERE %s
		ORDER BY %s
		LIMIT ? OFFSET ?`, spec.fromSQL, taskActorNameJoins(), spec.whereSQL, taskListOrderBy(filter.Sort))
	pageArgs := append(append([]interface{}{}, spec.args...), pageSize, offset)

	queryCtx, cancelQuery := mysqlReadQueryContext(ctx)
	rows, err := r.db.db.QueryContext(queryCtx, query, pageArgs...)
	if err != nil {
		cancelQuery()
		return nil, 0, fmt.Errorf("list tasks: %w", err)
	}
	defer cancelQuery()
	defer rows.Close()

	var items []*domain.TaskListItem
	for rows.Next() {
		item, err := scanTaskListItemRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func taskListOrderBy(sortToken string) string {
	token := strings.TrimSpace(sortToken)
	desc := strings.HasPrefix(token, "-")
	field := strings.TrimPrefix(token, "-")
	column := "business_updated_at"
	switch field {
	case "task_no":
		column = "t.task_no"
	case "due_at":
		column = "t.deadline_at"
	case "created_at":
		column = "t.created_at"
	case "updated_at", "":
		// Task list "updated_at" is the latest business event, not the physical
		// tasks.updated_at column. Maintenance backfills may touch thousands of
		// task rows in one second and must not scramble the user-facing order.
		column = "business_updated_at"
	default:
		column = "business_updated_at"
		desc = true
	}
	direction := "ASC"
	if desc || field == "" {
		direction = "DESC"
	}
	return column + " " + direction + ", t.id DESC"
}

func taskActorNameJoins() string {
	return `
			LEFT JOIN users requester_user ON requester_user.id = t.requester_id
			LEFT JOIN users creator_user ON creator_user.id = t.creator_id
			LEFT JOIN users designer_user ON designer_user.id = t.designer_id
			LEFT JOIN users handler_user ON handler_user.id = t.current_handler_id`
}

func (r *taskRepo) ListFilterOptions(ctx context.Context, filter repo.TaskListFilter) (*domain.TaskFilterOptions, error) {
	participants, err := r.listTaskActorFilterOptions(ctx, "participants", filter)
	if err != nil {
		return nil, fmt.Errorf("list task participants: %w", err)
	}
	creators, err := r.listTaskActorFilterOptions(ctx, "creator_id", filter)
	if err != nil {
		return nil, fmt.Errorf("list task creator filter options: %w", err)
	}
	designers, err := r.listTaskActorFilterOptions(ctx, "designer_id", filter)
	if err != nil {
		return nil, fmt.Errorf("list task designer filter options: %w", err)
	}
	auditors, err := r.listTaskActorFilterOptions(ctx, "current_handler_id", filter)
	if err != nil {
		return nil, fmt.Errorf("list current task auditors: %w", err)
	}
	departments, err := r.listTaskDepartmentFilterOptions(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list task department filter options: %w", err)
	}
	teams, err := r.listTaskTeamFilterOptions(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list task team filter options: %w", err)
	}
	return &domain.TaskFilterOptions{
		Participants:     participants,
		Creators:         creators,
		Auditors:         auditors,
		Designers:        designers,
		OwnerDepartments: departments,
		OwnerTeams:       teams,
	}, nil
}

func (r *taskRepo) listTaskActorFilterOptions(ctx context.Context, actorColumn string, filter repo.TaskListFilter) ([]domain.TaskFilterActorOption, error) {
	switch actorColumn {
	case "creator_id", "designer_id", "current_handler_id", "participants":
	default:
		return nil, fmt.Errorf("unsupported task actor filter column %q", actorColumn)
	}
	whereSQL, scopeArgs := taskFilterOptionsScopeWhere(filter)
	if actorColumn == "current_handler_id" {
		whereSQL += " AND t.task_status = 'PendingAudit'"
	}
	var source string
	if actorColumn == "participants" {
		pairs, err := r.participantPairs(ctx)
		if err != nil {
			return nil, err
		}
		source = participantSourceSQL(whereSQL)
		scopeArgs = append(scopeArgs, pairs)
	} else {
		source = "SELECT t.id,t.updated_at,t." + actorColumn + " AS actor_id FROM tasks t WHERE " + whereSQL
	}
	query := fmt.Sprintf(`
        SELECT actor_id,
		       COALESCE(NULLIF(u.display_name, ''), NULLIF(u.username, ''), CAST(actor_id AS CHAR)) AS name,
		       COALESCE(u.username, '') AS username,
		       COALESCE(u.display_name, '') AS display_name,
		       COALESCE(u.department, '') AS department,
		       COALESCE(u.team, '') AS team,
		       COUNT(DISTINCT actor_tasks.id) AS task_count,
               MAX(actor_tasks.updated_at) AS last_used_at
          FROM (%s) actor_tasks
          LEFT JOIN users u ON u.id = actor_tasks.actor_id
         WHERE actor_tasks.actor_id > 0
		 GROUP BY actor_id, u.username, u.display_name, u.department, u.team
		 ORDER BY last_used_at DESC, task_count DESC, actor_id DESC`, source)
	rows, err := r.db.db.QueryContext(ctx, query, scopeArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	options := make([]domain.TaskFilterActorOption, 0, 64)
	for rows.Next() {
		var option domain.TaskFilterActorOption
		var username, displayName, department, team sql.NullString
		var lastUsedAt sql.NullTime
		if err := rows.Scan(
			&option.ID,
			&option.Name,
			&username,
			&displayName,
			&department,
			&team,
			&option.TaskCount,
			&lastUsedAt,
		); err != nil {
			return nil, err
		}
		if username.Valid {
			option.Username = username.String
		}
		if displayName.Valid {
			option.DisplayName = displayName.String
		}
		if department.Valid {
			option.Department = department.String
		}
		if team.Valid {
			option.Team = team.String
		}
		option.LastUsedAt = fromNullTime(lastUsedAt)
		options = append(options, option)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return options, nil
}

func (r *taskRepo) listTaskDepartmentFilterOptions(ctx context.Context, filter repo.TaskListFilter) ([]domain.TaskFilterOrgOption, error) {
	whereSQL, scopeArgs := taskFilterOptionsScopeWhere(filter)
	rows, err := r.db.db.QueryContext(ctx, `
		SELECT t.owner_department_id,
		       COALESCE(NULLIF(d.name, ''), NULLIF(MAX(t.owner_department), ''), CAST(t.owner_department_id AS CHAR)) AS name,
		       COUNT(*) AS task_count,
		       MAX(t.updated_at) AS last_used_at
		  FROM tasks t
		  LEFT JOIN org_departments d ON d.id = t.owner_department_id
		 WHERE t.owner_department_id IS NOT NULL AND t.owner_department_id > 0 AND `+whereSQL+`
		 GROUP BY t.owner_department_id, d.name
		 ORDER BY last_used_at DESC, task_count DESC, t.owner_department_id DESC`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	options := make([]domain.TaskFilterOrgOption, 0, 32)
	for rows.Next() {
		var option domain.TaskFilterOrgOption
		var lastUsedAt sql.NullTime
		if err := rows.Scan(&option.ID, &option.Name, &option.TaskCount, &lastUsedAt); err != nil {
			return nil, err
		}
		option.LastUsedAt = fromNullTime(lastUsedAt)
		options = append(options, option)
	}
	return options, rows.Err()
}

func (r *taskRepo) listTaskTeamFilterOptions(ctx context.Context, filter repo.TaskListFilter) ([]domain.TaskFilterOrgOption, error) {
	whereSQL, scopeArgs := taskFilterOptionsScopeWhere(filter)
	rows, err := r.db.db.QueryContext(ctx, `
		SELECT t.owner_team_id,
		       COALESCE(NULLIF(team.name, ''), NULLIF(MAX(t.owner_org_team), ''), CAST(t.owner_team_id AS CHAR)) AS name,
		       COALESCE(team.department_id, MAX(t.owner_department_id)) AS department_id,
		       COALESCE(NULLIF(department.name, ''), NULLIF(MAX(t.owner_department), '')) AS department_name,
		       COUNT(*) AS task_count,
		       MAX(t.updated_at) AS last_used_at
		  FROM tasks t
		  LEFT JOIN org_teams team ON team.id = t.owner_team_id
		  LEFT JOIN org_departments department ON department.id = team.department_id
		 WHERE t.owner_team_id IS NOT NULL AND t.owner_team_id > 0 AND `+whereSQL+`
		 GROUP BY t.owner_team_id, team.name, team.department_id, department.name
		 ORDER BY last_used_at DESC, task_count DESC, t.owner_team_id DESC`, scopeArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	options := make([]domain.TaskFilterOrgOption, 0, 64)
	for rows.Next() {
		var option domain.TaskFilterOrgOption
		var departmentID sql.NullInt64
		var departmentName sql.NullString
		var lastUsedAt sql.NullTime
		if err := rows.Scan(&option.ID, &option.Name, &departmentID, &departmentName, &option.TaskCount, &lastUsedAt); err != nil {
			return nil, err
		}
		option.DepartmentID = fromNullInt64(departmentID)
		option.DepartmentName = departmentName.String
		option.LastUsedAt = fromNullTime(lastUsedAt)
		options = append(options, option)
	}
	return options, rows.Err()
}

func taskFilterOptionsScopeWhere(filter repo.TaskListFilter) (string, []interface{}) {
	where := []string{"1=1"}
	args := make([]interface{}, 0, 16)
	appendTaskDataScopeWhere(&where, &args, filter)
	return strings.Join(where, " AND "), args
}

func (r *taskRepo) hydrateTaskListSKUItems(ctx context.Context, items []*domain.TaskListItem) error {
	if len(items) == 0 {
		return nil
	}
	taskIDs := make([]int64, 0, len(items))
	byID := make(map[int64]*domain.TaskListItem, len(items))
	for _, item := range items {
		if item == nil || item.ID <= 0 {
			continue
		}
		taskIDs = append(taskIDs, item.ID)
		byID[item.ID] = item
	}
	if len(taskIDs) == 0 {
		return nil
	}
	placeholders := strings.TrimRight(strings.Repeat("?,", len(taskIDs)), ",")
	args := make([]interface{}, 0, len(taskIDs))
	for _, id := range taskIDs {
		args = append(args, id)
	}
	rows, err := r.db.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, task_id, sequence_no, sku_code, sku_status,
		       product_name_snapshot, product_short_name, design_requirement,
		       filing_status, erp_sync_status, erp_sync_required, erp_sync_version,
		       last_filed_at, COALESCE(filing_error_message, ''),
		       created_at, updated_at
		  FROM task_sku_items
		 WHERE task_id IN (%s)
		 ORDER BY task_id ASC, sequence_no ASC, id ASC`, placeholders), args...)
	if err != nil {
		return fmt.Errorf("hydrate task list sku items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		item, err := scanTaskListSKUItemRow(rows)
		if err != nil {
			return err
		}
		if taskItem := byID[item.TaskID]; taskItem != nil {
			taskItem.SKUItems = append(taskItem.SKUItems, item)
			if taskItem.BatchItemCount == 0 {
				taskItem.BatchItemCount = len(taskItem.SKUItems)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("hydrate task list sku items rows: %w", err)
	}
	return nil
}

func (r *taskRepo) UpdateStatus(ctx context.Context, tx repo.Tx, id int64, status domain.TaskStatus) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET task_status = ? WHERE id = ?`,
		string(status), id,
	)
	if err != nil {
		return fmt.Errorf("update task status: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) UpdateSKUItemBusinessInfo(ctx context.Context, tx repo.Tx, item *domain.TaskSKUItem) error {
	if item == nil {
		return fmt.Errorf("update task_sku_item business info: item is nil")
	}
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx, `
			UPDATE task_sku_items
			SET product_name_snapshot = ?,
			    product_short_name = ?,
			    category_code = ?,
			    quantity = ?,
			    design_requirement = ?,
			    cost_price = ?,
			    estimated_cost = ?,
			    cost_rule_id = ?,
			    cost_rule_name = ?,
			    cost_rule_source = ?,
			    matched_rule_version = ?,
			    prefill_source = ?,
			    prefill_at = ?,
			    requires_manual_review = ?,
			    manual_cost_override = ?,
			    manual_cost_override_reason = ?,
			    override_actor = ?,
			    override_at = ?,
			    variant_json = ?,
			    reference_file_refs_json = ?,
			    erp_sync_required = 1,
			    erp_sync_version = erp_sync_version + 1,
			    updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND task_id = ?`,
		item.ProductNameSnapshot,
		item.ProductShortName,
		item.CategoryCode,
		toNullInt64(item.Quantity),
		item.DesignRequirement,
		toNullFloat64(item.CostPrice),
		toNullFloat64(item.EstimatedCost),
		toNullInt64(item.CostRuleID),
		item.CostRuleName,
		item.CostRuleSource,
		toNullInt(item.MatchedRuleVersion),
		item.PrefillSource,
		toNullTime(item.PrefillAt),
		item.RequiresManualReview,
		item.ManualCostOverride,
		item.ManualCostOverrideReason,
		item.OverrideActor,
		toNullTime(item.OverrideAt),
		toNullJSONString(item.VariantJSON),
		marshalReferenceFileRefs(item.ReferenceFileRefs),
		item.ID,
		item.TaskID,
	)
	if err != nil {
		return fmt.Errorf("update task_sku_item business info: %w", err)
	}
	return nil
}

func (r *taskRepo) UpdateDetailBusinessInfo(ctx context.Context, tx repo.Tx, detail *domain.TaskDetail) error {
	sqlTx := Unwrap(tx)
	filingStatus := detail.FilingStatus
	if !filingStatus.Valid() {
		if detail.FiledAt != nil {
			filingStatus = domain.FilingStatusFiled
		} else {
			filingStatus = domain.FilingStatusNotFiled
		}
	}
	_, err := sqlTx.ExecContext(ctx, `
		UPDATE task_details
		SET category = ?,
		    category_id = ?,
		    category_code = ?,
		    category_name = ?,
		    source_product_id = ?,
		    source_product_name = ?,
		    source_search_entry_code = ?,
		    source_match_type = ?,
		    source_match_rule = ?,
		    matched_category_code = ?,
		    matched_search_entry_code = ?,
		    matched_mapping_rule_json = ?,
		    product_selection_snapshot_json = ?,
		    change_request = ?,
		    design_requirement = ?,
		    product_short_name = ?,
		    note = ?,
		    reference_file_refs_json = ?,
		    reference_link = ?,
		    spec_text = ?,
		    material = ?,
		    size_text = ?,
		    craft_text = ?,
		    width = ?,
		    height = ?,
		    area = ?,
		    quantity = ?,
		    process = ?,
		    procurement_price = ?,
		    cost_price = ?,
		    estimated_cost = ?,
		    cost_rule_id = ?,
		    cost_rule_name = ?,
		    cost_rule_source = ?,
		    matched_rule_version = ?,
		    prefill_source = ?,
		    prefill_at = ?,
		    requires_manual_review = ?,
		    manual_cost_override = ?,
		    manual_cost_override_reason = ?,
		    override_actor = ?,
		    override_at = ?,
		    filing_status = ?,
		    filing_error_message = ?,
		    filing_trigger_source = ?,
		    last_filing_attempt_at = ?,
		    last_filed_at = ?,
		    erp_sync_required = ?,
		    erp_sync_version = ?,
		    last_filing_payload_hash = ?,
		    last_filing_payload_json = ?,
		    filed_at = ?,
		    updated_at = CURRENT_TIMESTAMP
		WHERE task_id = ?`,
		detail.Category,
		toNullInt64(detail.CategoryID),
		detail.CategoryCode,
		detail.CategoryName,
		toNullInt64(detail.SourceProductID),
		detail.SourceProductName,
		detail.SourceSearchEntryCode,
		detail.SourceMatchType,
		detail.SourceMatchRule,
		detail.MatchedCategoryCode,
		detail.MatchedSearchEntryCode,
		detail.MatchedMappingRuleJSON,
		detail.ProductSelectionSnapshotJSON,
		detail.ChangeRequest,
		detail.DesignRequirement,
		detail.ProductShortName,
		detail.Note,
		detail.ReferenceFileRefsJSON,
		detail.ReferenceLink,
		detail.SpecText,
		detail.Material,
		detail.SizeText,
		detail.CraftText,
		toNullFloat64(detail.Width),
		toNullFloat64(detail.Height),
		toNullFloat64(detail.Area),
		toNullInt64(detail.Quantity),
		detail.Process,
		toNullFloat64(detail.ProcurementPrice),
		toNullFloat64(detail.CostPrice),
		toNullFloat64(detail.EstimatedCost),
		toNullInt64(detail.CostRuleID),
		detail.CostRuleName,
		detail.CostRuleSource,
		toNullInt(detail.MatchedRuleVersion),
		detail.PrefillSource,
		toNullTime(detail.PrefillAt),
		detail.RequiresManualReview,
		detail.ManualCostOverride,
		detail.ManualCostOverrideReason,
		detail.OverrideActor,
		toNullTime(detail.OverrideAt),
		string(filingStatus),
		detail.FilingErrorMessage,
		detail.FilingTriggerSource,
		toNullTime(detail.LastFilingAttemptAt),
		toNullTime(detail.LastFiledAt),
		detail.ERPSyncRequired,
		detail.ERPSyncVersion,
		detail.LastFilingPayloadHash,
		detail.LastFilingPayloadJSON,
		toNullTime(detail.FiledAt),
		detail.TaskID,
	)
	if err != nil {
		return fmt.Errorf("update task detail business info: %w", err)
	}
	// 列表与详情展示的「更新时间」读的是 tasks.updated_at。只改 task_details 时它不会动，
	// 运营编辑完备注或设计需求后看到的仍是旧时间。
	if _, err := sqlTx.ExecContext(ctx, `UPDATE tasks SET updated_at = CURRENT_TIMESTAMP WHERE id = ?`, detail.TaskID); err != nil {
		return fmt.Errorf("touch task updated_at after business info update: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, detail.TaskID); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) UpdatePriority(ctx context.Context, tx repo.Tx, id int64, priority domain.TaskPriority) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET priority = ? WHERE id = ?`,
		string(priority), id,
	)
	if err != nil {
		return fmt.Errorf("update task priority: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) UpdateDeadline(ctx context.Context, tx repo.Tx, id int64, deadlineAt *time.Time) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET deadline_at = ? WHERE id = ?`,
		toNullTime(deadlineAt), id,
	)
	if err != nil {
		return fmt.Errorf("update task deadline: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) UpdateProductBinding(ctx context.Context, tx repo.Tx, task *domain.Task) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET product_id = ?, sku_code = ?, product_name_snapshot = ? WHERE id = ?`,
		toNullInt64(task.ProductID),
		task.SKUCode,
		task.ProductNameSnapshot,
		task.ID,
	)
	if err != nil {
		return fmt.Errorf("update task product binding: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, task.ID); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) UpdateDesigner(ctx context.Context, tx repo.Tx, id int64, designerID *int64) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET designer_id = ? WHERE id = ?`,
		toNullInt64(designerID), id,
	)
	if err != nil {
		return fmt.Errorf("update task designer: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
		return err
	}
	return nil
}

func (r *taskRepo) ClaimPendingAssignment(ctx context.Context, tx repo.Tx, id int64, designerID int64, resultingStatus domain.TaskStatus) (bool, error) {
	sqlTx := Unwrap(tx)
	res, err := sqlTx.ExecContext(ctx, `
		UPDATE tasks
		   SET designer_id = ?,
		       current_handler_id = ?,
		       task_status = ?
		 WHERE id = ?
		   AND task_status = ?
		   AND designer_id IS NULL
		   AND current_handler_id IS NULL`,
		designerID,
		designerID,
		string(resultingStatus),
		id,
		string(domain.TaskStatusPendingAssign),
	)
	if err != nil {
		return false, fmt.Errorf("claim pending task assignment: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("claim pending task assignment rows affected: %w", err)
	}
	if affected == 1 {
		if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
			return false, err
		}
	}
	return affected == 1, nil
}

func (r *taskRepo) UpdateHandler(ctx context.Context, tx repo.Tx, id int64, handlerID *int64) error {
	sqlTx := Unwrap(tx)
	_, err := sqlTx.ExecContext(ctx,
		`UPDATE tasks SET current_handler_id = ? WHERE id = ?`,
		toNullInt64(handlerID), id,
	)
	if err != nil {
		return fmt.Errorf("update task handler: %w", err)
	}
	if err := reindexTaskSearchDocument(ctx, sqlTx, id); err != nil {
		return err
	}
	return nil
}

func scanTask(row *sql.Row) (*domain.Task, error) {
	var t domain.Task
	var productID, operatorGroupID, ownerDepartmentID, ownerTeamID, requesterID, designerID, currentHandlerID, lastCustomizationOperatorID sql.NullInt64
	var deadlineAt sql.NullTime
	var ownerDepartment, ownerOrgTeam, businessLane, customizationSourceType, warehouseRejectReason, warehouseRejectCategory sql.NullString
	var primarySKUCode sql.NullString
	err := row.Scan(
		&t.ID, &t.TaskNo, &t.SourceMode, &productID, &t.SKUCode, &t.ProductNameSnapshot,
		&t.TaskType, &operatorGroupID, &t.OwnerTeam, &ownerDepartment, &ownerOrgTeam, &ownerDepartmentID, &ownerTeamID, &t.CreatorID, &requesterID, &designerID, &currentHandlerID,
		&t.TaskStatus, &t.WorkflowRevision, &t.Priority, &deadlineAt, &t.NeedOutsource, &t.IsOutsource, &businessLane, &t.CustomizationRequired, &customizationSourceType,
		&lastCustomizationOperatorID, &warehouseRejectReason, &warehouseRejectCategory,
		&t.IsBatchTask, &t.BatchItemCount, &t.BatchMode, &primarySKUCode, &t.SKUGenerationStatus,
		&t.CreatedAt, &t.UpdatedAt, &t.PendingAuditHandover,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("scan task: %w", err)
	}
	t.ProductID = fromNullInt64(productID)
	t.OperatorGroupID = fromNullInt64(operatorGroupID)
	t.OwnerDepartmentID = fromNullInt64(ownerDepartmentID)
	t.OwnerTeamID = fromNullInt64(ownerTeamID)
	t.RequesterID = fromNullInt64(requesterID)
	t.DesignerID = fromNullInt64(designerID)
	t.CurrentHandlerID = fromNullInt64(currentHandlerID)
	t.LastCustomizationOperatorID = fromNullInt64(lastCustomizationOperatorID)
	if ownerDepartment.Valid {
		t.OwnerDepartment = ownerDepartment.String
	}
	if ownerOrgTeam.Valid {
		t.OwnerOrgTeam = ownerOrgTeam.String
	}
	t.DeadlineAt = fromNullTime(deadlineAt)
	if businessLane.Valid {
		t.BusinessLane = domain.NormalizeTaskBusinessLane(domain.TaskBusinessLane(businessLane.String), t.CustomizationRequired)
	} else {
		t.BusinessLane = domain.TaskBusinessLaneFromLegacy(t.CustomizationRequired)
	}
	if customizationSourceType.Valid {
		t.CustomizationSourceType = domain.CustomizationSourceType(customizationSourceType.String)
	}
	if warehouseRejectReason.Valid {
		t.WarehouseRejectReason = warehouseRejectReason.String
	}
	if warehouseRejectCategory.Valid {
		t.WarehouseRejectCategory = warehouseRejectCategory.String
	}
	if primarySKUCode.Valid {
		t.PrimarySKUCode = primarySKUCode.String
	}
	if !t.BatchMode.Valid() {
		t.BatchMode = domain.TaskBatchModeSingle
	}
	if t.PrimarySKUCode == "" {
		t.PrimarySKUCode = t.SKUCode
	}
	if t.BatchItemCount == 0 && t.SKUCode != "" {
		t.BatchItemCount = 1
	}
	if !t.SKUGenerationStatus.Valid() {
		if t.TaskType == domain.TaskTypeNewProductDevelopment || t.TaskType == domain.TaskTypePurchaseTask {
			t.SKUGenerationStatus = domain.TaskSKUGenerationStatusCompleted
		} else {
			t.SKUGenerationStatus = domain.TaskSKUGenerationStatusNotApplicable
		}
	}
	return &t, nil
}

func scanTaskRow(rows *sql.Rows) (*domain.Task, error) {
	var t domain.Task
	var productID, operatorGroupID, ownerDepartmentID, ownerTeamID, requesterID, designerID, currentHandlerID, lastCustomizationOperatorID sql.NullInt64
	var deadlineAt sql.NullTime
	var ownerDepartment, ownerOrgTeam, businessLane, customizationSourceType, warehouseRejectReason, warehouseRejectCategory sql.NullString
	var primarySKUCode sql.NullString
	err := rows.Scan(
		&t.ID, &t.TaskNo, &t.SourceMode, &productID, &t.SKUCode, &t.ProductNameSnapshot,
		&t.TaskType, &operatorGroupID, &t.OwnerTeam, &ownerDepartment, &ownerOrgTeam, &ownerDepartmentID, &ownerTeamID,
		&t.CreatorID, &requesterID, &designerID, &currentHandlerID,
		&t.TaskStatus, &t.WorkflowRevision, &t.Priority, &deadlineAt, &t.NeedOutsource, &t.IsOutsource, &businessLane, &t.CustomizationRequired, &customizationSourceType,
		&lastCustomizationOperatorID, &warehouseRejectReason, &warehouseRejectCategory,
		&t.IsBatchTask, &t.BatchItemCount, &t.BatchMode, &primarySKUCode, &t.SKUGenerationStatus,
		&t.CreatedAt, &t.UpdatedAt, &t.PendingAuditHandover,
	)
	if err != nil {
		return nil, fmt.Errorf("scan task row: %w", err)
	}
	t.ProductID = fromNullInt64(productID)
	t.OperatorGroupID = fromNullInt64(operatorGroupID)
	t.OwnerDepartmentID = fromNullInt64(ownerDepartmentID)
	t.OwnerTeamID = fromNullInt64(ownerTeamID)
	t.RequesterID = fromNullInt64(requesterID)
	t.DesignerID = fromNullInt64(designerID)
	t.CurrentHandlerID = fromNullInt64(currentHandlerID)
	t.LastCustomizationOperatorID = fromNullInt64(lastCustomizationOperatorID)
	if ownerDepartment.Valid {
		t.OwnerDepartment = ownerDepartment.String
	}
	if ownerOrgTeam.Valid {
		t.OwnerOrgTeam = ownerOrgTeam.String
	}
	t.DeadlineAt = fromNullTime(deadlineAt)
	if businessLane.Valid {
		t.BusinessLane = domain.NormalizeTaskBusinessLane(domain.TaskBusinessLane(businessLane.String), t.CustomizationRequired)
	} else {
		t.BusinessLane = domain.TaskBusinessLaneFromLegacy(t.CustomizationRequired)
	}
	if customizationSourceType.Valid {
		t.CustomizationSourceType = domain.CustomizationSourceType(customizationSourceType.String)
	}
	if warehouseRejectReason.Valid {
		t.WarehouseRejectReason = warehouseRejectReason.String
	}
	if warehouseRejectCategory.Valid {
		t.WarehouseRejectCategory = warehouseRejectCategory.String
	}
	if primarySKUCode.Valid {
		t.PrimarySKUCode = primarySKUCode.String
	}
	if !t.BatchMode.Valid() {
		t.BatchMode = domain.TaskBatchModeSingle
	}
	if t.PrimarySKUCode == "" {
		t.PrimarySKUCode = t.SKUCode
	}
	if t.BatchItemCount == 0 && t.SKUCode != "" {
		t.BatchItemCount = 1
	}
	if !t.SKUGenerationStatus.Valid() {
		if t.TaskType == domain.TaskTypeNewProductDevelopment || t.TaskType == domain.TaskTypePurchaseTask {
			t.SKUGenerationStatus = domain.TaskSKUGenerationStatusCompleted
		} else {
			t.SKUGenerationStatus = domain.TaskSKUGenerationStatusNotApplicable
		}
	}
	return &t, nil
}

func scanTaskListItemRow(rows *sql.Rows) (*domain.TaskListItem, error) {
	var item domain.TaskListItem
	var productID, requesterID, designerID, currentHandlerID sql.NullInt64
	var sourceProductID sql.NullInt64
	var ownerDepartmentID, ownerTeamID sql.NullInt64
	var deadlineAt sql.NullTime
	var batchMode sql.NullString
	var primarySKUCode sql.NullString
	var businessLane sql.NullString
	var costRuleID, matchedRuleVersion sql.NullInt64
	var costPrice, estimatedCost sql.NullFloat64
	var category, categoryCode, categoryName sql.NullString
	var sourceProductName, sourceSearchEntryCode, sourceMatchType, sourceMatchRule sql.NullString
	var matchedCategoryCode, matchedSearchEntryCode sql.NullString
	var productSelectionSnapshotJSON sql.NullString
	var specText, material, sizeText, craftText sql.NullString
	var costRuleName, costRuleSource, prefillSource, manualCostOverrideReason, overrideActor sql.NullString
	var requiresManualReview, manualCostOverride sql.NullBool
	var filingStatus sql.NullString
	var filingErrorMessage, filingTriggerSource, lastFilingPayloadHash, lastFilingPayloadJSON sql.NullString
	var requesterName, creatorName, designerName, currentHandlerName sql.NullString
	var erpSyncRequired sql.NullBool
	var erpSyncVersion sql.NullInt64
	var prefillAt, overrideAt, filedAt, lastFilingAttemptAt, lastFiledAt sql.NullTime
	if err := rows.Scan(
		&item.ID, &item.TaskNo, &productID, &item.SKUCode, &item.ProductNameSnapshot,
		&item.TaskType, &item.SourceMode, &item.OwnerTeam, &item.OwnerDepartment, &item.OwnerOrgTeam, &ownerDepartmentID, &ownerTeamID, &item.WorkflowRevision, &item.Priority, &item.CreatorID, &requesterID, &designerID, &currentHandlerID,
		&requesterName, &creatorName, &designerName, &currentHandlerName,
		&item.TaskStatus, &item.CreatedAt, &item.UpdatedAt, &deadlineAt, &businessLane, &item.CustomizationRequired,
		&item.IsBatchTask, &item.BatchItemCount, &batchMode, &primarySKUCode, &item.SKUCodeType,
		&category, &categoryCode, &categoryName,
		&sourceProductID, &sourceProductName, &sourceSearchEntryCode, &sourceMatchType, &sourceMatchRule,
		&matchedCategoryCode, &matchedSearchEntryCode, &productSelectionSnapshotJSON,
		&specText, &material, &sizeText, &craftText,
		&costPrice, &estimatedCost, &costRuleID, &costRuleName, &costRuleSource,
		&matchedRuleVersion, &prefillSource, &prefillAt,
		&requiresManualReview, &manualCostOverride, &manualCostOverrideReason, &overrideActor, &overrideAt,
		&filingStatus, &filingErrorMessage, &filingTriggerSource, &lastFilingAttemptAt, &lastFiledAt, &erpSyncRequired, &erpSyncVersion,
		&lastFilingPayloadHash, &lastFilingPayloadJSON, &filedAt, &item.AuditState,
	); err != nil {
		return nil, fmt.Errorf("scan task list item: %w", err)
	}
	item.ProductID = fromNullInt64(productID)
	item.OwnerDepartmentID = fromNullInt64(ownerDepartmentID)
	item.OwnerTeamID = fromNullInt64(ownerTeamID)
	item.RequesterID = fromNullInt64(requesterID)
	item.DesignerID = fromNullInt64(designerID)
	item.CurrentHandlerID = fromNullInt64(currentHandlerID)
	item.DeadlineAt = fromNullTime(deadlineAt)
	if businessLane.Valid {
		item.BusinessLane = domain.NormalizeTaskBusinessLane(domain.TaskBusinessLane(businessLane.String), item.CustomizationRequired)
	} else {
		item.BusinessLane = domain.TaskBusinessLaneFromLegacy(item.CustomizationRequired)
	}
	item.WorkflowLane = item.BusinessLane.WorkflowLane()
	if batchMode.Valid {
		item.BatchMode = domain.TaskBatchMode(batchMode.String)
	}
	if primarySKUCode.Valid {
		item.PrimarySKUCode = primarySKUCode.String
	}
	if !item.BatchMode.Valid() {
		item.BatchMode = domain.TaskBatchModeSingle
	}
	if item.PrimarySKUCode == "" {
		item.PrimarySKUCode = item.SKUCode
	}
	if !item.SKUCodeType.Valid() {
		item.SKUCodeType = domain.TaskSKUCodeTypeRegular
	}
	if item.BatchItemCount == 0 && item.SKUCode != "" {
		item.BatchItemCount = 1
	}
	if category.Valid {
		item.Category = category.String
	}
	if requesterName.Valid {
		item.RequesterName = requesterName.String
	}
	if creatorName.Valid {
		item.CreatorName = creatorName.String
	}
	if designerName.Valid {
		item.DesignerName = designerName.String
	}
	if currentHandlerName.Valid {
		item.CurrentHandlerName = currentHandlerName.String
	}
	if categoryCode.Valid {
		item.CategoryCode = categoryCode.String
	}
	if categoryName.Valid {
		item.CategoryName = categoryName.String
	}
	item.SourceProductID = fromNullInt64(sourceProductID)
	if sourceProductName.Valid {
		item.SourceProductName = sourceProductName.String
	}
	if sourceSearchEntryCode.Valid {
		item.SourceSearchEntryCode = sourceSearchEntryCode.String
	}
	if sourceMatchType.Valid {
		item.SourceMatchType = sourceMatchType.String
	}
	if sourceMatchRule.Valid {
		item.SourceMatchRule = sourceMatchRule.String
	}
	if matchedCategoryCode.Valid {
		item.MatchedCategoryCode = matchedCategoryCode.String
	}
	if matchedSearchEntryCode.Valid {
		item.MatchedSearchEntryCode = matchedSearchEntryCode.String
	}
	if productSelectionSnapshotJSON.Valid {
		item.ProductSelectionSnapshotJSON = productSelectionSnapshotJSON.String
	}
	if specText.Valid {
		item.SpecText = specText.String
	}
	if material.Valid {
		item.Material = material.String
	}
	if sizeText.Valid {
		item.SizeText = sizeText.String
	}
	if craftText.Valid {
		item.CraftText = craftText.String
	}
	item.CostPrice = fromNullFloat64(costPrice)
	item.EstimatedCost = fromNullFloat64(estimatedCost)
	item.CostRuleID = fromNullInt64(costRuleID)
	if costRuleName.Valid {
		item.CostRuleName = costRuleName.String
	}
	if costRuleSource.Valid {
		item.CostRuleSource = costRuleSource.String
	}
	item.MatchedRuleVersion = fromNullInt(matchedRuleVersion)
	if prefillSource.Valid {
		item.PrefillSource = prefillSource.String
	}
	item.PrefillAt = fromNullTime(prefillAt)
	if requiresManualReview.Valid {
		item.RequiresManualReview = requiresManualReview.Bool
	}
	if manualCostOverride.Valid {
		item.ManualCostOverride = manualCostOverride.Bool
	}
	if manualCostOverrideReason.Valid {
		item.ManualCostOverrideReason = manualCostOverrideReason.String
	}
	if overrideActor.Valid {
		item.OverrideActor = overrideActor.String
	}
	item.OverrideAt = fromNullTime(overrideAt)
	if filingStatus.Valid {
		item.FilingStatus = domain.FilingStatus(filingStatus.String)
	}
	if filingErrorMessage.Valid {
		item.FilingErrorMessage = filingErrorMessage.String
	}
	if filingTriggerSource.Valid {
		item.FilingTriggerSource = filingTriggerSource.String
	}
	item.LastFilingAttemptAt = fromNullTime(lastFilingAttemptAt)
	item.LastFiledAt = fromNullTime(lastFiledAt)
	if erpSyncRequired.Valid {
		item.ERPSyncRequired = erpSyncRequired.Bool
	}
	if erpSyncVersion.Valid {
		item.ERPSyncVersion = erpSyncVersion.Int64
	}
	if lastFilingPayloadHash.Valid {
		item.LastFilingPayloadHash = lastFilingPayloadHash.String
	}
	if lastFilingPayloadJSON.Valid {
		item.LastFilingPayloadJSON = lastFilingPayloadJSON.String
	}
	if !item.FilingStatus.Valid() {
		if filedAt.Valid {
			item.FilingStatus = domain.FilingStatusFiled
		} else {
			item.FilingStatus = domain.FilingStatusNotFiled
		}
	}
	item.FiledAt = fromNullTime(filedAt)
	return &item, nil
}

func scanTaskSKUItem(scanner interface{ Scan(...interface{}) error }) (*domain.TaskSKUItem, error) {
	var item domain.TaskSKUItem
	var productID sql.NullInt64
	var erpProductID sql.NullString
	var filingStatus string
	var erpSyncStatus string
	var lastFiledAt sql.NullTime
	var prefillAt, overrideAt sql.NullTime
	var quantity sql.NullInt64
	var baseSalePrice, costPrice, estimatedCost sql.NullFloat64
	var costRuleID sql.NullInt64
	var matchedRuleVersion sql.NullInt64
	var variantJSON []byte
	var referenceFileRefsJSON sql.NullString
	if err := scanner.Scan(
		&item.ID,
		&item.TaskID,
		&item.SequenceNo,
		&item.SKUCode,
		&item.SKUStatus,
		&productID,
		&erpProductID,
		&filingStatus,
		&erpSyncStatus,
		&item.ERPSyncRequired,
		&item.ERPSyncVersion,
		&lastFiledAt,
		&item.FilingErrorMessage,
		&item.ProductNameSnapshot,
		&item.ProductShortName,
		&item.CategoryCode,
		&item.MaterialMode,
		&item.CostPriceMode,
		&quantity,
		&baseSalePrice,
		&costPrice,
		&estimatedCost,
		&costRuleID,
		&item.CostRuleName,
		&item.CostRuleSource,
		&matchedRuleVersion,
		&item.PrefillSource,
		&prefillAt,
		&item.RequiresManualReview,
		&item.ManualCostOverride,
		&item.ManualCostOverrideReason,
		&item.OverrideActor,
		&overrideAt,
		&item.DesignRequirement,
		&item.SetModeHint,
		&variantJSON,
		&referenceFileRefsJSON,
		&item.DedupeKey,
		&item.SKUCodeType,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, fmt.Errorf("scan task_sku_item: %w", err)
	}
	item.ProductID = fromNullInt64(productID)
	item.ERPProductID = fromNullString(erpProductID)
	if !item.SKUCodeType.Valid() {
		item.SKUCodeType = domain.TaskSKUCodeTypeRegular
	}
	item.FilingStatus = domain.FilingStatus(filingStatus)
	if !item.FilingStatus.Valid() {
		item.FilingStatus = domain.FilingStatusPending
	}
	item.ERPSyncStatus = domain.FilingStatus(erpSyncStatus)
	if !item.ERPSyncStatus.Valid() {
		item.ERPSyncStatus = item.FilingStatus
	}
	item.LastFiledAt = fromNullTime(lastFiledAt)
	item.Quantity = fromNullInt64(quantity)
	item.BaseSalePrice = fromNullFloat64(baseSalePrice)
	item.CostPrice = fromNullFloat64(costPrice)
	item.EstimatedCost = fromNullFloat64(estimatedCost)
	item.CostRuleID = fromNullInt64(costRuleID)
	item.MatchedRuleVersion = fromNullInt(matchedRuleVersion)
	item.PrefillAt = fromNullTime(prefillAt)
	item.OverrideAt = fromNullTime(overrideAt)
	if len(variantJSON) > 0 {
		item.VariantJSON = append(item.VariantJSON[:0], variantJSON...)
		item.ProductIID = productIIDFromVariantJSON(variantJSON)
	}
	if referenceFileRefsJSON.Valid {
		item.ReferenceFileRefs = domain.ParseReferenceFileRefsJSON(referenceFileRefsJSON.String)
	}
	if item.ReferenceFileRefs == nil {
		item.ReferenceFileRefs = []domain.ReferenceFileRef{}
	}
	return &item, nil
}

func scanTaskListSKUItemRow(scanner interface{ Scan(...interface{}) error }) (*domain.TaskSKUItem, error) {
	var item domain.TaskSKUItem
	var filingStatus string
	var erpSyncStatus string
	var lastFiledAt sql.NullTime
	if err := scanner.Scan(
		&item.ID,
		&item.TaskID,
		&item.SequenceNo,
		&item.SKUCode,
		&item.SKUStatus,
		&item.ProductNameSnapshot,
		&item.ProductShortName,
		&item.DesignRequirement,
		&filingStatus,
		&erpSyncStatus,
		&item.ERPSyncRequired,
		&item.ERPSyncVersion,
		&lastFiledAt,
		&item.FilingErrorMessage,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan task list sku item: %w", err)
	}
	item.FilingStatus = domain.FilingStatus(filingStatus)
	item.ERPSyncStatus = domain.FilingStatus(erpSyncStatus)
	item.LastFiledAt = fromNullTime(lastFiledAt)
	if !item.SKUStatus.Valid() {
		item.SKUStatus = domain.TaskSKUStatusReserved
	}
	if !item.FilingStatus.Valid() {
		if item.LastFiledAt != nil {
			item.FilingStatus = domain.FilingStatusFiled
		} else {
			item.FilingStatus = domain.FilingStatusNotFiled
		}
	}
	if !item.ERPSyncStatus.Valid() {
		item.ERPSyncStatus = item.FilingStatus
	}
	return &item, nil
}

func productIIDFromVariantJSON(raw []byte) string {
	if len(raw) == 0 {
		return ""
	}
	var obj map[string]interface{}
	if err := json.Unmarshal(raw, &obj); err != nil {
		return ""
	}
	for _, key := range []string{"product_i_id", "i_id"} {
		if value, ok := obj[key]; ok {
			if text, ok := value.(string); ok {
				return strings.TrimSpace(text)
			}
		}
	}
	return ""
}

func marshalReferenceFileRefs(refs []domain.ReferenceFileRef) string {
	normalized := domain.NormalizeReferenceFileRefs(refs)
	if len(normalized) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(normalized)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

type taskListQuerySpec struct {
	usesFullText bool
	fromSQL      string
	countFromSQL string
	whereSQL     string
	args         []interface{}
}

type taskListQueryBuildOptions struct {
	EventTaskIDs             []int64
	LiteralDocumentKeyword   bool
	UseSearchDocumentKeyword bool
}

func buildTaskListQuerySpec(filter repo.TaskListFilter, candidateFilters []domain.TaskQueryFilterDefinition) (taskListQuerySpec, error) {
	return buildTaskListQuerySpecWithOptions(filter, candidateFilters, taskListQueryBuildOptions{})
}

func buildTaskListQuerySpecWithOptions(filter repo.TaskListFilter, candidateFilters []domain.TaskQueryFilterDefinition, options taskListQueryBuildOptions) (taskListQuerySpec, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if err := appendTaskQueryDefinitionWhere(&where, &args, filter.TaskQueryFilterDefinition); err != nil {
		return taskListQuerySpec{}, err
	}
	if clause, clauseArgs, err := buildTaskBoardCandidateScopeClause(candidateFilters); err != nil {
		return taskListQuerySpec{}, err
	} else if clause != "" {
		where = append(where, clause)
		args = append(args, clauseArgs...)
	}
	if err := appendTaskOperationalBucketWhere(&where, &args, filter.OperationalBucket, time.Now().UTC()); err != nil {
		return taskListQuerySpec{}, err
	}

	if filter.MineActorID != nil {
		actorID := *filter.MineActorID
		where = append(where, `(
			t.created_at >= ?
			AND (
				t.creator_id = ?
				OR t.current_handler_id = ?
				OR (COALESCE(t.current_handler_id,0)=0 AND t.designer_id = ? AND t.task_status IN (?, ?, ?))
			)
		)`)
		args = append(args,
			time.Date(2026, time.June, 30, 0, 0, 0, 0, taskOperationalLocation()),
			actorID,
			actorID,
			actorID, string(domain.TaskStatusAssigned), string(domain.TaskStatusInProgress), string(domain.TaskStatusBlocked),
		)
		where = append(where, "t.task_status NOT IN (?, ?, ?)")
		args = append(args, string(domain.TaskStatusCompleted), string(domain.TaskStatusArchived), string(domain.TaskStatusCancelled))
	}
	if err := appendTaskSelection(&where, &args, filter, options.EventTaskIDs); err != nil {
		return taskListQuerySpec{}, err
	}
	if filter.CreatorID != nil {
		where = append(where, "t.creator_id = ?")
		args = append(args, *filter.CreatorID)
	}
	switch filter.AuditState {
	case domain.TaskAuditClaimed:
		where = append(where, "t.current_handler_id > 0")
	case domain.TaskAuditUnclaimed:
		where = append(where, "COALESCE(t.current_handler_id, 0) = 0", "NOT "+taskPendingHandoverSQL)
	case domain.TaskAuditHandover:
		where = append(where, "COALESCE(t.current_handler_id, 0) = 0", taskPendingHandoverSQL)
	}
	if filter.CurrentHandlerID != nil {
		where = append(where, "t.current_handler_id = ?")
		args = append(args, *filter.CurrentHandlerID)
	}
	if filter.DesignerID != nil {
		where = append(where, "t.designer_id = ?")
		args = append(args, *filter.DesignerID)
	}
	if filter.DesignerEmpty != nil && *filter.DesignerEmpty {
		where = append(where, "(t.designer_id IS NULL OR t.designer_id = 0)")
	}
	if filter.Overdue != nil {
		overdueExpr := `(t.deadline_at IS NOT NULL AND t.deadline_at < ? AND t.task_status NOT IN (?, ?, ?))`
		if *filter.Overdue {
			where = append(where, overdueExpr)
			args = append(args, time.Now(), string(domain.TaskStatusCompleted), string(domain.TaskStatusArchived), string(domain.TaskStatusCancelled))
		} else {
			where = append(where, "NOT "+overdueExpr)
			args = append(args, time.Now(), string(domain.TaskStatusCompleted), string(domain.TaskStatusArchived), string(domain.TaskStatusCancelled))
		}
	}
	if filter.CreatedFrom != nil {
		where = append(where, "t.created_at >= ?")
		args = append(args, *filter.CreatedFrom)
	}
	if filter.CreatedTo != nil {
		where = append(where, "t.created_at <= ?")
		args = append(args, *filter.CreatedTo)
	}
	usesFullText := false
	if terms := strings.Fields(filter.Keyword); filter.NameOnly && len(terms) > 0 {
		clause, values := taskListNameMatch(terms)
		where = append(where, clause)
		args = append(args, values...)
	} else if !filter.NameOnly && strings.TrimSpace(filter.Keyword) != "" {
		kw := normalizeTaskListKeyword(filter.Keyword)
		if codes := taskListKeywordCodes(filter.Keyword); len(codes) > 0 {
			// A pasted list is a union of exact identities, not a full-text
			// phrase. Use source tables so child SKUs do not wait for indexing.
			placeholders := strings.TrimRight(strings.Repeat("?,", len(codes)), ",")
			branches := []string{
				"SELECT id FROM tasks WHERE task_no IN (" + placeholders + ")",
				"SELECT id FROM tasks WHERE sku_code IN (" + placeholders + ")",
				"SELECT id FROM tasks WHERE primary_sku_code IN (" + placeholders + ")",
				"SELECT task_id FROM task_sku_items WHERE sku_code IN (" + placeholders + ")",
			}
			where = append(where, "t.id IN ("+strings.Join(branches, " UNION ALL ")+")")
			for range branches {
				for _, code := range codes {
					args = append(args, code)
				}
			}
		} else if options.UseSearchDocumentKeyword {
			// Recall matching task ids from the search-document read model via a
			// UNION ALL of indexed lookups, then semi-join with t.id IN (...).
			// Keeping the union inside an IN subquery lets each branch use its own
			// BTREE / FULLTEXT index and keeps every placeholder in WHERE order,
			// instead of an OR predicate that scans the whole document table.
			recallSQL, recallArgs, fullText := taskSearchDocumentKeywordRecall(kw, options.LiteralDocumentKeyword)
			usesFullText = fullText
			if recallSQL != "" {
				where = append(where, "t.id IN ("+recallSQL+")")
				args = append(args, recallArgs...)
			} else {
				where = append(where, "1 = 0")
			}
		} else {
			keywordClauses := []string{
				"t.product_name_snapshot LIKE ?",
				"t.owner_team LIKE ?",
				"COALESCE(t.owner_department, '') LIKE ?",
				"COALESCE(t.owner_org_team, '') LIKE ?",
				`EXISTS (
				SELECT 1
				  FROM users task_keyword_actor
				 WHERE task_keyword_actor.id IN (t.creator_id, t.requester_id, t.designer_id, t.current_handler_id)
					   AND (
						task_keyword_actor.display_name LIKE ?
						OR task_keyword_actor.username LIKE ?
					   )
			)`,
				`EXISTS (
				SELECT 1
				  FROM task_sku_items tsi_text
				 WHERE tsi_text.task_id = t.id
				   AND (
					tsi_text.product_name_snapshot LIKE ?
					OR tsi_text.product_short_name LIKE ?
					OR tsi_text.design_requirement LIKE ?
				   )
			)`,
			}
			keywordArgs := []interface{}{kw.Like, kw.Like, kw.Like, kw.Like, kw.Like, kw.Like, kw.Like, kw.Like, kw.Like}
			if kw.HasInt64 {
				keywordClauses = append(keywordClauses, "t.id = ?")
				keywordArgs = append(keywordArgs, kw.Int64)
			}
			if kw.IsCode {
				keywordClauses = append(keywordClauses,
					"t.task_no = ?",
					"t.sku_code = ?",
					"t.primary_sku_code = ?",
					"t.task_no LIKE ?",
					"t.sku_code LIKE ?",
					"t.primary_sku_code LIKE ?",
					`EXISTS (
					SELECT 1
					  FROM task_sku_items tsi
					 WHERE tsi.task_id = t.id
					   AND (tsi.sku_code = ? OR tsi.sku_code LIKE ?)
				)`,
				)
				keywordArgs = append(keywordArgs, kw.Upper, kw.Upper, kw.Upper, kw.Upper+"%", kw.Upper+"%", kw.Upper+"%", kw.Upper, kw.Upper+"%")
			} else {
				keywordClauses = append(keywordClauses,
					"t.task_no LIKE ?",
					"t.sku_code LIKE ?",
					"t.primary_sku_code LIKE ?",
					`EXISTS (
					SELECT 1
					  FROM task_sku_items tsi
					 WHERE tsi.task_id = t.id
					   AND tsi.sku_code LIKE ?
				)`,
				)
				keywordArgs = append(keywordArgs, kw.Like, kw.Like, kw.Like, kw.Like)
			}
			where = append(where, "("+strings.Join(keywordClauses, " OR ")+")")
			args = append(args, keywordArgs...)
		}
	}
	if filter.ExcludePendingAuditHandover {
		where = append(where, `NOT EXISTS (
			SELECT 1
			  FROM audit_handovers ah_pending
			 WHERE ah_pending.task_id = t.id
			   AND ah_pending.status = ?
		)`)
		args = append(args, string(domain.HandoverStatusPendingTakeover))
	}
	appendTaskDataScopeWhere(&where, &args, filter)

	whereSQL := strings.Join(where, " AND ")
	baseFromSQL := taskListBaseFromSQL()
	return taskListQuerySpec{
		fromSQL:      baseFromSQL,
		usesFullText: usesFullText,
		countFromSQL: baseFromSQL,
		whereSQL:     whereSQL,
		args:         args,
	}, nil
}

func appendTaskOperationalBucketWhere(
	where *[]string,
	args *[]interface{},
	bucket domain.TaskOperationalBucket,
	now time.Time,
) error {
	if bucket == "" {
		return nil
	}
	if !bucket.Valid() {
		return fmt.Errorf("invalid task operational bucket %q", bucket)
	}

	todayStart, tomorrowStart, _, _ := taskOperationalBoundaries(now, taskOperationalLocation())
	switch bucket {
	case domain.TaskOperationalBucketActive:
		*where = append(*where, "t.task_status NOT IN ('Completed', 'Archived', 'Cancelled')")
	case domain.TaskOperationalBucketDesignPending:
		*where = append(*where, "t.task_status IN ('Draft', 'PendingAssign', 'Assigned', 'InProgress')")
	case domain.TaskOperationalBucketPendingAudit:
		*where = append(*where, "t.task_status = 'PendingAudit'", "t.task_type <> 'retouch_task'")
	case domain.TaskOperationalBucketHandover:
		*where = append(*where, "t.task_status = 'PendingAudit'", "COALESCE(t.current_handler_id, 0) = 0", taskPendingHandoverSQL)
	case domain.TaskOperationalBucketCustomizationInProgress:
		*where = append(*where,
			"t.task_status NOT IN ('Completed', 'Archived', 'Cancelled')",
			"(COALESCE(t.business_lane, '') = 'customization' OR t.customization_required = 1)",
		)
	case domain.TaskOperationalBucketOverdue:
		*where = append(*where,
			"t.task_status NOT IN ('Completed', 'Archived', 'Cancelled')",
			"t.deadline_at IS NOT NULL",
			"t.deadline_at < ?",
		)
		*args = append(*args, todayStart)
	case domain.TaskOperationalBucketDueToday:
		*where = append(*where, "t.deadline_at >= ?", "t.deadline_at < ?")
		*args = append(*args, todayStart, tomorrowStart)
	case domain.TaskOperationalBucketTodayCreated:
		*where = append(*where, "t.created_at >= ?", "t.created_at < ?")
		*args = append(*args, todayStart, tomorrowStart)
	}
	return nil
}

func taskListBaseFromSQL() string {
	return `
		FROM tasks t
		LEFT JOIN task_details td ON td.task_id = t.id`
}

func taskListSearchDocumentKeywordSupported(keyword string) bool {
	kw := normalizeTaskListKeyword(keyword)
	return kw.HasInt64 || kw.IsCode || len([]rune(kw.Raw)) >= 2
}

// taskSearchDocumentKeywordRecall returns a subquery selecting matching task ids
// from task_search_documents plus its ordered args, for use as
// `t.id IN (<recall>)`. Code / numeric keywords recall through a UNION ALL of
// indexed lookups. The final return value indicates whether MATCH was used.
func taskSearchDocumentKeywordRecall(kw normalizedSearchKeyword, literal bool) (string, []interface{}, bool) {
	if kw.HasInt64 || kw.IsCode {
		branches := make([]string, 0, 14)
		args := make([]interface{}, 0, 14)
		if kw.HasInt64 {
			branches = append(branches, "SELECT task_id FROM task_search_documents WHERE task_id = ?")
			args = append(args, kw.Int64)
			if len([]rune(kw.Raw)) >= 2 {
				branches = append(branches, "SELECT task_id FROM task_sku_items WHERE sku_code LIKE ?")
				args = append(args, kw.Like)
			}
		}
		if kw.IsCode {
			exact := []string{"task_no", "sku_code", "primary_sku_code", "product_i_id"}
			for _, col := range exact {
				branches = append(branches, "SELECT task_id FROM task_search_documents WHERE "+col+" = ?")
				args = append(args, kw.Upper)
			}
			for _, col := range exact {
				branches = append(branches, "SELECT task_id FROM task_search_documents WHERE "+col+" LIKE ?")
				args = append(args, kw.Upper+"%")
			}
			branches = append(branches,
				"SELECT task_id FROM task_sku_items WHERE sku_code = ?",
				"SELECT task_id FROM task_sku_items WHERE sku_code LIKE ?",
			)
			args = append(args, kw.Upper, kw.Upper+"%")
		}
		if len(branches) == 0 {
			return "", nil, false
		}
		return "SELECT task_id FROM (" + strings.Join(branches, " UNION ALL ") + ") tsd_kw", args, false
	}
	if len([]rune(kw.Raw)) >= 2 {
		// Pasted product paths contain many common ngrams. InnoDB can exhaust
		// its per-query result cache even when just one title matches. Search
		// the same document literally, including punctuation and dimensions.
		if literal || strings.Count(kw.Raw, "/")+strings.Count(kw.Raw, "／") >= 2 {
			return "SELECT task_id FROM task_search_documents WHERE INSTR(search_text, ?) > 0", []interface{}{kw.Raw}, false
		}
		return "SELECT task_id FROM task_search_documents WHERE MATCH(search_text) AGAINST (? IN BOOLEAN MODE)", []interface{}{booleanPhraseSearchQuery(kw.Raw)}, true
	}
	return "", nil, false
}

func appendTaskDataScopeWhere(where *[]string, args *[]interface{}, filter repo.TaskListFilter) {
	if filter.ScopeViewAll {
		return
	}
	scopeClauses := make([]string, 0, 8)
	scopeArgs := make([]interface{}, 0, 32)

	if len(filter.ScopeUserIDs) > 0 {
		userIDs := int64ValuesToInterfaces(filter.ScopeUserIDs)
		if len(userIDs) > 0 {
			placeholders := strings.TrimRight(strings.Repeat("?,", len(userIDs)), ",")
			scopeClauses = append(scopeClauses,
				"(t.creator_id IN ("+placeholders+") OR t.designer_id IN ("+placeholders+") OR t.current_handler_id IN ("+placeholders+"))",
			)
			scopeArgs = append(scopeArgs, userIDs...)
			scopeArgs = append(scopeArgs, userIDs...)
			scopeArgs = append(scopeArgs, userIDs...)
		}
	}
	if len(filter.ScopeDepartmentIDs) > 0 {
		clause, clauseArgs := buildInt64InClause("t.owner_department_id", filter.ScopeDepartmentIDs)
		if clause != "" {
			scopeClauses = append(scopeClauses, clause)
			scopeArgs = append(scopeArgs, clauseArgs...)
		}
	}
	if len(filter.ScopeTeamIDs) > 0 {
		clause, clauseArgs := buildInt64InClause("t.owner_team_id", filter.ScopeTeamIDs)
		if clause != "" {
			scopeClauses = append(scopeClauses, clause)
			scopeArgs = append(scopeArgs, clauseArgs...)
		}
	}
	if len(scopeClauses) == 0 {
		*where = append(*where, "1=0")
		return
	}
	*where = append(*where, "("+strings.Join(scopeClauses, " OR ")+")")
	*args = append(*args, scopeArgs...)
}

func businessLaneConditionSQL(lane domain.TaskBusinessLane) string {
	switch lane {
	case domain.TaskBusinessLaneCustomization:
		return "(COALESCE(t.business_lane, '') = 'customization' OR (COALESCE(t.business_lane,'') NOT IN ('normal','customization') AND t.customization_required = 1))"
	case domain.TaskBusinessLaneNormal:
		return "(t.business_lane = 'normal' OR (COALESCE(t.business_lane,'') NOT IN ('normal','customization') AND COALESCE(t.customization_required,0) = 0))"
	default:
		return ""
	}
}

func int64ValuesToInterfaces(values []int64) []interface{} {
	out := make([]interface{}, 0, len(values))
	for _, value := range values {
		if value <= 0 {
			continue
		}
		out = append(out, value)
	}
	return out
}

func stringsToSlice(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func appendTaskQueryDefinitionWhere(where *[]string, args *[]interface{}, filter domain.TaskQueryFilterDefinition) error {
	appendInClause(where, args, "t.task_status", comparableValuesToStrings(filter.Statuses))
	appendInClause(where, args, "t.priority", comparableValuesToStrings(filter.Priorities))
	appendInClause(where, args, "t.task_type", comparableValuesToStrings(filter.TaskTypes))
	appendInClause(where, args, "t.source_mode", comparableValuesToStrings(filter.SourceModes))
	appendBusinessLaneClause(where, args, filter.BusinessLanes)
	appendInClause(where, args, "t.owner_department", domain.ExpandOrgDepartmentAliases(stringsToSlice(filter.OwnerDepartments)))
	appendInClause(where, args, "t.owner_org_team", domain.ExpandOrgTeamAliases(stringsToSlice(filter.OwnerOrgTeams)))
	return nil
}

func appendBusinessLaneClause(where *[]string, args *[]interface{}, lanes []domain.TaskBusinessLane) {
	if len(lanes) == 0 {
		return
	}
	seen := map[domain.TaskBusinessLane]struct{}{}
	conditions := make([]string, 0, len(lanes))
	for _, lane := range lanes {
		lane = domain.TaskBusinessLane(strings.TrimSpace(string(lane)))
		if _, exists := seen[lane]; exists {
			continue
		}
		seen[lane] = struct{}{}
		if cond := businessLaneConditionSQL(lane); cond != "" {
			conditions = append(conditions, cond)
		}
	}
	if len(conditions) == 0 {
		return
	}
	*where = append(*where, "("+strings.Join(conditions, " OR ")+")")
}

func buildTaskBoardCandidateScopeClause(candidateFilters []domain.TaskQueryFilterDefinition) (string, []interface{}, error) {
	if len(candidateFilters) == 0 {
		return "", nil, nil
	}

	scopeClauses := make([]string, 0, len(candidateFilters))
	scopeArgs := make([]interface{}, 0)
	for _, candidate := range candidateFilters {
		candidateWhere := make([]string, 0, 8)
		candidateArgs := make([]interface{}, 0, 16)
		if err := appendTaskQueryDefinitionWhere(&candidateWhere, &candidateArgs, candidate); err != nil {
			return "", nil, err
		}
		if len(candidateWhere) == 0 {
			scopeClauses = append(scopeClauses, "1=1")
		} else {
			scopeClauses = append(scopeClauses, "("+strings.Join(candidateWhere, " AND ")+")")
		}
		scopeArgs = append(scopeArgs, candidateArgs...)
	}
	return "(" + strings.Join(scopeClauses, " OR ") + ")", scopeArgs, nil
}

func appendInClause(where *[]string, args *[]interface{}, expr string, values []string) {
	clause, clauseArgs := buildInClause(expr, values)
	if clause == "" {
		return
	}
	*where = append(*where, clause)
	*args = append(*args, clauseArgs...)
}

func buildInClause(expr string, values []string) (string, []interface{}) {
	if len(values) == 0 {
		return "", nil
	}
	placeholders := make([]string, 0, len(values))
	args := make([]interface{}, 0, len(values))
	for _, value := range values {
		placeholders = append(placeholders, "?")
		args = append(args, value)
	}
	return expr + " IN (" + strings.Join(placeholders, ", ") + ")", args
}

func comparableValuesToStrings[T ~string](values []T) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, string(value))
	}
	return out
}
