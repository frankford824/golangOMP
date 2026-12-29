package mysqlrepo

import (
	"context"
	"fmt"
	"time"

	"workflow/domain"
	"workflow/repo"
)

// Use a single read snapshot for both calendars. An approved supplement may be
// credited to a different settlement month than its original work date.
// Materialize the supplement join so MySQL can index the batch/source pair.
// Inlining it scans all supplement ledger lines for every approved work.
func (r *assetWorkbenchRepo) ReadPerformanceFacts(ctx context.Context, from, until time.Time, firstMonth, lastMonth string) ([]repo.AssetWorkbenchPerformanceFact, error) {
	rows, err := r.db.db.QueryContext(ctx, `
		WITH booked AS (
			SELECT l.batch_id, l.item_type, l.source_ref_id, l.submission_item_id, l.amount
			FROM asset_workbench_settlement_items l
			JOIN asset_workbench_settlement_batches b ON b.id = l.batch_id
			WHERE b.status IN (?, ?) AND l.business_month BETWEEN ? AND ?
			  AND l.item_type IN (?, ?)
		), activity AS (
			SELECT i.payee_user_id, i.business_month, i.submitted_at AS work_time, '' AS work_date,
				i.difficulty_class, i.page_count, COALESCE(g.amount, i.gross_amount) AS gross, 0 AS errors
			FROM asset_workbench_submission_items i
			LEFT JOIN booked g ON g.batch_id = i.current_settlement_batch_id
				AND g.item_type = ? AND g.submission_item_id = i.id
			WHERE i.entry_kind = ? AND i.qc_status <> ? AND i.voided_at IS NULL
			  AND ((i.pricing_status = ? AND i.qc_status IN (?, ?) AND i.settlement_status = ?
				AND i.current_settlement_batch_id IS NULL)
			    OR i.current_settlement_batch_id IN (
				SELECT id FROM asset_workbench_settlement_batches WHERE status IN (?, ?)))
			  AND (i.business_month BETWEEN ? AND ? OR (i.submitted_at >= ? AND i.submitted_at < ?))
			UNION ALL
			SELECT /*+ NO_MERGE(g) */ s.payee_user_id, s.business_month, s.created_at, COALESCE(CAST(s.supplement_date AS CHAR), ''),
				s.difficulty_class, s.page_count, COALESCE(g.amount, s.gross_amount), 0
			FROM asset_workbench_settlement_supplements s
			LEFT JOIN booked g ON g.batch_id = s.linked_batch_id AND g.item_type = ? AND g.source_ref_id = s.id
			WHERE s.status IN (?, ?, ?)
			  AND (s.business_month BETWEEN ? AND ? OR (s.supplement_date >= ? AND s.supplement_date < ?)
				OR (s.supplement_date IS NULL AND s.created_at >= ? AND s.created_at < ?))
			UNION ALL
			SELECT COALESCE(e.payee_user_id, i.payee_user_id), e.business_month, e.created_at, '', '', 0, 0, e.error_count
			FROM asset_workbench_error_records e
			LEFT JOIN asset_workbench_submission_items i ON e.submission_item_id = i.id
			WHERE e.business_month BETWEEN ? AND ? AND e.match_status = ? AND e.error_count > 0
			  AND (e.difficulty_class <> '' OR (i.entry_kind = ? AND i.qc_status <> ? AND i.voided_at IS NULL))
		)
		SELECT a.payee_user_id, COALESCE(NULLIF(p.real_name, ''), NULLIF(u.display_name, ''), u.username),
			COALESCE(CAST(u.employee_no AS CHAR), NULLIF(p.personnel_no, ''), CAST(u.id AS CHAR)),
			COALESCE(p.worker_type, ''), COALESCE(p.job_grade, ''), a.business_month,
			a.work_time, a.work_date, a.difficulty_class, a.page_count, CAST(ROUND(a.gross * 10000) AS SIGNED), a.errors
		FROM activity a
		JOIN users u ON u.id = a.payee_user_id
		LEFT JOIN asset_workbench_profiles p ON p.user_id = a.payee_user_id`,
		domain.AssetWorkbenchBatchStatusGenerated, domain.AssetWorkbenchBatchStatusConfirmed, firstMonth, lastMonth,
		domain.AssetWorkbenchItemTypeGrossPiecework, domain.AssetWorkbenchItemTypeSupplement,
		domain.AssetWorkbenchItemTypeGrossPiecework, domain.AssetWorkbenchSubmissionEntryKindNormal, domain.AssetWorkbenchSubmissionStatusVoided,
		domain.AssetWorkbenchPricingStatusPriced, domain.AssetWorkbenchSubmissionStatusSubmitted, domain.AssetWorkbenchSubmissionStatusChecked,
		domain.AssetWorkbenchSettlementStatusUnsettled, domain.AssetWorkbenchBatchStatusGenerated, domain.AssetWorkbenchBatchStatusConfirmed,
		firstMonth, lastMonth, from, until,
		domain.AssetWorkbenchItemTypeSupplement, domain.AssetWorkbenchSupplementStatusApproved, domain.AssetWorkbenchSupplementStatusInBatch,
		domain.AssetWorkbenchSupplementStatusSettled, firstMonth, lastMonth, from.Format(time.DateOnly), until.Format(time.DateOnly), from, until,
		firstMonth, lastMonth, domain.AssetWorkbenchErrorMatchStatusMatched, domain.AssetWorkbenchSubmissionEntryKindNormal, domain.AssetWorkbenchSubmissionStatusVoided)
	if err != nil {
		return nil, fmt.Errorf("read workbench performance: %w", err)
	}
	defer rows.Close()
	var result []repo.AssetWorkbenchPerformanceFact
	for rows.Next() {
		var fact repo.AssetWorkbenchPerformanceFact
		if err := rows.Scan(&fact.PayeeID, &fact.Name, &fact.EmployeeNo, &fact.WorkerType, &fact.JobGrade,
			&fact.BusinessMonth, &fact.WorkTime, &fact.WorkDate, &fact.DifficultyClass, &fact.PageCount,
			&fact.AmountUnits, &fact.ErrorCount); err != nil {
			return nil, fmt.Errorf("scan workbench performance: %w", err)
		}
		result = append(result, fact)
	}
	return result, rows.Err()
}
