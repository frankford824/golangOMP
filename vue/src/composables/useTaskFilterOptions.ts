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
  const names = new Map<string, number>()
  for (const { label } of out) names.set(label, (names.get(label) || 0) + 1)
  return out.map(item => names.get(item.label)! > 1 ? { ...item, label: item.label + '（' + item.value + '）' } : item)
}

function withEmpty(options: BaseSelectOption[], includeEmpty: boolean, emptyLabel: string) {
  return includeEmpty ? [{ value: '', label: emptyLabel }, ...options] : options
}

function orgOptions(list: TaskFilterOrgOption[] | undefined): BaseSelectOption[] {
  const seen = new Set<string>()
  const out: BaseSelectOption[] = []
  for (const row of list ?? []) {
    const value = row.id ? 'id:' + row.id : String(row.name ?? '').trim()
    if (!value || seen.has(value)) continue
    seen.add(value)
    out.push({ value, label: row.name || value })
  }
  return out
}

export function useTaskFilterOptions(
  includeEmpty = true,
  emptyLabel = '全部',
  selectedDepartment: () => string = () => '',
  autoLoad = true,
) {
  const participantOptions = ref<BaseSelectOption[]>([])
  const creatorOptions = ref<BaseSelectOption[]>(withEmpty([], includeEmpty, emptyLabel))
  const assigneeOptions = ref<BaseSelectOption[]>(withEmpty([], includeEmpty, emptyLabel))
  const auditorOptions = ref<BaseSelectOption[]>([])
  const ownerDepartmentOptions = ref<BaseSelectOption[]>([])
  const ownerTeamRows = ref<TaskFilterOrgOption[]>([])
  const ownerTeamOptions = computed<BaseSelectOption[]>(() => {
    const department = selectedDepartment().trim()
    const rows = department
      ? ownerTeamRows.value.filter((row) => department.startsWith('id:')
        ? !row.department_id || 'id:' + row.department_id === department
        : !row.department_name || row.department_name === department)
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
      participantOptions.value = actorOptions(options.participants ?? [...options.creators ?? [], ...options.designers ?? [], ...options.auditors ?? []])
      auditorOptions.value = actorOptions(options.auditors)
      creatorOptions.value = withEmpty(actorOptions(options.creators), includeEmpty, emptyLabel)
      assigneeOptions.value = withEmpty(actorOptions(options.designers), includeEmpty, emptyLabel)
      ownerDepartmentOptions.value = orgOptions(options.owner_departments)
      ownerTeamRows.value = options.owner_teams ?? []
    } catch {
      loadError.value = '加载任务筛选候选失败，请稍后重试'
      participantOptions.value = []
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
    if (autoLoad) void loadFilterOptions()
  })

  return {
    participantOptions,
    ownerTeamRows,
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
