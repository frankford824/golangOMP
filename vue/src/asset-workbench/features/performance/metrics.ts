import type { PerformanceRow } from '@aw/shared/api/assetWorkbenchApi'
import { formatInt, formatMoney, formatPercent } from '@aw/shared/format/number'
import { reportDifficultyLabel } from '@aw/features/settlement/reportMetrics'

export type RankingMetric = 'page_count' | 'work_index' | 'gross_amount'
export type RankedScore = { value: number; rank: number }
export type GroupKey = 'fulltime' | 'parttime' | 'unknown'
export const workerFilters = ['all', 'fulltime', 'parttime'] as const
export type WorkerFilter = typeof workerFilters[number]
export type Comparison = { value: number; previous: number }
type RankedWorker = Comparison & {
  id: number
  period: string
  name: string
  employee: string
  job: string
  rank: number
  amounts: Record<string, Comparison>
}
export type PeriodRows = Map<string, PerformanceRow[]>
export type Ability = { label: string; values: number[] }
export const abilityLabels = ['作图量', '作图指数', '出错量', 'A 类及以上作图指数']
export const workerLabels = { fulltime: '全职', parttime: '兼职', unknown: '未设置' }
export const metricLabels = { page_count: '作图量', work_index: '作图指数', gross_amount: '计件额' }
const indexFormat = new Intl.NumberFormat('zh-CN', { maximumFractionDigits: 4 })

export function workerGroup(row: PerformanceRow): GroupKey {
  return row.worker_type === 'fulltime' || row.worker_type === 'parttime' ? row.worker_type : 'unknown'
}

export function filterWorkers(rows: PerformanceRow[], type: WorkerFilter) {
  return type === 'all' ? rows : rows.filter(row => workerGroup(row) === type)
}

export function todayShanghai() {
  return new Intl.DateTimeFormat('sv-SE', { timeZone: 'Asia/Shanghai' }).format(new Date())
}

export function shiftPeriod(period: string, amount: number): string {
  const isMonth = period.length === 7
  const date = new Date((isMonth ? period + '-01' : period) + 'T00:00:00Z')
  if (isMonth) date.setUTCMonth(date.getUTCMonth() + amount)
  else date.setUTCDate(date.getUTCDate() + amount)
  return date.toISOString().slice(0, isMonth ? 7 : 10)
}

export function groupPeriods(rows: PerformanceRow[]) {
  const periods: PeriodRows = new Map()
  for (const row of rows) {
    const period = periods.get(row.period) ?? []
    period.push(row)
    periods.set(row.period, period)
  }
  return periods
}

export function rangePeriods(periods: PeriodRows, start: string, end: string) {
  const dates = new Set<string>()
  for (const key of periods.keys()) {
    for (const date of [key, shiftPeriod(key, 1)]) {
      if (date >= start && date <= end) dates.add(date)
    }
  }
  return [...dates].sort().reverse()
}

export function trend({ value, previous }: Comparison) {
  if (previous === 0) return value === 0 ? '—' : '新增'
  if (value === previous) return '持平 0.00%'
  return (value > previous ? '↑ ' : '↓ ') + formatPercent(Math.abs(value - previous) / previous * 100, 2)
}

export function metricValue(metric: RankingMetric, value: number) {
  if (metric === 'gross_amount') return formatMoney(value)
  if (metric === 'page_count') return formatInt(value)
  return indexFormat.format(value)
}

export function ratio(numerator: number, denominator: number) {
  return denominator ? formatPercent(100 * numerator / denominator, 2) : '—'
}

export function sum(rows: PerformanceRow[], metric: RankingMetric | 'item_count' | 'error_count' | 'advanced_index') {
  const units = rows.reduce((total, row) => total + Math.round((row[metric] ?? 0) * 10000), 0)
  return units / 10000
}

function workerInfo(person: PerformanceRow) {
  return {
    id: person.payee_user_id, name: person.name, employee: person.employee_no,
    job: [workerLabels[workerGroup(person)], person.job_grade].filter(Boolean).join(' · '),
  }
}

function assignRanks<T extends { id: number }>(rows: T[], score: (row: T) => RankedScore) {
  rows.sort((a, b) => score(b).value - score(a).value || a.id - b.id)
  let rank = 0
  rows.forEach((row, index) => {
    if (!index || score(row).value !== score(rows[index - 1]).value) rank = index + 1
    score(row).rank = rank
  })
}

