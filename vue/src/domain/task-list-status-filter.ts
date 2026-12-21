import type { components, operations } from '@/services/v1Types/__generated__'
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

type PersonRole = NonNullable<NonNullable<operations['listTasksV8']['parameters']['query']>['person_role']>
type MatchReason = components['schemas']['TaskPersonMatch']['reasons'][number]

const roleLabels: Record<PersonRole, string> = {
  related: '全部关联', handler: '当前待处理', creator: '创建的任务', designer: '负责设计或修图',
  submitted: '提交过设计', uploaded: '上传过文件', post_close: '结单后改过文件',
  auditor: '正在审核', audit_history: '参与过审核', custom_review: '审核过定制',
  approved: '审核通过', returned: '审核打回', released: '已释放的审核',
  handover_from: '交过班', handover_to: '收到交班',
  reopened: '重开过任务', assigned: '安排过任务', updated: '改过资料',
  cancelled: '终止过任务', restored: '恢复过任务', warehouse: '处理过入库', procurement: '处理过采购',
}
export const personRoles = Object.entries(roleLabels).map(([value, label]) => ({ value, label }))
export const personRoleGroups = [
  { type: 'group' as const, key: 'work', label: '任务', children: ['related', 'handler', 'creator', 'designer', 'submitted', 'uploaded', 'post_close'] },
  { type: 'group' as const, key: 'review', label: '审核与交班', children: ['auditor', 'audit_history', 'custom_review', 'approved', 'returned', 'released', 'handover_from', 'handover_to'] },
  { type: 'group' as const, key: 'changes', label: '其他操作', children: ['reopened', 'assigned', 'updated', 'cancelled', 'restored', 'warehouse', 'procurement'] },
].map(group => ({ ...group, children: personRoles.filter(item => group.children.includes(item.value)) }))

export const reasonLabels: Record<MatchReason, string> = {
  creator: '创建了任务', requester: '提出了需求', designer: '负责设计或修图', handler: '正在处理',
  auditor: '正在审核', past_handler: '处理过任务', past_designer: '曾负责设计或修图',
  handover_from: '交过班', handover_to: '收到交班', taken_over: '接过班', audit_transfer: '曾负责审核',
  audit_history: '参与过审核', custom_review: '审核过定制', approved: '审核通过', returned: '审核打回',
  claimed: '领取过审核', released: '审核已释放', submitted: '提交过设计', post_close: '结单后改过文件',
  uploaded: '上传过文件', delivery: '上传过成品', source: '上传过源文件', reference: '上传过参考图',
  style: '上传过默认款式', product_image: '上传过商品图', reopened: '重开过任务', restored: '恢复过任务',
  cancelled: '终止过任务', assigned: '安排过设计或修图', assigned_audit: '安排过审核',
  retouched: '完成了修图', planned: '完成了 SKU 策划', warehouse: '处理过入库', procurement: '处理过采购',
  updated: '改过任务资料', cost_updated: '维护过成本', changed_reference: '改过参考图', deleted_asset: '删除过文件',
}

export const preciseNodeLabels: Record<string, string> = {
  Draft: '草稿', PendingAssign: '待指派', Assigned: '已指派', design: '设计中', retouch: '修图中',
  unclaimed: '审核待领取', claimed: '审核中', handover: '交班待接手', Blocked: '阻塞',
  Completed: '已结单', Archived: '已归档', Cancelled: '已终止', other: '其他历史节点',
}

export const auditNodes = ['unclaimed', 'claimed', 'handover']
export const terminalNodes = ['Completed', 'Archived', 'Cancelled']
