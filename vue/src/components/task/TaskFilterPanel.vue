<template>
  <section class="filter-panel" aria-labelledby="task-filter-title">
    <header class="filter-heading">
      <h2 id="task-filter-title"><SlidersHorizontal :size="19" aria-hidden="true" />高级筛选</h2>
      <button type="button" aria-label="关闭筛选" @click="emit('close')"><X :size="20" /></button>
    </header>
    <NForm label-placement="top" size="medium" :show-feedback="false" class="filter-form" @submit.prevent="apply">
      <div class="filter-scroll">
        <section class="filter-section people-section">
          <h3>按人员查任务</h3>
          <NFormItem label="人员">
            <NSelect :to="false" :value="draft.personId || null" clearable filterable aria-label="人员"
              :input-props="{ 'aria-label': '人员' }" placeholder="搜索姓名" :options="participantOptions"
              :loading="optionsLoading" @update:value="changePerson($event)" />
          </NFormItem>
          <NFormItem label="参与方式">
            <NSelect :to="false" :value="draft.personRole || 'related'" aria-label="参与方式"
              filterable :input-props="{ 'aria-label': '参与方式' }" :options="personRoleGroups" @update:value="patch({ personRole: String($event) })" />
          </NFormItem>
          <p v-if="roleHint" class="wide help">{{ roleHint }}</p>
        </section>
        <section class="node-section">
          <div class="node-heading">
            <h3>当前节点</h3>
            <button type="button" class="multi-mode" :aria-pressed="multi" @click="toggleMulti">
              <ListChecks :size="15" aria-hidden="true" />多选
            </button>
            <button type="button" class="any-node" :aria-pressed="!draft.status.length && !draft.nodes?.length" @click="clearNode">不限<span v-if="counts && !scopeHint">（{{ counts.total }}）</span></button>
          </div>
          <div class="status-options" role="group" aria-label="当前节点">
            <button v-for="node in nodes" :key="node" type="button" class="status-option"
              :aria-pressed="isSelected(node)" @click="selectNode(node)">
              {{ nodeLabel(node) }}<small v-if="counts">{{ countFor(node) }}</small>
            </button>
          </div>
          <TaskAuditFilters v-if="onlyAudit" :state="progress" :auditor-id="reviewer" :counts="counts"
            :options="reviewerOptions" :loading="optionsLoading" @change="selectAudit" />
          <p v-if="scopeHint" class="help">{{ scopeHint }}</p>
          <p v-if="multi" class="help">符合其中一个节点就会显示。</p>
          <p v-if="reviewer" class="help">{{ draft.personId ? '跨节点查询请先清除当前审核人。' : '点击多选可改查该人的当前待处理任务。' }}</p>
          <p v-if="notice" class="help" role="status">{{ notice }}</p>
          <p v-if="countsError" class="help" role="status">节点数量暂不可用，仍可筛选。</p>
          <p v-else-if="countsLoading" class="help" role="status">正在统计各节点…</p>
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
          <h3>部门与人员</h3>
          <p class="wide help">只查某个人的所有任务，选上方的姓名即可。</p>
          <NFormItem label="归属部门"><NSelect :to="false" :value="draft.ownerDepartment || null" clearable filterable aria-label="归属部门" :input-props="{ 'aria-label': '归属部门' }" placeholder="全部部门" :options="departmentSelectOptions" @update:value="onOwnerDepartmentChange(String($event || ''))" /></NFormItem>
          <NFormItem label="归属团队"><NSelect :to="false" :value="draft.ownerOrgTeam || null" clearable filterable aria-label="归属团队" :input-props="{ 'aria-label': '归属团队' }" placeholder="全部团队" :options="teamSelectOptions" @update:value="patch({ ownerOrgTeam: String($event || '') })" /></NFormItem>
          <NFormItem label="创建人"><NSelect :to="false" :value="draft.creatorId || null" clearable filterable aria-label="创建人" :input-props="{ 'aria-label': '创建人' }" placeholder="选择创建人" :options="creatorSelectOptions" @update:value="patch({ creatorId: String($event || '') })" /></NFormItem>
          <NFormItem label="设计或修图"><NSelect :to="false" :value="draft.assigneeId || null" clearable filterable aria-label="负责设计或修图" :input-props="{ 'aria-label': '负责设计或修图' }" placeholder="选择人员" :options="assigneeSelectOptions" @update:value="patch({ assigneeId: String($event || '') })" /></NFormItem>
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
      <p v-if="conflict" class="conflict" role="alert">{{ conflict }}</p>
      <footer class="filter-actions"><button type="button" @click="reset">重置</button><button type="button" class="apply-filter" :disabled="!!conflict" @click="apply">应用筛选</button></footer>
    </NForm>
  </section>
</template>

