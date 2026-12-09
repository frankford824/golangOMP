<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

import { assetWorkbenchApi, type AssetWorkbenchEventRow, type PersonnelSuggestion } from '@aw/shared/api/assetWorkbenchApi'
import { useRoutePageCopy } from '@aw/app/useRoutePageCopy'
import { usePageRequest } from '@aw/shared/composables/usePageRequest'
import { exportDeletionTraces, deletionTimeLabel } from '@aw/features/export/deletionTraces'
import { formatInt } from '@aw/shared/format/number'
import { chipClass, entityTypeMeta, eventReasonText, eventTypeMeta } from '@aw/shared/format/status'
import WorkbenchDataGrid from '@aw/shared/grid/WorkbenchDataGrid.vue'
import AsyncBoundary from '@aw/shared/ui/AsyncBoundary.vue'
import PersonnelAutocomplete from '@aw/shared/ui/PersonnelAutocomplete.vue'

const filters = ref({
  event_type: 'all',
  entity_type: 'all',
  entity_id: '',
  date: '',
  actor_user_id: '',
})
const selectedActor = ref<PersonnelSuggestion | null>(null)
const { label: pageLabel, subtitle: pageSubtitle } = useRoutePageCopy('/settings/events')
type EventGridRow = AssetWorkbenchEventRow & { event_label: string; entity_label: string; actor_label: string; reason_label: string; created_at_label: string }

const eventFilterOptions = [
  { value: 'all', label: '全部事件' },
  { value: 'profile.pii_viewed', label: '查看完整资料' },
  { value: 'profile.upserted', label: '更新人员资料' },
  { value: 'settlement.visibility_changed', label: '调整客户端结算展示' },
  { value: 'submission.created', label: '提交作品' },
  { value: 'system_asset.downloaded', label: '下载素材' },
  { value: 'system_asset.batch_downloaded', label: '批量下载素材' },
  { value: 'file.moved', label: '移动文件' },
  { value: 'file.deleted', label: '删除文件' },
  { value: 'file.renamed', label: '重命名文件' },
  { value: 'item.repriced', label: '重新计价' },
  { value: 'item.qc_updated', label: '更新质检' },
  { value: 'settlement.confirmed', label: '确认结算' },
  { value: 'member.identity_changed', label: '调整成员功能' },
  { value: 'account.merged', label: '合并账号' },
]
const entityFilterOptions = [
  { value: 'all', label: '全部对象' },
  { value: 'submission', label: '作品提交' },
  { value: 'submission_item', label: '作品明细' },
  { value: 'submission_file', label: '交付文件' },
  { value: 'system_asset', label: '素材库文件' },
  { value: 'settlement_batch', label: '结算批次' },
  { value: 'member', label: '成员管理' },
  { value: 'profile', label: '人员资料' },
]
const pageSize = 50
const page = ref(1)
const appliedFilters = ref({ ...filters.value })
const deletions = ref(false)
const filtersChanged = computed(() => filters.value.date !== appliedFilters.value.date ||
  filters.value.event_type !== appliedFilters.value.event_type ||
  (selectedActor.value ? String(selectedActor.value.user_id) : filters.value.actor_user_id.trim()) !== appliedFilters.value.actor_user_id)
const exportBusy = ref(false)
const exportNotice = ref('')
let exportRequest: AbortController | undefined
function requestFilters() {
  const f = appliedFilters.value
  return {
    view: deletions.value ? 'deletions' : undefined,
    date: f.date || undefined,
    event_type: f.event_type === 'all' ? undefined : f.event_type,
    entity_type: !deletions.value && f.entity_type !== 'all' ? f.entity_type : undefined,
    entity_id: !deletions.value && f.entity_id ? f.entity_id : undefined,
    actor_user_id: f.actor_user_id || undefined,
  }
}
const eventsRequest = usePageRequest(
  signal => assetWorkbenchApi.listEvents({ ...requestFilters(), page: page.value, page_size: pageSize }, signal),
  { items: [], total: 0 },
  '操作日志加载失败',
)
const rows = computed(() => eventsRequest.data.value?.items ?? [])
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
const total = computed(() => eventsRequest.data.value?.total ?? 0)
const loading = eventsRequest.loading
const error = eventsRequest.error

