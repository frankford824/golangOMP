package domain

import (
	"encoding/json"
	"time"
)

type TaskAssetGroupScopeKind string

const (
	TaskAssetGroupScopeTask    TaskAssetGroupScopeKind = "task"
	TaskAssetGroupScopeSKU     TaskAssetGroupScopeKind = "sku"
	TaskAssetGroupScopeRetouch TaskAssetGroupScopeKind = "retouch_requirement"
)

type TaskAssetGroupRevisionStatus string

const (
	TaskAssetGroupRevisionDraft      TaskAssetGroupRevisionStatus = "draft"
	TaskAssetGroupRevisionSubmitted  TaskAssetGroupRevisionStatus = "submitted"
	TaskAssetGroupRevisionFinalized  TaskAssetGroupRevisionStatus = "finalized"
	TaskAssetGroupRevisionRejected   TaskAssetGroupRevisionStatus = "rejected"
	TaskAssetGroupRevisionSuperseded TaskAssetGroupRevisionStatus = "superseded"
)

type TaskAssetGroupMode string

const (
	TaskAssetGroupModeSingle TaskAssetGroupMode = "single"
	TaskAssetGroupModeSet    TaskAssetGroupMode = "set"
)

type TaskAssetSourceStage string

const (
	TaskAssetSourceDesign    TaskAssetSourceStage = "design"
	TaskAssetSourceAudit     TaskAssetSourceStage = "audit"
	TaskAssetSourceRetouch   TaskAssetSourceStage = "retouch"
	TaskAssetSourceMigration TaskAssetSourceStage = "migration"
	TaskAssetSourceReopen    TaskAssetSourceStage = "reopen"
)

// TaskAssetGroupSKUProfile is the deliberately narrow, read-only SKU view
// exposed by task/resource-group APIs.  Do not replace this with
// ProductManagementRecord: that record also carries ERP identifiers,
// synchronization state, operator capabilities and full cost traces which are
// not part of asset visibility.
type TaskAssetGroupSKUProfile struct {
	ID               int64                          `json:"id"`
	TaskID           int64                          `json:"task_id"`
	TaskSKUItemID    *int64                         `json:"task_sku_item_id,omitempty"`
	SKUCode          string                         `json:"sku_code"`
	ProductIID       string                         `json:"product_i_id,omitempty"`
	ERPIID           string                         `json:"erp_i_id,omitempty"`
	CategoryName     string                         `json:"category_name,omitempty"`
	ProductFamily    string                         `json:"product_family,omitempty"`
	ProductName      string                         `json:"product_name,omitempty"`
	ComboSKUCodes    []string                       `json:"combo_sku_codes,omitempty"`
	CostPrice        *float64                       `json:"cost_price,omitempty"`
	CostTrace        *TaskAssetGroupSKUCostSummary  `json:"cost_trace,omitempty"`
	SpecText         string                         `json:"spec_text,omitempty"`
	SizeText         string                         `json:"size_text,omitempty"`
	AreaTrace        *TaskAssetGroupSKUAreaSummary  `json:"area_trace,omitempty"`
	ERPSyncStatus    ProductManagementERPSyncStatus `json:"erp_sync_status,omitempty"`
	LastERPSyncedAt  *time.Time                     `json:"last_erp_synced_at,omitempty"`
	LastERPCheckedAt *time.Time                     `json:"last_erp_checked_at,omitempty"`
}

type TaskAssetGroupSKUCostSummary struct {
	RuleName                 string          `json:"rule_name,omitempty"`
	RuleSource               string          `json:"rule_source,omitempty"`
	MatchedRuleVersion       *int            `json:"matched_rule_version,omitempty"`
	RequiresManualReview     bool            `json:"requires_manual_review"`
	ManualCostOverride       bool            `json:"manual_cost_override"`
	ManualCostOverrideReason string          `json:"manual_cost_override_reason,omitempty"`
	InputSnapshot            json.RawMessage `json:"input_snapshot,omitempty"`
	CalculationSnapshot      json.RawMessage `json:"calculation_snapshot,omitempty"`
}

type TaskAssetGroupSKUAreaSummary struct {
	WidthM      *float64 `json:"width_m,omitempty"`
	HeightM     *float64 `json:"height_m,omitempty"`
	Quantity    *float64 `json:"quantity,omitempty"`
	AreaM2      *float64 `json:"area_m2,omitempty"`
	SourceLabel string   `json:"source_label,omitempty"`
	Warning     string   `json:"warning,omitempty"`
}

