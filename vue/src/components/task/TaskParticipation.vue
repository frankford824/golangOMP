<template>
  <div v-if="groups.length" class="participation" aria-label="关联原因">
    <div v-for="group in groups" :key="group.id" class="person-line">
      <strong>{{ group.name }}</strong>
      <span>{{ (expanded ? group.labels : group.labels.slice(0, 2)).join('、') }}</span>
      <button v-if="group.labels.length > 2 && !full" type="button" data-card-no-nav
        :aria-expanded="expanded" @click.stop="showAll = !showAll" @keydown.stop>
        {{ expanded ? '收起' : '另有 ' + (group.labels.length - 2) + ' 项' }}
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import type { Task } from '@/domain/types/task'
import { reasonLabels } from '@/domain/task-list-status-filter'

const props = defineProps<{
  task: Task
  personName?: (id: string) => string
  full?: boolean
}>()
const showAll = ref(false)
const expanded = computed(() => props.full || showAll.value)
watch(() => props.task.personMatches, () => { showAll.value = false })
const groups = computed(() => (props.task.personMatches ?? []).flatMap(match => {
  const id = String(match.person_id)
  const reasons = [...new Set(match.reasons)]
  // Give different activities the two visible slots before repeating the review outcome.
  if (reasons.includes('custom_review') && reasons.length > 2) {
    const outcome = (code: string) => Number(code === 'approved' || code === 'returned')
    reasons.sort((a, b) => outcome(a) - outcome(b))
  }
  const labels = reasons.map(reason => reasonLabels[reason]).filter(Boolean)
  return labels.length ? [{ id, name: props.personName?.(id) || '#' + id, labels }] : []
}))
</script>

<style scoped>
.participation {
  color: rgb(var(--yb-text));
  font-size: 12px;
  line-height: 1.6;
  background: rgb(var(--yb-brand-soft));
  padding: 5px 8px;
  margin-block: 2px;
  border-radius: 6px;
  white-space: normal;
  overflow-wrap: anywhere;
}
.person-line strong { font-weight: 600; margin-right: 6px; }
.person-line button { padding: 0 3px; margin-left: 4px; color: rgb(var(--yb-brand-strong)); font: inherit; cursor: pointer; }
.person-line button:hover { text-decoration: underline; }
</style>
