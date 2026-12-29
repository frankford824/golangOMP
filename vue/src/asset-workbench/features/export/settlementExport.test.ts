import { describe, expect, it, vi } from 'vitest'
import { Workbook } from 'exceljs'

import type { SettlementReport, SettlementReportRow } from '@aw/shared/api/assetWorkbenchApi'

import {
  buildSettlementPayrollExportRows,
  buildSettlementReportExportRow,
  errorImportTemplateHeaders,
  exportSettlementWorkbook,
  exportSettlementReportWorkbook,
  payrollRowLabel,
} from './settlementExport'

describe('asset workbench settlement export', () => {
  it('maps fixed two payroll row types into export labels', () => {
    const rows = buildSettlementPayrollExportRows([
      {
        payee_user_id: 1001,
        payee_name: '张三',
        worker_type: 'parttime',
        business_month: '2026-06',
        row_type: 'normal_piecework',
        item_count: 2,
        page_count: 6,
        gross_amount: 120,
        error_count: 1,
        deduction_amount: 4,
        welfare_amount: 30,
        supplement_amount: 0,
        adjustment_amount: -6,
        net_amount: 140,
      },
      {
        payee_user_id: 1001,
        payee_name: '张三',
        worker_type: 'parttime',
        business_month: '2026-06',
        row_type: 'supplement_piecework',
        item_count: 0,
        page_count: 0,
        gross_amount: 0,
        error_count: 0,
        deduction_amount: 0,
        welfare_amount: 0,
        supplement_amount: 0,
        adjustment_amount: 0,
        net_amount: 0,
      },
    ])

    expect(rows).toEqual([
      expect.objectContaining({
        payeeName: '张三',
        workerTypeLabel: '兼职',
        rowTypeLabel: '日常计件工资',
        itemCount: 2,
        grossAmount: 120,
        deductionAmount: 4,
        welfareAmount: 30,
        adjustmentAmount: -6,
        netAmount: 140,
      }),
      expect.objectContaining({
        payeeName: '张三',
        rowTypeLabel: '补录计件工资',
        supplementAmount: 0,
        netAmount: 0,
      }),
    ])
    expect(rows[0]).not.toHaveProperty('pageCount')
  })

  it('exports each person-month total once, including people with only supplement work', () => {
    const payroll = {
      payee_user_id: 1001,
      business_month: '2026-06',
      row_type: 'normal_piecework' as const,
      item_count: 0,
      page_count: 0,
      gross_amount: 0,
      error_count: 0,
      deduction_amount: 0,
      welfare_amount: 0,
      supplement_amount: 0,
      adjustment_amount: 0,
      net_amount: 0,
    }
    const supplement = { ...payroll, row_type: 'supplement_piecework' as const }
    const reportRow = {
      payee_user_id: 1001, row_type: 'supplement_piecework',
      monthly_coefficient: 3, monthly_contribution_rate: 0.12,
    } as SettlementReportRow
    const report = { rows: [reportRow] } as SettlementReport
    expect(buildSettlementPayrollExportRows([payroll, supplement], report).map(row => row.monthly_coefficient))
      .toEqual([undefined, 3])
    report.rows.unshift({ ...reportRow, row_type: 'normal_piecework' })
    expect(buildSettlementPayrollExportRows([payroll, supplement], report).map(row => row.monthly_contribution_rate))
      .toEqual([0.12, undefined])
  })

  it('keeps each gross column scoped to its row even when both earnings are present', () => {
    const person = {
      payee_user_id: 101, business_month: '2026-11', gross_amount: 43.76, supplement_amount: 706.79,
      item_count: 1, page_count: 1, error_count: 0, deduction_amount: 0, welfare_amount: 0, adjustment_amount: 0,
    }
    const normal = { ...person, row_type: 'normal_piecework' as const, net_amount: 43.76 }
    const supplement = { ...person, row_type: 'supplement_piecework' as const, net_amount: 706.79 }
    expect(buildSettlementPayrollExportRows([normal, supplement]).map(row => row.grossAmount)).toEqual([43.76, 706.79])
  })

  it('exports normal and supplement gross by row and counts each work and payment once', async () => {
    let output: Blob | undefined
    const capture = vi.spyOn(URL, 'createObjectURL').mockImplementation(blob => {
      output = blob as Blob
      return 'blob:qa'
    })
    vi.stubGlobal('document', { createElement: () => ({ click() {} }), body: { appendChild() {}, removeChild() {} } })
    try {
      const normal = { payee_user_id: 1, business_month: '2026-11', item_count: 3, page_count: 7, gross_amount: 43.76,
        error_count: 0, deduction_amount: 25, welfare_amount: 0, supplement_amount: 0, adjustment_amount: 0, net_amount: 18.76, actual_net_amount: 43.76,
        row_type: 'normal_piecework' as const }
      const supplement = { ...normal, row_type: 'supplement_piecework' as const, item_count: 1, page_count: 4, gross_amount: 0, deduction_amount: 0, supplement_amount: 706.79, net_amount: 706.79, actual_net_amount: 706.79 }
      const aggregate = { ...normal, item_count: 4, page_count: 11, supplement_amount: 706.79, net_amount: 725.55, actual_net_amount: 750.55 }
      await exportSettlementWorkbook({ businessMonth: '2026-11', preview: {
        business_month: '2026-11', rows: [aggregate], totals: aggregate, payroll_rows: [normal, supplement],
      } })
      const workbook = new Workbook()
      await workbook.xlsx.load(await output!.arrayBuffer())
      const summary = workbook.getWorksheet('人月汇总')!
      expect(summary.getCell('D1').value).toBe('单数')
      expect(summary.getCell('D2').value).toBe(4)
      expect(summary.getCell('D3').value).toBe(4)
      const payroll = workbook.getWorksheet('工资条')!
      expect([payroll.getCell('G2').value, payroll.getCell('G3').value]).toEqual([43.76, 706.79])
      expect(payroll.getCell('N3').value).toBe(706.79)
      expect([summary.getCell('E2').value, summary.getCell('E3').value]).toEqual([750.55, 750.55])

      const rows: SettlementReportRow[] = [normal, supplement].map(row => ({
        ...row, personnel_no: 'J83', creator_name: '测试人员', worker_type: 'parttime', job_grade: 'J1',
        created_date: '2026-11-01', created_date_end: '2026-11-28', order_count: row.item_count,
        monthly_coefficient: 0, monthly_contribution_rate: 0, monthly_error_rate: 0, error_rate: 0,
        quality_actual_deduction_amount: 0, page_count_share: 0, error_count_share: 0, month_amount_share: 0,
        difficulty_metrics: [],
      }))
      const totals = { ...rows[0], ...aggregate, row_type: 'total' as const }
      expect(buildSettlementReportExportRow({ ...totals, row_type: 'normal_piecework' }, []).gross_amount).toBe(43.76)
      expect(buildSettlementReportExportRow({ ...totals, row_type: 'supplement_piecework' }, []).gross_amount).toBe(706.79)
      await exportSettlementReportWorkbook({ businessMonth: '2026-11', report: {
        business_month: '2026-11', rows, totals, difficulty_classes: [], difficulty_coefficients: {},
        worker_type_average_error_rates: {}, generated_at: '2026-12-01',
        order_count_policy: 'distinct_non_empty_order_no', settlement_data_mode: 'monthly_settlement_sources',
      } })
      const reportWorkbook = new Workbook()
      await reportWorkbook.xlsx.load(await output!.arrayBuffer())
      const sheet = reportWorkbook.getWorksheet('计件统计')!
      const amounts = (row: number) => ['J', 'Q', 'S', 'T'].map(column => sheet.getCell(column + row).value)
      expect(amounts(2)).toEqual([43.76, 0, 18.76, 43.76])
      expect(amounts(3)).toEqual([706.79, 706.79, 706.79, 706.79])
      expect(amounts(4)).toEqual([750.55, 706.79, 725.55, 750.55])
    } finally {
      capture.mockRestore()
      vi.unstubAllGlobals()
    }
  })

  it('keeps unknown row types on the normal payroll side', () => {
    expect(payrollRowLabel('legacy')).toBe('日常计件工资')
  })

  it('keeps the first and last upload dates in report exports', () => {
    const row = {
      row_type: 'normal_piecework',
      payee_user_id: 1001,
      business_month: '2026-06',
      personnel_no: 'P-001',
      worker_type: 'parttime',
      monthly_coefficient: 3,
      monthly_contribution_rate: 0.12,
      monthly_error_rate: 0,
      quality_actual_deduction_amount: 0,
      actual_net_amount: 50,
      adjustment_amount: 0,
      creator_name: '张三',
      job_grade: 'P1',
      created_date: '2026-06-02',
      created_date_end: '2026-06-10',
      order_count: 2,
      item_count: 2,
      page_count: 5,
      gross_amount: 50,
      error_count: 0,
      deduction_amount: 0,
      welfare_amount: 0,
      supplement_amount: 0,
      net_amount: 50,
      error_rate: 0,
      page_count_share: 1,
      error_count_share: 0,
      month_amount_share: 1,
      difficulty_metrics: [],
    } as SettlementReportRow

    expect(buildSettlementReportExportRow(row, [])).toEqual(expect.objectContaining({
      created_date: '2026-06-02',
      created_date_end: '2026-06-10',
      personnel_no: 'P-001',
      monthly_contribution_rate: 0.12,
      error_rate: 0,
    }))
  })

  it('puts the four deduction matching fields first and keeps order number optional', () => {
    expect(errorImportTemplateHeaders.slice(0, 4)).toEqual(['日期', '出错人', '出错分类', '出错张数'])
    expect(errorImportTemplateHeaders.at(-1)).toBe('线上订单号')
  })
})
