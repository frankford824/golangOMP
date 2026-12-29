import { createPinia, setActivePinia } from 'pinia'
import { expect, it, vi } from 'vitest'
import { tasksApi } from '@/services/api/tasksApi'
import { useTasksStore } from '@/stores/tasks'

vi.mock('@/services/api/tasksApi', () => ({
  tasksApi: { list: vi.fn(), getDetail: vi.fn(), getById: vi.fn() },
}))

it('keeps a known creation time across partial task reads without inventing one for new rows', async () => {
  setActivePinia(createPinia())
  const store = useTasksStore()
  const task = { id: 42, task_no: 'RW-42', task_type: 'new_product_development', task_status: 'Completed' }
  const created = '2026-07-28T08:05:25Z'
  vi.mocked(tasksApi.list)
    .mockResolvedValueOnce({ data: { data: [{ ...task, created_at: created }] } } as never)
    .mockResolvedValueOnce({ data: { data: [task, { ...task, id: 43, task_no: 'RW-43' }] } } as never)
  vi.mocked(tasksApi.getDetail).mockResolvedValueOnce({ data: { data: { task } } } as never)
  vi.mocked(tasksApi.getById).mockResolvedValueOnce({ data: { data: {} } } as never)

  await store.loadTaskListForView({ sort: '-created_at' })
  await store.loadTaskById('42')
  expect(store.getById('42')?.createdAt).toBe(created)
  await store.loadTaskListForView({ sort: 'created_at' })
  expect(store.list.map(row => row.createdAt)).toEqual([created, ''])
})
