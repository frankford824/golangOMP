<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { Download, Table2 } from 'lucide-vue-next'

import {
  assetWorkbenchApi,
  type PersonnelSuggestion,
  type DifficultyClassRow,
  type ErrorImportBatchRow,
  type ErrorImportRecordRow,
  type SettlementBatchDetail,
  type SettlementBatchRow,
  type SettlementPayoutIssue,
  type SettlementPayrollRow,
  type SettlementPreview,
  type SettlementSupplementRow,
  type SupplementPermissionRow,
  type UploadDirectoryRow,
} from '@aw/shared/api/assetWorkbenchApi'
import { useAssetWorkbenchSessionStore } from '@aw/app/session.store'
import { uploadWorkbenchFile } from '@aw/features/upload/uploadFlow'
import { pieceworkGross, payrollMetricRows, payrollMetrics, reportDifficultyKey, reportDifficultyLabel } from '@aw/features/settlement/reportMetrics'
import { exportErrorImportTemplateWorkbook, exportSettlementWorkbook, exportSupplementImportTemplateWorkbook, payrollRowLabel as payrollTypeLabel } from '@aw/features/export/settlementExport'
import { usePageRequest } from '@aw/shared/composables/usePageRequest'
import LedgerReadout from '@aw/shared/console/LedgerReadout.vue'
import SettlementHubTabs from '@aw/shared/console/SettlementHubTabs.vue'
import { currentBusinessMonth, isImportBusinessMonth } from '@aw/shared/format/businessMonth'
import { difficultyCodes } from '@aw/shared/format/difficulty'
import { formatInt, formatMoney, formatPercent } from '@aw/shared/format/number'
import {
  batchStatusMeta,
  chipClass,
  directionMeta,
  duplicateMeta,
  enabledMeta,
  itemTypeMeta,
  supplementStatusMeta,
  workerTypeMeta,
} from '@aw/shared/format/status'
import WorkbenchDataGrid from '@aw/shared/grid/WorkbenchDataGrid.vue'
import QualityImportReview from '@aw/features/settlement/QualityImportReview.vue'
import PayoutIssues from '@aw/features/settlement/PayoutIssues.vue'
import SpreadsheetWorkbench from '@aw/shared/spreadsheet/SpreadsheetWorkbench.vue'
import { buildImportReviewSource, workbookReviewRowsToFiles } from '@aw/shared/spreadsheet/excelReview'
import type {
  WorkbenchSpreadsheetActionPayload,
  WorkbenchSpreadsheetColumn,
  WorkbenchSpreadsheetSource,
  WorkbenchSpreadsheetValidation,
} from '@aw/shared/spreadsheet/types'
import AsyncBoundary from '@aw/shared/ui/AsyncBoundary.vue'
import PersonnelPicker from '@aw/shared/ui/PersonnelPicker.vue'
import { parseApiErrorPayload, resolveApiUserMessage } from '@/utils/api-message-zh'

interface GridColumn {
  key: string
  label: string
  width: number
  align?: 'left' | 'right' | 'center'
}

type PayrollGridRow = SettlementPayrollRow & { grid_id: string; row_label: string; payee_name_label: string; worker_type_label: string }
type BatchGridRow = SettlementBatchRow & { status_label: string }
type BatchItemGridRow = {
  id: number
  item_type: string
  item_type_label: string
  payee_user_id: number
  quantity: number
  direction: string
  direction_label: string
  amount: number
}
type PermissionGridRow = SupplementPermissionRow & { status_label: string; reason_label: string }
type SupplementGridRow = SettlementSupplementRow & { status_label: string; duplicate_label: string; supplement_date_label: string; action: string }
type ErrorImportGridRow = ErrorImportBatchRow & { created_at_label: string; status_label: string; action: string }
type ErrorImportRecordGridRow = ErrorImportRecordRow & { payee_name_label: string; match_status_label: string; occurred_date_label: string; issue_label: string }
type SettlementSectionKey = 'preview' | 'batches' | 'supplements' | 'adjustments'

const session = useAssetWorkbenchSessionStore()
const canAttachSupplementFile = computed(() => session.hasAnyCapability(['asset.workbench.submit', 'asset.workbench.manage']))
const canReverseConfirmedBatch = computed(() => Boolean(
  session.bootstrap?.access?.asset_roles?.includes('SuperAdmin') || session.bootstrap?.user?.roles?.includes('SuperAdmin'),
))
const route = useRoute()
const requestedMonth = route?.query?.month
const month = ref(typeof requestedMonth === 'string' && /^\d{4}-(0[1-9]|1[0-2])$/.test(requestedMonth) ? requestedMonth : defaultBusinessMonth())
const preview = ref<SettlementPreview | null>(null)
const batches = ref<SettlementBatchRow[]>([])
const supplements = ref<SettlementSupplementRow[]>([])
const supplementPermissions = ref<SupplementPermissionRow[]>([])
const errorImports = ref<ErrorImportBatchRow[]>([])
const difficultyRows = ref<DifficultyClassRow[]>([])
const uploadDirectories = ref<UploadDirectoryRow[]>([])
const eligibleSupplementMonths = ref<string[]>([])
const entryEligibleSupplementMonths = ref<string[]>([])
const entryEligiblePayeeUserId = ref(0)
const supplementMonth = ref(currentBusinessMonth())
const selectedBatch = ref<SettlementBatchDetail | null>(null)
const pendingCancelBatch = ref<SettlementBatchRow | null>(null)
const pendingReverseBatch = ref<SettlementBatchRow | null>(null)
const pendingDeleteSupplement = ref<SettlementSupplementRow | null>(null)
const selectedErrorImport = ref<ErrorImportBatchRow | null>(null)
const pendingDeleteErrorImport = ref<ErrorImportBatchRow | null>(null)
const cancelReason = ref('')
const reverseReason = ref('')
const reverseConfirmedUnpaid = ref(false)
const supplementDeleteReason = ref('')
const errorImportDeleteReason = ref('')
const errorImportDetailLoading = ref(false)
const errorImportDeleting = ref(false)
const exporting = ref(false)
const generatingBatch = ref(false)
const confirmingBatchId = ref<number | null>(null)
const payoutWarning = ref<{ batchNo: string; blocked: boolean; people: SettlementPayoutIssue[] } | null>(null)
const reversingBatchId = ref<number | null>(null)
const eligibleMonthsLoading = ref(false)
const entryEligibleMonthsLoading = ref(false)
const activeSettlementSection = ref<SettlementSectionKey>('preview')
watch(() => route?.query?.section, (section) => {
  activeSettlementSection.value = section === 'batches' || section === 'supplements' || section === 'adjustments' ? section : 'preview'
}, { immediate: true })
const confirmedBatches = computed(() => batches.value.filter((batch) => batch.status === 'confirmed' && batch.business_month === month.value))
async function selectAdjustmentBatch(event: Event) {
  const id = Number((event.target as HTMLSelectElement).value)
  const batch = confirmedBatches.value.find((row) => row.id === id)
  if (!batch) return
  await openBatch(batch, 'adjustments')
}
const showPayrollBreakdown = ref(true)
const notice = ref('')
const errorInputRef = ref<HTMLInputElement | null>(null)
const supplementInputRef = ref<HTMLInputElement | null>(null)
const settlementSpreadsheetOpen = ref(false)
const importReviewSource = ref<WorkbenchSpreadsheetSource | null>(null)
const importReviewLoading = ref(false)
const qualityImportFile = ref<File | null>(null)
const pendingImportKind = ref<'quality' | 'supplement' | null>(null)
const importMonthInput = ref<HTMLInputElement | null>(null)
const importMonth = ref('')
const latestImportMonth = currentBusinessMonth()
const importMonthReady = computed(() => isImportBusinessMonth(importMonth.value, latestImportMonth))
const importReviewRevision = ref(0)
const supplementPage = ref(1)
const supplementPageSize = ref(20)
const supplementTotal = ref(0)
const supplementSearch = ref('')
const supplementPayeeFilter = ref(0)
const supplementStatusFilter = ref('')
const supplementDateFilter = ref('')
const supplementSortBy = ref('supplement_date')
const supplementSortDir = ref<'asc' | 'desc'>('desc')
const supplementUploadDirectoryId = ref(0)
const supplementUploadFile = ref<File | null>(null)
const supplementUploadInput = ref<HTMLInputElement | null>(null)
const supplementUploading = ref(false)
const supplementUploadProgress = ref(0)
const settlementRequest = usePageRequest(
  async () => {
    const [previewResult, batchResult, supplementResult, permissionResult, difficultyResult, uploadDirectoryResult, errorImportResult] = await Promise.all([
      assetWorkbenchApi.previewSettlement(month.value),
      assetWorkbenchApi.listSettlementBatches({ business_month: month.value, page: 1, page_size: 20 }),
      assetWorkbenchApi.listSettlementSupplements(buildSupplementListParams()),
      assetWorkbenchApi.listSupplementPermissions({ business_month: month.value, page: 1, page_size: 50 }),
      assetWorkbenchApi.listDifficultyClasses(),
      canAttachSupplementFile.value ? assetWorkbenchApi.listUploadDirectories() : Promise.resolve([]),
      assetWorkbenchApi.listErrorImports({ business_month: month.value, page: 1, page_size: 100 }),
    ])
    return {
      preview: previewResult,
      batches: batchResult.items,
      supplements: supplementResult.items,
      supplementTotal: supplementResult.total,
      supplementPermissions: permissionResult.items,
      difficulties: difficultyResult,
      uploadDirectories: uploadDirectoryResult,
      errorImports: errorImportResult.items,
    }
  },
  null,
  '结算数据加载失败',
)
const monthlyReportRequest = usePageRequest((signal) => assetWorkbenchApi.settlementReport(month.value, signal))
const monthlyReport = computed(() => monthlyReportRequest.data.value?.business_month === month.value ? monthlyReportRequest.data.value : null)
const monthlyMetricsByRow = computed(() => payrollMetricRows(monthlyReport.value))
const loading = settlementRequest.loading
const error = settlementRequest.error
const supplementForm = ref({
  payee_user_id: 0,
  order_no: '',
  supplement_date: todayDate(),
  difficulty_class: '',
  page_count: 1,
  gross_amount: 0,
  finalized: true,
})
const permissionPayeeName = ref('')
const permissionSaving = ref(false)
const permissionReview = ref<(Parameters<typeof assetWorkbenchApi.upsertSupplementPermission>[0] & { payeeName: string }) | null>(null)
let permissionMonthsRequest = 0
const permissionForm = ref({
  payee_user_id: 0,
  enabled: true,
  reason: '',
})
const adjustmentForm = ref({
  payee_user_id: 0,
  adjustment_type: 'adjustment',
  direction: 'credit',
  amount: 0,
  reason: '',
})
const adjustmentMode = computed({
  get: () => (adjustmentForm.value.direction === 'debit' ? 'debit' : 'credit'),
  set: (value: 'credit' | 'debit') => {
    adjustmentForm.value.direction = value
    adjustmentForm.value.adjustment_type = value === 'debit' ? 'reversal' : 'adjustment'
  },
})
const moneyColumns = new Set(['gross_amount', 'deduction_amount', 'quality_actual_deduction_amount', 'welfare_amount', 'supplement_amount', 'adjustment_amount', 'net_amount', 'actual_net_amount', 'amount'])
const intColumns = new Set(['item_count', 'page_count', 'error_count', 'quantity', 'total_rows', 'matched_rows', 'unmatched_rows', 'ambiguous_rows'])
const percentageColumns = ['error_rate', 'worker_type_average_error_rate', 'monthly_contribution_rate'] as const
const difficultyOptions = computed(() => difficultyCodes(difficultyRows.value))
const selectedSupplementUploadDirectory = computed(() => uploadDirectories.value.find((item) => item.id === supplementUploadDirectoryId.value) ?? null)

