import type { PerformanceDashboard } from '@aw/shared/api/assetWorkbenchApi'
import { downloadBlob } from '@aw/features/export/settlementExport'
import { reportDifficultyLabel } from '@aw/features/settlement/reportMetrics'
import {
  compareGroups, filterWorkers, groupPeriods, metricLabels, rankPeople, rangeMetrics, rangePeriods, rankRange, shiftPeriod,
  workerGroup, workerLabels, type Comparison, type RankingMetric, type WorkerFilter,
} from './metrics'

function growth({ value, previous }: Comparison) {
  if (!previous) return value ? '新增' : null
  return (value - previous) / previous
}

export async function exportPerformance(
  data: PerformanceDashboard, canViewPay: boolean, range?: { metric: RankingMetric; worker: WorkerFilter },
) {
  const { Workbook } = await import('exceljs')
  const workbook = new Workbook()
  const worker = range?.worker ?? 'all'
  const days = groupPeriods(filterWorkers(data.daily, worker))
  const months = groupPeriods(filterWorkers(data.monthly, worker))
  const dayKeys = rangePeriods(days, data.date_from, data.date_to)
  const monthKeys = rangePeriods(months, data.date_from.slice(0, 7), data.date_to.slice(0, 7))
  const showPay = canViewPay && data.can_view_pay

  function worksheet(name: string, headers: string[]) {
    const sheet = workbook.addWorksheet(name)
    sheet.columns = headers.map(header => ({
      header,
      width: Math.max(15, header.length * 2 + 4),
      style: { numFmt: /环比|占比/.test(header) ? '0.00%' : header === '总计件额' ? '#,##0.00' : 'General' },
    }))
    sheet.getRow(1).font = { bold: true }
    sheet.views = [{ state: 'frozen', ySplit: 1, xSplit: 2 }]
    sheet.autoFilter = { from: { row: 1, column: 1 }, to: { row: 1, column: headers.length } }
    return sheet
  }

  function addRangeRanking() {
    const metrics = rangeMetrics(showPay)
    const sheet = worksheet('区间汇总排名', [
      '开始日期', '结束日期', '姓名', '工号', '岗位',
      ...metrics.flatMap(key => ['总' + metricLabels[key], metricLabels[key] + '排名']),
    ])
    const totals = filterWorkers(data.range_totals, worker)
    for (const row of rankRange(totals, range?.metric ?? 'page_count', showPay)) {
      sheet.addRow([
        data.date_from, data.date_to, row.name, row.employee, row.job,
        ...metrics.flatMap(key => [row.scores[key].value, row.scores[key].rank]),
      ])
    }
  }

  function addRanking(metric: RankingMetric) {
    const monthly = metric === 'gross_amount'
    const classes = monthly ? data.difficulty_classes : []
    const sheet = worksheet((monthly ? '月度' : '每日') + metricLabels[metric] + '排名', [
      monthly ? '结算月' : '日期', '排名', '姓名', '工号', '岗位', metricLabels[metric],
      monthly ? '上月计件额' : '昨日', monthly ? '月环比' : '日环比',
      ...classes.flatMap(code => [reportDifficultyLabel(code) + '计件额', reportDifficultyLabel(code) + '月环比']),
    ])
    for (const period of monthly ? monthKeys : dayKeys) {
      for (const row of rankPeople(monthly ? months : days, period, metric, classes)) {
        sheet.addRow([
          period, row.rank, row.name, row.employee, row.job, row.value, row.previous, growth(row),
          ...classes.flatMap(code => {
            const amount = row.amounts['amount:' + code]
            return [amount.value, growth(amount)]
          }),
        ])
      }
    }
  }
  if (range) addRangeRanking()
  addRanking('page_count')
  addRanking('work_index')
  if (showPay) addRanking('gross_amount')
  for (const monthly of [false, true]) {
    const sheet = worksheet(monthly ? '岗位月报' : '岗位日报', [
      monthly ? '结算月' : '日期', '岗位', '作图人数', '作图量', '作图量占比', '作图量环比',
      '作图指数', '作图指数占比', '作图指数环比', '人均作图指数', '人均指数环比',
    ])
    const periods = monthly ? months : days
    for (const key of monthly ? monthKeys : dayKeys) {
      const current = periods.get(key) ?? []
      const groups = compareGroups(current, periods.get(shiftPeriod(key, -1)) ?? [])
        .filter(group => worker === 'all' || group.key === worker)
      const total = groups.reduce((value, group) => value + group.quantity.value, 0)
      const index = groups.reduce((value, group) => value + group.score.value, 0)
      for (const group of groups) {
        sheet.addRow([
          key, group.label, group.count, group.quantity.value, total ? group.quantity.value / total : null, growth(group.quantity),
          group.score.value, index ? group.score.value / index : null, growth(group.score), group.average.value, growth(group.average),
        ])
      }
    }
  }
  const ability = worksheet('月度能力', ['结算月', '姓名', '工号', '岗位', '作图量', '作图指数', '出错量', 'A 类及以上作图指数'])
  for (const key of monthKeys) {
    for (const row of months.get(key) ?? []) {
      ability.addRow([key, row.name, row.employee_no, workerLabels[workerGroup(row)], row.page_count, row.work_index, row.error_count, row.advanced_index])
    }
  }
  if (!range) addRangeRanking()
  const buffer = await workbook.xlsx.writeBuffer()
  const suffix = worker === 'all' ? '' : '_' + workerLabels[worker]
  downloadBlob(new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }),
    `管理看板_${data.date_from}_${data.date_to}${suffix}.xlsx`)
}
