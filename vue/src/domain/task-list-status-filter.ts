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
]

export type ProcessingStage = 'design' | 'retouch' | ''
export const taskNodeLabels: Record<ActiveTaskStatus | Exclude<ProcessingStage, ''>, string> = {
  Draft: '草稿', PendingAssign: '待指派', Assigned: '已指派',
  InProgress: '进行中', design: '设计中', retouch: '修图中',
  PendingAudit: '审核', Completed: '已结单', Archived: '已归档',
  Cancelled: '已终止', Blocked: '阻塞',
}
