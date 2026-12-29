import type {
  SettlementBatchDetail,
  SettlementItemRow,
  SettlementPayrollRow,
  SettlementPreview,
  SettlementPreviewRow,
  SettlementReport,
  SettlementReportDifficultyMetric,
  SettlementReportRow,
  SettlementSupplementRow,
} from '@aw/shared/api/assetWorkbenchApi'
import { pieceworkGross, payrollMetricRows, payrollMetrics, reportDifficultyKey as difficultyKey, reportDifficultyLabel as difficultyLabel } from '@aw/features/settlement/reportMetrics'
import { supplementStatusMeta } from '@aw/shared/format/status'

interface SettlementWorkbookInput {
  businessMonth: string
  preview?: SettlementPreview | null
  batchDetail?: SettlementBatchDetail | null
  monthlyReport?: SettlementReport | null
}

interface SettlementReportWorkbookInput {
  businessMonth: string
  report?: SettlementReport
  reports?: Array<{ businessMonth: string; report: SettlementReport }>
}

export interface SettlementPayrollExportRow {
  [field: string]: string | number | undefined
  payeeName: string
  workerTypeLabel: string
  payeeUserId: number
  businessMonth: string
  rowTypeLabel: string
  itemCount: number
  grossAmount: number
  errorCount: number
  deductionAmount: number
  qualityActualDeductionAmount?: number
  welfareAmount: number
  supplementAmount: number
  adjustmentAmount: number
  netAmount: number
  actualNetAmount: number
}

export const errorImportTemplateHeaders = [
  '日期',
  '出错人',
  '出错分类',
  '出错张数',
  '问题描述',
  '抽查/售后',
  '处理方法',
  '登记人',
  '备注',
  '工资条类型',
  '文件名',
  '线上订单号',
] as const

export function payrollRowLabel(rowType: string): string {
  return rowType === 'supplement_piecework' ? '补录计件工资' : '日常计件工资'
}

export function buildSettlementPayrollExportRows(rows: SettlementPayrollRow[], report?: SettlementReport | null): SettlementPayrollExportRow[] {
  const byRow = payrollMetricRows(report)
  return exportPersonMonthMetrics(rows, (row) => ({
    ...payrollMetrics(row, report, byRow),
    payeeName: row.payee_name || `用户 ${row.payee_user_id}`,
    workerTypeLabel: workerTypeLabel(row.worker_type),
    payeeUserId: row.payee_user_id,
    businessMonth: row.business_month,
    rowTypeLabel: payrollRowLabel(row.row_type),
    itemCount: row.item_count,
    grossAmount: pieceworkGross(row, row.row_type),
    errorCount: row.error_count,
    deductionAmount: row.deduction_amount,
    qualityActualDeductionAmount: row.quality_actual_deduction_amount,
    welfareAmount: row.welfare_amount,
    supplementAmount: row.supplement_amount,
    adjustmentAmount: row.adjustment_amount,
    netAmount: row.net_amount,
    actualNetAmount: row.actual_net_amount ?? row.net_amount,
  }))
}

function exportPersonMonthMetrics<
  Row extends { payee_user_id: number; business_month: string },
  Output extends { monthly_coefficient?: number; monthly_contribution_rate?: number },
>(rows: Row[], buildRow: (row: Row) => Output): Output[] {
  const seen = new Set<string>()
  return rows.map((row) => {
    const output = buildRow(row)
    const key = `${row.business_month}:${row.payee_user_id}`
    if (seen.has(key)) {
      delete output.monthly_coefficient
      delete output.monthly_contribution_rate
    }
    if (output.monthly_coefficient !== undefined || output.monthly_contribution_rate !== undefined) seen.add(key)
    return output
  })
}

export async function exportSettlementWorkbook(input: SettlementWorkbookInput): Promise<void> {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  workbook.created = new Date()

  const payrollRows = buildSettlementPayrollExportRows(
    input.batchDetail?.payroll_rows?.length ? input.batchDetail.payroll_rows : input.preview?.payroll_rows ?? [],
    input.monthlyReport,
  )
  appendPayrollSheet(workbook, payrollRows, input.monthlyReport?.difficulty_classes ?? [])
  if (input.monthlyReport) appendMonthlyContributionSheet(workbook, input.monthlyReport)
  if (input.preview?.rows?.length) {
    appendSummarySheet(workbook, input.preview, input.monthlyReport)
  }
  if (input.batchDetail?.items?.length) {
    appendItemSheet(workbook, input.batchDetail.items)
  }

  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    `asset-workbench-settlement-${sanitizeFilename(input.businessMonth)}.xlsx`,
  )
}