type DefaultStyleRevision struct {
	ID        int64             `json:"id"`
	GroupID   int64             `json:"group_id"`
	File      *TaskResourceFile `json:"file,omitempty"`
	Removed   bool              `json:"removed"`
	CreatedBy int64             `json:"created_by"`
	Reason    string            `json:"reason"`
	CreatedAt time.Time         `json:"created_at"`
}

type DefaultStyleHistory struct {
	Items []DefaultStyleRevision `json:"items"`
}

type DefaultStyleUpdate struct {
	TaskAssetID              *int64 `json:"task_asset_id,omitempty"`
	Remove                   bool   `json:"remove,omitempty"`
	ExpectedGroupLockVersion *int64 `json:"expected_group_lock_version"`
	IdempotencyKey           string `json:"idempotency_key"`
	Reason                   string `json:"reason"`
}

type DefaultStyleUpdateResult struct {
	GroupLockVersion int64 `json:"group_lock_version"`
	RevisionID       int64 `json:"revision_id"`
}

type TaskAssetGroup struct {
	DefaultStyle         *DefaultStyleRevision     `json:"default_style,omitempty"`
	PendingDefaultStyle  *DefaultStyleRevision     `json:"pending_default_style,omitempty"`
	ID                   int64                     `json:"id"`
	TaskID               int64                     `json:"task_id"`
	ScopeKind            TaskAssetGroupScopeKind   `json:"scope_kind"`
	TaskSKUItemID        *int64                    `json:"task_sku_item_id,omitempty"`
	RetouchRequirementID *int64                    `json:"retouch_requirement_id,omitempty"`
	WorkingRevisionID    *int64                    `json:"working_revision_id,omitempty"`
	FinalizedRevisionID  *int64                    `json:"finalized_revision_id,omitempty"`
	LockVersion          int64                     `json:"lock_version"`
	MigrationIncomplete  bool                      `json:"migration_incomplete"`
	MigrationIssue       string                    `json:"migration_issue,omitempty"`
	TaskNo               string                    `json:"task_no,omitempty"`
	SKUCode              string                    `json:"sku_code,omitempty"`
	ProductName          string                    `json:"product_name,omitempty"`
	CreatorID            int64                     `json:"creator_id,omitempty"`
	CreatorName          string                    `json:"creator_name,omitempty"`
	BusinessLane         TaskBusinessLane          `json:"business_lane,omitempty"`
	SKUProfile           *TaskAssetGroupSKUProfile `json:"sku_profile,omitempty"`
	WorkingRevision      *TaskAssetGroupRevision   `json:"working_revision,omitempty"`
	FinalizedRevision    *TaskAssetGroupRevision   `json:"finalized_revision,omitempty"`
	CreatedAt            time.Time                 `json:"created_at"`
	UpdatedAt            time.Time                 `json:"updated_at"`
}

type TaskAssetGroupRevision struct {
	FinalOutputWaived bool                              `json:"final_output_waived,omitempty"`
	ID                int64                             `json:"id"`
	GroupID           int64                             `json:"group_id"`
	RevisionNo        int                               `json:"revision_no"`
	Status            TaskAssetGroupRevisionStatus      `json:"status"`
	Mode              TaskAssetGroupMode                `json:"mode"`
	SourceTaskAssetID *int64                            `json:"source_task_asset_id,omitempty"`
	SourceFile        *TaskResourceFile                 `json:"source_file,omitempty"`
	SourceStage       TaskAssetSourceStage              `json:"source_stage"`
	CreatedBy         int64                             `json:"created_by"`
	CreatedByName     string                            `json:"created_by_name,omitempty"`
	Reason            string                            `json:"reason,omitempty"`
	LegacyMigration   bool                              `json:"legacy_migration"`
	EvidenceSummary   *ResourceGroupRevisionEvidence    `json:"evidence_summary,omitempty"`
	Items             []TaskAssetGroupRevisionItem      `json:"items"`
	References        []TaskAssetGroupRevisionReference `json:"references"`
	SubmittedAt       *time.Time                        `json:"submitted_at,omitempty"`
	FinalizedAt       *time.Time                        `json:"finalized_at,omitempty"`
	CreatedAt         time.Time                         `json:"created_at"`
}