const totals = computed(() => preview.value?.totals)
const payrollRows = computed(() => preview.value?.payroll_rows ?? [])
const ledgerSegments = computed(() => {
  const value = totals.value
  if (!value) {
    return [
      { key: 'gross', label: '日常计件', value: formatMoney(0), hint: '待生成预览', expandable: true },
      { key: 'deduction', label: '质检扣款', value: formatMoney(0), hint: '结算时读取质检错误表', expandable: true },
      { key: 'supplement', label: '补录计件', value: formatMoney(0), hint: '工资条第二行', expandable: true },
      { key: 'net', label: '应发净额', value: formatMoney(0), hint: '待生成预览', money: true, expandable: true },
      { key: 'actual-net', label: '实发净额', value: formatMoney(0), hint: '待生成预览', money: true },
    ]
  }
  return [
    { key: 'gross', label: '日常计件', value: formatMoney(value.gross_amount), hint: `${formatInt(value.item_count)} 单`, expandable: true },
    { key: 'deduction', label: '质检扣款', value: formatMoney(value.deduction_amount), hint: `${formatInt(value.error_count)} 个出错`, expandable: true },
    { key: 'supplement', label: '补录计件', value: formatMoney(value.supplement_amount), hint: '单独工资行', expandable: true },
    { key: 'net', label: '应发净额', value: formatMoney(value.net_amount), hint: '按系统质检应扣计算', money: true, expandable: true },
    { key: 'actual-net', label: '实发净额', value: formatMoney(value.actual_net_amount ?? value.net_amount), hint: '按质检实际扣款计算', money: true },
  ]
})
const payrollGridRows = computed(() => payrollRows.value.map(toPayrollGridRow) as unknown as Record<string, unknown>[])
const batchGridRows = computed(() => batches.value.map(toBatchGridRow) as unknown as Record<string, unknown>[])
const batchItemGridRows = computed(() => (selectedBatch.value?.items ?? []).map(toBatchItemGridRow) as unknown as Record<string, unknown>[])
const batchPayrollGridRows = computed(() => (selectedBatch.value?.payroll_rows ?? []).map(toPayrollGridRow) as unknown as Record<string, unknown>[])
const permissionGridRows = computed(() => supplementPermissions.value.map(toPermissionGridRow) as unknown as Record<string, unknown>[])
const supplementRowsWithLabels = computed<SupplementGridRow[]>(() =>
  supplements.value.map((row) => ({
    ...row,
    status_label: supplementStatusMeta(row.status).label,
    duplicate_label: duplicateMeta(row.duplicate_hint_json?.has_duplicates).label,
    supplement_date_label: supplementDateOf(row) || '未填写',
    action: 'actions',
  })),
)
const filteredSupplementRows = computed(() => supplementRowsWithLabels.value)
const supplementGridRows = computed(() => filteredSupplementRows.value as unknown as Record<string, unknown>[])
const errorImportGridRows = computed(() => errorImports.value.map<ErrorImportGridRow>((row) => ({
  ...row,
  created_at_label: formatDateTime(row.created_at),
  status_label: ['completed', 'imported'].includes(row.status) ? '已导入' : row.status || '—',
  action: 'actions',
})) as unknown as Record<string, unknown>[])
const errorImportRecordGridRows = computed(() => (selectedErrorImport.value?.records ?? []).map<ErrorImportRecordGridRow>((row) => ({
  ...row,
  payee_name_label: row.payee_name || (row.payee_user_id ? `用户 ${row.payee_user_id}` : '未匹配'),
  match_status_label: errorImportMatchStatusLabel(row.match_status),
  payroll_row_type_label: row.match_status === 'matched' ? payrollTypeLabel(row.payroll_row_type ?? 'normal_piecework') : '—',
  occurred_date_label: row.occurred_date?.slice(0, 10) || '—',
  issue_label: errorImportIssueLabel(row),
})) as unknown as Record<string, unknown>[])
const supplementCanPrev = computed(() => supplementPage.value > 1)
const supplementCanNext = computed(() => supplementPage.value * supplementPageSize.value < supplementTotal.value)
const manualSupplementDuplicateWarning = computed(() => {
  const name = supplementForm.value.order_no.trim().toLowerCase()
  const payeeID = Number(supplementForm.value.payee_user_id || 0)
  if (!name || !payeeID) return ''
  const matches = supplements.value.filter((row) =>
    row.payee_user_id === payeeID &&
    row.business_month === supplementMonth.value &&
    row.status !== 'voided' &&
    row.order_no.trim().toLowerCase() === name,
  )
  if (!matches.length) return ''
  return `已有 ${formatInt(matches.length)} 条同名补录记录，请确认是否重复上传。`
})
const entryEligibleReady = computed(() =>
  entryEligiblePayeeUserId.value === supplementForm.value.payee_user_id && entryEligibleSupplementMonths.value.length > 0,
)
const selectedBatchConfirmed = computed(() => selectedBatch.value?.batch.status === 'confirmed' && selectedBatch.value.batch.business_month === month.value)
const hasGeneratedBatch = computed(() => batches.value.some((batch) => batch.status === 'generated'))
const settlementSteps = computed(() => [
  {
    key: 'preview' as const,
    title: '预览工资',
    status: loading.value ? '读取中' : payrollRows.value.length ? `${formatInt(payrollRows.value.length)} 行可核对` : '暂无待结算明细',
  },
  {
    key: 'batches' as const,
    title: '批次确认',
    status: loading.value ? '读取中' : hasGeneratedBatch.value ? '有批次待确认' : confirmedBatches.value.length ? '已有确认批次' : '暂无待确认批次',
  },
])
const settlementUtilities = [
  { key: 'supplements' as const, title: '补录管理' },
  { key: 'adjustments' as const, title: '工资调整' },
]
const pinnedPayrollColumns = ['payee_name_label', 'personnel_no']
const payrollGridColumns = computed<GridColumn[]>(() => [
  { key: 'payee_name_label', label: '姓名', width: 116 },
  { key: 'personnel_no', label: '人员编号', width: 116 },
  { key: 'worker_type_label', label: '人员类型', width: 96 },
  { key: 'row_label', label: '工资条', width: 140 },
  { key: 'item_count', label: '单数', width: 88, align: 'right' },
  { key: 'gross_amount', label: '毛额', width: 100, align: 'right' },
  { key: 'error_count', label: '出错数', width: 90, align: 'right' },
  { key: 'error_rate', label: '出错率', width: 92, align: 'right' },
  { key: 'worker_type_average_error_rate', label: '出错及格线平均水平', width: 160, align: 'right' },
  { key: 'deduction_amount', label: '质检应扣款', width: 112, align: 'right' },
  { key: 'quality_actual_deduction_amount', label: '质检实际扣款', width: 126, align: 'right' },
  { key: 'welfare_amount', label: '福利', width: 100, align: 'right' },
  { key: 'supplement_amount', label: '补录', width: 100, align: 'right' },
  { key: 'adjustment_amount', label: '调整', width: 100, align: 'right' },
  { key: 'net_amount', label: '应发净额', width: 112, align: 'right' },
  { key: 'actual_net_amount', label: '实发净额', width: 112, align: 'right' },
  ...(monthlyReport.value?.difficulty_classes ?? []).map(difficulty => ({
    key: reportDifficultyKey(difficulty, 'coefficient_subtotal'),
    label: `${reportDifficultyLabel(difficulty)}小计系数`,
    width: 128,
    align: 'right' as const,
  })),
  { key: 'monthly_coefficient', label: '月度综合系数', width: 130, align: 'right' },
  { key: 'monthly_contribution_rate', label: '月度贡献率', width: 112, align: 'right' },
])
const batchGridColumns = computed<GridColumn[]>(() => [
  { key: 'batch_no', label: '批次号', width: 190 },
  { key: 'business_month', label: '结算月', width: 108 },
  { key: 'status_label', label: '状态', width: 96 },
  { key: 'net_amount', label: '应发净额', width: 112, align: 'right' },
  { key: 'actions', label: '动作', width: 212, align: 'center' },
])
const batchItemGridColumns = computed<GridColumn[]>(() => [
  { key: 'item_type_label', label: '结算项目', width: 150 },
  { key: 'payee_user_id', label: '人员', width: 96 },
  { key: 'quantity', label: '数量', width: 88, align: 'right' },
  { key: 'direction_label', label: '方向', width: 88 },
  { key: 'amount', label: '金额', width: 112, align: 'right' },
])
const permissionGridColumns = computed<GridColumn[]>(() => [
  { key: 'payee_user_id', label: '人员', width: 96 },
  { key: 'business_month', label: '结算月', width: 108 },
  { key: 'status_label', label: '状态', width: 96 },
  { key: 'reason_label', label: '备注', width: 180 },
])
const supplementGridColumns = computed<GridColumn[]>(() => [
  { key: 'payee_user_id', label: '人员', width: 96 },
  { key: 'order_no', label: '文件/作品名称', width: 170 },
  { key: 'supplement_date_label', label: '补录日期', width: 110 },
  { key: 'status_label', label: '状态', width: 96 },
  { key: 'duplicate_label', label: '查重', width: 108 },
  { key: 'gross_amount', label: '补录金额', width: 112, align: 'right' },
  { key: 'action', label: '动作', width: 120, align: 'center' },
])
const errorImportGridColumns = computed<GridColumn[]>(() => [
  { key: 'original_filename', label: '质检 Excel', width: 220 },
  { key: 'created_at_label', label: '导入时间', width: 150 },
  { key: 'status_label', label: '状态', width: 92 },
  { key: 'total_rows', label: '总行数', width: 84, align: 'right' },
  { key: 'matched_rows', label: '已匹配', width: 84, align: 'right' },
  { key: 'unmatched_rows', label: '未匹配', width: 84, align: 'right' },
  { key: 'ambiguous_rows', label: '多匹配', width: 84, align: 'right' },
  { key: 'error_count', label: '出错数', width: 84, align: 'right' },
  { key: 'deduction_amount', label: '扣款金额', width: 108, align: 'right' },
  { key: 'action', label: '操作', width: 150, align: 'center' },
])
const errorImportRecordGridColumns = computed<GridColumn[]>(() => [
  { key: 'payee_name_label', label: '人员', width: 120 },
  { key: 'payroll_row_type_label', label: '工资条', width: 120 },
  { key: 'order_no', label: '作品/订单', width: 180 },
  { key: 'difficulty_class', label: '难度', width: 76 },
  { key: 'occurred_date_label', label: '发生日期', width: 110 },
  { key: 'error_count', label: '出错数', width: 84, align: 'right' },
  { key: 'deduction_amount', label: '扣款金额', width: 108, align: 'right' },
  { key: 'match_status_label', label: '匹配状态', width: 100 },
  { key: 'issue_label', label: '质检明细', width: 240 },
])
const settlementSpreadsheetSource = computed<WorkbenchSpreadsheetSource>(() => ({
  id: 'asset-settlement-spreadsheet',
  revision: `${month.value}:${payrollRows.value.map(row => `${row.payee_user_id},${row.net_amount},${row.quality_actual_deduction_amount ?? ''},${row.actual_net_amount ?? ''}`).join('|')}:${batches.value.length}:${supplements.value.length}:${supplementPermissions.value.length}:${errorImports.value.length}`,
  mode: 'settlement',
  title: `${month.value} 结算表格工作台`,
  description: '用于集中核对工资条、每次质检导入、批次和补录记录。这里不替代批次确认、删除、调整等原页面动作。',
  readonly: true,
  actions: [
    { key: 'refresh_settlement', label: '刷新预览', tone: 'neutral' },
    { key: 'export_settlement', label: '导出工资条', tone: 'money', disabled: exporting.value || errorImportDeleting.value || loading.value || (!preview.value && !selectedBatch.value) },
    { key: 'open_error_import', label: '导入质检扣款', tone: 'neutral' },
    { key: 'open_supplement_import', label: '导入补录', tone: 'neutral' },
  ],
  sheets: [
    {
      id: 'payroll',
      name: '工资条',
      rowKey: 'grid_id',
      readonly: true,
      freezeHeader: true,
      columns: toSpreadsheetColumns(payrollGridColumns.value),
      rows: payrollGridRows.value.map(row => ({
        ...row,
        ...Object.fromEntries(percentageColumns.map(key => [key, gridValue(key, row[key])])),
      })),
    },
    {
      id: 'error-imports',
      name: '质检导入',
      rowKey: 'id',
      readonly: true,
      freezeHeader: true,
      columns: toSpreadsheetColumns(errorImportGridColumns.value.filter((column) => column.key !== 'action')),
      rows: errorImportGridRows.value,
    },
    {
      id: 'batches',
      name: '批次',
      rowKey: 'id',
      readonly: true,
      freezeHeader: true,
      columns: toSpreadsheetColumns(batchGridColumns.value.filter((column) => column.key !== 'actions')),
      rows: batchGridRows.value,
    },
    {
      id: 'supplements',
      name: '补录',
      rowKey: 'id',
      readonly: true,
      freezeHeader: true,
      columns: toSpreadsheetColumns(supplementGridColumns.value.filter((column) => column.key !== 'action')),
      rows: supplementGridRows.value,
      validations: supplementSpreadsheetValidations.value,
    },
  ],
}))
const supplementSpreadsheetValidations = computed<WorkbenchSpreadsheetValidation[]>(() =>
  supplementRowsWithLabels.value
    .filter((row) => row.duplicate_hint_json?.has_duplicates)
    .map((row) => ({
      rowKey: row.id,
      columnKey: 'duplicate_label',
      tone: 'warn',
      message: `${row.order_no} 存在重复提示，导入或确认前需要复核。`,
    })),
)