export async function exportErrorImportTemplateWorkbook(): Promise<void> {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  workbook.created = new Date()

  const sheet = workbook.addWorksheet('出错记录导入表')
  sheet.columns = [
    { key: 'occurred_date', width: 14 },
    { key: 'payee_name', width: 18 },
    { key: 'difficulty_class', width: 16 },
    { key: 'error_count', width: 14 },
    { key: 'issue_description', width: 28 },
    { key: 'source_type', width: 14 },
    { key: 'handling_method', width: 18 },
    { key: 'reporter_name', width: 14 },
    { key: 'remark', width: 18 },
    { key: 'payroll_row_type', width: 20 },
    { key: 'file_name', width: 28 },
    { key: 'order_no', width: 24 },
  ]
  const requiredHeaders = errorImportTemplateHeaders.slice(0, 4)
  sheet.addRow([{
    richText: [
      { text: `★ 必填（红色表头）：${requiredHeaders.join('、')}。`, font: { bold: true, color: { argb: 'FFB42318' } } },
      { text: '每行填写线上订单号或完整文件名。工资条类型可留空，系统按原作品归入日常或补录。未找到或匹配多件作品时，请修正后重试。导入时请选择结算年月，实际扣款在工作台录入。' },
    ],
  }])
  sheet.mergeCells(1, 1, 1, errorImportTemplateHeaders.length)
  sheet.addRow([...errorImportTemplateHeaders])
  sheet.addRow([new Date(2026, 6, 1), '张三', 'C类', 1, '年龄做错了', '抽查', '重修', '李四', '', '', '', ''])
  sheet.getRow(1).font = { color: { argb: 'FF6B6258' } }
  sheet.getRow(1).alignment = { vertical: 'middle', wrapText: true }
  sheet.getRow(1).height = 34
  sheet.getRow(2).font = { bold: true }
  sheet.getRow(2).alignment = { vertical: 'middle', horizontal: 'center' }
  for (let column = 1; column <= requiredHeaders.length; column++) {
    sheet.getRow(2).getCell(column).font = { bold: true, color: { argb: 'FFB42318' } }
  }
  sheet.getColumn(1).numFmt = 'yyyy-mm-dd'
  sheet.getColumn(12).numFmt = '@'
  sheet.views = [{ state: 'frozen', ySplit: 2 }]

  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    'asset-workbench-error-deduction-template.xlsx',
  )
}

export async function exportSupplementImportTemplateWorkbook(): Promise<void> {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  workbook.created = new Date()

  const sheet = workbook.addWorksheet('补录导入模板')
  sheet.columns = [
    { header: 'payee_user_id', key: 'payee_user_id', width: 16 },
    { header: 'order_no', key: 'order_no', width: 24 },
    { header: 'supplement_date', key: 'supplement_date', width: 14 },
    { header: 'difficulty_class', key: 'difficulty_class', width: 16 },
    { header: 'page_count', key: 'page_count', width: 12 },
    { header: 'gross_amount', key: 'gross_amount', width: 14 },
    { header: 'finalized', key: 'finalized', width: 12 },
  ]
  sheet.addRow({
    payee_user_id: 1001,
    order_no: '示例文件名或作品名',
    supplement_date: new Date(2026, 6, 1),
    difficulty_class: '填写已启用难度代码',
    page_count: 1,
    gross_amount: 20,
    finalized: '是',
  })
  sheet.getColumn(3).numFmt = 'yyyy-mm-dd'
  formatSheet(sheet)

  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    'asset-workbench-supplement-import-template.xlsx',
  )
}

