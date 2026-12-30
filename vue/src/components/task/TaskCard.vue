<template>
  <div
    class="tc"
    :class="{
      'tc--selected': selected,
      'tc--oa': oaEnabled,
      'tc--overdue': overdue,
      'tc--claimable': claimable,
      'tc--customization': customization,
    }"
  >
    <div class="tc-eyebrow">
      <label class="tc-check" @click.stop>
        <input
          type="checkbox"
          class="tc-check-input"
          :aria-label="`选择任务 ${task.taskNo}`"
          :checked="selected"
          @change="emit('toggleSelect')"
        />
      </label>
      <div class="tc-field tc-number">
        <span class="tc-no tc-copy-zone" data-card-copy-zone>{{ task.taskNo }}</span>
        <button v-if="canCopyNo" type="button" class="tc-copy-icon" title="复制任务号"
          :aria-label="oaEnabled ? '复制任务号' : `复制任务号 ${task.taskNo}`"
          @click.stop="emit('copy', task.taskNo, '任务号')"><Copy :size="13" /></button>
      </div>
      <div class="tc-tags">
        <span class="tc-priority" :class="`tc-priority--${priorityMeta.tone}`">{{ priorityMeta.label }}</span>
        <TaskTypeBadge :type="task.businessType ?? task.taskType" />
      </div>
    </div>

    <div class="tc-field tc-heading">
      <RouterLink v-if="oaEnabled" class="tc-title" :to="detailTo ?? ('/tasks/' + task.id)" :title="title" @click.stop>{{ title }}</RouterLink>
      <div v-else class="tc-title tc-copy-zone" :title="title" data-card-copy-zone>{{ title }}</div>
      <button v-if="!oaEnabled && canCopyTitle" type="button" class="tc-copy-icon" title="复制任务名称"
        :aria-label="`复制任务名称 ${title}`" @click.stop="emit('copy', title, '任务名称')"><Copy :size="13" /></button>
    </div>

    <!-- 状态与批量入口 -->
    <div class="tc-status">
      <TaskMainStatusBadge
        v-if="task.mainStatus"
        :status="task.mainStatus"
        :label-override="statusLabelOverride"
      />
      <TaskStatusTag v-else :status="task.status" />
      <span v-if="!oaEnabled" class="tc-category" :class="{ 'tc-category--custom': categoryKind === 'custom' }">{{ categoryLabel }}</span>
      <WorkflowLaneTag v-if="!oaEnabled && showLaneTag" :lane="task.businessLane" />
      <span v-if="task.status === 'PendingAudit' && task.auditState === 'claimed'" class="tc-auditor"
        :title="task.currentHandlerName || undefined">审核人 · {{ task.currentHandlerName || task.currentHandlerId }}</span>
      <FilingStatusBadge
        v-if="task.filing_status || isRetouch"
        :status="task.filing_status"
        :task-type="task.businessType ?? task.taskType"
        :missing-fields-summary="task.missing_fields_summary_cn"
        :error-message="task.filing_error_message"
      />
      <span v-if="oaEnabled || isBatch" class="tc-status-actions">
        <button v-if="oaEnabled" type="button" class="tc-peek" :aria-label="`速览 ${task.taskNo}`" @click.stop="emit('peek')">速览</button>
        <button v-if="isBatch && hasMoreBatch" type="button" class="tc-batch-more" @click.stop="emit('openBatch')">
          查看全部 {{ batchCount }} 项 <ChevronRight :size="14" />
        </button>
        <span v-else-if="isBatch" class="tc-batch-count">共 {{ batchCount }} 项</span>
      </span>
    </div>

    <TaskParticipation :task="task" :person-name="personName" />

    <div v-if="isBatch && batchPreview.length" class="tc-batch" data-card-no-nav="true" @click.stop>
      <div
        v-for="item in batchPreview"
        :key="item.key"
        class="tc-batch-row"
        :title="item.skuCode ? `${item.skuCode} · ${item.summary}` : item.summary"
      >
        <span class="tc-batch-index">{{ item.seq }}</span>
        <span v-if="item.skuCode" class="tc-batch-sku">{{ item.skuCode }}</span>
        <span class="tc-batch-text"><strong v-if="item.matched">匹配 · </strong>{{ item.summary }}</span>
      </div>
    </div>

    <div class="tc-meta" :class="{ 'tc-meta--batch': isBatch }">
      <div class="tc-field tc-owner">
        <span class="tc-meta-key">归属</span>
        <span class="tc-meta-val" :title="ownership">{{ ownership }}</span>
      </div>
      <div class="tc-field tc-sku">
        <span v-if="!isBatch" class="tc-meta-key">SKU</span>
        <span class="tc-meta-val tc-meta-sku tc-copy-zone" :title="sku" data-card-copy-zone>{{ sku }}</span>
        <button v-if="canCopySku" type="button" class="tc-copy-icon" title="复制 SKU"
          :aria-label="oaEnabled ? '复制 SKU' : `复制 SKU ${sku}`" @click.stop="emit('copy', sku, 'SKU')"><Copy :size="13" /></button>
      </div>
      <template v-if="!isBatch">
        <div class="tc-field">
          <span class="tc-meta-key">创建人</span>
          <span class="tc-meta-val" :title="creator">{{ creator }}</span>
        </div>
        <div v-if="showDesigner" class="tc-field">
          <span class="tc-meta-key">设计</span>
          <span class="tc-meta-val" :title="designer === '-' ? undefined : designer">{{ designer === '-' ? '—' : designer }}</span>
        </div>
      </template>
    </div>

    <div class="tc-footer">
      <div class="tc-times">
        <span class="tc-time"><span><CalendarPlus :size="13" />创建时间</span> <b>{{ formatDateBeijing(task.createdAt) || '—' }}</b></span>
        <span class="tc-time"><span><History :size="13" />更新</span> <b>{{ formatTaskRecordDateBeijing(task.updatedAt) || '—' }}</b></span>
        <span class="tc-time" :class="{ 'tc-time--overdue': overdue }">
          <span><AlarmClock :size="13" />截止<template v-if="overdue"> · 已逾期</template></span> <b>{{ dueText }}</b>
        </span>
      </div>
      <BaseButton
        v-if="claimable"
        size="sm"
        variant="secondary"
        :loading="claiming"
        :disabled="claimDisabled"
        @click.stop="emit('claim')"
      >
        {{ claimLabel }}
      </BaseButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { RouteLocationRaw } from 'vue-router'
