import { computed, onMounted, ref } from 'vue'
import type { BaseSelectOption } from '@/components/base/BaseSelect.vue'
import {
  tasksApi,
  type TaskFilterActorOption,
  type TaskFilterOrgOption,
  type TaskFilterOptionsResponse,
} from '@/services/api/tasksApi'

function extractFilterOptions(payload: unknown): TaskFilterOptionsResponse {
  const body =
    payload && typeof payload === 'object' && 'data' in payload
      ? (payload as { data?: unknown }).data
      : payload
  return body && typeof body === 'object' ? body as TaskFilterOptionsResponse : {}
}

function actorOptions(list: TaskFilterActorOption[] | undefined): BaseSelectOption[] {
  const seen = new Set<string>()
  const out: BaseSelectOption[] = []
  for (const row of list ?? []) {
    const value = String(row.id ?? '').trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    const label = String(row.name || row.display_name || row.username || value).trim()
    out.push({ value, label: label || value })
  }
  return out
}

function withEmpty(options: BaseSelectOption[], includeEmpty: boolean, emptyLabel: string) {
  return includeEmpty ? [{ value: '', label: emptyLabel }, ...options] : options
}

function orgOptions(list: TaskFilterOrgOption[] | undefined): BaseSelectOption[] {
  const seen = new Set<string>()
  const out: BaseSelectOption[] = []
  for (const row of list ?? []) {
    const value = String(row.name ?? '').trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push({ value, label: value })
  }
  return out
}

export function useTaskFilterOptions(
  includeEmpty = true,
  emptyLabel = '全部',
  selectedDepartment: () => string = () => '',
) {
  const creatorOptions = ref<BaseSelectOption[]>(withEmpty([], includeEmpty, emptyLabel))
  const assigneeOptions = ref<BaseSelectOption[]>(withEmpty([], includeEmpty, emptyLabel))
  const auditorOptions = ref<BaseSelectOption[]>([])
  const ownerDepartmentOptions = ref<BaseSelectOption[]>([])
  const ownerTeamRows = ref<TaskFilterOrgOption[]>([])
  const ownerTeamOptions = computed<BaseSelectOption[]>(() => {
    const department = selectedDepartment().trim()
    const rows = department
      ? ownerTeamRows.value.filter((row) => !row.department_name || row.department_name === department)
      : ownerTeamRows.value
    return orgOptions(rows)
  })
  const loading = ref(false)
  const loadError = ref('')

  async function loadFilterOptions() {
    if (loading.value) return
    loading.value = true
    loadError.value = ''
    try {
      const res = await tasksApi.filterOptions()
      const options = extractFilterOptions(res?.data)
      const auditors = actorOptions(options.auditors)
      const names = new Set<string>()
      const duplicates = new Set<string>()
      for (const option of auditors) {
        if (names.has(option.label)) duplicates.add(option.label)
        names.add(option.label)
      }
      auditorOptions.value = auditors.map(option => duplicates.has(option.label)
        ? { ...option, label: `${option.label}（${option.value}）` }
        : option)
      creatorOptions.value = withEmpty(actorOptions(options.creators), includeEmpty, emptyLabel)
      assigneeOptions.value = withEmpty(actorOptions(options.designers), includeEmpty, emptyLabel)
      ownerDepartmentOptions.value = orgOptions(options.owner_departments)
      ownerTeamRows.value = options.owner_teams ?? []
    } catch {
      loadError.value = '加载任务筛选候选失败，请稍后重试'
      auditorOptions.value = []
      creatorOptions.value = withEmpty([], includeEmpty, emptyLabel)
      assigneeOptions.value = withEmpty([], includeEmpty, emptyLabel)
      ownerDepartmentOptions.value = []
      ownerTeamRows.value = []
    } finally {
      loading.value = false
    }
  }

  onMounted(() => {
    void loadFilterOptions()
  })

  return {
    creatorOptions,
    auditorOptions,
    assigneeOptions,
    ownerDepartmentOptions,
    ownerTeamOptions,
    loadFilterOptions,
    loadError,
    loading,
  }
}
