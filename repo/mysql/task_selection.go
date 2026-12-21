package mysqlrepo

import (
	"context"
	"fmt"
	"strings"

	"workflow/repo"
)

// This expression partitions every row exactly once, including old workflows.
// Use the identical expression for the drawer counts and the selected nodes.
const taskNodeSQL = `CASE
 WHEN t.task_status = 'PendingAudit' THEN CASE
   WHEN t.current_handler_id > 0 THEN 'claimed'
   WHEN ` + taskPendingHandoverSQL + ` THEN 'handover' ELSE 'unclaimed' END
 WHEN t.task_status = 'InProgress' AND t.task_type = 'retouch_task' THEN 'retouch'
 WHEN t.task_status = 'InProgress' AND t.task_type IN ('original_product_development','new_product_development') THEN 'design'
 WHEN t.task_status IN ('Draft','PendingAssign','Assigned','Completed','Archived','Cancelled','Blocked') THEN t.task_status
 ELSE 'other' END`

const handlerFallbackSQL = `(COALESCE(t.current_handler_id,0)=0 AND t.designer_id = ? AND t.task_status IN ('Assigned','InProgress','Blocked'))`

// Only business participants are included. Background syncs and administrators
// performing a reassignment are not evidence of a reviewer or designer role.
const auditActorEvents = `'task.audit.claimed','task.audit.approved','task.audit.returned_to_design','task.audit.handed_over','task.audit.taken_over'`
const assignmentEvents = `'task.created','task.assigned','task.reassigned','task.batch_assigned'`

// Modern approval closes the task directly. Retouch and planning also emit
// task.closed, so a close alone does not identify an audit decision.
const approvedClose = `(a.event_type='task.closed' AND JSON_VALUE(a.payload,'$.mode')='design_audit')`

// A manager can release another reviewer. Only legacy events without a
// from_handler_id key fall back to the operator who recorded the release.
const releasedReviewer = `CASE WHEN JSON_CONTAINS_PATH(a.payload,'one','$.from_handler_id') THEN JSON_VALUE(a.payload,'$.from_handler_id' RETURNING SIGNED) ELSE a.operator_id END`
const auditTransferEvents = `'task.audit.transferred','task.audit.reassigned'`

// Each source is shared by the candidate picker and the per-task EXISTS test.
// The SQL fragments are constants, never client-provided identifiers.
type taskActorSource struct {
	table, column, condition string
}

func historySources(role string) []taskActorSource {
	switch role {
	case "approved":
		return []taskActorSource{{"audit_records", "a.auditor_id", "a.action='approve'"}, {"task_event_logs", "a.operator_id", "(a.event_type='task.audit.approved' OR " + approvedClose + ")"}}
	case "returned":
		return []taskActorSource{{"audit_records", "a.auditor_id", "a.action='reject'"}, {"task_event_logs", "a.operator_id", "a.event_type='task.audit.returned_to_design'"}}
	case "released":
		return []taskActorSource{{"task_event_logs", releasedReviewer, "a.event_type='task.audit.released'"}}
	case "handover_from", "handover_to":
		col := "a.from_auditor_id"
		if role == "handover_to" {
			col = "a.to_auditor_id"
		}
		// A previous shift must not be mistaken for the current outstanding transfer.
		return []taskActorSource{{"audit_handovers", col, `(a.status='pending_takeover' OR NOT (t.task_status='PendingAudit' AND COALESCE(t.current_handler_id,0)=0 AND ` + taskPendingHandoverSQL + `))`}}
	}
	recipientCondition := "a.status='taken_over'"
	if role == "related" {
		recipientCondition = "1=1"
	}
	sources := []taskActorSource{
		{"audit_records", "a.auditor_id", "1=1"},
		{"audit_handovers", "a.from_auditor_id", "1=1"},
		{"audit_handovers", "a.to_auditor_id", recipientCondition},
		{"task_event_logs", "a.operator_id", "(a.event_type IN (" + auditActorEvents + ") OR " + approvedClose + ")"},
		{"task_event_logs", releasedReviewer, "a.event_type='task.audit.released'"},
		{"task_event_logs", "JSON_VALUE(a.payload,'$.from_handler_id' RETURNING SIGNED)", "a.event_type IN (" + auditTransferEvents + ")"},
		{"task_event_logs", "JSON_VALUE(a.payload,'$.to_handler_id' RETURNING SIGNED)", "a.event_type IN (" + auditTransferEvents + ")"},
	}
	if role == "related" {
		sources = append(sources,
			taskActorSource{"task_event_logs", "a.operator_id", "(a.event_type IN ('task.design.submitted','task.design_submitted','task.asset.version.created') OR (a.event_type='task.closed' AND JSON_VALUE(a.payload,'$.mode') IN ('retouch','sku_planning')))"},
			taskActorSource{"task_event_logs", "JSON_VALUE(a.payload,'$.designer_id' RETURNING SIGNED)", "a.event_type IN (" + assignmentEvents + ")"},
			taskActorSource{"task_event_logs", "JSON_VALUE(a.payload,'$.previous_designer_id' RETURNING SIGNED)", "a.event_type IN (" + assignmentEvents + ")"})
	}
	return sources
}

