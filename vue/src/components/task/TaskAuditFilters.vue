<template>
  <div class="audit-filters">
    <div class="audit-states" role="group" aria-label="审核进度">
      <span>审核进度</span>
      <button v-for="item in states" :key="item.value" type="button"
        :aria-pressed="state === item.value" @click="emit('change', item.value, '')">
        {{ item.label }}
      </button>
    </div>
    <div class="auditor-picker">
      <span>当前审核人</span>
      <BaseSelect
        class="auditor-select"
        :model-value="auditorId"
        :options="auditorOptions"
        :disabled="loading"
        :value-label="auditorId ? '审核人 ' + auditorId : undefined"
        :placeholder="loading ? '加载中…' : '全部审核人'"
        :empty-text="auditorOptions.length ? '没有匹配的审核人' : '当前没有人领取审核'"
        filter-placeholder="搜索审核人"
        clearable filterable
        @update:model-value="selectAuditor"
      />
      <button v-if="loadError" class="retry" type="button" @click="loadFilterOptions">重新加载审核人</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import BaseSelect from '@/components/base/BaseSelect.vue'
import { useTaskFilterOptions } from '@/composables/useTaskFilterOptions'
import type { TaskAuditState } from '@/domain/types/task'

defineProps<{ state: TaskAuditState | ''; auditorId: string }>()
const emit = defineEmits<{ change: [state: TaskAuditState | '', auditorId: string] }>()
const { auditorOptions, loading, loadError, loadFilterOptions } = useTaskFilterOptions(false)
defineExpose({ refresh: loadFilterOptions })
const states = [
  { label: '全部审核', value: '' },
  { label: '待领取', value: 'unclaimed' },
  { label: '审核中', value: 'claimed' },
  { label: '交班待接手', value: 'handover' },
] as const

function selectAuditor(value: string | number) {
  emit('change', 'claimed', String(value))
}
</script>

<style scoped>
.audit-filters, .audit-states, .auditor-picker {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  color: rgb(var(--yb-text-muted));
  font-size: 13px;
}
.audit-filters { gap: 8px 24px; padding: 4px 0 8px; }
.audit-states { gap: 4px; }
.audit-states > span, .auditor-picker > span { font-weight: 600; margin-right: 8px; }
.audit-states button, .retry {
  background: transparent;
  border: 1px solid transparent;
  border-radius: 8px;
  padding: 5px 12px;
  color: inherit;
  font: inherit;
  cursor: pointer;
}
.audit-states button:hover { background: rgb(var(--yb-surface-muted)); }
.audit-states button[aria-pressed="true"] {
  color: rgb(var(--yb-brand-strong));
  background: rgb(var(--yb-brand-soft));
  border-color: rgb(var(--yb-brand-border));
  font-weight: 600;
}
.audit-states button:focus-visible, .retry:focus-visible { outline: 2px solid rgb(var(--yb-brand)); }
.auditor-select { width: 12rem; }
.auditor-select :deep(.base-select-control) { height: 36px; }
.retry { color: rgb(var(--yb-brand-strong)); }
@media (max-width: 720px) {
  .audit-states button { padding-inline: 7px; }
  .auditor-picker { width: 100%; }
  .auditor-select { flex: 1; min-width: 9rem; }
}
</style>