import { RouterLink } from 'vue-router'
import { oaEnabled } from '@/oa/access'
import { AlarmClock, CalendarPlus, ChevronRight, Copy, History } from 'lucide-vue-next'
import { computed } from 'vue'
import type { Task } from '@/domain/types/task'
import { formatDateBeijing, formatTaskRecordDateBeijing } from '@/utils/date'
import TaskParticipation from './TaskParticipation.vue'
import TaskStatusTag from './TaskStatusTag.vue'
import TaskTypeBadge from './TaskTypeBadge.vue'
import WorkflowLaneTag from './WorkflowLaneTag.vue'
import TaskMainStatusBadge from '../business/TaskMainStatusBadge.vue'
import FilingStatusBadge from '../business/FilingStatusBadge.vue'
import BaseButton from '../base/BaseButton.vue'

export interface TaskCardBatchPreviewItem {
  key: string
  seq: number | string
  skuCode?: string
  summary: string
  matched?: boolean
}

const props = defineProps<{
  task: Task
  personName?: (id: string) => string
  detailTo?: RouteLocationRaw
  selected: boolean
  overdue: boolean
  claimable: boolean
  customization: boolean
  title: string
  sku: string
  ownership: string
  creator: string
  designer: string
  showDesigner: boolean
  categoryLabel: string
  categoryKind: 'normal' | 'custom'
  showLaneTag: boolean
  statusLabelOverride?: string
  isRetouch: boolean
  isBatch: boolean
  batchCount: number
  batchPreview: TaskCardBatchPreviewItem[]
  hasMoreBatch: boolean
  claiming: boolean
  claimDisabled: boolean
  claimLabel: string
  canCopyNo: boolean
  canCopyTitle: boolean
  canCopySku: boolean
  dueText: string
}>()

const priorityMeta = computed(() => ({
  normal: { label: '普通', tone: 'normal' },
  high: { label: '加急', tone: 'high' },
  drawing: { label: '出单画图', tone: 'drawing' },
}[props.task.priority] ?? { label: '普通', tone: 'normal' }))

const emit = defineEmits<{
  toggleSelect: []
  copy: [value: string, label: string]
  claim: []
  peek: []
  openBatch: []
}>()
</script>