<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { NCheckbox, NDatePicker, NForm, NFormItem, NInput, NSelect } from 'naive-ui'
import { SlidersHorizontal, ListChecks, X } from 'lucide-vue-next'
import TaskAuditFilters from './TaskAuditFilters.vue'
import { taskNodeLabels, terminalNodes, preciseNodeLabels, auditNodes, personRoleGroups, taskTypeOptions, type ProcessingStage } from '@/domain/task-list-status-filter'
import type { ActiveTaskStatus as TaskStatus, TaskAuditState } from '@/domain/types/task'
import { useTaskFilterOptions } from '@/composables/useTaskFilterOptions'
import type { TaskListParams } from '@/services/apiTypes'
import { tasksApi } from '@/services/api/tasksApi'
import { TASK_PRIORITY_OPTIONS } from '@/domain/task-priority'

export interface TaskListFilters { personId?: string; personRole?: string; nodes?: string[]; status: TaskStatus[]; taskCategory: string; taskType: string; priority: string; creatorId: string; assigneeId: string; dateFrom: string; dateTo: string; overdueOnly: boolean; ownerDepartment: string; ownerOrgTeam: string }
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
  pool?: boolean
  scopeHint?: string
  options?: ReturnType<typeof useTaskFilterOptions>
  countParams?: (filters: TaskListFilters, keyword: string, reviewer: string) => TaskListParams
}>(), { keyword: '' })
const emit = defineEmits<{ apply: [TaskListFilters, string, NodeFilters]; reset: [TaskListFilters, string]; close: [] }>()
const cloneFilters = (filters: TaskListFilters): TaskListFilters => ({ ...filters, status: [...filters.status], nodes: [...filters.nodes ?? []] })
const draft = reactive<TaskListFilters>(cloneFilters(props.filters))
const draftKeyword = ref(props.keyword)
function patch(partial: Partial<TaskListFilters>) { Object.assign(draft, partial) }
type NodeKey = keyof typeof taskNodeLabels
const stage = ref<ProcessingStage>(props.node?.stage || '')
const progress = ref<TaskAuditState | ''>(props.node?.progress || '')
const reviewer = ref(props.node?.reviewer || '')
const notice = ref('')
const multi = ref(!!draft.nodes?.length || draft.status.length > 1 || (draft.status.includes('InProgress') && !stage.value))
const counts = ref<Record<string, number>>()
const countsError = ref(false)
const countsLoading = ref(false)
const roleHint = computed(() => {
  switch (draft.personRole) {
    case 'handler': return '查看现在需要这个人处理的任务。'
    case 'auditor': return '只看已领取且还在审核的任务。'
    case 'audit_history': return '包括领过、审过或交接过的审核任务。'
    case 'custom_review': return '包括旧版定制审核的通过和打回记录。'
    case 'handover_from': case 'handover_to': return '待接手的任务只看这次交班。'
    case 'designer': return '按任务上记录的设计师查，不包括代交文件。'
    case 'submitted': return '按实际提交设计的账号查。'
    case 'uploaded': return '只算上传成功的文件，不含自动生成的预览图。'
    case 'post_close': return '包括结单后补传的文件。'
    case 'updated': return '包括改资料、改参考图、删文件和维护成本。'
    case undefined: case 'related': return '按姓名查看参与过的任务，同一条只算一次。'
    default: return ''
  }
})
const nodes = computed(() => {
  const keys = multi.value ? Object.keys(preciseNodeLabels) : Object.keys(taskNodeLabels).filter(k => k !== 'InProgress')
  if (!multi.value && counts.value?.other) keys.push('other')
  return keys.filter(node => !(props.mine && terminalNodes.includes(node))
    && (node !== 'other' || !!counts.value?.other || draft.nodes?.includes('other')))
})
function nodeLabel(key: string) { return preciseNodeLabels[key] || taskNodeLabels[key as NodeKey] }
function countFor(key: string) {
  return key === 'PendingAudit' ? auditNodes.reduce((n, k) => n + (counts.value?.[k] || 0), 0) : counts.value?.[key] || 0
}
const onlyAudit = computed(() => !multi.value && draft.status.length === 1 && draft.status[0] === 'PendingAudit')
const availableTypes = computed(() => taskTypeOptions.filter(option => {
  if (stage.value === 'design') return ['ORIGINAL_PRODUCT_DEV', 'NEW_PRODUCT_DEV'].includes(option.value)
  if (stage.value === 'retouch') return option.value === 'RETOUCH_TASK'
  if (onlyAudit.value) return !['RETOUCH_TASK', 'SKU_PLANNING'].includes(option.value)
  return true
}))
function changePerson(id: string | number | null) {
  draft.personId = String(id || '')
  if (!id) draft.personRole = 'related'
}
function selectAudit(state: TaskAuditState | '', id: string) {
  progress.value = state
  reviewer.value = id
}
function isSelected(node: string) {
  if (multi.value) return draft.nodes?.includes(node) || false
  if (node === 'design' || node === 'retouch') return stage.value === node
  return draft.status.includes(node as TaskStatus)
}
function clearNode() {
  draft.status = []
  draft.nodes = []
  stage.value = ''
  selectAudit('', '')
  notice.value = ''
}
function enterMulti() {
  if (reviewer.value && draft.personId) {
    notice.value = '已选人员和当前审核人，请先清除其中一项再多选。'
    return
  }
  const picked = draft.status.flatMap(status => {
    if (status === 'PendingAudit') {
      if (progress.value) return [progress.value]
      return draft.personId && ['handler','auditor'].includes(draft.personRole || '') ? ['claimed'] : auditNodes
    }
    if (status === 'InProgress') return stage.value ? [stage.value] : ['design', 'retouch']
    return [status]
  })
  if (reviewer.value) {
    draft.personId = reviewer.value
    draft.personRole = 'handler'
    notice.value = '已保留所选人员，范围改为当前待处理。'
  }
  draft.nodes = picked
  draft.status = []
  stage.value = ''
  selectAudit('', '')
  multi.value = true
}
if (multi.value && !draft.nodes?.length) enterMulti()
function toggleMulti() {
  if (!multi.value) { enterMulti(); return }
  const selected = draft.nodes || []
  if (selected.length > 1 || selected.includes('other')) {
    notice.value = '请保留一个普通节点或点「不限」后退出多选。'
    return
  }
  clearNode()
  multi.value = false
  const node = selected[0]
  if (auditNodes.includes(node)) {
    draft.status = ['PendingAudit']
    progress.value = node as TaskAuditState
  } else if (node) selectNode(node)
}
function selectNode(node: string) {
  const wasSelected = isSelected(node)
  notice.value = ''
  if (multi.value || node === 'other') {
    if (!multi.value) { clearNode(); multi.value = true }
    const current = draft.nodes || []
    draft.nodes = wasSelected ? current.filter(item => item !== node) : [...current, node]
    return
  }
  const processing = node === 'design' || node === 'retouch'
  draft.status = wasSelected ? [] : [processing ? 'InProgress' : node as TaskStatus]
  stage.value = processing && !wasSelected ? node : ''
  if (!onlyAudit.value) {
    if (reviewer.value) notice.value = '离开审核节点，已清除当前审核人。跨节点查人请用上方参与方式。'
    selectAudit('', '')
  }
  if (draft.taskType && !availableTypes.value.some(item => item.value === draft.taskType)) {
    draft.taskType = ''
    notice.value = '已清除与所选节点不兼容的任务类型。'
  }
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
  participantOptions,
  creatorOptions,
  auditorOptions,
  assigneeOptions,
  ownerDepartmentOptions,
  ownerTeamOptions,
  loadFilterOptions,
  loadError: optionsLoadError,
  loading: optionsLoading,
} = props.options ?? useTaskFilterOptions(true, '全部', () => draft.ownerDepartment ?? '')
const reviewerOptions = computed(() => {
  const options = auditorOptions.value.map(item => ({ value: String(item.value), label: item.label }))
  if (reviewer.value && !options.some(item => item.value === reviewer.value)) {
    options.push({ value: reviewer.value, label: props.node?.reviewerLabel || '审核人 #' + reviewer.value })
  }
  return options
})
const departmentSelectOptions = computed(() => ownerDepartmentOptions.value.map((item) => ({ label: item.label, value: item.value })))
const teamSelectOptions = computed(() => {
  if (!props.options) return ownerTeamOptions.value.map(({ value, label }) => ({ value, label }))
  const dept = draft.ownerDepartment
  return props.options.ownerTeamRows.value.filter(row => !dept || (dept.startsWith('id:')
    ? 'id:' + row.department_id === dept : row.department_name === dept))
    .map(row => ({ label: row.name, value: 'id:' + row.id }))
})
const creatorSelectOptions = computed(() => creatorOptions.value.filter((item) => item.value).map((item) => ({ label: item.label, value: item.value })))
const assigneeSelectOptions = computed(() => assigneeOptions.value.filter((item) => item.value).map((item) => ({ label: item.label, value: item.value })))
// 接口成功但返回空数组时下拉同样是空的，必须和「加载失败」分开告诉用户，否则只能看到空白。
const hasLoadedOptions = computed(() => Boolean(
  departmentSelectOptions.value.length
  || teamSelectOptions.value.length
  || creatorSelectOptions.value.length
  || assigneeSelectOptions.value.length
  || reviewerOptions.value.length || participantOptions.value.length,
))
const conflict = computed(() => {
  if (draft.dateFrom && draft.dateTo && draft.dateFrom > draft.dateTo) return '结束日期不能早于开始日期。'
  if (draft.personRole && draft.personRole !== 'related' && !draft.personId) return '请选择人员，或把参与方式改为全部关联。'
  const role = draft.personId && draft.personRole
  if (props.pool && draft.taskCategory === 'customization' && (draft.assigneeId || role === 'designer')) return '定制未指派任务没有设计师，请清除设计师条件或切换到全任务。'
  if (role === 'designer' && draft.assigneeId && draft.assigneeId !== draft.personId) return '两处选择的设计师不同，请保留一个。'
  if (role === 'creator' && draft.creatorId && draft.creatorId !== draft.personId) return '两个创建人条件不同，请保留一个。'
  if (role === 'handler' && reviewer.value && reviewer.value !== draft.personId) return '审核中的任务由审核人处理，请选择同一人。'
  if (role === 'auditor' && reviewer.value && reviewer.value !== draft.personId) return '两个当前审核人条件不同，请保留一个。'
  const keys = draft.nodes?.length ? draft.nodes : draft.status.map(status =>
    status === 'PendingAudit' ? progress.value || 'claimed' : status)
  if (role === 'auditor' && keys.some(k => k !== 'claimed')) return '正在审核只适用于审核中，查其他节点请选「当前待处理」。'
  if ((role === 'handler' || props.mine || draft.overdueOnly) && keys.some(k => terminalNodes.includes(k))) return '不能同时查看已结束的任务，请调整节点。'
  if (role === 'handler' && keys.some(k => ['unclaimed', 'handover'].includes(k))) return '这些任务还没人接手，请改选「全部关联」。'
  if (draft.nodes?.some(node => (node === 'retouch' && draft.taskType && draft.taskType !== 'RETOUCH_TASK')
    || (node === 'design' && draft.taskType && !['ORIGINAL_PRODUCT_DEV','NEW_PRODUCT_DEV'].includes(draft.taskType))
    || (auditNodes.includes(node) && ['SKU_PLANNING','RETOUCH_TASK'].includes(draft.taskType)))) return '任务类型与已选节点冲突，请清除类型或调整节点。'
  return ''
})
watch(() => props.countParams && !conflict.value
  ? JSON.stringify(props.countParams(draft, draftKeyword.value.trim(), reviewer.value)) : '',
  (key, _, cleanup) => {
    counts.value = undefined
    countsLoading.value = Boolean(key)
    countsError.value = false
    if (!key) return
    const controller = new AbortController()
    const timer = setTimeout(async () => {
      try {
        const response = await tasksApi.nodeCounts(JSON.parse(key), controller.signal)
        if (!controller.signal.aborted) counts.value = response.data.data
      } catch {
        if (!controller.signal.aborted) countsError.value = true
      } finally {
        if (!controller.signal.aborted) countsLoading.value = false
      }
    }, 250)
    cleanup(() => { clearTimeout(timer); controller.abort() })
  }, { immediate: true })