const eventGridRowsWithLabels = computed<EventGridRow[]>(() =>
  rows.value.map((row) => ({
    ...row,
    work_id: row.deletion_trace?.work_id ?? '—',
    order_no: row.deletion_trace?.order_no || '—',
    file_name: row.deletion_trace?.filename || '—',
    file_id: row.event_type === 'file.deleted' ? row.entity_id : '—',
    directory: row.deletion_trace?.directory || '—',
    submission_no: row.deletion_trace?.submission_no || '—',
    path: row.deletion_trace?.relative_path || '—',
    voided_at: row.deletion_trace?.voided_at ? deletionTimeLabel(row.deletion_trace.voided_at) : '—',
    event_label: eventTypeMeta(row.event_type).label,
    entity_label: entityTypeMeta(row.entity_type).label,
    actor_label: row.actor_display_name || row.actor_username || (row.actor_user_id ? `人员编号 ${row.actor_user_id}` : '系统'),
    reason_label: eventReasonText(row.reason),
    created_at_label: deletionTimeLabel(row.created_at),
  })),
)
const eventGridRows = computed(() => eventGridRowsWithLabels.value as unknown as Record<string, unknown>[])
const eventGridColumns = computed<Array<{ key: string; label: string; width: number; align?: 'left' | 'right' | 'center' }>>(() => [
  { key: 'event_label', label: '事件', width: 180 },
  ...(deletions.value ? [
    { key: 'order_no', label: '系统订单号', width: 240 },
    { key: 'work_id', label: '作品编号', width: 110 },
    { key: 'file_name', label: '原始文件名', width: 260 },
    { key: 'directory', label: '上传目录', width: 150 },
  ] : [{ key: 'entity_label', label: '对象', width: 148 }]),
  ...(deletions.value ? [] : [{ key: 'entity_id', label: '记录编号', width: 100 }]),
  { key: 'actor_label', label: '操作者', width: 140 },
  { key: 'reason_label', label: '原因', width: 220 },
  { key: 'created_at_label', label: '日志时间', width: 190 },
  ...(deletions.value ? [
    { key: 'file_id', label: '文件编号', width: 110 },
    { key: 'submission_no', label: '提交编号', width: 230 },
    { key: 'path', label: '原始相对路径', width: 240 },
    { key: 'voided_at', label: '作废快照时间', width: 190 },
    { key: 'id', label: '审计事件编号', width: 140 },
  ] : []),
])

function gridRowAsEvent(row: Record<string, unknown>): EventGridRow {
  return row as unknown as EventGridRow
}

async function loadEvents() {
  await eventsRequest.run()
}

function updateActor(value: string) {
  filters.value.actor_user_id = value
  selectedActor.value = null
}

function selectActor(person: PersonnelSuggestion) {
  filters.value.actor_user_id = person.name
  selectedActor.value = person
}

function applyFilters() {
  const text = filters.value.actor_user_id.trim()
  const id = selectedActor.value ? String(selectedActor.value.user_id) : text
  if (id && !/^[1-9]\d*$/.test(id)) {
    error.value = '请从候选中选择操作者，或输入账号编号。'
    return
  }
  exportNotice.value = ''
  appliedFilters.value = { ...filters.value, actor_user_id: id }
  page.value = 1
  void loadEvents()
}

function switchView(next: boolean) {
  if (next === deletions.value) return
  deletions.value = next
  filters.value = { ...filters.value, event_type: 'all', entity_type: 'all', entity_id: '' }
  appliedFilters.value = { ...appliedFilters.value, event_type: 'all', entity_type: 'all', entity_id: '' }
  page.value = 1
  eventsRequest.reset()
  exportNotice.value = ''
  void loadEvents()
}

async function downloadTrace() {
  if (exportBusy.value) return
  const params = requestFilters()
  exportRequest = new AbortController()
  exportBusy.value = true
  exportNotice.value = ''
  try {
    const result = await exportDeletionTraces(params, exportRequest.signal)
    exportNotice.value = result ? `已导出作废作品 ${result.works} 条、删除文件 ${result.files} 条。` : '当前筛选没有可导出的删除痕迹。'
  } catch (err) {
    if (!exportRequest.signal.aborted) exportNotice.value = err instanceof Error ? err.message : '导出失败，请重试。'
  } finally {
    exportBusy.value = false
  }
}
onBeforeUnmount(() => exportRequest?.abort())

function changePage(delta: number) {
  page.value = Math.min(pageCount.value, Math.max(1, page.value + delta))
  void loadEvents()
}

onMounted(() => {
  void loadEvents()
})
</script>

