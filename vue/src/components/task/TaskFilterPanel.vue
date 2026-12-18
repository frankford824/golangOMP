<template>
  <section class="filter-panel" aria-labelledby="task-filter-title">
    <header class="filter-heading">
      <h2 id="task-filter-title"><SlidersHorizontal :size="19" aria-hidden="true" />高级筛选</h2>
      <button type="button" aria-label="关闭筛选" @click="emit('close')"><X :size="20" /></button>
    </header>
    <NForm label-placement="top" size="medium" :show-feedback="false" class="filter-form" @submit.prevent="apply">
      <div class="filter-scroll">
        <section class="node-section">
          <div class="node-heading">
            <h3>当前节点</h3>
            <button type="button" class="multi-mode" :aria-pressed="multi" @click="toggleMulti">
              <ListChecks :size="15" aria-hidden="true" />多选
            </button>
            <button type="button" class="any-node" :aria-pressed="!draft.status.length" @click="clearNode">不限</button>
          </div>
          <div class="status-options" role="group" aria-label="当前节点">
            <button v-for="node in nodes" :key="node" type="button" class="status-option"
              :aria-pressed="isSelected(node)" @click="selectNode(node)">
              {{ taskNodeLabels[node] }}
            </button>
          </div>
          <TaskAuditFilters v-if="onlyAudit" :state="progress" :auditor-id="reviewer"
            :options="reviewerOptions" :loading="optionsLoading" @change="selectAudit" />
          <p v-else-if="multi && draft.status.includes('PendingAudit')" class="multi-hint">单独选择「审核」可细分审核进度和当前审核人。</p>
        </section>
        <section class="filter-section">
          <h3>任务属性</h3>
          <NFormItem label="任务分组"><NSelect :to="false" :value="draft.taskCategory || null" clearable aria-label="任务分组" :input-props="{ 'aria-label': '任务分组' }" placeholder="全部分组" :options="taskCategoryOptions" @update:value="patch({ taskCategory: String($event || '') })" /></NFormItem>
          <NFormItem label="任务类型"><NSelect :to="false" :value="draft.taskType || null" clearable aria-label="任务类型" :input-props="{ 'aria-label': '任务类型' }" placeholder="全部类型" :options="availableTypes" @update:value="patch({ taskType: String($event || '') })" /></NFormItem>
          <NFormItem label="优先级"><NSelect :to="false" :value="draft.priority || null" clearable aria-label="优先级" :input-props="{ 'aria-label': '优先级' }" placeholder="全部" :options="priorityOptions" @update:value="patch({ priority: String($event || '') })" /></NFormItem>
          <NFormItem label="截止情况"><NCheckbox :checked="draft.overdueOnly" @update:checked="patch({ overdueOnly: !!$event })">仅看已逾期</NCheckbox></NFormItem>
        </section>

        <section v-if="optionsLoading || optionsLoadError || !hasLoadedOptions" class="options-status" :class="{ 'is-error': Boolean(optionsLoadError) }" role="status">
          <span v-if="optionsLoading">正在加载部门、团队和人员候选…</span>
          <template v-else-if="optionsLoadError">
            <span>{{ optionsLoadError }}，部门、团队和人员暂时选不了。</span>
            <button type="button" @click="loadFilterOptions">重新加载</button>
          </template>
          <span v-else>没有可选的部门、团队或人员，可能是你的可见范围内还没有相关任务。</span>
        </section>

        <section class="filter-section">
          <h3>组织与人员</h3>
          <NFormItem label="归属部门"><NSelect :to="false" :value="draft.ownerDepartment || null" clearable filterable aria-label="归属部门" :input-props="{ 'aria-label': '归属部门' }" placeholder="全部部门" :options="departmentSelectOptions" @update:value="onOwnerDepartmentChange(String($event || ''))" /></NFormItem>
          <NFormItem label="归属团队"><NSelect :to="false" :value="draft.ownerOrgTeam || null" clearable filterable aria-label="归属团队" :input-props="{ 'aria-label': '归属团队' }" placeholder="全部团队" :options="teamSelectOptions" @update:value="patch({ ownerOrgTeam: String($event || '') })" /></NFormItem>
          <NFormItem label="创建人"><NSelect :to="false" :value="draft.creatorId || null" clearable filterable aria-label="创建人" :input-props="{ 'aria-label': '创建人' }" placeholder="选择创建人" :options="creatorSelectOptions" @update:value="patch({ creatorId: String($event || '') })" /></NFormItem>
          <NFormItem label="设计师 / 执行人"><NSelect :to="false" :value="draft.assigneeId || null" clearable filterable aria-label="设计师或执行人" :input-props="{ 'aria-label': '设计师或执行人' }" placeholder="选择人员" :options="assigneeSelectOptions" @update:value="patch({ assigneeId: String($event || '') })" /></NFormItem>
        </section>

        <section class="filter-section">
          <h3>创建时间</h3>
          <NFormItem label="开始日期"><NDatePicker :to="false" :value="dateFromMs" type="date" placeholder="选择日期" clearable class="w-full" @update:value="onDateFrom" /></NFormItem>
          <NFormItem label="结束日期"><NDatePicker :to="false" :value="dateToMs" type="date" placeholder="选择日期" clearable class="w-full" @update:value="onDateTo" /></NFormItem>
        </section>

        <section class="filter-section keyword-section">
          <NFormItem label="关键词" class="wide"><NInput :value="draftKeyword" clearable placeholder="任务号、SKU、任务名称" @update:value="draftKeyword = $event || ''" /></NFormItem>
        </section>
      </div>
      <footer class="filter-actions"><button type="button" @click="reset">重置</button><button type="button" class="apply-filter" @click="apply">应用筛选</button></footer>
    </NForm>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { NCheckbox, NDatePicker, NForm, NFormItem, NInput, NSelect } from 'naive-ui'