// ResourceGroupRevisionEvidence is a parsed, read-only projection of the
// versioned metadata stored in a migrated revision's reason. It never contains
// event payloads, object-storage addresses, or inferred upload sessions.
type ResourceGroupRevisionEvidence struct {
	SchemaVersion            string    `json:"schema_version"`
	ManifestSHA256           string    `json:"manifest_sha256"`
	Confidence               string    `json:"confidence"`
	ConfirmedBy              int64     `json:"confirmed_by"`
	ConfirmedAt              time.Time `json:"confirmed_at"`
	EvidenceEventCount       int64     `json:"evidence_event_count"`
	EvidenceEventIDs         []string  `json:"evidence_event_ids"`
	EvidenceEventIDsComplete bool      `json:"evidence_event_ids_complete"`
	UploadSessionIDs         []string  `json:"upload_session_ids"`
	UploadSessionsKnown      bool      `json:"upload_sessions_known"`
	BusinessReason           string    `json:"business_reason,omitempty"`
	BusinessReasonSHA256     string    `json:"business_reason_sha256,omitempty"`
}

type TaskAssetGroupRevisionItem struct {
	ID          int64             `json:"id"`
	RevisionID  int64             `json:"revision_id"`
	TaskAssetID int64             `json:"task_asset_id"`
	SortOrder   int               `json:"sort_order"`
	ItemName    string            `json:"item_name,omitempty"`
	File        *TaskResourceFile `json:"file,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
}

type TaskResourceFileAvailability string

const (
	TaskResourceFileAvailable             TaskResourceFileAvailability = "available"
	TaskResourceFileHistoricalUnavailable TaskResourceFileAvailability = "historical_unavailable"
)

type TaskResourceFile struct {
	RevisionItemID    int64                        `json:"revision_item_id,omitempty"`
	TaskAssetID       int64                        `json:"task_asset_id"`
	FileName          string                       `json:"file_name"`
	MimeType          string                       `json:"mime_type,omitempty"`
	FileSize          *int64                       `json:"file_size,omitempty"`
	Availability      TaskResourceFileAvailability `json:"availability,omitempty"`
	UnavailableReason string                       `json:"unavailable_reason,omitempty"`
	StorageKey        string                       `json:"-"`
	DownloadURL       string                       `json:"download_url,omitempty"`
	PreviewURL        string                       `json:"preview_url,omitempty"`
	DownloadExpiry    *time.Time                   `json:"download_expires_at,omitempty"`
}

type ResourceRoleFilter string

const (
	ResourceRoleFilterReference    ResourceRoleFilter = "reference"
	ResourceRoleFilterSource       ResourceRoleFilter = "source"
	ResourceRoleFilterFinal        ResourceRoleFilter = "final"
	ResourceRoleFilterDefaultStyle ResourceRoleFilter = "default_style"
)

func (r ResourceRoleFilter) Valid() bool {
	switch r {
	case "", ResourceRoleFilterReference, ResourceRoleFilterSource, ResourceRoleFilterFinal, ResourceRoleFilterDefaultStyle:
		return true
	default:
		return false
	}
}

type TaskAssetGroupRevisionReference struct {
	ID                 int64                        `json:"id"`
	RevisionID         int64                        `json:"revision_id"`
	ReferenceFileRefID int64                        `json:"reference_file_ref_id"`
	FormalTaskAssetID  *int64                       `json:"formal_task_asset_id,omitempty"`
	SortOrder          int                          `json:"sort_order"`
	RefIDSnapshot      string                       `json:"ref_id"`
	FileNameSnapshot   string                       `json:"file_name,omitempty"`
	ScopeSnapshot      string                       `json:"scope,omitempty"`
	MimeType           string                       `json:"mime_type,omitempty"`
	FileSize           *int64                       `json:"file_size,omitempty"`
	Availability       TaskResourceFileAvailability `json:"availability,omitempty"`
	UnavailableReason  string                       `json:"unavailable_reason,omitempty"`
	StorageKey         string                       `json:"-"`
	DownloadURL        string                       `json:"download_url,omitempty"`
	PreviewURL         string                       `json:"preview_url,omitempty"`
	CreatedAt          time.Time                    `json:"created_at"`
}

type ResourceBundle struct {
	CanManageDefaultStyle bool             `json:"can_manage_default_style,omitempty"`
	TaskID                int64            `json:"task_id"`
	WorkflowRevision      int64            `json:"workflow_revision"`
	Groups                []TaskAssetGroup `json:"groups"`
}

type ResourceGroupListParams struct {
	TaskID              int64
	SKUCode             string
	SKUCodes            []string
	TaskNo              string
	CreatorID           *int64
	ResourceRole        ResourceRoleFilter
	Query               string
	FormatCategory      AssetFormatCategoryFilter
	BusinessLane        TaskBusinessLane
	FileFormat          string
	ResourceOwnerID     *int64
	ResourceCreatedFrom *time.Time
	ResourceCreatedTo   *time.Time
	TaskType            TaskType
	Page                int
	PageSize            int
	Access              ResourceGroupAccessFilter
	KeepGroupView       bool
}

// FlatResourceItem is one cross-SKU resource row used when the asset-center
// list is filtered by resource role or file format.
type FlatResourceItem struct {
	GroupID           int64              `json:"group_id"`
	TaskID            int64              `json:"task_id"`
	RevisionID        int64              `json:"revision_id"`
	ResourceItemID    int64              `json:"resource_item_id"`
	TaskAssetID       int64              `json:"task_asset_id,omitempty"`
	SortOrder         int                `json:"sort_order"`
	TaskNo            string             `json:"task_no"`
	TaskType          TaskType           `json:"task_type"`
	SKUCode           string             `json:"sku_code,omitempty"`
	ResourceRole      ResourceRoleFilter `json:"resource_role"`
	FileName          string             `json:"file_name"`
	MimeType          string             `json:"mime_type,omitempty"`
	ResourceOwnerID   int64              `json:"resource_owner_id,omitempty"`
	ResourceOwnerName string             `json:"resource_owner_name,omitempty"`
	ResourceCreatedAt time.Time          `json:"resource_created_at"`
	PreviewURL        string             `json:"preview_url,omitempty"`
	DownloadURL       string             `json:"download_url,omitempty"`
	StorageKey        string             `json:"-"`
}

type ResourceGroupAccessFilter struct {
	ActorID       int64
	Global        bool
	Self          bool
	DepartmentIDs []int64
	TeamIDs       []int64
}

type ResourceGroupListResult struct {
	Items     []TaskAssetGroup   `json:"items"`
	FlatItems []FlatResourceItem `json:"flat_items,omitempty"`
	ViewMode  string             `json:"view_mode,omitempty"` // group | flat
	Page      int                `json:"page"`
	PageSize  int                `json:"page_size"`
	Total     int64              `json:"total"`
}

type ResourceGroupRevisionListParams struct {
	Page     int
	PageSize int
}

type ResourceGroupRevisionListResult struct {
	Items               []TaskAssetGroupRevision `json:"items"`
	WorkingRevisionID   *int64                   `json:"working_revision_id,omitempty"`
	FinalizedRevisionID *int64                   `json:"finalized_revision_id,omitempty"`
	Page                int                      `json:"page"`
	PageSize            int                      `json:"page_size"`
	Total               int64                    `json:"total"`
}

type ResourceGroupBatchDownloadRequest struct {
	GroupIDs []int64 `json:"group_ids"`
}

type ResourceGroupDownloadItem struct {
	GroupID        int64  `json:"group_id"`
	RevisionID     int64  `json:"revision_id"`
	RevisionItemID int64  `json:"revision_item_id"`
	TaskID         int64  `json:"task_id"`
	SKUCode        string `json:"sku_code,omitempty"`
	SortOrder      int    `json:"sort_order"`
	Filename       string `json:"filename"`
	MimeType       string `json:"mime_type,omitempty"`
	FileSize       *int64 `json:"file_size,omitempty"`
	DownloadURL    string `json:"download_url"`
}

type ResourceGroupBatchDownloadManifest struct {
	Items []ResourceGroupDownloadItem `json:"items"`
}

type ResourceGroupPublicationSnapshot struct {
	GroupID                    int64              `json:"resource_group_id"`
	TaskID                     int64              `json:"task_id"`
	TaskNo                     string             `json:"task_no"`
	SKUCode                    string             `json:"sku_code,omitempty"`
	Mode                       TaskAssetGroupMode `json:"mode"`
	FinalizedRevisionID        int64              `json:"finalized_revision_id"`
	CurrentFinalizedRevisionID int64              `json:"current_finalized_revision_id,omitempty"`
	CoverRevisionItemID        int64              `json:"cover_revision_item_id"`
	Files                      []TaskResourceFile `json:"files"`
}

type TaskWorkflowLock struct {
	BusinessLane      TaskBusinessLane `json:"business_lane,omitempty"`
	TaskID            int64            `json:"task_id"`
	TaskType          TaskType         `json:"task_type"`
	Status            TaskStatus       `json:"status"`
	WorkflowRevision  int64            `json:"workflow_revision"`
	CurrentHandlerID  *int64           `json:"current_handler_id,omitempty"`
	DesignerID        *int64           `json:"designer_id,omitempty"`
	Customization     bool             `json:"customization"`
	CreatorID         int64            `json:"creator_id"`
	RequesterID       *int64           `json:"requester_id,omitempty"`
	OwnerDepartmentID *int64           `json:"owner_department_id,omitempty"`
	OwnerTeamID       *int64           `json:"owner_team_id,omitempty"`
}

func (t TaskWorkflowLock) AllowsFinalOutputWaiver() bool {
	switch t.TaskType {
	case TaskTypeCustomerCustomization, TaskTypeRegularCustomization:
		return true
	case TaskTypeOriginalProductDevelopment, TaskTypeNewProductDevelopment:
		return t.BusinessLane == TaskBusinessLaneCustomization || t.Customization
	default:
		return false
	}
}

func (t TaskWorkflowLock) AccessSubject() TaskAccessSubject {
	return TaskAccessSubject{
		TaskID: t.TaskID, CreatorID: t.CreatorID, RequesterID: t.RequesterID,
		DesignerID: t.DesignerID, CurrentHandlerID: t.CurrentHandlerID,
		OwnerDepartmentID: t.OwnerDepartmentID, OwnerTeamID: t.OwnerTeamID,
		TaskType: t.TaskType,
	}
}

type StagedTaskAssetBinding struct {
	TaskAssetID         int64  `json:"task_asset_id"`
	TaskID              int64  `json:"task_id"`
	BindingState        string `json:"binding_state"`
	BoundGroupID        *int64 `json:"bound_group_id,omitempty"`
	BoundRole           string `json:"bound_role,omitempty"`
	StagedTaskSKUItemID *int64 `json:"staged_task_sku_item_id,omitempty"`
	StagedRetouchID     *int64 `json:"staged_retouch_requirement_id,omitempty"`
	StagedRole          string `json:"staged_role"`
	StagedBy            *int64 `json:"staged_by,omitempty"`
	UploadStatus        string `json:"upload_status"`
	StorageKey          string `json:"storage_key,omitempty"`
	AccessRevoked       bool   `json:"access_revoked"`
}

// StagedTaskAssetPreviewAccess is the minimal, stable-ID authorization
// projection for previewing an unbound upload. It intentionally contains no
// organization display names or legacy roles.
type StagedTaskAssetPreviewAccess struct {
	TaskAssetID int64 `json:"task_asset_id,omitempty"`
	TaskID      int64
	StagedBy    int64
}

type SubmitResourceGroupInput struct {
	FinalOutputWaived        bool               `json:"final_output_waived,omitempty"`
	GroupID                  int64              `json:"group_id"`
	ExpectedGroupLockVersion int64              `json:"expected_group_lock_version"`
	Mode                     TaskAssetGroupMode `json:"mode"`
	SourceTaskAssetID        *int64             `json:"source_task_asset_id,omitempty"`
	FinalTaskAssetIDs        []int64            `json:"final_task_asset_ids"`
	ReferenceFileRefIDs      []int64            `json:"reference_file_ref_ids"`
}

type SubmitDesignV2Request struct {
	SubmitCandidates         bool                       `json:"submit_candidates,omitempty"`
	ExpectedWorkflowRevision int64                      `json:"expected_workflow_revision"`
	IdempotencyKey           string                     `json:"idempotency_key"`
	Groups                   []SubmitResourceGroupInput `json:"groups"`
}

type AuditDecisionType string

const (
	TaskAuditDecisionApprove        AuditDecisionType = "approve"
	TaskAuditDecisionReturnToDesign AuditDecisionType = "return_to_design"
)

type AuditFileFeedback struct {
	GroupID     int64  `json:"group_id"`
	TaskAssetID int64  `json:"task_asset_id"`
	Note        string `json:"note"`
}

type AuditDecisionRequest struct {
	ConfirmCandidates        bool                       `json:"confirm_candidates,omitempty"`
	FileFeedback             []AuditFileFeedback        `json:"file_feedback,omitempty"`
	Decision                 AuditDecisionType          `json:"decision"`
	ExpectedWorkflowRevision int64                      `json:"expected_workflow_revision"`
	IdempotencyKey           string                     `json:"idempotency_key"`
	Reason                   string                     `json:"reason"`
	Groups                   []SubmitResourceGroupInput `json:"groups,omitempty"`
}

type ReopenTarget string

const (
	ReopenTargetDesign  ReopenTarget = "design"
	ReopenTargetAudit   ReopenTarget = "audit"
	ReopenTargetRetouch ReopenTarget = "retouch"
)

type ReopenTaskRequest struct {
	Target                   ReopenTarget `json:"target"`
	Reason                   string       `json:"reason"`
	ExpectedWorkflowRevision int64        `json:"expected_workflow_revision"`
	IdempotencyKey           string       `json:"idempotency_key"`
}