function payrollRowLabel(row: SettlementPayrollRow) {
  return row.row_type === 'supplement_piecework' ? '补录计件工资' : '日常计件工资'
}

function toPayrollGridRow(row: SettlementPayrollRow): PayrollGridRow {
  return {
    ...row,
    ...payrollMetrics(row, monthlyReport.value, monthlyMetricsByRow.value),
    gross_amount: pieceworkGross(row, row.row_type),
    actual_net_amount: row.actual_net_amount ?? row.net_amount,
    grid_id: `${row.payee_user_id}-${row.row_type}`,
    row_label: payrollRowLabel(row),
    payee_name_label: row.payee_name || `用户 ${row.payee_user_id}`,
    worker_type_label: workerTypeMeta(row.worker_type || '').label,
  }
}

function toBatchGridRow(row: SettlementBatchRow): BatchGridRow {
  return {
    ...row,
    status_label: row.status === 'cancelled' && row.confirmed_at ? '已撤销确认' : batchStatusMeta(row.status).label,
  }
}

function toSpreadsheetColumns(columns: GridColumn[]): WorkbenchSpreadsheetColumn[] {
  return columns.map((column) => ({
    key: column.key,
    label: column.label,
    width: column.width,
    align: column.align,
    readonly: true,
    kind: isMoneyColumn(column.key) ? 'money' : intColumns.has(column.key) ? 'number' : column.key.includes('status') ? 'status' : 'text',
  }))
}

function toBatchItemGridRow(row: SettlementBatchDetail['items'][number]): BatchItemGridRow {
  return {
    id: row.id,
    item_type: row.item_type,
    item_type_label: itemTypeMeta(row.item_type).label,
    payee_user_id: row.payee_user_id,
    quantity: row.quantity,
    direction: row.direction,
    direction_label: directionMeta(row.direction).label,
    amount: row.amount,
  }
}

function toPermissionGridRow(row: SupplementPermissionRow): PermissionGridRow {
  return {
    ...row,
    status_label: enabledMeta(row.enabled).label,
    reason_label: row.reason || '无备注',
  }
}

function gridRowAsBatch(row: Record<string, unknown>): SettlementBatchRow {
  return row as unknown as SettlementBatchRow
}

function gridRowAsPermission(row: Record<string, unknown>): PermissionGridRow {
  return row as unknown as PermissionGridRow
}

function gridRowAsSupplement(row: Record<string, unknown>): SupplementGridRow {
  return row as unknown as SupplementGridRow
}

function gridRowAsBatchItem(row: Record<string, unknown>): BatchItemGridRow {
  return row as unknown as BatchItemGridRow
}

function gridRowAsErrorImport(row: Record<string, unknown>): ErrorImportBatchRow {
  return row as unknown as ErrorImportBatchRow
}

function isMoneyColumn(key: string) {
  return moneyColumns.has(key)
}

function gridValue(key: string, value: unknown) {
  if (key === 'quality_actual_deduction_amount' && value == null) return '—'
  if (moneyColumns.has(key)) return formatMoney(value)
  if (intColumns.has(key)) return formatInt(value)
  if (percentageColumns.some(column => column === key)) {
    return value == null ? '—' : formatPercent(Number(value) * 100, 2)
  }
  return value ?? '—'
}

function defaultBusinessMonth() {
  return currentBusinessMonth()
}

function todayDate() {
  const value = new Date()
  return `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}-${String(value.getDate()).padStart(2, '0')}`
}

function businessMonthFromDate(value: string) {
  return /^\d{4}-\d{2}-\d{2}$/.test(value) ? value.slice(0, 7) : ''
}

function supplementDateOf(row: SettlementSupplementRow) {
  return String(row.supplement_date || row.duplicate_hint_json?.supplement_date || '')
}

function formatDateTime(value?: string) {
  if (!value) return '—'
  return value.replace('T', ' ').replace(/Z$/, '').slice(0, 16)
}

function errorImportMatchStatusLabel(status: string) {
  if (status === 'matched') return '已匹配'
  if (status === 'ambiguous') return '多匹配'
  if (status === 'unmatched') return '未匹配'
  return status || '—'
}

function errorImportIssueLabel(row: ErrorImportRecordRow) {
  const payload = row.raw_payload_json ?? {}
  const candidates = ['问题描述', '错误描述', '质检问题', '备注', 'error_reason', 'reason']
  for (const key of candidates) {
    const value = payload[key]
    if (value !== undefined && value !== null && String(value).trim()) return String(value)
  }
  return '—'
}

function settlementActionError(err: unknown, fallback: string) {
  return resolveApiUserMessage(err, { fallback })
}

function buildSupplementListParams() {
  const params: Record<string, unknown> = {
    business_month: month.value,
    page: supplementPage.value,
    page_size: supplementPageSize.value,
    sort_by: supplementSortBy.value,
    sort_dir: supplementSortDir.value,
  }
  const name = supplementSearch.value.trim()
  if (name) params.order_no = name
  const payeeID = Number(supplementPayeeFilter.value)
  if (Number.isInteger(payeeID) && payeeID > 0) params.payee_user_id = payeeID
  if (supplementStatusFilter.value) params.status = supplementStatusFilter.value
  if (supplementDateFilter.value) params.supplement_date = supplementDateFilter.value
  return params
}

async function querySupplements() {
  supplementPage.value = 1
  await loadSettlement({ keepNotice: true })
}

async function resetSupplementQuery() {
  supplementSearch.value = ''
  supplementPayeeFilter.value = 0
  supplementStatusFilter.value = ''
  supplementDateFilter.value = ''
  supplementSortBy.value = 'supplement_date'
  supplementSortDir.value = 'desc'
  supplementPage.value = 1
  supplementPageSize.value = 20
  await loadSettlement({ keepNotice: true })
}

async function changeSupplementPage(delta: number) {
  const nextPage = Math.max(1, supplementPage.value + delta)
  if (nextPage === supplementPage.value) return
  supplementPage.value = nextPage
  await loadSettlement({ keepNotice: true })
}

async function loadSettlement(options: { keepNotice?: boolean } = {}) {
  payoutWarning.value = null
  error.value = ''
  if (!options.keepNotice) notice.value = ''
  const [data] = await Promise.all([settlementRequest.run(), monthlyReportRequest.run()])
  if (!data) return
  preview.value = data.preview
  batches.value = data.batches
  supplements.value = data.supplements
  supplementTotal.value = data.supplementTotal
  supplementPermissions.value = data.supplementPermissions
  errorImports.value = data.errorImports
  difficultyRows.value = data.difficulties
  uploadDirectories.value = data.uploadDirectories
  if (!supplementUploadDirectoryId.value && data.uploadDirectories[0]) {
    supplementUploadDirectoryId.value = data.uploadDirectories[0].id
  }
  if (!difficultyOptions.value.includes(supplementForm.value.difficulty_class)) {
    supplementForm.value.difficulty_class = difficultyOptions.value[0] || ''
  }
  selectedBatch.value = null
  if (selectedErrorImport.value) {
    const current = (data.errorImports as ErrorImportBatchRow[]).find((item) => item.id === selectedErrorImport.value?.id)
    if (!current) selectedErrorImport.value = null
  }
}

async function generateBatch() {
  if (generatingBatch.value) return
  const requestedMonth = month.value
  payoutWarning.value = null
  error.value = ''
  notice.value = ''
  generatingBatch.value = true
  try {
    const batch = await assetWorkbenchApi.generateSettlementBatch(requestedMonth)
    if (requestedMonth !== month.value) return
    if (!batch.incomplete_payees?.length) notice.value = `已生成批次：${batch.batch_no}`
    activeSettlementSection.value = 'batches'
    await loadSettlement({ keepNotice: true })
    if (requestedMonth === month.value && batch.incomplete_payees?.length) {
      payoutWarning.value = { batchNo: batch.batch_no, blocked: false, people: batch.incomplete_payees }
    }
  } catch (err) {
    if (requestedMonth === month.value) error.value = settlementActionError(err, '生成批次失败，请确认本月是否还有待结算明细。')
  } finally {
    generatingBatch.value = false
  }
}

async function confirmBatch(batch: SettlementBatchRow) {
  if (confirmingBatchId.value) return
  payoutWarning.value = null
  error.value = ''
  notice.value = ''
  confirmingBatchId.value = batch.id
  try {
    await assetWorkbenchApi.confirmSettlementBatch(batch.id)
    if (batch.business_month !== month.value) return
    notice.value = `已确认批次：${batch.batch_no}`
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    if (batch.business_month !== month.value) return
    const { code, details } = parseApiErrorPayload(err)
    const people = details?.incomplete_payees
    if (code === 'INVALID_STATE_TRANSITION' && details?.batch_id === batch.id && Array.isArray(people) && people.length) {
      payoutWarning.value = { batchNo: batch.batch_no, blocked: true, people }
    } else {
      error.value = settlementActionError(err, '确认批次失败，请检查人员工资资料是否完整。')
    }
  } finally {
    confirmingBatchId.value = null
  }
}