export async function exportQCImportTemplateWorkbook(): Promise<void> {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  workbook.created = new Date()

  const sheet = workbook.addWorksheet('状态导入表')
  sheet.columns = [
    { header: '明细ID', key: 'item_id', width: 14 },
    { header: '订单号', key: 'order_no', width: 24 },
    { header: '质检状态', key: 'qc_status', width: 16 },
    { header: '原因', key: 'reason', width: 32 },
  ]
  sheet.addRow({ item_id: 10001, order_no: '示例订单号', qc_status: '需修', reason: '示例驳回原因' })
  sheet.addRow({ item_id: 10002, order_no: '示例订单号2', qc_status: '通过', reason: '' })
  formatSheet(sheet)

  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    'asset-workbench-status-update-template.xlsx',
  )
}

export async function exportSettlementSupplementWorkbook(input: {
  businessMonth: string
  fetchPage: (page: number) => Promise<{ items: SettlementSupplementRow[]; total: number }>
}): Promise<number> {
  const limit = 5000
  const rows = new Map<number, SettlementSupplementRow>()
  let expectedTotal: number | undefined
  for (let page = 1; ; page += 1) {
    const result = await input.fetchPage(page)
    if (result.total > limit) throw new Error(`一次最多导出 ${limit} 条，请缩小筛选范围。`)
    expectedTotal ??= result.total
    if (result.total !== expectedTotal) throw new Error('补录记录已变化，请刷新后重新导出。')
    for (const row of result.items) {
      if (rows.has(row.id)) throw new Error('补录记录已变化，请刷新后重新导出。')
      rows.set(row.id, row)
    }
    if (rows.size === expectedTotal) break
    if (!result.items.length || rows.size > expectedTotal) throw new Error('读取补录记录不完整，请刷新后重试。')
  }
  if (!rows.size) throw new Error('没有匹配的补录记录可导出。')

  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  const sheet = workbook.addWorksheet('补录记录')
  sheet.columns = [
    { header: '结算月', width: 12 },
    { header: '补录人员编号', width: 16 },
    { header: '文件/作品名称', width: 42 },
    { header: '关联文件', width: 42 },
    { header: '补录日期', width: 14 },
    { header: '分类', width: 16 },
    { header: '张数', width: 10 },
    { header: '状态', width: 12 },
    { header: '金额（元）', width: 12 },
  ]
  for (const row of rows.values()) {
    sheet.addRow([
      row.business_month, row.payee_user_id, row.order_no,
      (row.files ?? []).map((file) => file.display_name || file.original_filename).join('、'),
      row.supplement_date || '', row.difficulty_class, row.page_count,
      supplementStatusMeta(row.status).label, row.gross_amount,
    ])
  }
  sheet.getColumn(9).numFmt = '0.00'
  sheet.autoFilter = 'A1:I1'
  formatSheet(sheet)
  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    `补录记录-${sanitizeFilename(input.businessMonth || 'all')}.xlsx`,
  )
  return rows.size
}

export async function exportSettlementReportWorkbook(input: SettlementReportWorkbookInput): Promise<void> {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  workbook.creator = 'asset-workbench'
  workbook.created = new Date()

  const reportItems = input.reports?.length
    ? input.reports
    : input.report
      ? [{ businessMonth: input.businessMonth, report: input.report }]
      : []
  if (!reportItems.length) {
    throw new Error('没有可导出的计件统计数据')
  }
  for (const item of reportItems) {
    appendReportSheet(workbook, item.report, reportItems.length > 1 ? `${item.businessMonth}统计` : '计件统计')
    appendReportDifficultySheet(workbook, item.report, reportItems.length > 1 ? `${item.businessMonth}难度` : '难度明细')
  }

  const buffer = await workbook.xlsx.writeBuffer()
  downloadBlob(
    new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    `asset-workbench-report-${sanitizeFilename(input.businessMonth)}.xlsx`,
  )
}

