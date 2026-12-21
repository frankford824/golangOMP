import { describe, expect, it } from 'vitest'
import type { Task } from '@/domain/types/task'
import { enrichTaskDomainFields } from '@/domain/mappers/task-mappers'
import { getTaskCenterCardStatusDisplayLabel } from '@/domain/task-center-card-status'

function task(status: Task['status'], businessLane: Task['businessLane'] = 'normal'): Task {
  return enrichTaskDomainFields({
    status,
    businessLane,
    taskType: 'NEW_PRODUCT_DEV',
    productSource: 'new',
  } as Task)
}

describe('task-center-card-status v8 states', () => {
  it('uses the unified audit label for normal and customization tasks', () => {
    expect(getTaskCenterCardStatusDisplayLabel(task('PendingAudit'))).toBe('待审核')
    expect(getTaskCenterCardStatusDisplayLabel(task('PendingAudit', 'customization'))).toBe('待审核')
  })

  it('distinguishes unclaimed, claimed and handover tasks only at the audit node', () => {
    const pending = task('PendingAudit')
    expect(getTaskCenterCardStatusDisplayLabel({ ...pending, auditState: 'unclaimed' })).toBe('审核待领取')
    expect(getTaskCenterCardStatusDisplayLabel({ ...pending, auditState: 'claimed' })).toBe('审核中')
    expect(getTaskCenterCardStatusDisplayLabel({ ...pending, auditState: 'handover' })).toBe('交班待接手')
    expect(getTaskCenterCardStatusDisplayLabel({ ...task('Completed'), auditState: 'claimed' })).toBe('已结单')
  })

  it('uses the same termination label as the task center filters', () => {
    expect(getTaskCenterCardStatusDisplayLabel(task('Cancelled'))).toBe('已终止')
  })

  it('uses the completed label without deriving removed workflow nodes', () => {
    expect(getTaskCenterCardStatusDisplayLabel(task('Completed'))).toBe('已结单')
  })
})
