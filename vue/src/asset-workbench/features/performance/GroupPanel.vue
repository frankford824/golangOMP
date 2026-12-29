<script setup lang="ts">
import { computed } from 'vue'
import type { PerformanceRow } from '@aw/shared/api/assetWorkbenchApi'
import { compareGroups, metricValue, sum, trend } from './metrics'
import PerformanceChart from './PerformanceChart.vue'

const props = defineProps<{ current: PerformanceRow[]; previous: PerformanceRow[]; monthly: boolean }>()
const groups = computed(() => compareGroups(props.current, props.previous))
const charts = computed(() => [
  {
    label: '作图量', total: metricValue('page_count', sum(props.current, 'page_count')),
    slices: groups.value.map(group => ({ name: group.label, value: group.quantity.value })),
    shares: groups.value.map(group => group.quantityShare),
  },
  {
    label: '作图指数', total: metricValue('work_index', sum(props.current, 'work_index')),
    slices: groups.value.map(group => ({ name: group.label, value: group.score.value })),
    shares: groups.value.map(group => group.scoreShare),
  },
])
const metrics = [
  { key: 'quantity', title: '作图量', metric: 'page_count' },
  { key: 'score', title: '作图指数', metric: 'work_index' },
  { key: 'average', title: '人均作图指数', metric: 'work_index' },
] as const
</script>

<template>
  <section class="aw-performance-groups">
    <div class="aw-performance-donuts">
      <section v-for="chart in charts" :key="chart.label">
        <h3>{{ chart.label }}占比</h3>
        <div class="aw-performance-pie">
          <div class="aw-performance-ring">
            <PerformanceChart v-if="chart.total !== '0'" :slices="chart.slices" :label="chart.label + '岗位占比饼图'" />
            <div class="aw-performance-center"><strong>{{ chart.total }}</strong><span>合计</span></div>
          </div>
          <div class="aw-performance-key">
            <span v-for="(group, index) in groups" :key="group.key">
              <i />{{ group.label }} <strong>{{ chart.shares[index] }}</strong>
            </span>
          </div>
        </div>
      </section>
    </div>
    <div class="aw-performance-table">
      <table aria-label="岗位指标和环比">
        <thead>
          <tr>
            <th scope="col">岗位</th>
            <th scope="col">作图人数</th>
            <template v-for="item in metrics" :key="item.key">
              <th scope="col">{{ item.title }}</th>
              <th v-if="item.key !== 'average'" scope="col">{{ item.title }}占比</th>
              <th scope="col">{{ monthly ? '月环比' : '日环比' }}</th>
            </template>
          </tr>
        </thead>
        <tbody>
          <tr v-for="group in groups" :key="group.key">
            <th scope="row">{{ group.label }}</th>
            <td>{{ group.count }}</td>
            <template v-for="item in metrics" :key="item.key">
              <td>{{ metricValue(item.metric, group[item.key].value) }}</td>
              <td v-if="item.key !== 'average'">{{ item.key === 'quantity' ? group.quantityShare : group.scoreShare }}</td>
              <td :class="['aw-performance-trend', { 'is-up': group[item.key].value > group[item.key].previous, 'is-down': group[item.key].value < group[item.key].previous }]">
                {{ trend(group[item.key]) }}
              </td>
            </template>
          </tr>
        </tbody>
      </table>
    </div>
    <p class="aw-copy">人均作图指数按本期有计件作品的人数计算。环比对比{{ monthly ? '上一个结算月' : '前一个自然日' }}。</p>
  </section>
</template>