function appendPayrollSheet(workbook: import('exceljs').Workbook, rows: SettlementPayrollExportRow[], difficulties: string[]) {
  const sheet = workbook.addWorksheet('工资条')
  sheet.columns = [
    { header: '姓名', key: 'payeeName', width: 16 },
    { header: '人员类型', key: 'workerTypeLabel', width: 12 },
    { header: '人员编号', key: 'personnel_no', width: 16 },
    { header: '结算月', key: 'businessMonth', width: 12 },
    { header: '工资条类型', key: 'rowTypeLabel', width: 16 },
    { header: '单数', key: 'itemCount', width: 10 },
    { header: '毛额', key: 'grossAmount', width: 12 },
    { header: '出错数', key: 'errorCount', width: 10 },
    { header: '出错率', key: 'error_rate', width: 12, style: { numFmt: '0.00%' } },
    { header: '出错及格线平均水平', key: 'worker_type_average_error_rate', width: 20, style: { numFmt: '0.00%' } },
    { header: '质检应扣款', key: 'deductionAmount', width: 12 },
    { header: '质检实际扣款', key: 'qualityActualDeductionAmount', width: 16 },
    { header: '福利', key: 'welfareAmount', width: 12 },
    { header: '补录', key: 'supplementAmount', width: 12 },
    { header: '调整', key: 'adjustmentAmount', width: 12 },
    { header: '应发净额', key: 'netAmount', width: 12 },
    { header: '实发净额', key: 'actualNetAmount', width: 12 },
    ...difficulties.map(difficulty => ({
      header: `${difficultyLabel(difficulty)}小计系数`, key: difficultyKey(difficulty, 'coefficient_subtotal'), width: 18,
    })),
    { header: '月度综合系数', key: 'monthly_coefficient', width: 16 },
    { header: '月度贡献率', key: 'monthly_contribution_rate', width: 16, style: { numFmt: '0.00%' } },
  ]
  sheet.addRows(rows)
  formatSheet(sheet)
}

function appendMonthlyContributionSheet(workbook: import('exceljs').Workbook, report: SettlementReport) {
  const sheet = workbook.addWorksheet('月度贡献')
  sheet.columns = [
    { header: '人员编号', key: 'personnel_no', width: 16 },
    { header: '姓名', key: 'creator_name', width: 18 },
    { header: '人员类型', key: 'worker_type_label', width: 12 },
    { header: '个人月度出错率', key: 'monthly_error_rate', width: 18, style: { numFmt: '0.00%' } },
    { header: '出错及格线平均水平', key: 'worker_type_average_error_rate', width: 20, style: { numFmt: '0.00%' } },
    { header: '月度综合系数', key: 'monthly_coefficient', width: 18 },
    { header: '月度贡献率', key: 'monthly_contribution_rate', width: 16, style: { numFmt: '0.00%' } },
  ]
  const byPayee = new Map(report.rows.map(row => [row.payee_user_id, row]))
  for (const row of byPayee.values()) {
    sheet.addRow({ ...row, worker_type_label: workerTypeLabel(row.worker_type) })
  }
  sheet.addRow({ creator_name: '全员合计', monthly_coefficient: report.totals.monthly_coefficient, monthly_contribution_rate: report.totals.monthly_contribution_rate })
  formatSheet(sheet)
}

function appendSummarySheet(workbook: import('exceljs').Workbook, preview: SettlementPreview, report?: SettlementReport | null) {
  const sheet = workbook.addWorksheet('人月汇总')
  sheet.columns = [
    { header: '姓名', key: 'payee_name', width: 16 },
    { header: '人员类型', key: 'worker_type_label', width: 12 },
    { header: '人员编号', key: 'personnel_no', width: 16 },
    { header: '单数', key: 'item_count', width: 10 },
    { header: '毛额', key: 'gross_amount', width: 12 },
    { header: '出错数', key: 'error_count', width: 10 },
    { header: '出错率', key: 'error_rate', width: 12, style: { numFmt: '0.00%' } },
    { header: '出错及格线平均水平', key: 'worker_type_average_error_rate', width: 20, style: { numFmt: '0.00%' } },
    { header: '质检应扣款', key: 'deduction_amount', width: 12 },
    { header: '质检实际扣款', key: 'quality_actual_deduction_amount', width: 16 },
    { header: '福利', key: 'welfare_amount', width: 12 },
    { header: '补录', key: 'supplement_amount', width: 12 },
    { header: '应发净额', key: 'net_amount', width: 12 },
    { header: '实发净额', key: 'actual_net_amount', width: 12 },
  ]
  const infoByPayee = new Map<number, { personnelNo?: string; workCount: number; actualDeduction?: number }>()
  for (const row of preview.payroll_rows ?? []) {
    const info = infoByPayee.get(row.payee_user_id) ?? { workCount: 0 }
    info.personnelNo ||= row.personnel_no
    info.workCount += row.item_count
    if (row.quality_actual_deduction_amount != null) {
      info.actualDeduction = (info.actualDeduction ?? 0) + row.quality_actual_deduction_amount
    }
    infoByPayee.set(row.payee_user_id, info)
  }

  let itemCount = 0
  let actualDeduction: number | undefined
  for (const row of preview.rows) {
    const info = infoByPayee.get(row.payee_user_id)
    const workCount = info?.workCount ?? row.item_count
    itemCount += workCount
    if (info?.actualDeduction !== undefined) actualDeduction = (actualDeduction ?? 0) + info.actualDeduction
    sheet.addRow({
      ...summaryExportRow(row),
      personnel_no: info?.personnelNo || row.payee_user_id,
      item_count: workCount,
      worker_type_average_error_rate: report?.worker_type_average_error_rates?.[row.worker_type ?? ''],
      quality_actual_deduction_amount: info?.actualDeduction,
    })
  }
  sheet.addRow({
    ...summaryExportRow(preview.totals),
    payee_name: '合计',
    worker_type_label: '全部',
    item_count: itemCount,
    quality_actual_deduction_amount: actualDeduction,
  })
  formatSheet(sheet)
}

