<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { CalendarRange, ChartColumn, ChartPie, ChevronLeft, ChevronRight, Download, Radar, Wallet } from 'lucide-vue-next'
import { useAssetWorkbenchBootstrap } from '@aw/app/useAssetWorkbenchBootstrap'
import { assetWorkbenchApi, type PerformanceDashboard } from '@aw/shared/api/assetWorkbenchApi'
import { usePageRequest } from '@aw/shared/composables/usePageRequest'
import { formatInt, formatMoney } from '@aw/shared/format/number'
import AsyncBoundary from '@aw/shared/ui/AsyncBoundary.vue'
import RankingPanel from '@aw/features/performance/RankingPanel.vue'
import RangeRankingPanel from '@aw/features/performance/RangeRankingPanel.vue'
import GroupPanel from '@aw/features/performance/GroupPanel.vue'
import AbilityPanel from '@aw/features/performance/AbilityPanel.vue'
import {
  filterWorkers, groupPeriods, metricLabels, metricValue, rangeMetrics, shiftPeriod, sum, todayShanghai,
  workerFilters, workerLabels, type RankingMetric, type WorkerFilter,
} from '@aw/features/performance/metrics'
import '@aw/styles/performance.css'

const tabs = [
  { key: 'ranking', label: '每日排名', icon: ChartColumn },
  { key: 'range', label: '区间汇总排名', icon: CalendarRange },
  { key: 'pay', label: '月度计件额', icon: Wallet },
  { key: 'groups', label: '岗位对比', icon: ChartPie },
  { key: 'ability', label: '能力雷达', icon: Radar },
] as const
const { hasAnyCapability } = useAssetWorkbenchBootstrap()
const tab = ref<typeof tabs[number]['key']>('ranking')
const today = todayShanghai()
const from = ref(today.slice(0, 7) + '-01')
const to = ref(today)
const day = ref(today)
const month = ref(today.slice(0, 7))
const dailyMetric = ref<'page_count' | 'work_index'>('page_count')
const rangeMetric = ref<RankingMetric>('page_count')
const rangeWorker = ref<WorkerFilter>('all')
const groupByMonth = ref(false)
const exporting = ref(false)
const exportError = ref('')
const query = usePageRequest<PerformanceDashboard>(signal => assetWorkbenchApi.performanceDashboard(from.value, to.value, signal), null, '管理看板加载失败')
const data = query.data
const rangeTotals = computed(() => filterWorkers(data.value?.range_totals ?? [], rangeWorker.value))
const canViewPay = computed(() => !!data.value?.can_view_pay && hasAnyCapability(['asset.workbench.settlement']))
const showAmount = computed(() => (tab.value === 'pay' || tab.value === 'range') && canViewPay.value)
const availableTabs = computed(() => tabs.filter(item => item.key !== 'pay' || canViewPay.value))
const monthly = computed(() => tab.value === 'pay' || tab.value === 'ability' || (tab.value === 'groups' && groupByMonth.value))
const valid = computed(() => !!from.value && !!to.value && from.value <= to.value && to.value <= today)
const start = computed(() => data.value?.date_from.slice(0, monthly.value ? 7 : 10) ?? '')
const end = computed(() => data.value?.date_to.slice(0, monthly.value ? 7 : 10) ?? '')
const period = computed({
  get: () => monthly.value ? month.value : day.value,
  set(value: string) {
    if (!value || value < start.value || value > end.value) return
    if (monthly.value) month.value = value
    else day.value = value
  },
})
const periods = computed(() => groupPeriods((monthly.value ? data.value?.monthly : data.value?.daily) ?? []))
const current = computed(() => periods.value.get(period.value) ?? [])
const previous = computed(() => periods.value.get(shiftPeriod(period.value, -1)) ?? [])
const summary = computed(() => {
  const rows = tab.value === 'range' ? rangeTotals.value : current.value
  const people = rows.filter(row => row.item_count > 0).length
  const score = sum(rows, 'work_index')
  const metrics = [
    { label: '作图人数', value: formatInt(people), unit: '人' },
    { label: '作图量', value: formatInt(sum(rows, 'page_count')), unit: '张' },
    { label: '作图指数', value: metricValue('work_index', score) },
    { label: '人均作图指数', value: people ? metricValue('work_index', score / people) : '—' },
  ]
  if (showAmount.value) metrics.push({ label: '计件额', value: formatMoney(sum(rows, 'gross_amount')) })
  return metrics
})

