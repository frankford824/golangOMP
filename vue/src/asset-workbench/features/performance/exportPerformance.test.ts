import { Workbook } from 'exceljs'
import { describe, expect, it, vi } from 'vitest'
import type { PerformanceDashboard } from '@aw/shared/api/assetWorkbenchApi'
import { downloadBlob } from '@aw/features/export/settlementExport'
import { exportPerformance } from './exportPerformance'
import type { WorkerFilter } from './metrics'

vi.mock('@aw/features/export/settlementExport', () => ({ downloadBlob: vi.fn() }))

async function exported(client: boolean, server: boolean, worker: WorkerFilter = 'all') {
  const person = {
    period: '2026-01-31/2026-02-01', payee_user_id: 1, name: '同名', employee_no: '001', worker_type: 'parttime',
    job_grade: 'J1', page_count: 8, item_count: 1, work_index: 1.5, advanced_index: 1.5, error_count: 0, gross_amount: 10,
  }
  const full = { ...person, worker_type: 'fulltime', job_grade: 'P1' }
  const part = { ...person, payee_user_id: 2, employee_no: '002', page_count: 5, gross_amount: 32.25 }
  const data: PerformanceDashboard = {
    date_from: '2026-01-31', date_to: '2026-02-01', can_view_pay: server, a_coefficient: 1.5, difficulty_classes: [],
    daily: [full, part].map(row => ({ ...row, period: '2026-02-01' })),
    monthly: [{ ...full, period: '2026-02', gross_amount: 888 }, { ...part, period: '2026-02' }],
    range_totals: [full, part],
  }
  vi.mocked(downloadBlob).mockClear()
  await exportPerformance(data, client, { metric: 'gross_amount', worker })
  const [blob, filename] = vi.mocked(downloadBlob).mock.calls[0]
  const suffix = { all: '', fulltime: '_全职', parttime: '_兼职' }[worker]
  expect(filename).toBe('管理看板_2026-01-31_2026-02-01' + suffix + '.xlsx')
  const workbook = new Workbook()
  await workbook.xlsx.load(await blob.arrayBuffer())
  return workbook
}

describe('range ranking workbook', () => {
  it('exports one row per person in view order with all numeric scores and ranks', async () => {
    const workbook = await exported(true, true)
    const sheet = workbook.worksheets[0]
    expect(sheet.name).toBe('区间汇总排名')
    expect(sheet.rowCount).toBe(3)
    expect(sheet.getRow(2).values).toEqual([undefined, '2026-01-31', '2026-02-01', '同名', '002', '兼职 · J1', 5, 2, 1.5, 1, 32.25, 1])
    expect(sheet.getCell('J2').numFmt).toBe('#,##0.00')
    expect(workbook.getWorksheet('月度计件额排名')?.getCell('F2').value).toBe(888)
  })

  it.each([
    ['fulltime', '全职', '001', 8, 10],
    ['parttime', '兼职', '002', 5, 32.25],
  ] as const)('filters every worksheet and reranks within %s', async (worker, label, employee, pages, gross) => {
    const workbook = await exported(true, true, worker)
    const sheet = workbook.worksheets[0]
    expect(sheet.name).toBe('区间汇总排名')
    expect(sheet.getCell('D2').value).toBe(employee)
    expect(sheet.getRow(2).values).toEqual([undefined, '2026-01-31', '2026-02-01', '同名', employee,
      label + (worker === 'fulltime' ? ' · P1' : ' · J1'), pages, 1, 1.5, 1, gross, 1])
    for (const page of workbook.worksheets) {
      expect(page.rowCount).toBe(2)
      if (page.name.startsWith('岗位')) {
        expect(page.getCell('B2').value).toBe(label)
        expect(page.getCell('D2').value).toBe(pages)
        expect(page.getCell('E2').value).toBe(1)
      } else if (page.name === '月度能力') {
        expect(page.getCell('C2').value).toBe(employee)
      } else if (page !== sheet) {
        expect(page.getCell('D2').value).toBe(employee)
        expect(page.getCell('B2').value).toBe(1)
      }
    }
  })

  it('keeps restricted exports filtered without reintroducing pay or pay rank', async () => {
    const workbook = await exported(true, false, 'parttime')
    const sheet = workbook.worksheets[0]
    expect(sheet.rowCount).toBe(2)
    expect(sheet.getCell('D2').value).toBe('002')
    expect(sheet.columnCount).toBe(9)
    expect(workbook.getWorksheet('月度计件额排名')).toBeUndefined()
  })

  it.each([[false, true], [true, false]])('hides both pay and pay rank if either check fails (%s, %s)', async (client, server) => {
    const workbook = await exported(client, server)
    const sheet = workbook.getWorksheet('区间汇总排名')!
    expect(sheet.columnCount).toBe(9)
    expect(sheet.getCell('D2').value).toBe('001')
    expect(JSON.stringify(sheet.getSheetValues())).not.toMatch(/计件额|32\.25/)
    expect(workbook.getWorksheet('月度计件额排名')).toBeUndefined()
  })
})
