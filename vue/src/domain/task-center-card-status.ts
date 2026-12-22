import type { Task } from './types/task'
import { getMainTaskStatusLabel, getTaskStatusLabel } from './enums/task-status'

/** 任务中心只展示 v8 活动主状态，不根据业务线派生并行节点。 */
export function getTaskCenterCardStatusLabel(task: Task): string | null {
  if (task.status === 'Cancelled') return '已终止'
  if (task.status !== 'PendingAudit') return null
  switch (task.auditState) {
    case 'unclaimed': return '审核待领取'
    case 'claimed': return '审核中'
    case 'handover': return '交班待接手'
    default: return null
  }
}

export function getCustomizationDetailStatusLabel(_task: Task): string | null {
  return null
}

export function getTaskCenterCardStatusDisplayLabel(task: Task): string {
  const label = getTaskCenterCardStatusLabel(task)
  if (label) return label
  if (task.mainStatus) return getMainTaskStatusLabel(task.mainStatus)
  return getTaskStatusLabel(task.status)
}
