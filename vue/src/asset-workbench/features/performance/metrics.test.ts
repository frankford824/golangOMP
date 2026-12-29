import { describe, expect, it } from 'vitest'
import type { PerformanceRow } from '@aw/shared/api/assetWorkbenchApi'
import { abilityAverage, compareGroups, filterWorkers, groupPeriods, rangePeriods, rankPeople, rankRange, shiftPeriod, sum, trend } from './metrics'

function worker(id: number, period: string, pages: number, score: number, group = 'fulltime'): PerformanceRow {
  return {
    payee_user_id: id, name: '同名', worker_type: group, job_grade: 'P1', period, employee_no: String(id),
    page_count: pages, work_index: score, item_count: 1, advanced_index: score, error_count: 0,
  }
}

describe('performance comparisons', () => {
  it('filters by profile type before summing and ranking, retaining unassigned workers only in all', () => {
    const totals = [
      worker(1, '2026-01', 20, 8, 'parttime'), worker(2, '2026-01', 6, 5), worker(3, '2026-01', 6, 2),
      worker(4, '2026-01', 40, 12, ''), worker(5, '2026-01', 3, 7),
    ]
    const full = filterWorkers(totals, 'fulltime')
    expect(sum(full, 'page_count')).toBe(15)
    expect(sum(full, 'work_index')).toBe(14)
    expect(rankRange(full, 'page_count', false).map(row => [row.id, row.rank, row.scores.work_index.rank]))
      .toEqual([[2, 1, 2], [3, 1, 3], [5, 3, 1]])
    expect(filterWorkers(totals, 'parttime')).toEqual([totals[0]])
    expect(filterWorkers(full, 'parttime')).toEqual([])
    expect(filterWorkers(totals, 'all')).toHaveLength(5)
  })

  it('ranks each range metric independently with stable ties and no pay-based ordering for managers', () => {
    const totals = [
      { ...worker(3, '2026-01-30/2026-02-01', 4, 10), gross_amount: 20.01 },
      { ...worker(1, '2026-01-30/2026-02-01', 4, 5), gross_amount: 0 },
      { ...worker(2, '2026-01-30/2026-02-01', 2, 5), gross_amount: 20.02 },
    ]
    const rows = rankRange(totals, 'gross_amount', true)
    expect(rows.map(row => [row.id, row.value, row.rank, row.scores.page_count.rank, row.scores.work_index.rank]))
      .toEqual([[2, 20.02, 1, 3, 2], [3, 20.01, 2, 1, 1], [1, 0, 3, 1, 2]])
    expect(rankRange(totals, 'work_index', true).map(row => row.id)).toEqual([3, 1, 2])
    const limited = rankRange(totals, 'gross_amount', false)
    expect(limited.map(row => [row.id, row.value, row.rank])).toEqual([[1, 4, 1], [3, 4, 1], [2, 2, 3]])
    expect(JSON.stringify(limited)).not.toContain('gross_amount')
    expect(rankRange([], 'page_count', false)).toEqual([])
  })

  it('uses the preceding calendar day, includes falls to zero, and respects the filter', () => {
    const days = groupPeriods([
      worker(1, '2024-02-29', 6, 4), worker(2, '2024-02-29', 5, 2),
      worker(1, '2024-03-01', 9, 3), worker(3, '2024-03-01', 9, 5),
    ])
    expect(rangePeriods(days, '2024-03-01', '2024-03-02')).toEqual(['2024-03-02', '2024-03-01'])
    const ranking = rankPeople(days, '2024-03-01', 'page_count')
    expect(ranking.map(row => [row.id, row.rank, trend(row)])).toEqual([
      [1, 1, '↑ 50.00%'], [3, 1, '新增'], [2, 3, '↓ 100.00%'],
    ])
    expect(rankPeople(days, '2024-03-01', 'work_index').map(row => row.id)).toEqual([3, 1, 2])
    expect(shiftPeriod('2026-01', -1)).toBe('2025-12')
  })

  it('compares each pay category on its own baseline and excludes errors from pay', () => {
    const periods = groupPeriods([
      { ...worker(1, '2026-01', 2, 4), category_amount: { A: 25, B: 5 }, gross_amount: 30, error_count: 3 },
      { ...worker(1, '2025-12', 3, 4), category_amount: { A: 20, B: 10 }, gross_amount: 30 },
    ])
    const [row] = rankPeople(periods, '2026-01', 'gross_amount', ['A', 'B'])
    expect(trend(row)).toBe('持平 0.00%')
    expect(trend(row.amounts['amount:A'])).toBe('↑ 25.00%')
    expect(trend(row.amounts['amount:B'])).toBe('↓ 50.00%')
  })

  it('uses total work for shares and per-worker averages for radar and role comparisons', () => {
    const rows = [worker(1, '2026-01', 4, 5), worker(2, '2026-01', 2, 3), worker(3, '2026-01', 4, 2, 'parttime')]
    const [fulltime, parttime] = compareGroups(rows, [worker(1, '2025-12', 4, 2)])
    expect(fulltime.quantityShare).toBe('60.00%')
    expect(parttime.scoreShare).toBe('20.00%')
    expect(trend(fulltime.average)).toBe('↑ 100.00%')
    expect(abilityAverage(rows, 'fulltime')?.values).toEqual([3, 4, 0, 4])
    const errorOnly = { ...worker(4, '2026-01', 0, 0), item_count: 0, error_count: 1 }
    expect(abilityAverage([...rows, errorOnly], 'fulltime')?.values).toEqual([3, 4, 0, 4])
    expect(abilityAverage([], 'parttime')).toBeNull()
    expect(compareGroups([], [])[0].quantityShare).toBe('—')
  })
})
