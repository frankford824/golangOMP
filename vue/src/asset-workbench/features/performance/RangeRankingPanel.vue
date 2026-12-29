<script setup lang="ts">
import { computed } from 'vue'
import type { PerformanceRow } from '@aw/shared/api/assetWorkbenchApi'
import RankingBars from './RankingBars.vue'
import { metricLabels, metricValue, rangeMetrics, rankRange, workerLabels, type RankingMetric, type WorkerFilter } from './metrics'

const props = defineProps<{ totals: PerformanceRow[]; metric: RankingMetric; canViewPay: boolean; worker: WorkerFilter }>()
const workerLabel = computed(() => props.worker === 'all' ? '' : workerLabels[props.worker])
const metrics = computed(() => rangeMetrics(props.canViewPay))
const ranked = computed(() => rankRange(props.totals, props.metric, props.canViewPay))
const leaders = computed(() => ranked.value.slice(0, 10))
</script>

<template>
  <section v-if="ranked.length" class="aw-performance-ranking">
    <h3><span v-if="workerLabel">{{ workerLabel }} · </span>总{{ metricLabels[metric] }}排名<span v-if="ranked.length > leaders.length"> · 前 10 人</span></h3>
    <RankingBars :leaders="leaders" :metric="metric" />
    <header class="aw-performance-title">
      <h3>人员汇总明细</h3>
      <span class="aw-copy">各项独立排名，数值相同并列。</span>
    </header>
    <div :key="metric" class="aw-performance-table aw-performance-range">
      <table aria-label="区间汇总排名明细">
        <thead>
          <tr>
            <th scope="col">姓名</th>
            <th scope="col">工号</th>
            <th scope="col">岗位</th>
            <th v-for="key in metrics" :key="key" scope="col" :aria-sort="key === metric ? 'descending' : undefined">
              总{{ metricLabels[key] }} / 排名{{ key === metric ? ' ↓' : '' }}
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="row in ranked" :key="row.id">
            <th scope="row">{{ row.name }}</th>
            <td>{{ row.employee }}</td>
            <td>{{ row.job }}</td>
            <td v-for="key in metrics" :key="key" class="aw-performance-score" :class="{ 'is-selected': key === metric }">
              <span>总{{ metricLabels[key] }}</span>
              {{ metricValue(key, row.scores[key].value) }}
              <small>第 {{ row.scores[key].rank }} 名</small>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
  <p v-else class="aw-async-state">所选日期区间内暂无{{ workerLabel }}作图记录。</p>
</template>