func appendTaskSelection(where *[]string, args *[]interface{}, filter repo.TaskListFilter) error {
	if filter.OwnerDepartmentID != nil {
		*where = append(*where, "t.owner_department_id = ?")
		*args = append(*args, *filter.OwnerDepartmentID)
	}
	if filter.OwnerTeamID != nil {
		*where = append(*where, "t.owner_team_id = ?")
		*args = append(*args, *filter.OwnerTeamID)
	}
	appendInClause(where, args, "("+taskNodeSQL+")", filter.Nodes)
	if filter.PersonID == nil {
		return nil
	}
	var clauses []string
	add := func(sql string) {
		clauses = append(clauses, sql)
		for i := 0; i < strings.Count(sql, "?"); i++ {
			*args = append(*args, *filter.PersonID)
		}
	}
	switch filter.PersonRole {
	case "creator":
		add("t.creator_id = ?")
	case "designer":
		add("t.designer_id = ?")
	case "handler":
		add("t.task_status NOT IN ('Completed','Archived','Cancelled') AND (t.current_handler_id = ? OR " + handlerFallbackSQL + ")")
	case "auditor":
		add("t.task_status = 'PendingAudit' AND t.current_handler_id = ?")
	case "related", "audit_history", "approved", "returned", "released", "handover_from", "handover_to":
		if filter.PersonRole == "related" {
			add("? IN (t.creator_id,t.requester_id,t.designer_id,t.current_handler_id)")
		}
		// Probe each indexed task history only once even for the union of all roles.
		byTable := make(map[string][]string)
		var tables []string
		for _, src := range historySources(filter.PersonRole) {
			if len(byTable[src.table]) == 0 {
				tables = append(tables, src.table)
			}
			byTable[src.table] = append(byTable[src.table], "("+src.condition+" AND "+src.column+" = ?)")
		}
		for _, table := range tables {
			add("EXISTS (SELECT 1 FROM " + table + " a WHERE a.task_id=t.id AND (" + strings.Join(byTable[table], " OR ") + "))")
		}
	default:
		return fmt.Errorf("unsupported task person role")
	}
	*where = append(*where, "("+strings.Join(clauses, " OR ")+")")
	return nil
}

// No outer joins to multi-row history tables: a task can have many audit rounds.
func participantSourceSQL(scope string) string {
	var sources []string
	for _, col := range []string{"creator_id", "requester_id", "designer_id", "current_handler_id"} {
		sources = append(sources, "SELECT t.id,t.updated_at,t."+col+" AS actor_id FROM visible t")
	}
	for _, src := range historySources("related") {
		sources = append(sources, "SELECT t.id,t.updated_at,"+src.column+" AS actor_id FROM visible t JOIN "+src.table+" a ON a.task_id=t.id WHERE "+src.condition)
	}
	return "WITH visible AS (SELECT t.id,t.updated_at,t.creator_id,t.requester_id,t.designer_id,t.current_handler_id FROM tasks t WHERE " + scope + ") " + strings.Join(sources, " UNION ALL ")
}

func (r *taskRepo) TaskNodeCounts(ctx context.Context, filter repo.TaskListFilter) (map[string]int64, error) {
	opts := taskListQueryBuildOptions{UseSearchDocumentKeyword: !filter.NameOnly && taskListSearchDocumentKeywordSupported(filter.Keyword) && taskSearchDocumentsTableExists(ctx, r.db.db)}
	for {
		spec, err := buildTaskListQuerySpecWithOptions(filter, nil, opts)
		if err != nil {
			return nil, err
		}
		counts, err := r.queryNodeCounts(ctx, spec)
		if err != nil && spec.usesFullText && !opts.LiteralDocumentKeyword && ctx.Err() == nil && (isMySQLFullTextCacheLimit(err) || isMySQLFullTextIndexMissing(err)) {
			opts.LiteralDocumentKeyword = true
			continue
		}
		return counts, err
	}
}

func (r *taskRepo) queryNodeCounts(ctx context.Context, spec taskListQuerySpec) (map[string]int64, error) {
	queryCtx, cancel := mysqlReadQueryContext(ctx)
	defer cancel()
	rows, err := r.db.db.QueryContext(queryCtx, "SELECT "+taskNodeSQL+" AS task_node,COUNT(*) "+spec.countFromSQL+" WHERE "+spec.whereSQL+" GROUP BY task_node", spec.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int64{"total": 0}
	for rows.Next() {
		var key string
		var n int64
		if err := rows.Scan(&key, &n); err != nil {
			return nil, err
		}
		counts[key] = n
		counts["total"] += n
	}
	return counts, rows.Err()
}