<style scoped>
.tc {
  --tc-rail: rgb(var(--yb-brand));
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 6px;
  min-width: 0;
  container-type: inline-size;
  padding: 9px 13px 10px 14px;
  background: rgb(var(--yb-surface));
  border: 1px solid rgb(var(--yb-border));
  border-radius: 13px;
  box-shadow: 0 1px 2px rgb(var(--yb-shadow) / 0.04);
  cursor: pointer;
  overflow: hidden;
  user-select: text;
  transition: transform 0.18s ease, box-shadow 0.18s ease, border-color 0.18s ease;
}
.tc::before {
  content: '';
  position: absolute;
  inset: 9px auto 9px 0;
  width: 3px;
  border-radius: 3px;
  background: var(--tc-rail);
  transition: inset 160ms ease-out;
}
.tc:focus-within,
.tc:hover {
  border-color: rgb(var(--yb-brand) / 0.45);
  box-shadow: 0 14px 30px -16px rgb(var(--yb-shadow-stone) / 0.22);
}
.tc:is(:hover, :focus-within, .tc--selected)::before {
  inset: 0 auto 0 0;
}
@media (hover: hover) and (prefers-reduced-motion: no-preference) {
  .tc:hover { transform: translateY(-2px); }
  .tc:hover:active { transform: none; transition-duration: 75ms; }
}
.tc--customization {
  --tc-rail: rgb(var(--yb-purple-text));
}
.tc--overdue {
  --tc-rail: rgb(var(--yb-danger));
  border-color: rgb(var(--yb-warning-border));
}
.tc--selected {
  border-color: rgb(var(--yb-brand) / 0.55);
  box-shadow: 0 0 0 1px rgb(var(--yb-brand) / 0.35), 0 10px 24px -14px rgb(var(--yb-brand) / 0.4);
}
.tc--selected::before {
  width: 4px;
}

/* 单号保留末尾流水号，窄卡片把标签移至下一行。 */
.tc-field, .tc-eyebrow, .tc-tags, .tc-status-actions {
  display: flex;
  align-items: center;
  min-width: 0;
  gap: 6px;
}
.tc-eyebrow, .tc-tags {
  flex-wrap: wrap;
  row-gap: 3px;
}
.tc-number { gap: 2px; max-width: calc(100% - 30px); }
.tc-check, .tc-copy-icon {
  display: inline-grid;
  place-items: center;
  flex: none;
  width: 24px;
  height: 24px;
  cursor: pointer;
}
.tc-check-input {
  width: 15px;
  height: 15px;
  cursor: pointer;
  accent-color: rgb(var(--yb-brand));
}
.tc-no {
  font-family: var(--yb-font-data);
  font-size: 11.5px;
  font-weight: 600;
  line-height: 1.4;
  color: rgb(var(--yb-text-secondary));
  overflow-wrap: anywhere;
}
.tc-tags { margin-inline-start: auto; }
.tc-category {
  padding-inline-start: 10px;
  border-inline-start: 1px solid rgb(var(--yb-border));
  font-size: 12px;
  color: rgb(var(--yb-text-muted));
  line-height: 1.15;
}
.tc-category--custom { color: rgb(var(--yb-purple-text)); }
.tc-tags :deep(.task-type-badge), .tc-status :deep(.lane-tag) {
  font-size: 11px;
  font-weight: 600;
  padding: 2px 7px;
  border-radius: 5px;
  line-height: 1.5;
}
.tc-priority {
  border: 1px solid transparent;
  border-radius: 6px;
  padding: 2px 7px;
  font-size: 11px;
  font-weight: 650;
  line-height: 1.5;
  white-space: nowrap;
}
.tc-priority--normal {
  background: rgb(var(--yb-brand) / 0.07);
  border-color: rgb(var(--yb-brand) / 0.14);
  color: rgb(var(--yb-brand-strong));
}
.tc-priority--high {
  background: rgb(var(--yb-warning-soft));
  border-color: rgb(var(--yb-warning-border));
  color: rgb(var(--yb-warning-text));
}
.tc-priority--drawing {
  background: rgb(var(--yb-danger-soft));
  border-color: rgb(var(--yb-danger) / 0.25);
  color: rgb(var(--yb-danger));
}

/* 标题 */
.tc-title {
  font-size: 14px;
  font-weight: 680;
  line-height: 1.4;
  color: rgb(var(--yb-text));
  min-width: 0;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  overflow: hidden;
  overflow-wrap: anywhere;
  word-break: break-word;
}

/* 状态:圆点 + 文字(复用现有徽章组件,内部 pill 改写为扁平点) */
.tc-status {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 10px;
}
.tc-status :deep(.inline-flex) {
  gap: 7px;
  padding: 0;
  border-radius: 0;
  border-color: transparent;
  background: transparent;
  font-size: 11.5px;
  font-weight: 650;
}
.tc-status :deep(.inline-flex)::before {
  content: '';
  width: 7px;
  height: 7px;
  border-radius: 50%;
  flex: none;
  background: currentColor;
}
.tc-auditor {
  min-width: 0;
  max-width: 12em;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: rgb(var(--yb-text-muted-strong));
  font-size: 12px;
}
.tc-status-actions {
  margin-inline-start: auto;
  flex-wrap: wrap;
  gap: 4px 10px;
}
.tc-batch-count {
  font-size: 12px;
  color: rgb(var(--yb-text-muted));
}