watch(canViewPay, allowed => {
  if (!allowed && tab.value === 'pay') tab.value = 'ranking'
  if (!allowed && rangeMetric.value === 'gross_amount') rangeMetric.value = 'page_count'
})

async function load() {
  if (!valid.value) return
  exportError.value = ''
  const result: PerformanceDashboard | null = await query.run()
  if (!result || query.error.value || query.loading.value) return
  day.value = result.daily.find(row => row.period >= result.date_from && row.period <= result.date_to)?.period ?? result.date_to
  month.value = result.date_to.slice(0, 7)
}

function shortcut(range: 'week' | 'month' | 'last') {
  const first = today.slice(0, 7) + '-01'
  from.value = range === 'week' ? shiftPeriod(today, -6) : range === 'last' ? shiftPeriod(first.slice(0, 7), -1) + '-01' : first
  to.value = range === 'last' ? shiftPeriod(first, -1) : today
  void load()
}

function selectPeriod(event: Event) {
  const input = event.target as HTMLInputElement
  period.value = input.value
  input.value = period.value
}

async function exportWorkbook() {
  const report = data.value
  if (!report || exporting.value) return
  const range = tab.value === 'range' ? { metric: rangeMetric.value, worker: rangeWorker.value } : undefined
  exporting.value = true
  exportError.value = ''
  try {
    const { exportPerformance } = await import('@aw/features/performance/exportPerformance')
    await exportPerformance(report, canViewPay.value, range)
  } catch {
    exportError.value = '报表导出失败，请重试。'
  } finally {
    exporting.value = false
  }
}

onMounted(load)
</script>

