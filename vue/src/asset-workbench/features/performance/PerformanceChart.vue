<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { init, use, type ECharts, type EChartsCoreOption } from 'echarts/core'
import { PieChart, RadarChart } from 'echarts/charts'
import { RadarComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { abilityLabels, type Ability } from './metrics'

use([PieChart, RadarChart, RadarComponent, TooltipComponent, CanvasRenderer])

const props = defineProps<{
  label: string
  slices?: Array<{ name: string; value: number }>
  abilities?: Ability[]
}>()
const host = ref<HTMLDivElement>()
let chart: ECharts | undefined
let observer: ResizeObserver | undefined

function draw() {
  if (!host.value || !host.value.clientWidth || !host.value.clientHeight) return
  chart ??= init(host.value)
  const style = getComputedStyle(host.value)
  const token = (name: string) => style.getPropertyValue('--aw-' + name).trim()
  const common: EChartsCoreOption = {
    color: [token('accent'), token('status-submitted'), token('ink-muted')],
    animation: false,
    textStyle: { fontFamily: style.fontFamily, color: token('ink') },
    tooltip: { trigger: 'item', renderMode: 'richText', confine: true },
  }
  const abilities = props.abilities ?? []
  if (props.slices) {
    chart.setOption({
      ...common,
      series: [{
        type: 'pie', radius: ['64%', '90%'], center: ['50%', '50%'],
        stillShowZeroSum: false, label: { show: false }, labelLine: { show: false },
        itemStyle: { borderColor: token('surface'), borderWidth: 3 },
        data: props.slices,
      }],
    }, { notMerge: true })
    return
  }
  const width = host.value.clientWidth
  chart.setOption({
    ...common,
    radar: {
      radius: Math.min(width * 0.30, host.value.clientHeight * 0.37),
      splitNumber: 4, axisNameGap: 10,
      axisName: { color: token('ink-2'), fontSize: 12 },
      indicator: abilityLabels.map((label, axis) => ({
        name: axis === 3 && width < 480 ? 'A 类及以上\n作图指数' : label,
        max: Math.max(1, ...abilities.map(series => series.values[axis])) * 1.1,
      })),
      splitArea: { areaStyle: { color: [token('surface'), token('surface-raised')] } },
      splitLine: { lineStyle: { color: token('hairline-strong') } },
      axisLine: { lineStyle: { color: token('hairline') } },
    },
    series: [{
      type: 'radar', symbolSize: 6,
      data: abilities.map(item => ({
        name: item.label,
        value: item.values.map(value => Number(value.toFixed(4))),
        areaStyle: { opacity: 0.12 }, lineStyle: { width: 2 },
      })),
    }],
  }, { notMerge: true })
}

watch(() => [props.slices, props.abilities], draw, { flush: 'post' })
onMounted(() => {
  draw()
  observer = new ResizeObserver(() => {
    chart?.resize()
    draw()
  })
  if (host.value) observer.observe(host.value)
})
onBeforeUnmount(() => {
  observer?.disconnect()
  chart?.dispose()
})
</script>

<template>
  <div ref="host" class="aw-performance-chart" role="img" :aria-label="label" />
</template>
