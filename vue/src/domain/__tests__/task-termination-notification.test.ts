import { expect, it } from 'vitest'
import { formatNotification } from '../notification-text'

it('explains who terminated the task and keeps the reason visible', () => {
  const note = formatNotification('task_cancelled', {
    task_id: 71, task_no: 'QA-71', cancel_reason: '客户撤单', cancelled_by_name: '小孙',
  })
  expect(note.title).toBe('任务已终止')
  expect(note.content).toBe('小孙终止了任务 QA-71，原因是客户撤单')
  expect(formatNotification('task_cancelled', {}).content).toBe('该任务已终止')
})