import { SlidersHorizontal, ListChecks, X } from 'lucide-vue-next'
import TaskAuditFilters from './TaskAuditFilters.vue'
import { taskNodeLabels, taskTypeOptions, type ProcessingStage } from '@/domain/task-list-status-filter'
import type { ActiveTaskStatus as TaskStatus, TaskAuditState } from '@/domain/types/task'
import { useTaskFilterOptions } from '@/composables/useTaskFilterOptions'
import { TASK_PRIORITY_OPTIONS } from '@/domain/task-priority'

export interface TaskListFilters { status: TaskStatus[]; taskCategory: string; taskType: string; priority: string; creatorId: string; assigneeId: string; dateFrom: string; dateTo: string; overdueOnly: boolean; ownerDepartment: string; ownerOrgTeam: string }
const emptyFilters = (): TaskListFilters => ({ status: [], taskCategory: '', taskType: '', priority: '', creatorId: '', assigneeId: '', dateFrom: '', dateTo: '', overdueOnly: false, ownerDepartment: '', ownerOrgTeam: '' })
export interface NodeFilters {
  stage: ProcessingStage
  progress: TaskAuditState | ''
  reviewer: string
  reviewerLabel?: string
}
const props = withDefaults(defineProps<{
  filters: TaskListFilters
  keyword?: string
  node?: NodeFilters
  mine?: boolean
}>(), { keyword: '' })
const emit = defineEmits<{ apply: [TaskListFilters, string, NodeFilters]; reset: [TaskListFilters, string]; close: [] }>()
const cloneFilters = (filters: TaskListFilters): TaskListFilters => ({ ...filters, status: [...filters.status] })
const draft = reactive<TaskListFilters>(cloneFilters(props.filters))
const draftKeyword = ref(props.keyword)
function patch(partial: Partial<TaskListFilters>) { Object.assign(draft, partial) }
type NodeKey = keyof typeof taskNodeLabels
const stage = ref<ProcessingStage>(props.node?.stage || '')
const progress = ref<TaskAuditState | ''>(props.node?.progress || '')
const reviewer = ref(props.node?.reviewer || '')
const multi = ref(draft.status.length > 1 || (draft.status.includes('InProgress') && !stage.value))
const nodes = computed(() => (Object.keys(taskNodeLabels) as NodeKey[]).filter(node => {
  if (node === 'Completed' && props.mine && !draft.status.includes('Completed')) return false
  if (multi.value) return node !== 'design' && node !== 'retouch'
  return node !== 'InProgress'
}))
const onlyAudit = computed(() => draft.status.length === 1 && draft.status[0] === 'PendingAudit')
const availableTypes = computed(() => taskTypeOptions.filter(option => {
  if (stage.value === 'design') return ['ORIGINAL_PRODUCT_DEV', 'NEW_PRODUCT_DEV'].includes(option.value)
  if (stage.value === 'retouch') return option.value === 'RETOUCH_TASK'
  if (onlyAudit.value) return !['RETOUCH_TASK', 'SKU_PLANNING'].includes(option.value)
  return true
}))
function selectAudit(state: TaskAuditState | '', id: string) {
  progress.value = state
  reviewer.value = id
}
function isSelected(node: NodeKey) {
  if (node === 'design' || node === 'retouch') return stage.value === node
  return draft.status.includes(node)
}
function clearNode() {
  draft.status = []
  stage.value = ''
  selectAudit('', '')
}
function toggleMulti() {
  multi.value = !multi.value
  if (!multi.value && (draft.status.length > 1 || draft.status.includes('InProgress'))) clearNode()
  if (multi.value) stage.value = ''
}
function selectNode(node: NodeKey) {
  const wasSelected = isSelected(node)
  const processing = node === 'design' || node === 'retouch'
  const status: TaskStatus = processing ? 'InProgress' : node
  if (multi.value) {
    draft.status = wasSelected ? draft.status.filter(item => item !== status) : [...draft.status, status]
  } else {
    draft.status = wasSelected ? [] : [status]
  }
  stage.value = processing && !wasSelected ? node : ''
  if (!onlyAudit.value) selectAudit('', '')
  if (draft.taskType && !availableTypes.value.some(item => item.value === draft.taskType)) draft.taskType = ''
}
function onOwnerDepartmentChange(value: string) { patch({ ownerDepartment: value, ownerOrgTeam: '' }) }
function parseDateMs(value: string): number | null { if (!value) return null; const ms = Date.parse(value.includes('T') ? value : `${value}T00:00:00`); return Number.isFinite(ms) ? ms : null }
function formatDate(ms: number | null): string { if (ms == null) return ''; const date = new Date(ms); return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}` }
const dateFromMs = computed(() => parseDateMs(draft.dateFrom))
const dateToMs = computed(() => parseDateMs(draft.dateTo))
function onDateFrom(value: number | null) { patch({ dateFrom: formatDate(value) }) }
function onDateTo(value: number | null) { patch({ dateTo: formatDate(value) }) }
const taskCategoryOptions = [{ label: '常规任务', value: 'normal' }, { label: '定制任务', value: 'customization' }]
const priorityOptions = [...TASK_PRIORITY_OPTIONS]
const {
  creatorOptions,
  auditorOptions,
  assigneeOptions,
  ownerDepartmentOptions,
  ownerTeamOptions,
  loadFilterOptions,
  loadError: optionsLoadError,
  loading: optionsLoading,
} = useTaskFilterOptions(true, '全部', () => draft.ownerDepartment ?? '')
const reviewerOptions = computed(() => {
  const options = auditorOptions.value.map(item => ({ value: String(item.value), label: item.label }))
  if (reviewer.value && !options.some(item => item.value === reviewer.value)) {
    options.push({ value: reviewer.value, label: props.node?.reviewerLabel || '审核人 #' + reviewer.value })
  }
  return options
})
const departmentSelectOptions = computed(() => ownerDepartmentOptions.value.map((item) => ({ label: item.label, value: item.value })))
const teamSelectOptions = computed(() => ownerTeamOptions.value.map((item) => ({ label: item.label, value: item.value })))
const creatorSelectOptions = computed(() => creatorOptions.value.filter((item) => item.value).map((item) => ({ label: item.label, value: item.value })))
const assigneeSelectOptions = computed(() => assigneeOptions.value.filter((item) => item.value).map((item) => ({ label: item.label, value: item.value })))
// 接口成功但返回空数组时下拉同样是空的，必须和「加载失败」分开告诉用户，否则只能看到空白。
const hasLoadedOptions = computed(() => Boolean(
  departmentSelectOptions.value.length
  || teamSelectOptions.value.length
  || creatorSelectOptions.value.length
  || assigneeSelectOptions.value.length
  || reviewerOptions.value.length,
))
function apply() {
  emit('apply', cloneFilters(draft), draftKeyword.value.trim(), {
    stage: stage.value,
    progress: onlyAudit.value ? progress.value : '',
    reviewer: onlyAudit.value ? reviewer.value : '',
    reviewerLabel: reviewerOptions.value.find(option => option.value === reviewer.value)?.label,
  })
}
function reset() {
  clearNode()
  multi.value = false
  const next = emptyFilters()
  Object.assign(draft, next)
  draftKeyword.value = ''
  emit('reset', next, '')
}
</script>

<style scoped>
.filter-panel {
  height: 100%;
  display: grid;
  grid-template-rows: auto minmax(0, 1fr);
  background: rgb(var(--yb-surface));
  color: rgb(var(--yb-text));
  --gutter: 24px;
}
.filter-heading, .filter-actions, .node-heading, h2, .multi-mode { display: flex; align-items: center; }
.filter-heading { justify-content: space-between; padding: 16px var(--gutter); border-bottom: 1px solid rgb(var(--yb-border)); }
h2 { gap: 10px; font-size: 19px; font-weight: 680; margin: 0; }
h2 svg { color: rgb(var(--yb-brand)); }
h3 { font-size: 14px; font-weight: 650; margin: 0; line-height: 22px; }
button { font: inherit; cursor: pointer; background: transparent; color: inherit; border: 0; }
button:focus-visible { outline: 2px solid rgb(var(--yb-brand)); outline-offset: 2px; }
.filter-heading button { display: grid; place-items: center; width: 34px; height: 34px; border-radius: 8px; color: rgb(var(--yb-text-secondary)); }
.filter-heading button:hover { background: rgb(var(--yb-surface-muted)); }
.filter-form { min-height: 0; display: grid; grid-template-rows: minmax(0, 1fr) auto; }
.filter-scroll { min-height: 0; overflow: auto; overscroll-behavior: contain; }
.node-section, .filter-section { padding: 16px 0; margin-inline: var(--gutter); border-bottom: 1px solid rgb(var(--yb-border)); }
.node-heading { gap: 12px; margin-bottom: 12px; }
.node-heading h3 { margin-right: auto; }
.node-heading button { font-size: 12px; color: rgb(var(--yb-text-secondary)); padding: 3px 0; }
.node-heading button[aria-pressed="true"], .node-heading button:hover { color: rgb(var(--yb-brand)); font-weight: 600; }
.multi-mode { gap: 4px; }
.node-heading .any-node { padding-left: 12px; border-left: 1px solid rgb(var(--yb-border)); }
.status-options { display: grid; grid-template-columns: repeat(5, minmax(0, 1fr)); gap: 8px; }
.status-option {
  min-height: 36px;
  border: 1px solid rgb(var(--yb-border));
  border-radius: 8px;
  font-size: 13px;
  padding: 0 3px;
  color: rgb(var(--yb-text-secondary));
}
.status-option:hover { border-color: rgb(var(--yb-brand-border)); color: rgb(var(--yb-brand)); }
.status-option[aria-pressed="true"] {
  border-color: rgb(var(--yb-brand));
  background: rgb(var(--yb-brand-soft));
  color: rgb(var(--yb-brand-strong));
  font-weight: 650;
}
.multi-hint, .options-status { font-size: 12px; color: rgb(var(--yb-text-muted)); margin: 10px 0 0; }
.filter-section { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 10px 16px; }
.filter-section h3, .wide { grid-column: 1 / -1; }
.filter-section :deep(.n-form-item-label) { font-size: 13px; color: rgb(var(--yb-text-secondary)); padding-bottom: 6px; }
.filter-section :deep(.n-form-item), .filter-section :deep(.n-form-item-blank) { min-width: 0; }
.filter-panel :deep(.n-base-selection), .filter-panel :deep(.n-input) { --n-border-radius: 7px !important; }
.options-status { margin-inline: var(--gutter); }
.options-status.is-error { color: rgb(var(--yb-danger-text)); }
.options-status button { color: rgb(var(--yb-brand)); }
.w-full { width: 100%; }
.keyword-section { border: 0; }
.filter-actions { justify-content: flex-end; gap: 12px; padding: 14px var(--gutter) max(14px, env(safe-area-inset-bottom)); border-top: 1px solid rgb(var(--yb-border)); }
.filter-actions button { min-height: 38px; padding: 0 22px; border: 1px solid rgb(var(--yb-border)); border-radius: 8px; font-size: 14px; }
.filter-actions .apply-filter { border-color: rgb(var(--yb-brand)); background: rgb(var(--yb-brand)); color: rgb(var(--yb-text-inverse)); font-weight: 600; }
@media (max-width: 520px) {
  .filter-panel { --gutter: 16px; }
  .filter-heading { padding-block: 12px; }
  .status-options { gap: 6px; }
  .filter-section { gap: 12px 10px; }
  .filter-actions .apply-filter { flex: 1; }
  .filter-panel :deep(.n-base-selection), .filter-panel :deep(.n-input) { --n-font-size: 13px !important; }
}
@media (max-width: 359px) {
  .filter-section { grid-template-columns: minmax(0, 1fr); }
  .status-option { font-size: 12px; }
}
</style>