function startCancelBatch(batch: SettlementBatchRow) {
  pendingCancelBatch.value = batch
  cancelReason.value = ''
}

async function cancelBatch() {
  const batch = pendingCancelBatch.value
  if (!batch) return
  const reason = cancelReason.value.trim()
  if (!reason) {
    error.value = '请填写取消原因'
    return
  }
  error.value = ''
  notice.value = ''
  try {
    await assetWorkbenchApi.cancelSettlementBatch(batch.id, reason)
    notice.value = `已取消批次：${batch.batch_no}`
    pendingCancelBatch.value = null
    cancelReason.value = ''
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = settlementActionError(err, '取消批次失败')
  }
}

function startReverseBatchConfirmation(batch: SettlementBatchRow) {
  pendingReverseBatch.value = batch
  pendingCancelBatch.value = null
  reverseReason.value = ''
  reverseConfirmedUnpaid.value = false
  error.value = ''
}

function closeReverseBatchConfirmation() {
  pendingReverseBatch.value = null
  reverseReason.value = ''
  reverseConfirmedUnpaid.value = false
}

async function reverseBatchConfirmation() {
  const batch = pendingReverseBatch.value
  if (!batch || reversingBatchId.value) return
  const reason = reverseReason.value.trim()
  if (!reason) {
    error.value = '请填写撤销确认原因'
    return
  }
  if (!reverseConfirmedUnpaid.value) {
    error.value = '请确认该批次尚未实际发放；已发放批次只能使用工资调整'
    return
  }
  error.value = ''
  notice.value = ''
  reversingBatchId.value = batch.id
  try {
    await assetWorkbenchApi.reverseSettlementBatchConfirmation(batch.id, {
      reason,
      expected_batch_no: batch.batch_no,
      confirm_unpaid: true,
    })
    notice.value = `已撤销确认：${batch.batch_no}；原结算快照已保留，作品已恢复为未结算状态`
    closeReverseBatchConfirmation()
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = settlementActionError(err, '撤销确认失败')
  } finally {
    reversingBatchId.value = null
  }
}

async function openBatch(batch: SettlementBatchRow, section: SettlementSectionKey = 'batches') {
  error.value = ''
  try {
    selectedBatch.value = await assetWorkbenchApi.getSettlementBatchDetail(batch.id)
    activeSettlementSection.value = section
  } catch (err) {
    error.value = settlementActionError(err, '批次明细加载失败')
  }
}

async function startImport(kind: 'quality' | 'supplement') {
  if (importReviewLoading.value || qualityImportFile.value || importReviewSource.value) return
  cancelImportReview()
  error.value = ''
  pendingImportKind.value = kind
  await nextTick()
  importMonthInput.value?.focus()
}

function openErrorImport() {
  void startImport('quality')
}

function openSupplementImport() {
  void startImport('supplement')
}

function chooseImportFiles() {
  if (!importMonthReady.value) return
  if (pendingImportKind.value === 'quality') errorInputRef.value?.click()
  if (pendingImportKind.value === 'supplement') supplementInputRef.value?.click()
}

async function downloadErrorTemplate() {
  error.value = ''
  notice.value = ''
  try {
    await exportErrorImportTemplateWorkbook()
    notice.value = '出错导入模板已生成'
  } catch (err) {
    error.value = err instanceof Error ? err.message : '模板生成失败'
  }
}

async function downloadSupplementTemplate() {
  error.value = ''
  notice.value = ''
  try {
    await exportSupplementImportTemplateWorkbook()
    notice.value = '补录导入模板已生成'
  } catch (err) {
    error.value = err instanceof Error ? err.message : '补录模板生成失败'
  }
}

function handleErrorImport(event: Event) {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  target.value = ''
  if (!file || pendingImportKind.value !== 'quality' || !importMonthReady.value) return
  pendingImportKind.value = null
  error.value = ''
  qualityImportFile.value = file
}

async function prepareSupplementReview(files: File[]) {
  if (!files.length || pendingImportKind.value !== 'supplement' || !importMonthReady.value || importReviewLoading.value) return
  error.value = ''
  notice.value = ''
  importReviewLoading.value = true
  try {
    importReviewSource.value = await buildImportReviewSource('supplement', files, ++importReviewRevision.value)
    pendingImportKind.value = null
    notice.value = `已载入 ${formatInt(files.length)} 个补录 Excel，确认前可先校对。`
  } catch (err) {
    importReviewSource.value = null
    error.value = err instanceof Error ? err.message : 'Excel 预览加载失败'
  } finally {
    importReviewLoading.value = false
  }
}

async function handleSupplementImport(event: Event) {
  const target = event.target as HTMLInputElement
  const files = Array.from(target.files ?? [])
  target.value = ''
  await prepareSupplementReview(files)
}

async function handleSupplementDrop(event: DragEvent) {
  if (pendingImportKind.value !== 'supplement' || !importMonthReady.value) {
    if (pendingImportKind.value !== 'supplement') openSupplementImport()
    return
  }
  const files = Array.from(event.dataTransfer?.files ?? []).filter(isExcelFile)
  await prepareSupplementReview(files)
}

function isExcelFile(file: File) {
  return /\.(xlsx|xls)$/i.test(file.name)
}

async function importSupplementFiles(files: File[], targetMonth: string) {
  if (!files.length) return
  error.value = ''
  notice.value = ''
  try {
    let created = 0
    let failed = 0
    const messages: string[] = []
    for (const file of files) {
      try {
        const result = await assetWorkbenchApi.importSettlementSupplementsExcel(targetMonth, file)
        created += result.created?.length ?? 0
        failed += result.failures?.length ?? 0
        messages.push(...(result.failures ?? []).slice(0, 3).map((item) => `${file.name} 第 ${item.row} 行：${item.reason}`))
      } catch (err) {
        failed += 1
        messages.push(`${file.name}：${err instanceof Error ? err.message : '导入失败'}`)
      }
    }
    if (created > 0) month.value = targetMonth
    notice.value = `补录 Excel 已导入 ${targetMonth}：文件 ${formatInt(files.length)} 个，成功 ${formatInt(created)} 行，失败 ${formatInt(failed)} 项`
    if (messages.length > 0) {
      error.value = messages.slice(0, 5).join('；')
    }
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = err instanceof Error ? err.message : '补录 Excel 批量导入失败'
  }
}

async function handleImportReviewAction(payload: WorkbenchSpreadsheetActionPayload) {
  if (payload.action.key === 'cancel_import') {
    cancelImportReview()
    return
  }
  if (payload.action.key !== 'confirm_import' || !importReviewSource.value || importReviewLoading.value || !importMonthReady.value) return
  const targetMonth = importMonth.value
  importReviewLoading.value = true
  error.value = ''
  notice.value = ''
  try {
    const files = await workbookReviewRowsToFiles(importReviewSource.value, payload.sheets, 'asset-workbench-supplement')
    await importSupplementFiles(files, targetMonth)
    cancelImportReview({ keepNotice: true })
  } catch (err) {
    error.value = err instanceof Error ? err.message : '导入校对表提交失败'
  } finally {
    importReviewLoading.value = false
  }
}

async function handleQualityImported(batch: ErrorImportBatchRow) {
  cancelImportReview()
  month.value = batch.business_month
  notice.value = `质检 Excel 已导入 ${batch.business_month}，共 ${formatInt(batch.total_rows)} 行，${formatInt(batch.matched_rows)} 行计入扣款。`
  await loadSettlement({ keepNotice: true })
}

async function openErrorImportDetail(row: ErrorImportBatchRow) {
  if (errorImportDetailLoading.value) return
  error.value = ''
  errorImportDetailLoading.value = true
  try {
    selectedErrorImport.value = await assetWorkbenchApi.getErrorImportDetail(row.id)
  } catch (err) {
    error.value = settlementActionError(err, '质检导入明细加载失败')
  } finally {
    errorImportDetailLoading.value = false
  }
}

function startDeleteErrorImport(row: ErrorImportBatchRow) {
  pendingDeleteErrorImport.value = row
  errorImportDeleteReason.value = ''
}

async function deleteErrorImport() {
  const row = pendingDeleteErrorImport.value
  if (!row || errorImportDeleting.value) return
  const reason = errorImportDeleteReason.value.trim()
  if (!reason) {
    error.value = '请填写删除质检导入的原因'
    return
  }
  error.value = ''
  notice.value = ''
  errorImportDeleting.value = true
  try {
    await assetWorkbenchApi.deleteErrorImport(row.id, reason)
    notice.value = `已删除质检导入：${row.original_filename}；本月工资预览已重新计算`
    pendingDeleteErrorImport.value = null
    errorImportDeleteReason.value = ''
    if (selectedErrorImport.value?.id === row.id) selectedErrorImport.value = null
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = settlementActionError(err, '删除质检导入失败；若本月已有结算批次，请先取消或撤销该批次')
  } finally {
    errorImportDeleting.value = false
  }
}

function cancelImportReview(options: { keepNotice?: boolean } = {}) {
  pendingImportKind.value = null
  qualityImportFile.value = null
  importReviewSource.value = null
  importMonth.value = ''
  if (!options.keepNotice) notice.value = ''
}

async function handleSettlementSpreadsheetAction(payload: WorkbenchSpreadsheetActionPayload) {
  if (payload.action.key === 'refresh_settlement') {
    await loadSettlement()
    return
  }
  if (payload.action.key === 'export_settlement') {
    await exportSettlement()
    return
  }
  if (payload.action.key === 'open_error_import') {
    openErrorImport()
    return
  }
  if (payload.action.key === 'open_supplement_import') {
    openSupplementImport()
  }
}

function reviewSupplementPermission() {
  const { payee_user_id, enabled, reason } = permissionForm.value
  if (!payee_user_id || !supplementMonth.value || eligibleMonthsLoading.value || permissionSaving.value) return
  if (enabled && !eligibleSupplementMonths.value.includes(supplementMonth.value)) return
  permissionReview.value = {
    payee_user_id,
    business_month: supplementMonth.value,
    enabled,
    reason,
    payeeName: permissionPayeeName.value,
  }
}

async function upsertSupplementPermission() {
  const review = permissionReview.value
  if (!review || permissionSaving.value) return
  const { payeeName, ...payload } = review
  permissionSaving.value = true
  error.value = ''
  notice.value = ''
  try {
    const saved = await assetWorkbenchApi.upsertSupplementPermission(payload)
    const name = payeeName ? `${payeeName}（编号 ${saved.payee_user_id}）` : `编号 ${saved.payee_user_id}`
    notice.value = saved.enabled ? `已开放 ${name} 的 ${saved.business_month} 补录` : `已关闭 ${name} 的 ${saved.business_month} 补录`
    month.value = saved.business_month
    permissionReview.value = null
    permissionForm.value.reason = ''
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = settlementActionError(err, '保存补录开放设置失败')
  } finally {
    permissionSaving.value = false
  }
}

async function loadSupplementEligibleMonths() {
  const payeeUserID = permissionForm.value.payee_user_id
  if (!payeeUserID) {
    error.value = '请先选择要开放补录的人员'
    return
  }
  const request = ++permissionMonthsRequest
  error.value = ''
  notice.value = ''
  eligibleMonthsLoading.value = true
  try {
    const months = await assetWorkbenchApi.listSupplementEligibleMonths(payeeUserID)
    if (request !== permissionMonthsRequest) return
    eligibleSupplementMonths.value = months
    if (months.length) supplementMonth.value = months.includes(month.value) ? month.value : months[0]
    notice.value = months.length ? '已读取当前可开放月份' : '当前没有可开放的补录月份'
  } catch (err) {
    if (request === permissionMonthsRequest) error.value = settlementActionError(err, '读取可补录月份失败')
  } finally {
    if (request === permissionMonthsRequest) eligibleMonthsLoading.value = false
  }
}