export function rangeMetrics(canViewPay: boolean): RankingMetric[] {
  return canViewPay ? ['page_count', 'work_index', 'gross_amount'] : ['page_count', 'work_index']
}

export function rankRange(totals: PerformanceRow[], sortBy: RankingMetric, canViewPay: boolean) {
  const metrics = rangeMetrics(canViewPay)
  const selected = metrics.includes(sortBy) ? sortBy : 'page_count'
  const people = totals.map(person => ({
    ...workerInfo(person),
    scores: Object.fromEntries(metrics.map(key => [key, { value: person[key] ?? 0, rank: 0 }])),
  }))
  // Rank each column independently and leave the table sorted by the selected metric.
  for (const key of [...metrics.filter(key => key !== selected), selected]) {
    assignRanks(people, row => row.scores[key])
  }
  return people.map(row => ({ ...row, ...row.scores[selected] }))
}

export function rankPeople(periods: PeriodRows, period: string, metric: RankingMetric, categories: string[] = []) {
  const current = new Map((periods.get(period) ?? []).map(row => [row.payee_user_id, row]))
  const last = new Map((periods.get(shiftPeriod(period, -1)) ?? []).map(row => [row.payee_user_id, row]))
  const people = new Map([...last, ...current])
  const rows: RankedWorker[] = []
  for (const [id, person] of people) {
    const row = current.get(id)
    const before = last.get(id)
    if (!row?.item_count && !before?.item_count) continue
    const amounts: Record<string, Comparison> = {}
    for (const code of categories) {
      amounts['amount:' + code] = {
        value: row?.category_amount?.[code] ?? 0,
        previous: before?.category_amount?.[code] ?? 0,
      }
    }
    rows.push({
      ...workerInfo(person), period,
      value: row?.[metric] ?? 0, previous: before?.[metric] ?? 0,
      rank: 0, amounts,
    })
  }
  assignRanks(rows, row => row)
  return rows
}

export function rankingColumns(metric: RankingMetric, categories: string[]) {
  const monthly = metric === 'gross_amount'
  return [
    { key: 'rank', label: '排名', width: 74 },
    { key: 'period', label: monthly ? '结算月' : '日期', width: 118 },
    { key: 'name', label: '姓名', width: 128 },
    { key: 'employee', label: '工号', width: 108 },
    { key: 'job', label: '岗位', width: 122 },
    { key: 'value', label: metricLabels[metric], width: 122, align: 'right' as const },
    { key: 'previous', label: monthly ? '上月计件额' : '昨日', width: 124, align: 'right' as const },
    { key: 'change', label: monthly ? '月环比' : '日环比', width: 124, align: 'right' as const },
    ...(monthly ? categories.map(code => ({
      key: 'amount:' + code, label: reportDifficultyLabel(code) + ' · 环比', width: 156, align: 'right' as const,
    })) : []),
  ]
}

export function compareGroups(current: PerformanceRow[], previous: PerformanceRow[]) {
  const keys: GroupKey[] = ['fulltime', 'parttime']
  if ([...current, ...previous].some(row => workerGroup(row) === 'unknown')) keys.push('unknown')
  const pages = sum(current, 'page_count')
  const index = sum(current, 'work_index')
  return keys.map(key => {
    const members = current.filter(row => workerGroup(row) === key && row.item_count > 0)
    const before = previous.filter(row => workerGroup(row) === key && row.item_count > 0)
    const quantity = { value: sum(members, 'page_count'), previous: sum(before, 'page_count') }
    const score = { value: sum(members, 'work_index'), previous: sum(before, 'work_index') }
    const average = {
      value: members.length ? score.value / members.length : 0,
      previous: before.length ? score.previous / before.length : 0,
    }
    return {
      key, label: workerLabels[key], count: members.length,
      quantity, score, average, quantityShare: ratio(quantity.value, pages), scoreShare: ratio(score.value, index),
    }
  })
}

export function abilityAverage(rows: PerformanceRow[], group: GroupKey): Ability | null {
  const members = rows.filter(row => workerGroup(row) === group && row.item_count > 0)
  if (!members.length) return null
  return {
    label: workerLabels[group] + '人均',
    values: [
      sum(members, 'page_count'), sum(members, 'work_index'), sum(members, 'error_count'), sum(members, 'advanced_index'),
    ].map(value => value / members.length),
  }
}