function appendReportSheet(workbook: import('exceljs').Workbook, report: SettlementReport, name: string) {
  const sheet = workbook.addWorksheet(safeWorksheetName(name))
  const difficultyColumns = report.difficulty_classes.flatMap((difficulty) => [
    { header: `${difficultyLabel(difficulty)}单数`, key: difficultyKey(difficulty, 'item_count'), width: 12 },
    { header: `${difficultyLabel(difficulty)}小计系数`, key: difficultyKey(difficulty, 'coefficient_subtotal'), width: 18 },
    { header: `${difficultyLabel(difficulty)}金额`, key: difficultyKey(difficulty, 'gross_amount'), width: 12 },
    { header: `${difficultyLabel(difficulty)}出错`, key: difficultyKey(difficulty, 'error_count'), width: 12 },
    { header: `${difficultyLabel(difficulty)}质检扣款`, key: difficultyKey(difficulty, 'deduction_amount'), width: 12 },
    { header: `${difficultyLabel(difficulty)}占比%`, key: difficultyKey(difficulty, 'page_count_share'), width: 14, style: { numFmt: '0.00%' } },
    { header: `${difficultyLabel(difficulty)}全月占比%`, key: difficultyKey(difficulty, 'month_page_count_share'), width: 14, style: { numFmt: '0.00%' } },
  ])
  sheet.columns = [
    { header: '报表类型', key: 'row_type_label', width: 16 },
    { header: '人员编号', key: 'personnel_no', width: 16 },
    { header: '创建人', key: 'creator_name', width: 16 },
    { header: '人员类型', key: 'worker_type_label', width: 12 },
    { header: '岗级', key: 'job_grade', width: 10 },
    { header: '首次上传/补录日期', key: 'created_date', width: 18 },
    { header: '最近上传/补录日期', key: 'created_date_end', width: 18 },
    { header: '去重订单数', key: 'order_count', width: 10 },
    { header: '单数', key: 'item_count', width: 10 },
    { header: '毛额', key: 'gross_amount', width: 12 },
    { header: '出错数', key: 'error_count', width: 10 },
    { header: '出错率', key: 'error_rate', width: 12, style: { numFmt: '0.00%' } },
    { header: '出错及格线平均水平', key: 'worker_type_average_error_rate', width: 20, style: { numFmt: '0.00%' } },
    { header: '质检应扣款', key: 'deduction_amount', width: 12 },
    { header: '质检实际扣款', key: 'quality_actual_deduction_amount', width: 16 },
    { header: '福利', key: 'welfare_amount', width: 12 },
    { header: '补录', key: 'supplement_amount', width: 12 },
    { header: '调整', key: 'adjustment_amount', width: 12 },
    { header: '应发净额', key: 'net_amount', width: 12 },
    { header: '实发净额', key: 'actual_net_amount', width: 12 },
    { header: '作图量占比%', key: 'page_count_share', width: 14, style: { numFmt: '0.00%' } },
    { header: '出错数占比%', key: 'error_count_share', width: 14, style: { numFmt: '0.00%' } },
    { header: '月金额占比%', key: 'month_amount_share', width: 14, style: { numFmt: '0.00%' } },
    ...difficultyColumns,
    { header: '月度综合系数', key: 'monthly_coefficient', width: 16 },
    { header: '月度贡献率', key: 'monthly_contribution_rate', width: 16, style: { numFmt: '0.00%' } },
  ]
  sheet.addRows(exportPersonMonthMetrics(report.rows, row => buildSettlementReportExportRow(row, report.difficulty_classes)))
  sheet.addRow(buildSettlementReportExportRow({ ...report.totals, payee_user_id: 0, creator_name: '合计' }, report.difficulty_classes))
  formatSheet(sheet)
}

