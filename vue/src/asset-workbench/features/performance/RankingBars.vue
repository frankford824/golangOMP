<script setup lang="ts">
import { computed } from 'vue'
import { metricLabels, metricValue, trend, type RankedScore, type RankingMetric } from './metrics'

type Leader = RankedScore & { id: number; name: string; employee: string; previous?: number }
const props = defineProps<{ leaders: Leader[]; metric: RankingMetric }>()
const maximum = computed(() => Math.max(...props.leaders.flatMap(row => [row.value, row.previous ?? 0])) || 1)
</script>

<template>
  <div class="aw-performance-bars" :aria-label="metricLabels[metric] + '柱状图'" role="list">
    <div v-for="person in leaders" :key="person.id" class="aw-performance-bar" :class="{ 'aw-performance-bar--total': person.previous === undefined }" role="listitem">
      <span class="aw-performance-rank">{{ person.rank }}</span>
      <strong :title="person.name + ' · ' + person.employee">{{ person.name }}</strong>
      <div class="aw-performance-track" :title="person.previous === undefined ? undefined : '上期 ' + metricValue(metric, person.previous)">
        <i :style="{ width: (person.value / maximum * 100) + '%' }" />
        <b v-if="person.previous" :style="{ left: (person.previous / maximum * 100) + '%' }" />
      </div>
      <span class="aw-performance-number">{{ metricValue(metric, person.value) }}</span>
      <span v-if="person.previous !== undefined" :class="['aw-performance-trend', { 'is-up': person.value > person.previous, 'is-down': person.value < person.previous }]">
        {{ trend({ value: person.value, previous: person.previous }) }}
      </span>
    </div>
  </div>
</template>
