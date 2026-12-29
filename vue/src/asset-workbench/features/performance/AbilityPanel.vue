<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { PerformanceRow } from '@aw/shared/api/assetWorkbenchApi'
import { abilityAverage, abilityLabels, metricValue, workerGroup, workerLabels, type Ability } from './metrics'
import PerformanceChart from './PerformanceChart.vue'

const props = defineProps<{ rows: PerformanceRow[]; threshold: number }>()
const group = ref<'both' | 'fulltime' | 'parttime'>('both')
const person = ref<number>()
const candidates = computed(() => props.rows.filter(row => workerGroup(row) === group.value)
  .sort((a, b) => b.work_index - a.work_index || a.payee_user_id - b.payee_user_id))
watch(candidates, rows => {
  if (!rows.some(row => row.payee_user_id === person.value)) person.value = rows[0]?.payee_user_id
}, { immediate: true })
const series = computed(() => {
  const lines: Ability[] = []
  if (group.value === 'both') {
    for (const key of ['fulltime', 'parttime'] as const) {
      const average = abilityAverage(props.rows, key)
      if (average) lines.push(average)
    }
  } else {
    const selected = candidates.value.find(row => row.payee_user_id === person.value)
    if (selected) {
      lines.push({ label: selected.name, values: [selected.page_count, selected.work_index, selected.error_count, selected.advanced_index] })
    }
    const average = abilityAverage(props.rows, group.value)
    if (average) lines.push(average)
  }
  return lines
})
</script>

<template>
  <section class="aw-performance-ability">
    <div class="aw-performance-title">
      <div class="aw-performance-switch" role="group" aria-label="雷达图对比">
        <button type="button" :aria-pressed="group === 'both'" @click="group = 'both'">岗位人均</button>
        <button v-for="key in (['fulltime', 'parttime'] as const)" :key="key" type="button" :aria-pressed="group === key" @click="group = key">
          {{ workerLabels[key] }}个人
        </button>
      </div>
      <select v-if="group !== 'both' && candidates.length" v-model="person" aria-label="选择对比人员">
        <option v-for="row in candidates" :key="row.payee_user_id" :value="row.payee_user_id">{{ row.name }} · {{ row.employee_no }}</option>
      </select>
    </div>
    <div v-if="series.length" class="aw-performance-radar">
      <div>
        <PerformanceChart :abilities="series" label="月度能力雷达图" />
        <div class="aw-performance-key">
          <span v-for="(line, i) in series" :key="i"><i />{{ line.label }}</span>
        </div>
      </div>
      <div>
        <div class="aw-performance-table">
          <table aria-label="月度能力明细">
            <thead>
              <tr><th scope="col">指标</th><th v-for="(line, index) in series" :key="index" scope="col">{{ line.label }}</th></tr>
            </thead>
            <tbody>
              <tr v-for="(label, index) in abilityLabels" :key="label">
                <th scope="row">{{ label }}</th>
                <td v-for="(line, lineIndex) in series" :key="lineIndex">{{ metricValue('work_index', line.values[index]) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p class="aw-copy">按当月有计件作品的人员计算岗位人均值。各轴独立缩放，出错量越小越好。A 类及以上按难度系数 ≥ {{ threshold }} 计算。</p>
      </div>
    </div>
    <p v-else class="aw-async-state">本月暂无该岗位数据</p>
  </section>
</template>