function apply() {
  if (conflict.value) return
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
  draft.personId = ''
  draft.personRole = 'related'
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
.filter-form { min-height: 0; display: flex; flex-direction: column; }
.filter-scroll { flex: 1; }
.help, .conflict { font-size: 12px; line-height: 1.5; color: rgb(var(--yb-text-muted)); margin: 8px 0 0; }
.filter-section .help { margin: 0; }
.conflict { color: rgb(var(--yb-danger-text)); padding: 0 var(--gutter) 8px; }
.apply-filter:disabled { opacity: .5; cursor: not-allowed; }
.status-option small { display: block; font-size: 12px; font-variant-numeric: tabular-nums; opacity: .86; }
.status-option { padding-block: 6px; }
.filter-scroll { min-height: 0; overflow: auto; overscroll-behavior: contain; }
.node-section, .filter-section { padding: 16px 0; margin-inline: var(--gutter); border-bottom: 1px solid rgb(var(--yb-border)); }
.node-heading { gap: 12px; margin-bottom: 12px; }
.node-heading h3 { margin-right: auto; }
.node-heading button { font-size: 12px; color: rgb(var(--yb-text-secondary)); padding: 3px 0; }
.node-heading button[aria-pressed="true"], .node-heading button:hover { color: rgb(var(--yb-brand)); font-weight: 600; }
.multi-mode { gap: 4px; }
.node-heading .any-node { padding-left: 12px; border-left: 1px solid rgb(var(--yb-border)); }
.status-options { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 8px; }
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
  .status-options { gap: 6px; grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .filter-section { gap: 12px 10px; }
  .filter-actions .apply-filter { flex: 1; }
}
@media (max-width: 359px) {
  .filter-section { grid-template-columns: minmax(0, 1fr); }
  .status-option { font-size: 12px; }
}
</style>
