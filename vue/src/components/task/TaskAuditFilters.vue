<template>
  <section class="audit-filters" aria-label="审核条件">
    <div class="audit-states" role="group" aria-label="审核进度">
      <button v-for="item in states" :key="item.value" type="button"
        :aria-pressed="state === item.value"
        @click="emit('change', item.value, item.value === 'claimed' ? auditorId : '')">
        {{ item.label }}<small v-if="counts">{{ item.value ? counts[item.value] || 0 : (counts.claimed || 0) + (counts.unclaimed || 0) + (counts.handover || 0) }}</small>
      </button>
    </div>
    <div v-if="!state || state === 'claimed'" class="auditor-picker">
      <span>当前审核人</span>
      <NSelect :to="false" :value="auditorId || null" :options="options"
        :loading="loading" :disabled="loading" filterable clearable
        :input-props="{ 'aria-label': '当前审核人' }" aria-label="当前审核人"
        placeholder="全部审核人" @update:value="selectAuditor">
        <template #empty>{{ options.length ? '没有匹配的审核人' : '当前没有人领取审核' }}</template>
      </NSelect>
    </div>
  </section>
</template>

<script setup lang="ts">
import { NSelect } from 'naive-ui'
import type { TaskAuditState } from '@/domain/types/task'
import { auditProgressOptions as states } from '@/domain/task-list-status-filter'

defineProps<{
  state: TaskAuditState | ''
  auditorId: string
  counts?: Record<string, number>
  options: { label: string; value: string }[]
  loading: boolean
}>()
const emit = defineEmits<{ change: [state: TaskAuditState | '', auditorId: string] }>()
function selectAuditor(value: string | null) {
  emit('change', 'claimed', value || '')
}
</script>

<style scoped>
.audit-filters {
  margin-top: 12px;
  padding: 12px;
  border-radius: 10px;
  background: rgb(var(--yb-surface-muted));
}
.audit-states {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr)) minmax(0, 1.25fr);
  border: 1px solid rgb(var(--yb-border));
  border-radius: 8px;
  overflow: hidden;
  background: rgb(var(--yb-surface));
}
.audit-states button {
  min-height: 34px;
  padding: 0 3px;
  background: transparent;
  color: rgb(var(--yb-text-secondary));
  border: 0;
  font-size: 13px;
  cursor: pointer;
}
.audit-states small { display: block; font-size: 12px; }
.audit-states button + button { border-left: 1px solid rgb(var(--yb-border)); }
.audit-states button:hover { color: rgb(var(--yb-brand)); }
.audit-states button[aria-pressed="true"] {
  background: rgb(var(--yb-brand));
  color: rgb(var(--yb-text-inverse));
  font-weight: 600;
}
.audit-states button:focus-visible { outline: 2px solid currentColor; outline-offset: -4px; }
.auditor-picker {
  margin-top: 12px;
  display: grid;
  grid-template-columns: auto minmax(0, 1fr);
  align-items: center;
  gap: 14px;
  font-size: 13px;
}
@media (max-width: 420px) {
  .audit-filters { padding: 10px; }
  .audit-states button { font-size: 12px; }
}
</style>
