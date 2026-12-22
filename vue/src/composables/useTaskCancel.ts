import { ref } from 'vue'
import { tasksApi } from '@/services/api/tasksApi'
import type { CancelRequest } from '@/services/apiTypes'

export type CancelStep = 'creator' | 'admin' | 'done'

export function useTaskCancel() {
  const loading = ref(false)

  async function cancel(taskId: string, payload: CancelRequest): Promise<CancelStep> {
    loading.value = true
    try {
      await tasksApi.cancel(taskId, payload as unknown as Record<string, unknown>)
      return 'done'
    } catch (error) {
      const failure = error as { status?: number; response?: { status?: number }; code?: string; denyCode?: string }
      const status = failure.status ?? failure.response?.status
      const code = (failure.denyCode || failure.code || '').toLowerCase()
      if (status === 409 && !payload.force && !payload.confirm_started) {
        if (code === 'task_creator_confirmation_required') return 'creator'
        if (code === 'task_already_claimed') return 'admin'
      }
      if (status === 409) throw new Error('任务状态已变化，请刷新后再试。')
      if (status === 403) throw new Error('你没有终止这条任务的权限，请联系创建人或管理员。')
      throw error
    } finally {
      loading.value = false
    }
  }

  return { loading, cancel }
}