async function loadEntrySupplementEligibleMonths() {
  if (!supplementForm.value.payee_user_id) {
    error.value = '请先选择补录人员'
    return
  }
  error.value = ''
  notice.value = ''
  entryEligibleMonthsLoading.value = true
  try {
    const months = await assetWorkbenchApi.listSupplementEligibleMonths(supplementForm.value.payee_user_id)
    entryEligibleSupplementMonths.value = months
    entryEligiblePayeeUserId.value = supplementForm.value.payee_user_id
    if (months.length && !months.includes(supplementMonth.value)) {
      supplementMonth.value = months[0]
    }
    notice.value = months.length ? '已读取当前补录结算月' : '当前没有可录入的补录月份'
  } catch (err) {
    error.value = settlementActionError(err, '读取补录录入月份失败')
  } finally {
    entryEligibleMonthsLoading.value = false
  }
}

function requireEntrySupplementMonth() {
  if (!supplementForm.value.payee_user_id) {
    error.value = '请选择补录人员'
    return ''
  }
  if (entryEligiblePayeeUserId.value !== supplementForm.value.payee_user_id) {
    error.value = '请先读取该人员的可补录月份'
    return ''
  }
  if (!entryEligibleSupplementMonths.value.length) {
    error.value = '该人员暂无可补录月份'
    return ''
  }
  if (!entryEligibleSupplementMonths.value.includes(supplementMonth.value)) {
    error.value = '请选择该人员的可补录月份'
    return ''
  }
  return supplementMonth.value
}

async function selectPermissionPayee(person: PersonnelSuggestion) {
  permissionPayeeName.value = person.name
  eligibleSupplementMonths.value = []
  await loadSupplementEligibleMonths()
}

async function selectEntryPayee() {
  entryEligibleSupplementMonths.value = []
  entryEligiblePayeeUserId.value = 0
  await loadEntrySupplementEligibleMonths()
}

async function selectSupplementQueryPayee() {
  await querySupplements()
}

async function createSupplement() {
  error.value = ''
  notice.value = ''
  if (!businessMonthFromDate(supplementForm.value.supplement_date)) {
    error.value = '请选择补录日期'
    return
  }
  const selectedMonth = requireEntrySupplementMonth()
  if (!selectedMonth) return
  supplementUploading.value = true
  supplementUploadProgress.value = 0
  let uploadedSessionID = ''
  try {
    if (supplementUploadFile.value) {
      const directory = selectedSupplementUploadDirectory.value
      if (!directory) {
        error.value = '请选择补录文件的上传目录'
        return
      }
      const uploaded = await uploadWorkbenchFile(supplementUploadFile.value, {
        uploadDirectoryId: directory.id,
        expectedBusinessMonth: selectedMonth,
        relativePath: supplementUploadFile.value.name,
        onProgress: (progress) => {
          supplementUploadProgress.value = progress.percent
        },
      })
      uploadedSessionID = uploaded.sessionId
    }
    const payload = {
      ...supplementForm.value,
      business_month: selectedMonth,
      status: 'approved',
      ...(uploadedSessionID ? { upload_session_ids: [uploadedSessionID] } : {}),
    }
    await assetWorkbenchApi.createSettlementSupplement(payload)
    month.value = selectedMonth
    notice.value = uploadedSessionID
      ? `补录文件已关联并创建，金额按上传目录自动计价，计入 ${selectedMonth} 结算`
      : `手工补录已创建，计入 ${selectedMonth} 结算`
    supplementForm.value.order_no = ''
    supplementForm.value.supplement_date = todayDate()
    supplementForm.value.page_count = 1
    supplementForm.value.gross_amount = 0
    supplementUploadFile.value = null
    if (supplementUploadInput.value) supplementUploadInput.value.value = ''
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    if (uploadedSessionID) await assetWorkbenchApi.cancelUploadSession(uploadedSessionID).catch(() => undefined)
    error.value = settlementActionError(err, '创建补录失败')
  } finally {
    supplementUploading.value = false
  }
}

function selectAdminSupplementFile(event: Event) {
  const input = event.target as HTMLInputElement | null
  supplementUploadFile.value = input?.files?.[0] ?? null
  if (supplementUploadFile.value && !supplementForm.value.order_no.trim()) {
    supplementForm.value.order_no = supplementUploadFile.value.name
  }
}

function startDeleteSupplement(row: SettlementSupplementRow) {
  pendingDeleteSupplement.value = row
  supplementDeleteReason.value = ''
}

async function deleteSupplement() {
  const row = pendingDeleteSupplement.value
  if (!row) return
  const reason = supplementDeleteReason.value.trim()
  if (!reason) {
    error.value = '请填写删除原因'
    return
  }
  error.value = ''
  notice.value = ''
  try {
    await assetWorkbenchApi.deleteSettlementSupplement(row.id, reason)
    notice.value = `已删除补录：${row.order_no}`
    pendingDeleteSupplement.value = null
    supplementDeleteReason.value = ''
    await loadSettlement({ keepNotice: true })
  } catch (err) {
    error.value = err instanceof Error ? err.message : '删除补录失败'
  }
}

async function createAdjustment() {
  const batch = selectedBatch.value?.batch
  if (!batch) return
  error.value = ''
  notice.value = ''
  try {
    const adjustmentActionLabel = adjustmentForm.value.direction === 'debit' ? '扣回金额' : '补发金额'
    const created = await assetWorkbenchApi.createSettlementAdjustment(batch.id, {
      ...adjustmentForm.value,
      payload_json: {
        created_from: 'settlement_page',
        batch_no: batch.batch_no,
      },
    })
    notice.value = `已记录${adjustmentActionLabel}：${formatMoney(created.amount)}`
    adjustmentForm.value.amount = 0
    adjustmentForm.value.reason = ''
    await loadSettlement({ keepNotice: true })
    selectedBatch.value = await assetWorkbenchApi.getSettlementBatchDetail(batch.id)
  } catch (err) {
    error.value = err instanceof Error ? err.message : '工资调整保存失败'
  }
}

async function exportSettlement() {
  if (exporting.value || loading.value || errorImportDeleting.value || (!preview.value && !selectedBatch.value)) return
  error.value = ''
  notice.value = ''
  exporting.value = true
  const batch = selectedBatch.value
  const targetMonth = batch?.batch.business_month ?? month.value
  try {
    const [currentPreview, report] = await Promise.all([
      batch ? Promise.resolve(null) : assetWorkbenchApi.previewSettlement(targetMonth),
      assetWorkbenchApi.settlementReport(targetMonth),
    ])
    await exportSettlementWorkbook({
      businessMonth: targetMonth,
      preview: currentPreview,
      batchDetail: batch,
      monthlyReport: report,
    })
    notice.value = batch ? '已导出批次工资条与明细' : '已导出预览工资条'
  } catch (err) {
    error.value = err instanceof Error ? err.message : '导出结算工资条失败'
  } finally {
    exporting.value = false
  }
}

watch([selectedErrorImport, pendingDeleteErrorImport, permissionReview, pendingReverseBatch], ([detail, deletion, permission, reversal]) => {
  const dialog = [
    deletion && 'aw-quality-delete',
    detail && 'aw-quality-detail',
    permission && 'aw-supplement-permission-review',
    reversal && 'aw-batch-reversal',
  ].map((id) => id ? document.getElementById(id) : null).find(Boolean)
  dialog?.scrollIntoView?.({ block: 'nearest' })
  dialog?.focus({ preventScroll: true })
}, { flush: 'post' })

watch(month, () => {
  payoutWarning.value = null
  supplementPage.value = 1
})

onMounted(async () => {
  await loadSettlement()
  if (route?.hash === '#aw-quality-import-history') {
    await nextTick()
    document.getElementById('aw-quality-import-history')?.scrollIntoView({ block: 'start' })
  }
})
</script>