<template>
  <section class="aw-page-stack aw-performance">
    <header class="aw-page-bar">
      <div class="aw-page-bar__copy"><h2>统计区间</h2></div>
      <form class="aw-page-bar__actions" @submit.prevent="load">
        <div class="aw-performance-switch" role="group" aria-label="快捷日期">
          <button type="button" @click="shortcut('week')">近 7 天</button>
          <button type="button" @click="shortcut('month')">本月</button>
          <button type="button" @click="shortcut('last')">上月</button>
        </div>
        <div class="aw-performance-dates">
          <input v-model="from" type="date" lang="zh-CN" aria-label="开始日期" :max="today" required />
          <span>至</span>
          <input v-model="to" type="date" lang="zh-CN" aria-label="结束日期" :max="today" required />
        </div>
        <button class="aw-primary-button" type="submit" :disabled="!valid || query.loading.value">查询</button>
        <button class="aw-secondary-button" type="button" :disabled="!data || exporting || query.loading.value || !!query.error.value || data.date_from !== from || data.date_to !== to" @click="exportWorkbook">
          <Download :size="16" />{{ exporting ? '导出中…' : '导出报表' }}
        </button>
      </form>
    </header>
    <p v-if="!valid" class="aw-inline-alert aw-inline-alert--error" role="alert">请填写有效的开始和结束日期，结束日期不能晚于今天。</p>
    <p v-else-if="exportError" class="aw-inline-alert aw-inline-alert--error" role="alert">{{ exportError }}</p>
    <p v-else-if="data && !query.loading.value && (data.date_from !== from || data.date_to !== to)" class="aw-inline-alert">日期已修改，点击查询后更新报表。</p>
    <AsyncBoundary :loading="query.loading.value" :error="query.error.value" :empty="!data" loading-label="正在汇总作图数据…" @retry="load">
      <template v-if="data">
        <div class="aw-performance-tabs" role="group" aria-label="看板视图">
          <button v-for="item in availableTabs" :key="item.key" type="button" :aria-pressed="tab === item.key" @click="tab = item.key">
            <component :is="item.icon" :size="17" />{{ item.label }}
          </button>
        </div>
        <section class="aw-performance-surface">
          <div class="aw-performance-toolbar">
            <template v-if="tab === 'range'">
              <strong>{{ start }} 至 {{ end }}</strong>
              <div class="aw-performance-workers" role="group" aria-label="人员类型">
                <span>人员类型</span>
                <div class="aw-performance-switch">
                  <button v-for="type in workerFilters" :key="type" type="button" :aria-pressed="rangeWorker === type" @click="rangeWorker = type">
                    {{ type === 'all' ? '全部' : workerLabels[type] }}
                  </button>
                </div>
              </div>
            </template>
            <div v-else class="aw-performance-period">
              <button class="aw-grid-button" type="button" :disabled="period <= start" :aria-label="monthly ? '上个月' : '前一天'" @click="period = shiftPeriod(period, -1)"><ChevronLeft :size="16" /></button>
              <input :type="monthly ? 'month' : 'date'" lang="zh-CN" :value="period" :min="start" :max="end" :aria-label="monthly ? '查看结算月' : '查看日期'" @change="selectPeriod" />
              <button class="aw-grid-button" type="button" :disabled="period >= end" :aria-label="monthly ? '下个月' : '后一天'" @click="period = shiftPeriod(period, 1)"><ChevronRight :size="16" /></button>
            </div>
            <div v-if="tab === 'ranking'" class="aw-performance-switch" role="group" aria-label="排名指标">
              <button type="button" :aria-pressed="dailyMetric === 'page_count'" @click="dailyMetric = 'page_count'">作图量</button>
              <button type="button" :aria-pressed="dailyMetric === 'work_index'" @click="dailyMetric = 'work_index'">作图指数</button>
            </div>
            <div v-if="tab === 'range'" class="aw-performance-switch" role="group" aria-label="区间排名指标">
              <button v-for="key in rangeMetrics(canViewPay)" :key="key" type="button" :aria-pressed="rangeMetric === key" @click="rangeMetric = key">{{ metricLabels[key] }}</button>
            </div>
            <div v-if="tab === 'groups'" class="aw-performance-switch" role="group" aria-label="岗位统计周期">
              <button type="button" :aria-pressed="!groupByMonth" @click="groupByMonth = false">按日</button>
              <button type="button" :aria-pressed="groupByMonth" @click="groupByMonth = true">按月</button>
            </div>
            <span class="aw-copy">{{ monthly ? '按完整结算月统计' : '按北京时间统计，补录按补录日期归属' }}</span>
          </div>
          <dl class="aw-performance-summary">
            <div v-for="item in summary" :key="item.label">
              <dt>{{ item.label }}</dt>
              <dd>{{ item.value }}<small v-if="item.unit">{{ item.unit }}</small></dd>
            </div>
          </dl>
          <p v-if="showAmount" class="aw-copy">计件额包含日常和补录作品毛额，不计质检扣款、福利和调整。</p>
          <RankingPanel
            v-if="tab === 'ranking' || (tab === 'pay' && canViewPay)" :periods="periods" :period="period"
            :metric="tab === 'pay' ? 'gross_amount' : dailyMetric" :categories="data.difficulty_classes" :start="start" :end="end"
          />
          <RangeRankingPanel v-else-if="tab === 'range'" :key="rangeWorker" :totals="rangeTotals" :metric="rangeMetric" :can-view-pay="canViewPay" :worker="rangeWorker" />
          <GroupPanel v-else-if="tab === 'groups'" :current="current" :previous="previous" :monthly="monthly" />
          <AbilityPanel v-else-if="tab === 'ability'" :rows="current" :threshold="data.a_coefficient" />
        </section>
      </template>
    </AsyncBoundary>
  </section>
</template>