<template>
  <section class="aw-page-stack">
    <div class="aw-page-bar">
      <div class="aw-page-bar__copy">
        <p class="aw-eyebrow">设置</p>
        <h2>{{ pageLabel }}</h2>
        <p>{{ pageSubtitle }}。上传、质检、结算、资料维护等关键操作都会留下事件记录。</p>
      </div>
      <div class="aw-page-bar__actions">
        <button class="aw-secondary-button" type="button" @click="loadEvents">刷新</button>
      </div>
    </div>

    <div class="aw-data-surface">
      <div class="aw-inline-actions" aria-label="操作记录视图">
        <button type="button" :class="deletions ? 'aw-secondary-button' : 'aw-primary-button'" :aria-pressed="!deletions" :disabled="exportBusy" @click="switchView(false)">全部操作记录</button>
        <button type="button" :class="deletions ? 'aw-primary-button' : 'aw-secondary-button'" :aria-pressed="deletions" :disabled="exportBusy" @click="switchView(true)">删除痕迹明细</button>
      </div>
      <form class="aw-grid-toolbar" @submit.prevent="applyFilters">
        <select v-model="filters.event_type" aria-label="事件类型">
          <template v-if="deletions">
            <option value="all">全部删除痕迹</option><option value="item.voided">作废作品</option><option value="file.deleted">删除文件</option>
          </template>
          <option v-for="option in (deletions ? [] : eventFilterOptions)" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
        <select v-if="!deletions" v-model="filters.entity_type" aria-label="对象类型">
          <option v-for="option in entityFilterOptions" :key="option.value" :value="option.value">{{ option.label }}</option>
        </select>
        <PersonnelAutocomplete scope="audit_actor" label="操作者" placeholder="操作者姓名或编号"
          hide-label :model-value="filters.actor_user_id" :selected="selectedActor !== null"
          @update:model-value="updateActor" @selected="selectActor" />
        <input v-if="!deletions" v-model.trim="filters.entity_id" aria-label="对象记录编号" placeholder="对象记录编号" inputmode="numeric" pattern="[1-9][0-9]*" />
        <label>日志日期（北京时间） <input v-model="filters.date" type="date" aria-label="日志日期" /></label>
        <button type="submit" :disabled="loading || exportBusy">筛选</button>
        <span v-if="deletions && filtersChanged" class="aw-copy">点击筛选后可导出。</span>
        <span>{{ formatInt(total) }} 条匹配{{ deletions ? '痕迹' : '日志' }}</span>
        <button v-if="deletions" class="aw-secondary-button" type="button" :disabled="exportBusy || loading || !!error || !total || filtersChanged" @click="downloadTrace">
          {{ exportBusy ? '正在导出…' : '导出筛选结果 Excel' }}
        </button>
      </form>
      <p v-if="deletions && exportNotice" role="status" class="aw-copy">{{ exportNotice }}</p>
      <AsyncBoundary
        :loading="loading"
        :error="error"
        loading-label="正在加载操作日志"
        @retry="loadEvents"
      >
        <WorkbenchDataGrid
          v-if="rows.length"
          :columns="eventGridColumns"
          :rows="eventGridRows"
          row-key="id"
          :storage-key="deletions ? 'deletion-traces' : 'events'"
          :key="deletions ? 'deletions' : 'events'"
        >
          <template #cell="{ row, column, value }">
            <span
              v-if="column.key === 'event_label'"
              :class="chipClass(eventTypeMeta(gridRowAsEvent(row).event_type).tone)"
            >
              {{ value }}
            </span>
            <span
              v-else-if="column.key === 'entity_label'"
              :class="chipClass(entityTypeMeta(gridRowAsEvent(row).entity_type).tone)"
            >
              {{ value }}
            </span>
            <span v-else-if="column.key === 'entity_id'" class="aw-cell-num">{{ value || '—' }}</span>
            <span v-else-if="column.key === 'actor_label'">{{ value }}</span>
            <span v-else-if="column.key === 'created_at_label'" class="aw-cell-num">{{ value }}</span>
            <span v-else>{{ value || '—' }}</span>
          </template>
        </WorkbenchDataGrid>
        <div v-else class="aw-empty-state">
          <h3>暂无操作日志</h3>
          <p>上传、质检、结算、资料维护等关键操作会在这里留下记录。当前筛选返回 {{ total }} 条。</p>
        </div>
      </AsyncBoundary>
      <nav v-if="pageCount > 1" class="aw-drive-pager" aria-label="操作记录分页">
        <button class="aw-grid-button" type="button" :disabled="loading || page <= 1" @click="changePage(-1)">上一页</button>
        <span>第 {{ page }} / {{ pageCount }} 页</span>
        <button class="aw-grid-button" type="button" :disabled="loading || page >= pageCount" @click="changePage(1)">下一页</button>
      </nav>
    </div>
  </section>
</template>
