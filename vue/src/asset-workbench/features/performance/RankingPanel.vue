<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import WorkbenchDataGrid from '@aw/shared/grid/WorkbenchDataGrid.vue'
import { formatMoney } from '@aw/shared/format/number'
import { reportDifficultyLabel } from '@aw/features/settlement/reportMetrics'
import { metricLabels, metricValue, rangePeriods, rankingColumns, rankPeople, shiftPeriod, trend, type Comparison, type PeriodRows, type RankingMetric } from './metrics'

const props = defineProps<{
  periods: PeriodRows
  period: string
  metric: RankingMetric
  categories: string[]
  start: string
  end: string
}>()
const monthly = computed(() => props.metric === 'gross_amount')
const label = computed(() => metricLabels[props.metric])
const all = ref(false)
const columns = computed(() => rankingColumns(props.metric, props.categories))
const ranking = (period: string) => rankPeople(props.periods, period, props.metric, monthly.value ? props.categories : [])
const ranked = computed(() => ranking(props.period))
const categoryTotals = computed(() => {
  if (!monthly.value) return []
  return props.categories.map(code => {
    let value = 0
    let previous = 0
    for (const person of ranked.value) {
      const pair = person.amounts['amount:' + code]
      value += Math.round(pair.value * 100)
      previous += Math.round(pair.previous * 100)
    }
    return { code, category: reportDifficultyLabel(code), ...comparisonCell({ value: value / 100, previous: previous / 100 }) }
  })
})
const displayed = computed(() => {
  if (!all.value) return ranked.value
  return rangePeriods(props.periods, props.start, props.end).flatMap(ranking)
})
function comparisonCell(pair: Comparison) {
  return { amount: formatMoney(pair.value), label: trend(pair), direction: pair.value > pair.previous ? 'is-up' : pair.value < pair.previous ? 'is-down' : '' }
}

const table = computed(() => displayed.value.map(row => ({
  ...row,
  ...Object.fromEntries(Object.entries(row.amounts).map(([key, pair]) => [key, comparisonCell(pair)])),
  change: comparisonCell(row),
  key: row.period + ':' + row.id,
})))
const leaders = computed(() => ranked.value.filter(row => row.value > 0).slice(0, 10))
const maximum = computed(() => Math.max(1, ...leaders.value.flatMap(row => [row.value, row.previous])))
watch(() => [props.period, props.start, props.end], () => { all.value = false })
</script>

<template>
  <section class="aw-performance-ranking">
    <dl v-if="categoryTotals.length" class="aw-performance-categories" aria-label="各分类计件额及月环比">
      <div v-for="item in categoryTotals" :key="item.code">
        <dt>{{ item.category }}</dt>
        <dd><strong>{{ item.amount }}</strong> <span :class="['aw-performance-trend', item.direction]">{{ item.label }}</span></dd>
      </div>
    </dl>
    <header class="aw-performance-title">
      <h3>{{ label }}排名<span v-if="leaders.length === 10"> · 前 10 名</span></h3>
      <div v-if="leaders.length" class="aw-performance-key">
        <span><i />{{ period }}</span>
        <span><i class="aw-previous" />{{ shiftPeriod(period, -1) }}</span>
      </div>
    </header>
    <div v-if="leaders.length" class="aw-performance-bars" :aria-label="label + '柱状图'" role="list">
      <div v-for="person in leaders" :key="person.id" class="aw-performance-bar" role="listitem">
        <span class="aw-performance-rank">{{ person.rank }}</span>
        <strong :title="person.name + ' · ' + person.employee">{{ person.name }}</strong>
        <div class="aw-performance-track" :title="'上期 ' + metricValue(metric, person.previous)">
          <i :style="{ width: (person.value / maximum * 100) + '%' }" />
          <b v-if="person.previous" :style="{ left: (person.previous / maximum * 100) + '%' }" />
        </div>
        <span class="aw-performance-number">{{ metricValue(metric, person.value) }}</span>
        <span :class="['aw-performance-trend', { 'is-up': person.value > person.previous, 'is-down': person.value < person.previous }]">
          {{ trend(person) }}
        </span>
      </div>
    </div>
    <p v-else class="aw-async-state">{{ period }} 暂无{{ label }}数据</p>
    <header class="aw-performance-title">
      <h3>{{ monthly ? '月度计件额明细' : '每日排名明细' }}</h3>
      <div v-if="start !== end" class="aw-performance-switch" role="group" aria-label="明细范围">
        <button type="button" :aria-pressed="!all" @click="all = false">{{ monthly ? '所选月' : '所选日' }}</button>
        <button type="button" :aria-pressed="all" @click="all = true">全部{{ monthly ? '月份' : '日期' }}</button>
      </div>
    </header>
    <WorkbenchDataGrid
      v-if="table.length"
      :key="metric + period + all"
      :columns="columns"
      :rows="table"
      row-key="key"
      :aria-label="label + '排名明细'"
      :storage-key="'performance-' + metric"
      :column-tools="false"
      :pinned-columns="['name']"
      :row-height="monthly ? 60 : 42"
      :height="450"
    >
      <template #cell="{ column, value }">
        <div v-if="column.key === 'change' || column.key.startsWith('amount:')" class="aw-performance-pair">
          <span v-if="column.key !== 'change'">{{ (value as ReturnType<typeof comparisonCell>).amount }}</span>
          <small :class="['aw-performance-trend', (value as ReturnType<typeof comparisonCell>).direction]">{{ (value as ReturnType<typeof comparisonCell>).label }}</small>
        </div>
        <strong v-else-if="column.key === 'value'">{{ metricValue(metric, Number(value)) }}</strong>
        <span v-else-if="column.key === 'previous'">{{ metricValue(metric, Number(value)) }}</span>
        <span v-else>{{ value }}</span>
      </template>
    </WorkbenchDataGrid>
    <p v-else class="aw-copy">所选时段暂无排名明细。</p>
    <p class="aw-copy">环比按同一人的{{ monthly ? '上一结算月' : '前一自然日' }}计算。上期为零、本期有产出时显示“新增”。</p>
  </section>
</template>