<template>
  <section class="aw-page-stack">
    <SettlementHubTabs />
    <div class="aw-page-bar">
      <div class="aw-page-bar__copy">
        <h2>工资结算</h2>
      </div>
      <div class="aw-page-bar__actions">
        <label class="aw-month-control">
          <span>结算月</span>
          <input v-model="month" type="month" :disabled="!!qualityImportFile" aria-label="结算月份" />
        </label>
        <button class="aw-secondary-button" type="button" @click="() => loadSettlement()">刷新</button>
        <button class="aw-secondary-button" type="button" @click="settlementSpreadsheetOpen = !settlementSpreadsheetOpen">
          <Table2 :size="16" aria-hidden="true" />
          {{ settlementSpreadsheetOpen ? '收起表格工作台' : '表格工作台' }}
        </button>
      </div>
    </div>
    <nav class="aw-settlement-flow" aria-label="结算操作导航">
      <ol class="aw-settlement-flow__steps" aria-label="结算流程">
        <li v-for="(step, index) in settlementSteps" :key="step.key">
          <button
            class="aw-settlement-flow__step"
            type="button"
            :aria-current="activeSettlementSection === step.key ? 'step' : undefined"
            @click="activeSettlementSection = step.key"
          >
            <span class="aw-settlement-flow__index" aria-hidden="true">{{ index + 1 }}</span>
            <strong>{{ step.title }}</strong>
            <small>{{ step.status }}</small>
          </button>
        </li>
      </ol>
      <div class="aw-settlement-flow__utilities" aria-label="补充处理" role="group">
        <button
          v-for="item in settlementUtilities"
          :key="item.key"
          class="aw-secondary-button"
          type="button"
          :aria-current="activeSettlementSection === item.key ? 'page' : undefined"
          @click="activeSettlementSection = item.key"
        >{{ item.title }}</button>
      </div>
    </nav>
    <input
      ref="errorInputRef"
      class="aw-visually-hidden"
      type="file"
      accept=".xlsx"
      aria-label="导入质检扣款 Excel"
      :disabled="pendingImportKind !== 'quality' || !importMonthReady"
      @change="handleErrorImport"
    />
    <input
      ref="supplementInputRef"
      class="aw-visually-hidden"
      type="file"
      accept=".xlsx,.xls"
      multiple
      aria-label="导入补录 Excel"
      :disabled="pendingImportKind !== 'supplement' || !importMonthReady"
      @change="handleSupplementImport"
    />
    <p v-if="notice" class="aw-inline-alert">{{ notice }}</p>
    <p v-if="importReviewLoading" class="aw-inline-alert">正在处理导入校对表…</p>

    <section v-if="pendingImportKind" class="aw-inline-alert" aria-label="选择导入结算年月"
      @dragover.prevent @drop.prevent="pendingImportKind === 'supplement' && handleSupplementDrop($event)"
    >
      <label class="aw-month-control">
        <span>{{ pendingImportKind === 'quality' ? '质检' : '补录' }}导入结算年月</span>
        <input ref="importMonthInput" v-model="importMonth" type="month" lang="zh-CN" :max="latestImportMonth" :disabled="importReviewLoading" required />
      </label>
      <button class="aw-primary-button" type="button" :disabled="!importMonthReady || importReviewLoading" @click="chooseImportFiles">选择 Excel 文件</button>
      <button class="aw-secondary-button" type="button" :disabled="importReviewLoading" @click="cancelImportReview()">取消</button>
    </section>
    <QualityImportReview
      v-if="qualityImportFile"
      :file="qualityImportFile" @replace="qualityImportFile = $event"
      :business-month="importMonth"
      @close="cancelImportReview()"
      @imported="handleQualityImported"
    />
    <p v-if="importReviewSource" class="aw-inline-alert">补录将导入至 {{ importMonth }}</p>
    <SpreadsheetWorkbench
      v-if="importReviewSource"
      :source="{ ...importReviewSource, actions: importReviewSource.actions?.map(action => action.key === 'confirm_import'
        ? { ...action, disabled: action.disabled || !importMonthReady || importReviewLoading,
          label: importMonthReady ? `确认导入 ${importMonth}` : '请先选择导入年月' }
        : action) }"
      :height="460"
      @close="cancelImportReview"
      @action="handleImportReviewAction"
    />
    <SpreadsheetWorkbench
      v-if="settlementSpreadsheetOpen"
      :source="settlementSpreadsheetSource"
      :height="520"
      @close="settlementSpreadsheetOpen = false"
      @action="handleSettlementSpreadsheetAction"
    />

    <div class="aw-settlement-workbench aw-settlement-workbench--wide">
      <main class="aw-settlement-workspace">
        <section v-if="activeSettlementSection === 'preview'" class="aw-settlement-section">
          <div class="aw-settlement-section__head">
            <div>
              <h3>预览工资</h3>
              <p>先核对本月工资预览；质检扣款表只影响预览和后续批次，不会直接确认发薪。</p>
            </div>
            <div class="aw-inline-actions">
              <button class="aw-secondary-button" type="button" @click="downloadErrorTemplate">
                <Download :size="16" aria-hidden="true" />
                下载质检扣款表
              </button>
              <button class="aw-secondary-button" type="button" @click="openErrorImport">导入质检扣款</button>
              <button class="aw-secondary-button" type="button" :disabled="exporting || loading || errorImportDeleting || (!preview && !selectedBatch)" @click="exportSettlement">
                导出工资条
              </button>
            </div>
          </div>

          <div class="aw-panel">
            <div class="aw-panel__head">
              <div>
                <h3>工资条明细</h3>
                <label class="aw-inline-check"><input v-model="showPayrollBreakdown" type="checkbox" /> 展开全部列</label>
                <p v-if="monthlyReport" class="aw-copy">小计系数按本行作品数计算，月度综合系数和贡献率按人员汇总。</p>
              </div>
              <span v-if="monthlyReport" class="aw-chip aw-chip--neutral">总月度综合系数指标 {{ monthlyReport.totals.monthly_coefficient }}</span>
            </div>
            <p v-if="monthlyReportRequest.error.value" class="aw-inline-alert aw-inline-alert--error" role="alert">月度指标加载失败，请刷新后重试。</p>
            <AsyncBoundary
              :loading="loading"
              :error="error"
              :loading-label="`正在加载 ${month} 结算预览`"
              @retry="() => loadSettlement()"
            >
              <WorkbenchDataGrid
                v-if="payrollRows.length"
                :columns="showPayrollBreakdown ? payrollGridColumns : payrollGridColumns.filter(column => ['payee_name_label', 'personnel_no', 'row_label', 'item_count', 'gross_amount', 'error_rate', 'worker_type_average_error_rate', 'deduction_amount', 'quality_actual_deduction_amount', 'net_amount', 'actual_net_amount'].includes(column.key))"
                :rows="payrollGridRows"
                row-key="grid_id"
                storage-key="settlement-preview-payroll-v2"
                :pinned-columns="pinnedPayrollColumns"
                group-by="payee_user_id"
                :height="260"
                :row-height="34"
              >
                <template #cell="{ row, column, value }">
                  <RouterLink
                    v-if="column.key === 'quality_actual_deduction_amount' && Number(row.error_count) > 0"
                    :to="{ path: '/quality-errors', query: { month: String(row.business_month), payee_id: String(row.payee_user_id), row_type: String(row.row_type) } }"
                    class="aw-text-link"
                    :aria-label="`维护 ${row.payee_name_label} ${row.row_label}质检实际扣款`"
                  >{{ gridValue(column.key, value) }}</RouterLink>
                  <span v-else-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                  <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                  <span v-else>{{ gridValue(column.key, value) }}</span>
                </template>
              </WorkbenchDataGrid>
              <div v-else class="aw-empty-state">
                <h3>还没有可结算明细</h3>
                <p>生成预览后会在这里显示工资条明细。</p>
              </div>
            </AsyncBoundary>
          </div>

          <LedgerReadout payroll :eyebrow="`结算台账 · ${month}`" title="本月工资预览" :segments="ledgerSegments">
            <template #actions>
              <button class="aw-console-button" type="button" @click="() => loadSettlement()">刷新预览</button>
            </template>
            <template #detail>
              <div class="aw-sheet-detail">
                <WorkbenchDataGrid
                  v-if="payrollRows.length"
                  :columns="payrollGridColumns"
                  :rows="payrollGridRows"
                  row-key="grid_id"
                  storage-key="settlement-ledger-payroll"
                  :pinned-columns="pinnedPayrollColumns"
                  group-by="payee_user_id"
                  :height="440"
                  :row-height="34"
                >
                  <template #cell="{ column, value }">
                    <span v-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                    <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                    <span v-else>{{ gridValue(column.key, value) }}</span>
                  </template>
                </WorkbenchDataGrid>
                <div v-else class="aw-empty-state">
                  <h3>还没有可结算明细</h3>
                  <p>导入质检扣款表并生成预览后，这里会按人员分组显示每条工资行的计件、质检扣款与净额。</p>
                </div>
              </div>
            </template>
          </LedgerReadout>

          <div class="aw-panel">
            <div class="aw-panel__head">
              <div>
                <h3 id="aw-quality-import-history">质检导入记录</h3>
                <p class="aw-copy">每份 Excel 单独列示扣款；工资预览中的“质检扣款”是下列有效导入的合计。</p>
              </div>
              <span class="aw-chip aw-chip--neutral">{{ formatInt(errorImports.length) }} 份</span>
            </div>
            <WorkbenchDataGrid
              v-if="errorImports.length"
              :columns="errorImportGridColumns"
              :rows="errorImportGridRows"
              row-key="id"
              storage-key="settlement-error-imports"
              :height="260"
              :row-height="34"
            >
              <template #cell="{ row, column, value }">
                <div v-if="column.key === 'action'" class="aw-inline-actions">
                  <button class="aw-grid-button" type="button" :disabled="errorImportDetailLoading" @click="openErrorImportDetail(gridRowAsErrorImport(row))">明细</button>
                  <button class="aw-grid-button" type="button" @click="startDeleteErrorImport(gridRowAsErrorImport(row))">删除</button>
                </div>
                <span v-else-if="column.key === 'status_label'" class="aw-chip aw-chip--success">{{ value }}</span>
                <span v-else-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <div v-else class="aw-empty-state">
              <h3>本月还没有质检导入</h3>
              <p>导入质检 Excel 后，每次导入会在这里独立显示，不再只能看到累计总额。</p>
            </div>
          </div>

          <div v-if="selectedErrorImport" class="aw-panel" role="dialog" id="aw-quality-detail" tabindex="-1" aria-label="质检导入明细">
            <div class="aw-panel__head">
              <div>
                <p class="aw-eyebrow">质检 Excel 明细</p>
                <h3>{{ selectedErrorImport.original_filename }}</h3>
                <p class="aw-copy">
                  {{ formatDateTime(selectedErrorImport.created_at) }} · {{ formatInt(selectedErrorImport.error_count) }} 个出错 · 扣款 {{ formatMoney(selectedErrorImport.deduction_amount) }}
                </p>
              </div>
              <button class="aw-secondary-button" type="button" @click="selectedErrorImport = null">关闭</button>
            </div>
            <WorkbenchDataGrid
              v-if="errorImportRecordGridRows.length"
              :columns="errorImportRecordGridColumns"
              :rows="errorImportRecordGridRows"
              row-key="id"
              storage-key="settlement-error-import-records"
              :height="320"
              :row-height="34"
            >
              <template #cell="{ column, value }">
                <span v-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <p v-else class="aw-copy">这份质检表没有可显示的明细行。</p>
          </div>

          <div v-if="pendingDeleteErrorImport" class="aw-panel" role="dialog" id="aw-quality-delete" tabindex="-1" aria-label="删除质检导入">
            <div class="aw-panel__head">
              <div>
                <h3>删除质检导入</h3>
                <p class="aw-copy">{{ pendingDeleteErrorImport.original_filename }} · 扣款 {{ formatMoney(pendingDeleteErrorImport.deduction_amount) }}</p>
              </div>
              <span class="aw-chip aw-chip--warning">会重新计算工资预览</span>
            </div>
            <p class="aw-inline-alert aw-inline-alert--warning">删除会移除本表的质检应扣。受本表影响的人员及工资条会清除手填实扣。还有质检记录时可以重新维护实扣。已有待确认或已确认批次时，须先取消或撤销批次。</p>
            <label class="aw-field">
              <span>删除原因</span>
              <input v-model="errorImportDeleteReason" required placeholder="填写为何撤销这次质检导入" />
            </label>
            <div class="aw-inline-actions">
              <button class="aw-primary-button" type="button" :disabled="errorImportDeleting" @click="deleteErrorImport">
                {{ errorImportDeleting ? '删除中…' : '确认删除' }}
              </button>
              <button class="aw-secondary-button" type="button" :disabled="errorImportDeleting" @click="pendingDeleteErrorImport = null">取消</button>
            </div>
          </div>
        </section>

        <section v-if="activeSettlementSection === 'batches'" class="aw-settlement-section">
          <div class="aw-settlement-section__head">
            <div>
              <h3>批次确认</h3>
              <p>生成批次会锁定本月可结算明细；未确认前可以取消后重新生成。</p>
            </div>
            <button class="aw-primary-button" type="button" :disabled="generatingBatch || loading || hasGeneratedBatch" @click="generateBatch">
              {{ generatingBatch ? '生成中…' : hasGeneratedBatch ? '已有待确认批次' : '生成批次' }}
            </button>
          </div>

          <p v-if="error" class="aw-inline-alert aw-inline-alert--error" role="alert">{{ error }}</p>
          <PayoutIssues
            v-if="payoutWarning"
            v-bind="payoutWarning"
            :can-edit="session.hasAnyCapability(['asset.workbench.profile.manage'])"
          />
          <p v-else class="aw-inline-alert aw-inline-alert--info">
            确认批次前，请确保批次内所有人员都已补全姓名、身份证和支付宝信息。待确认批次可取消后释放作品；已确认批次仅超级管理员可在确认尚未实际发放、且没有工资调整记录时撤销确认。
          </p>

          <div class="aw-data-surface">
            <div class="aw-grid-toolbar">
              <span>结算批次</span>
              <span>{{ formatInt(batches.length) }} 个批次</span>
            </div>
            <WorkbenchDataGrid
              v-if="batches.length"
              :columns="batchGridColumns"
              :rows="batchGridRows"
              row-key="id"
              storage-key="settlement-batches"
              group-by="status_label"
              :height="260"
              :row-height="36"
            >
              <template #cell="{ row, column, value }">
                <div v-if="column.key === 'actions'" class="aw-inline-actions aw-inline-actions--compact">
                  <button class="aw-grid-button" type="button" @click="openBatch(gridRowAsBatch(row))">明细</button>
                  <button
                    v-if="gridRowAsBatch(row).status === 'generated'"
                    class="aw-grid-button aw-grid-button--strong"
                    type="button"
                    :disabled="confirmingBatchId !== null"
                    @click="confirmBatch(gridRowAsBatch(row))"
                  >
                    {{ confirmingBatchId === gridRowAsBatch(row).id ? '确认中…' : '确认' }}
                  </button>
                  <button v-if="gridRowAsBatch(row).status === 'generated'" class="aw-grid-button" type="button" @click="startCancelBatch(gridRowAsBatch(row))">
                    取消
                  </button>
                  <button
                    v-if="canReverseConfirmedBatch && gridRowAsBatch(row).status === 'confirmed'"
                    class="aw-secondary-button--danger"
                    type="button"
                    @click="startReverseBatchConfirmation(gridRowAsBatch(row))"
                  >
                    撤销确认
                  </button>
                </div>
                <span
                  v-else-if="column.key === 'status_label'"
                  :class="chipClass(batchStatusMeta(gridRowAsBatch(row).status).tone)"
                >
                  {{ value }}
                </span>
                <span v-else-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <div v-if="pendingCancelBatch" class="aw-panel">
              <div class="aw-panel__head">
                <div>
                  <h3>取消结算批次</h3>
                  <p class="aw-copy">{{ pendingCancelBatch.batch_no }}</p>
                </div>
                <span :class="chipClass(batchStatusMeta(pendingCancelBatch.status).tone)">
                  {{ batchStatusMeta(pendingCancelBatch.status).label }}
                </span>
              </div>
              <label class="aw-field">
                <span>取消原因</span>
                <input v-model="cancelReason" required />
              </label>
              <div class="aw-inline-actions">
                <button class="aw-primary-button" type="button" @click="cancelBatch">确认取消</button>
                <button class="aw-secondary-button" type="button" @click="pendingCancelBatch = null">返回</button>
              </div>
            </div>
            <div v-if="pendingReverseBatch" class="aw-panel aw-settlement-reversal" role="dialog" id="aw-batch-reversal" tabindex="-1" aria-label="撤销已确认批次">
              <div class="aw-panel__head">
                <div>
                  <h3>撤销已确认批次</h3>
                </div>
                <span class="aw-chip aw-chip--danger">高风险操作</span>
              </div>
              <dl class="aw-batch-reversal__facts">
                <div>
                  <dt>批次编号</dt>
                  <dd>{{ pendingReverseBatch.batch_no }}</dd>
                </div>
                <div>
                  <dt>结算月份</dt>
                  <dd>{{ pendingReverseBatch.business_month }}</dd>
                </div>
              </dl>
              <p class="aw-inline-alert aw-inline-alert--error">
                撤销后作品和补录将恢复为未结算/待结算状态，但原结算明细、付款快照和审计事件会保留。若工资已经实际发放，请勿撤销，必须使用工资调整。
              </p>
              <label class="aw-field">
                <span>撤销原因</span>
                <input v-model="reverseReason" aria-label="撤销确认原因" :disabled="reversingBatchId !== null" required />
              </label>
              <label class="aw-check-row">
                <input v-model="reverseConfirmedUnpaid" type="checkbox" :disabled="reversingBatchId !== null" />
                <span>我确认该批次尚未实际发放，且理解原结算快照会永久保留</span>
              </label>
              <div class="aw-inline-actions">
                <button class="aw-secondary-button" type="button" :disabled="reversingBatchId === pendingReverseBatch.id" @click="closeReverseBatchConfirmation">取消</button>
                <button
                  class="aw-secondary-button aw-secondary-button--danger"
                  type="button"
                  :disabled="reversingBatchId !== null || !reverseReason.trim() || !reverseConfirmedUnpaid"
                  @click="reverseBatchConfirmation"
                >
                  {{ reversingBatchId === pendingReverseBatch.id ? '撤销中…' : '确认撤销' }}
                </button>
              </div>
            </div>
            <div v-if="!batches.length" class="aw-empty-state">
              <h3>还没有结算批次</h3>
              <p>先在“预览工资”确认金额，再生成批次。</p>
            </div>
          </div>

          <div v-if="selectedBatch" class="aw-detail-panel">
            <div class="aw-detail-panel__head">
              <div>
                <p class="aw-eyebrow">批次明细</p>
                <h3>{{ selectedBatch.batch.batch_no }}</h3>
              </div>
              <div class="aw-inline-actions">
                <span :class="chipClass(batchStatusMeta(selectedBatch.batch.status).tone)">{{ batchStatusMeta(selectedBatch.batch.status).label }}</span>
                <span>应发净额 {{ formatMoney(selectedBatch.batch.net_amount) }}</span>
                <strong class="aw-cell-money">实发净额 {{ formatMoney(selectedBatch.actual_net_amount ?? selectedBatch.batch.net_amount) }}</strong>
                <button
                  v-if="selectedBatch.batch.status === 'generated'"
                  class="aw-primary-button"
                  type="button"
                  :disabled="confirmingBatchId === selectedBatch.batch.id"
                  @click="confirmBatch(selectedBatch.batch)"
                >
                  {{ confirmingBatchId === selectedBatch.batch.id ? '确认中…' : '确认批次' }}
                </button>
                <button v-if="selectedBatch.batch.status === 'generated'" class="aw-secondary-button" type="button" @click="startCancelBatch(selectedBatch.batch)">取消批次</button>
                <button
                  v-if="canReverseConfirmedBatch && selectedBatch.batch.status === 'confirmed'"
                  class="aw-secondary-button aw-secondary-button--danger"
                  type="button"
                  @click="startReverseBatchConfirmation(selectedBatch.batch)"
                >
                  撤销确认
                </button>
                <button v-if="selectedBatch.batch.status === 'confirmed'" class="aw-secondary-button" type="button" @click="activeSettlementSection = 'adjustments'">去记录工资调整</button>
              </div>
            </div>
            <WorkbenchDataGrid
              :columns="batchItemGridColumns"
              :rows="batchItemGridRows"
              row-key="id"
              storage-key="settlement-batch-items"
              group-by="item_type_label"
              :height="260"
              :row-height="34"
            >
              <template #cell="{ row, column, value }">
                <span v-if="column.key === 'item_type_label'" :class="chipClass(itemTypeMeta(gridRowAsBatchItem(row).item_type).tone)">{{ value }}</span>
                <span v-else-if="column.key === 'direction_label'" :class="chipClass(directionMeta(gridRowAsBatchItem(row).direction).tone)">{{ value }}</span>
                <span v-else-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <WorkbenchDataGrid
              v-if="selectedBatch.payroll_rows.length"
              :columns="payrollGridColumns"
              :rows="batchPayrollGridRows"
              row-key="grid_id"
              storage-key="settlement-batch-payroll"
              :pinned-columns="pinnedPayrollColumns"
              group-by="payee_user_id"
              :height="260"
              :row-height="34"
            >
              <template #cell="{ column, value }">
                <span v-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
          </div>
        </section>

        <section v-if="activeSettlementSection === 'supplements'" class="aw-settlement-section">
          <div class="aw-settlement-section__head">
            <div>
              <h3>补录管理</h3>
              <p>管理员可开放当前或历史未结算月份；已有生成或确认批次的月份锁定，取消批次后可重新开放。补录金额在所选月工资条中单独成行。</p>
            </div>
            <div class="aw-inline-actions">
              <button class="aw-secondary-button" type="button" @click="downloadSupplementTemplate">补录模板</button>
              <button class="aw-secondary-button" type="button" @click="openSupplementImport">导入补录</button>
            </div>
          </div>

          <div class="aw-two-column">
            <div class="aw-panel">
              <div class="aw-panel__head">
                <div>
                  <h3>补录开放</h3>
                  <p class="aw-copy">按人员和结算月开放；关闭权限或生成结算批次后，该人员不能再提交该月补录。</p>
                </div>
                <span :class="chipClass(enabledMeta(permissionForm.enabled).tone)">{{ enabledMeta(permissionForm.enabled).label }}</span>
              </div>
              <div v-show="!permissionReview" class="aw-form-grid">
                <PersonnelPicker
                  v-model="permissionForm.payee_user_id"
                  label="开放人员"
                  hint="选中后自动读取人员编码和可开放月份"
                  @selected="selectPermissionPayee"
                />
                <label>
                  开放结算月
                  <select v-model="supplementMonth" aria-label="开放补录结算月" :disabled="eligibleSupplementMonths.length === 0">
                    <option v-if="eligibleSupplementMonths.length === 0" :value="supplementMonth">暂无可开放月份</option>
                    <option v-for="item in eligibleSupplementMonths" :key="item" :value="item">{{ item }}</option>
                  </select>
                </label>
                <label>
                  开关
                  <select v-model="permissionForm.enabled">
                    <option :value="true">开放</option>
                    <option :value="false">关闭</option>
                  </select>
                </label>
                <label>
                  原因
                  <input v-model="permissionForm.reason" />
                </label>
              </div>
              <div v-show="!permissionReview" class="aw-inline-actions">
                <button class="aw-secondary-button" type="button" :disabled="eligibleMonthsLoading" @click="loadSupplementEligibleMonths">
                  读取可开放月份
                </button>
                <button class="aw-primary-button" type="button" :disabled="!permissionForm.payee_user_id || eligibleMonthsLoading || (permissionForm.enabled && eligibleSupplementMonths.length === 0)" @click="reviewSupplementPermission">核对开放设置</button>
              </div>
              <section v-if="permissionReview" class="aw-panel" role="dialog" id="aw-supplement-permission-review" tabindex="-1" aria-label="核对补录权限">
                <div class="aw-panel__head">
                  <h3>核对补录权限</h3>
                </div>
                <p><strong>{{ permissionReview.payeeName || '所选人员' }} · 编号 {{ permissionReview.payee_user_id }}</strong></p>
                <p>{{ permissionReview.business_month }} · {{ permissionReview.enabled ? '开放补录' : '关闭补录' }}</p>
                <p v-if="permissionReview.reason" class="aw-copy">{{ permissionReview.reason }}</p>
                <p v-if="error" role="alert" class="aw-inline-alert aw-inline-alert--error">{{ error }}</p>
                <div class="aw-inline-actions">
                  <button class="aw-secondary-button" type="button" :disabled="permissionSaving" @click="permissionReview = null">返回核对</button>
                  <button class="aw-primary-button" type="button" :disabled="permissionSaving" @click="upsertSupplementPermission">
                    {{ permissionSaving ? '保存中…' : permissionReview.enabled ? '确认开放补录' : '确认关闭补录' }}
                  </button>
                </div>
              </section>
            </div>

            <div class="aw-panel">
              <div class="aw-panel__head">
                <div>
                  <h3>补录录入</h3>
                  <p class="aw-copy">已批准补录会在工资条中单独形成补录计件工资行。</p>
                </div>
                <span class="aw-chip aw-chip--info">无补录显示 0</span>
              </div>
              <div class="aw-form-grid">
                <PersonnelPicker
                  v-model="supplementForm.payee_user_id"
                  label="补录人员"
                  hint="选中后自动读取人员编码和补录权限"
                  @selected="selectEntryPayee"
                />
                <label>
                  计入结算月
                  <select v-model="supplementMonth" :disabled="!entryEligibleReady">
                    <option v-if="!entryEligibleReady" :value="supplementMonth">{{ supplementMonth }}</option>
                    <option v-for="item in entryEligibleSupplementMonths" :key="item" :value="item">{{ item }}</option>
                  </select>
                </label>
                <label>
                  补录日期
                  <input v-model="supplementForm.supplement_date" type="date" />
                </label>
                <label>
                  文件/作品名称
                  <input v-model="supplementForm.order_no" placeholder="填写文件名或作品名" />
                </label>
                <label>
                  关联补录文件（可选）
                  <input ref="supplementUploadInput" type="file" accept="image/*" :disabled="!canAttachSupplementFile" @change="selectAdminSupplementFile" />
                </label>
                <label>
                  文件上传目录 / 计价分类
                  <select v-model.number="supplementUploadDirectoryId" :disabled="!supplementUploadFile">
                    <option :value="0" disabled>请选择上传目录</option>
                    <option v-for="directory in uploadDirectories" :key="directory.id" :value="directory.id">
                      {{ directory.name }} · {{ directory.difficulty_class }}类
                    </option>
                  </select>
                </label>
                <label>
                  难度
                  <select v-model="supplementForm.difficulty_class" :disabled="Boolean(supplementUploadFile)">
                    <option v-for="difficulty in difficultyOptions" :key="difficulty" :value="difficulty">{{ difficulty }}</option>
                  </select>
                </label>
                <label>
                  页数
                  <input v-model.number="supplementForm.page_count" min="1" type="number" />
                </label>
                <label>
                  补录金额
                  <input v-model.number="supplementForm.gross_amount" min="0" type="number" :disabled="Boolean(supplementUploadFile)" />
                </label>
                <label class="aw-inline-check">
                  <input v-model="supplementForm.finalized" type="checkbox" />
                  定稿
                </label>
              </div>
              <div class="aw-inline-actions">
                <button class="aw-secondary-button" type="button" :disabled="entryEligibleMonthsLoading" @click="loadEntrySupplementEligibleMonths">
                  检查补录权限
                </button>
                <button class="aw-primary-button" type="button" :disabled="supplementUploading" @click="createSupplement">
                  {{ supplementUploading ? `上传中 ${formatInt(supplementUploadProgress)}%` : (supplementUploadFile ? '上传文件并创建补录' : '创建手工补录') }}
                </button>
              </div>
              <p v-if="manualSupplementDuplicateWarning" class="aw-inline-alert aw-inline-alert--warning">
                {{ manualSupplementDuplicateWarning }}
              </p>
              <p class="aw-copy">
                {{ canAttachSupplementFile ? '选择文件时按上传目录自动计价，也可创建手工补录。' : '当前账号可创建手工补录或导入 Excel。关联作品文件需上传权限。' }}
                补录工资计入所选结算月，并在该月工资条中单独显示。
              </p>
              <div class="aw-inline-alert" @dragover.prevent @drop.prevent="handleSupplementDrop">
                <span>补录 Excel 批量导入</span>
                <button class="aw-secondary-button" type="button" @click="openSupplementImport">选择导入年月</button>
              </div>
            </div>
          </div>

          <div class="aw-data-surface">
            <div class="aw-grid-toolbar">
              <span>补录开放记录</span>
              <span>{{ formatInt(supplementPermissions.length) }} 条</span>
            </div>
            <WorkbenchDataGrid
              v-if="supplementPermissions.length"
              :columns="permissionGridColumns"
              :rows="permissionGridRows"
              row-key="id"
              storage-key="settlement-supplement-permissions"
              group-by="status_label"
              :height="220"
              :row-height="34"
            >
              <template #cell="{ row, column, value }">
                <span
                  v-if="column.key === 'status_label'"
                  :class="chipClass(gridRowAsPermission(row).enabled ? 'success' : 'neutral')"
                >
                  {{ value }}
                </span>
                <span v-else-if="column.align === 'right'" class="aw-cell-num">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <p v-else class="aw-copy">当前月份还没有补录开放记录</p>
          </div>

          <div class="aw-data-surface">
            <div class="aw-grid-toolbar">
              <span>补录查询</span>
              <span>第 {{ formatInt(supplementPage) }} 页 · {{ formatInt(filteredSupplementRows.length) }} / {{ formatInt(supplementTotal) }} 条</span>
            </div>
            <div class="aw-form-grid aw-form-grid--compact">
              <label>
                文件/作品名称（精确）
                <input v-model.trim="supplementSearch" placeholder="完整文件名或作品名" @keydown.enter.prevent="querySupplements" />
              </label>
              <PersonnelPicker
                v-model="supplementPayeeFilter"
                label="按人员查询"
                hint="姓名或人员编号"
                clearable
                @selected="selectSupplementQueryPayee"
                @cleared="querySupplements"
              />
              <label>
                状态
                <select v-model="supplementStatusFilter">
                  <option value="">全部状态</option>
                  <option value="draft">草稿</option>
                  <option value="approved">已批准</option>
                  <option value="in_batch">批次中</option>
                  <option value="settled">已结算</option>
                  <option value="voided">已作废</option>
                </select>
              </label>
              <label>
                补录日期
                <input v-model="supplementDateFilter" type="date" />
              </label>
              <label>
                排序字段
                <select v-model="supplementSortBy">
                  <option value="supplement_date">补录日期</option>
                  <option value="payee_user_id">人员编号</option>
                  <option value="order_no">作品名称</option>
                  <option value="gross_amount">补录金额</option>
                  <option value="created_at">创建时间</option>
                  <option value="updated_at">更新时间</option>
                </select>
              </label>
              <label>
                排序方向
                <select v-model="supplementSortDir">
                  <option value="desc">从新到旧 / 从大到小</option>
                  <option value="asc">从旧到新 / 从小到大</option>
                </select>
              </label>
              <label>
                每页
                <select v-model.number="supplementPageSize" @change="querySupplements">
                  <option :value="20">20 条</option>
                  <option :value="50">50 条</option>
                  <option :value="100">100 条</option>
                </select>
              </label>
            </div>
            <div class="aw-inline-actions">
              <button class="aw-primary-button" type="button" @click="querySupplements">查询补录</button>
              <button class="aw-secondary-button" type="button" @click="resetSupplementQuery">重置条件</button>
            </div>
            <WorkbenchDataGrid
              v-if="filteredSupplementRows.length"
              :columns="supplementGridColumns"
              :rows="supplementGridRows"
              row-key="id"
              storage-key="settlement-supplements"
              group-by="status_label"
              :height="220"
              :row-height="34"
            >
              <template #cell="{ row, column, value }">
                <div v-if="column.key === 'action'" class="aw-inline-actions">
                  <button
                    type="button"
                    :disabled="['in_batch', 'settled', 'voided'].includes(gridRowAsSupplement(row).status)"
                    @click="startDeleteSupplement(gridRowAsSupplement(row))"
                  >
                    删除
                  </button>
                </div>
                <span
                  v-else-if="column.key === 'status_label'"
                  :class="chipClass(supplementStatusMeta(gridRowAsSupplement(row).status).tone)"
                >
                  {{ value }}
                </span>
                <span
                  v-else-if="column.key === 'duplicate_label'"
                  :class="chipClass(duplicateMeta(gridRowAsSupplement(row).duplicate_hint_json?.has_duplicates).tone)"
                >
                  {{ value }}
                </span>
                <span v-else-if="isMoneyColumn(column.key)" class="aw-cell-money">{{ gridValue(column.key, value) }}</span>
                <span v-else>{{ gridValue(column.key, value) }}</span>
              </template>
            </WorkbenchDataGrid>
            <div v-if="supplementTotal > 0" class="aw-drive-pager">
              <button class="aw-secondary-button" type="button" :disabled="!supplementCanPrev || loading" @click="changeSupplementPage(-1)">
                上一页
              </button>
              <span>第 {{ formatInt(supplementPage) }} 页</span>
              <button class="aw-secondary-button" type="button" :disabled="!supplementCanNext || loading" @click="changeSupplementPage(1)">
                下一页
              </button>
            </div>
            <div v-if="pendingDeleteSupplement" class="aw-panel">
              <div class="aw-panel__head">
                <div>
                  <h3>删除补录</h3>
                  <p class="aw-copy">{{ pendingDeleteSupplement.order_no }} · {{ pendingDeleteSupplement.business_month }}</p>
                </div>
                <span :class="chipClass(supplementStatusMeta(pendingDeleteSupplement.status).tone)">
                  {{ supplementStatusMeta(pendingDeleteSupplement.status).label }}
                </span>
              </div>
              <label class="aw-field">
                <span>删除原因</span>
                <input v-model="supplementDeleteReason" required />
              </label>
              <div class="aw-inline-actions">
                <button class="aw-primary-button" type="button" @click="deleteSupplement">确认删除</button>
                <button class="aw-secondary-button" type="button" @click="pendingDeleteSupplement = null">取消</button>
              </div>
            </div>
            <p v-else-if="supplements.length" class="aw-copy">没有匹配当前查询条件的补录记录</p>
            <p v-else class="aw-copy">当前月份没有补录记录</p>
          </div>
        </section>

        <section v-if="activeSettlementSection === 'adjustments'" class="aw-settlement-section">
          <div class="aw-settlement-section__head">
            <div>
              <h3>工资调整</h3>
              <p>已确认批次不直接修改原始工资明细。需要补发或扣回时，在这里记录金额和原因。</p>
            </div>
            <label v-if="confirmedBatches.length" class="aw-field">
              <span>已确认批次</span>
              <select :value="selectedBatch?.batch.id ?? ''" @change="selectAdjustmentBatch">
                <option value="" disabled>选择批次</option>
                <option v-for="batch in confirmedBatches" :key="batch.id" :value="batch.id">{{ batch.batch_no }}</option>
              </select>
            </label>
          </div>

          <div v-if="selectedBatchConfirmed && selectedBatch" class="aw-panel">
            <div class="aw-panel__head">
              <div>
                <p class="aw-eyebrow">当前批次</p>
                <h3>{{ selectedBatch.batch.batch_no }}</h3>
              </div>
              <span :class="chipClass(batchStatusMeta(selectedBatch.batch.status).tone)">{{ batchStatusMeta(selectedBatch.batch.status).label }}</span>
            </div>
            <template v-if="selectedBatch.batch.status === 'confirmed'">
              <div class="aw-form-grid">
                <label>
                  人员编号
                  <input v-model.number="adjustmentForm.payee_user_id" type="number" min="1" />
                </label>
                <label>
                  处理方式
                  <select v-model="adjustmentMode">
                    <option value="credit">补发给员工</option>
                    <option value="debit">从工资中扣回</option>
                  </select>
                </label>
                <label>
                  金额
                  <input v-model.number="adjustmentForm.amount" type="number" min="0" />
                </label>
                <label class="aw-form-grid__full">
                  原因
                  <input v-model="adjustmentForm.reason" />
                </label>
              </div>
              <button class="aw-primary-button" type="button" @click="createAdjustment">保存调整记录</button>
            </template>
            <p v-else class="aw-copy">批次确认后才能记录工资调整。</p>
          </div>
          <div v-else class="aw-empty-state">
            <h3>{{ confirmedBatches.length ? '请选择已确认批次' : '本月暂无可调整的已确认批次' }}</h3>
            <p>{{ confirmedBatches.length ? '从上方选择批次后，可填写补发或扣回。' : '请核对结算月份，或到批次确认查看当前处理进度。' }}</p>
          </div>
        </section>
      </main>
    </div>
  </section>
</template>
