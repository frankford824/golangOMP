import { createPinia, setActivePinia } from 'pinia'
import { expect, it, vi } from 'vitest'
import { useTasksStore } from '@/stores/tasks'
import { tasksApi } from '@/services/api/tasksApi'

vi.mock('@/services/api/tasksApi', () => ({
  tasksApi: { list: vi.fn(), getDetail: vi.fn(), getById: vi.fn() },
}))

it('keeps reasons through detail reads but never carries them to another filter', async () => {
  setActivePinia(createPinia())
  const store = useTasksStore()
  const task = { id: 100, task_no: 'RW-100', task_type: 'new_product_development', task_status: 'Completed' }
  const matches = [{ person_id: 7, reasons: ['submitted', 'delivery'] }]
  vi.mocked(tasksApi.list).mockResolvedValueOnce({ data: { data: [{ ...task, person_matches: matches }] } } as never)
    .mockResolvedValueOnce({ data: { data: [task] } } as never)
  vi.mocked(tasksApi.getDetail).mockResolvedValue({ data: { data: { task } } } as never)
  vi.mocked(tasksApi.getById).mockResolvedValue({ data: { data: {} } } as never)
  await store.loadTaskListForView({ person_id: '7', person_role: 'related' })
  expect(store.list[0].personMatches).toEqual(matches)
  await store.loadTaskById('100')
  expect(store.list[0].personMatches).toEqual(matches)
  await store.loadTaskListForView({})
  expect(store.list[0].personMatches).toBeUndefined()
})