function appendReportDifficultySheet(workbook: import('exceljs').Workbook, report: SettlementReport, name: string) {
  const sheet = workbook.addWorksheet(safeWorksheetName(name))
  sheet.columns = [
    { header: '报表类型', key: 'row_type_label', width: 16 },
    { header: '人员编号', key: 'personnel_no', width: 16 },
    { header: '创建人', key: 'creator_name', width: 16 },
    { header: '难度', key: 'difficulty_class', width: 14 },
    { header: '去重订单数', key: 'order_count', width: 10 },
    { header: '单数', key: 'item_count', width: 10 },
    { header: '难度系数', key: 'difficulty_coefficient', width: 12 },
    { header: '小计系数', key: 'coefficient_subtotal', width: 12 },
    { header: '金额', key: 'gross_amount', width: 12 },
    { header: '出错数', key: 'error_count', width: 10 },
    { header: '出错率', key: 'error_rate', width: 12, style: { numFmt: '0.00%' } },
    { header: '质检应扣款', key: 'deduction_amount', width: 12 },
    { header: '行内作图占比%', key: 'page_count_share', width: 14, style: { numFmt: '0.00%' } },
    { header: '行内出错占比%', key: 'error_count_share', width: 14, style: { numFmt: '0.00%' } },
    { header: '全月作图占比%', key: 'month_page_count_share', width: 14, style: { numFmt: '0.00%' } },
  ]
  sheet.addRows(report.rows.flatMap((row) => row.difficulty_metrics.map((metric) => flattenDifficultyMetric(row, metric))))
  sheet.addRows(report.totals.difficulty_metrics.map((metric) => flattenDifficultyMetric({ ...report.totals, creator_name: '合计' }, metric)))
  formatSheet(sheet)
}


function appendItemSheet(workbook: import('exceljs').Workbook, rows: SettlementItemRow[]) {
  const sheet = workbook.addWorksheet('批次明细')
  sheet.columns = [
    { header: '类型', key: 'item_type', width: 18 },
    { header: '人员编号', key: 'payee_user_id', width: 12 },
    { header: '结算月', key: 'business_month', width: 12 },
    { header: '金额', key: 'amount', width: 12 },
    { header: '数量', key: 'quantity', width: 12 },
    { header: '单价', key: 'unit_price', width: 12 },
    { header: '方向', key: 'direction', width: 10 },
    { header: '来源', key: 'source_ref_type', width: 18 },
    { header: '来源编号', key: 'source_ref_id', width: 12 },
  ]
  sheet.addRows(rows)
  formatSheet(sheet)
}

function formatSheet(sheet: import('exceljs').Worksheet) {
  sheet.getRow(1).font = { bold: true }
  sheet.getRow(1).alignment = { vertical: 'middle', horizontal: 'center' }
  sheet.eachRow((row, index) => {
    row.height = index === 1 ? 22 : 20
  })
  sheet.views = [{ state: 'frozen', ySplit: 1 }]
}

function sanitizeFilename(value: string): string {
  return value.replace(/[^a-zA-Z0-9._-]/g, '-')
}

function safeWorksheetName(value: string): string {
  return value.replace(/[\\/?*[\]:]/g, '-').slice(0, 31) || '工作表'
}

function workerTypeLabel(value?: string | null): string {
  if (value === 'fulltime') return '全职'
  if (value === 'parttime') return '兼职'
  if (value === 'all') return '全部'
  return value || '未设置'
}

