import type { ActiveTaskStatus } from '@/domain/types/task'

/** v8 status filters are sent verbatim; the client no longer expands retired aliases. */
export function expandTaskListStatusFilter(statuses: ActiveTaskStatus[]): ActiveTaskStatus[] {
  return Array.from(new Set(statuses))
}

export const auditProgressOptions = [
  { label: '全部审核', value: '' },
  { label: '待领取', value: 'unclaimed' },
  { label: '审核中', value: 'claimed' },
  { label: '交班待接手', value: 'handover' },
] as const

export const taskTypeOptions = [
  { label: '原有产品开发', value: 'ORIGINAL_PRODUCT_DEV' },
  { label: '新品开发', value: 'NEW_PRODUCT_DEV' },
  { label: '策划 SKU', value: 'SKU_PLANNING' },
  { label: '修图任务', value: 'RETOUCH_TASK' },
  { label: '客户定制', value: 'CUSTOMER_CUSTOMIZATION' },
  { label: '常规定制', value: 'REGULAR_CUSTOMIZATION' },
  { label: '历史采购任务', value: 'purchase_task' },
]

export type ProcessingStage = 'design' | 'retouch' | ''
export const taskNodeLabels: Record<ActiveTaskStatus | Exclude<ProcessingStage, ''>, string> = {
  Draft: '草稿', PendingAssign: '待指派', Assigned: '已指派',
  InProgress: '进行中', design: '设计中', retouch: '修图中',
  PendingAudit: '审核', Completed: '已结单', Archived: '已归档',
  Cancelled: '已终止', Blocked: '阻塞',
}

export const personRoles = [
  { value: 'related', label: '全部关联' },
  { value: 'handler', label: '当前待处理' },
  { value: 'creator', label: '创建人' },
  { value: 'designer', label: '设计师 / 修图人' },
  { value: 'auditor', label: '当前审核人' },
  { value: 'audit_history', label: '历史审核人' },
  { value: 'approved', label: '审核通过人' },
  { value: 'returned', label: '审核打回人' },
  { value: 'released', label: '释放审核人' },
  { value: 'handover_from', label: '交班人' },
  { value: 'handover_to', label: '指定接手人' },
]

export const preciseNodeLabels: Record<string, string> = {
  Draft: '草稿', PendingAssign: '待指派', Assigned: '已指派', design: '设计中', retouch: '修图中',
  unclaimed: '审核待领取', claimed: '审核中', handover: '交班待接手', Blocked: '阻塞',
  Completed: '已结单', Archived: '已归档', Cancelled: '已终止', other: '其他历史节点',
}

export const auditNodes = ['unclaimed', 'claimed', 'handover']
export const terminalNodes = ['Completed', 'Archived', 'Cancelled']