.tc-batch {
  padding: 5px 9px;
  border-radius: 6px;
  background: rgb(var(--yb-surface-muted));
}
.tc-batch-row + .tc-batch-row { margin-top: 4px; }
.tc-batch-row {
  display: flex;
  align-items: baseline;
  gap: 7px;
  font-size: 11.5px;
  color: rgb(var(--yb-text-muted));
}
.tc-batch-index {
  min-width: 14px;
  font-family: var(--yb-font-data);
  font-size: 10px;
  font-weight: 700;
  color: rgb(var(--yb-text-muted));
}
.tc-batch-sku {
  flex: 0 0 auto;
  max-width: 42%;
  overflow: hidden;
  font-family: var(--yb-font-data);
  font-size: 10.5px;
  font-weight: 700;
  color: rgb(var(--yb-text-secondary));
  text-overflow: ellipsis;
  white-space: nowrap;
}
.tc-batch-text {
  min-width: 0;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.tc-batch-more {
  display: inline-flex;
  align-items: center;
  min-height: 24px;
  border: 0;
  background: none;
  color: rgb(var(--yb-brand));
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
}
.tc-batch-more:hover,
.tc-batch-more:focus-visible {
  color: rgb(var(--yb-brand-strong));
  text-decoration: underline;
}

/* 部门和同步摘要均允许占满整行 */
.tc-meta {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 6px 12px;
  color: rgb(var(--yb-text-body));
  font-size: 12px;
  line-height: 1.5;
}
.tc-owner, .tc-sku { grid-column: 1 / -1; }
.tc-meta:not(.tc-meta--batch) { margin-block: auto; }
.tc-meta--batch {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 2px 8px;
}
.tc-meta--batch .tc-meta-key { min-width: auto; }
.tc-meta--batch .tc-meta-sku {
  font-family: inherit;
  font-size: 11.5px;
  font-weight: 550;
}
.tc-sku .tc-copy-icon { margin-inline-start: -4px; }
.tc-meta-key {
  flex: none;
  min-width: 3em;
  color: rgb(var(--yb-text-muted));
}
.tc-meta-val {
  font-weight: 550;
  overflow-wrap: anywhere;
}
.tc-meta-sku {
  font-family: var(--yb-font-data);
  font-weight: 600;
  color: rgb(var(--yb-indigo-text));
}

/* 三个时间同列对齐，较窄时改为逐行展示 */
.tc-footer {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: auto;
  padding-top: 7px;
  border-top: 1px solid rgb(var(--yb-border));
}
.tc-times {
  flex: 1 1 100%;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, max-content));
  column-gap: 6px;
  justify-content: space-between;
  min-width: 0;
}
.tc-time {
  display: flex;
  flex-direction: column;
  gap: 3px;
  font-size: 11.5px;
  line-height: 1.4;
  color: rgb(var(--yb-text-muted));
}
.tc-time > span {
  display: inline-flex;
  gap: 4px;
  align-items: center;
}
.tc-time b {
  font-variant-numeric: tabular-nums;
  overflow-wrap: anywhere;
  font-weight: 550;
  color: rgb(var(--yb-text-secondary));
}
.tc-time--overdue, .tc-time--overdue b { color: rgb(var(--yb-danger)); }
.tc-footer :deep(button) { margin-inline-start: auto; min-height: 1.7rem; }
@container (max-width: 325px) {
  .tc-eyebrow { column-gap: 3px; }
  .tc-time { font-size: 11px; }
  .tc-no { font-size: 11px; }
  .tc-tags { gap: 3px; }
  .tc-priority, .tc-tags :deep(.task-type-badge) { padding-inline: 5px; }
}
@container (max-width: 304px) {
  .tc-times { grid-template-columns: 1fr; gap: 4px; }
  .tc-time { flex-direction: row; justify-content: space-between; flex-wrap: wrap; }
}
.tc-heading { align-items: flex-start; }
.tc-copy-zone { cursor: text; user-select: text; }
.tc-copy-icon {
  color: rgb(var(--yb-text-muted));
  border-radius: 5px;
}
.tc-copy-icon:hover, .tc-copy-icon:focus-visible {
  background: rgb(var(--yb-brand-soft));
  color: rgb(var(--yb-brand-strong));
}
.tc--oa .tc-title:hover { text-decoration: underline; }
.tc--oa .tc-no, .tc--oa .tc-meta { font-size: 12px; }
.tc--oa .tc-title { font-size: 13px; font-weight: 500; }
.tc--oa :is(.tc-no,.tc-meta-key,.tc-meta-val,.tc-time b,.tc-priority,.tc-status) { font-weight: 500; }
@media (hover: hover) {
  .tc-copy-icon { opacity: 0; }
  .tc:hover .tc-copy-icon, .tc:focus-within .tc-copy-icon { opacity: 1; }
}
.tc-peek { padding:2px 8px; border-radius:6px; color:var(--oa-accent); font-size:12px; }
</style>