function summaryExportRow(row: SettlementPreviewRow) {
  const output: Record<string, string | number | undefined> = {
    ...row,
    gross_amount: pieceworkGross(row, 'total'),
    error_rate: row.page_count > 0 ? row.error_count / row.page_count : 0,
    actual_net_amount: row.actual_net_amount ?? row.net_amount,
    payee_name: row.payee_name || (row.payee_user_id ? `用户 ${row.payee_user_id}` : ''),
    worker_type_label: workerTypeLabel(row.worker_type),
  }
  delete output.page_count
  return output
}

export function buildSettlementReportExportRow(row: SettlementReportRow, difficultyClasses: string[]) {
  const metrics = new Map(row.difficulty_metrics.map((metric) => [metric.difficulty_class, metric]))
  const output: Record<string, string | number | undefined> & {
    monthly_coefficient?: number
    monthly_contribution_rate?: number
  } = {
    row_type_label: reportRowLabel(row.row_type),
    personnel_no: row.personnel_no || row.payee_user_id || '',
    worker_type_label: row.worker_type ? workerTypeLabel(row.worker_type) : '',
    creator_name: row.creator_name,
    job_grade: row.job_grade,
    created_date: row.created_date,
    created_date_end: row.created_date_end || row.created_date,
    order_count: row.order_count,
    item_count: row.item_count,
    gross_amount: pieceworkGross(row, row.row_type),
    error_count: row.error_count,
    quality_actual_deduction_amount: row.quality_actual_deduction_amount ?? 0,
    adjustment_amount: row.adjustment_amount ?? 0,
    actual_net_amount: row.actual_net_amount ?? row.net_amount,
    monthly_coefficient: row.monthly_coefficient ?? 0,
    monthly_contribution_rate: row.monthly_contribution_rate ?? 0,
    worker_type_average_error_rate: row.worker_type_average_error_rate,
    deduction_amount: row.deduction_amount,
    welfare_amount: row.welfare_amount,
    supplement_amount: row.supplement_amount,
    net_amount: row.net_amount,
    error_rate: row.error_rate ?? 0,
    page_count_share: row.page_count_share ?? 0,
    error_count_share: row.error_count_share ?? 0,
    month_amount_share: row.month_amount_share ?? 0,
  }
  for (const difficulty of difficultyClasses) {
    const metric = metrics.get(difficulty)
    output[difficultyKey(difficulty, 'coefficient_subtotal')] = metric?.coefficient_subtotal ?? 0
    output[difficultyKey(difficulty, 'item_count')] = metric?.item_count ?? 0
    output[difficultyKey(difficulty, 'gross_amount')] = metric?.gross_amount ?? 0
    output[difficultyKey(difficulty, 'error_count')] = metric?.error_count ?? 0
    output[difficultyKey(difficulty, 'deduction_amount')] = metric?.deduction_amount ?? 0
    output[difficultyKey(difficulty, 'page_count_share')] = metric?.page_count_share ?? 0
    output[difficultyKey(difficulty, 'month_page_count_share')] = metric?.month_page_count_share ?? 0
  }
  return output
}

function flattenDifficultyMetric(row: Pick<SettlementReportRow, 'payee_user_id' | 'personnel_no' | 'creator_name' | 'row_type'>, metric: SettlementReportDifficultyMetric) {
  return {
    row_type_label: reportRowLabel(row.row_type),
    personnel_no: row.personnel_no || row.payee_user_id || '',
    creator_name: row.creator_name,
    difficulty_class: difficultyLabel(metric.difficulty_class),
    order_count: metric.order_count,
    item_count: metric.item_count,
    difficulty_coefficient: metric.difficulty_coefficient,
    coefficient_subtotal: metric.coefficient_subtotal,
    gross_amount: metric.gross_amount,
    error_count: metric.error_count,
    deduction_amount: metric.deduction_amount,
    error_rate: metric.error_rate ?? 0,
    page_count_share: metric.page_count_share ?? 0,
    error_count_share: metric.error_count_share ?? 0,
    month_page_count_share: metric.month_page_count_share ?? 0,
  }
}

function reportRowLabel(rowType: string): string {
  if (rowType === 'supplement_piecework') return '补录计件'
  if (rowType === 'total') return '合计'
  return '日常计件'
}





export function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  URL.revokeObjectURL(url)
}
