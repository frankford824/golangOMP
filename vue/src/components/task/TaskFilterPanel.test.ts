// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { NCheckbox, NDatePicker, NSelect } from 'naive-ui'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { tasksApi } from '@/services/api/tasksApi'
import TaskFilterPanel, { type TaskListFilters } from './TaskFilterPanel.vue'

vi.mock('@/services/api/tasksApi', () => ({ tasksApi: { nodeCounts: vi.fn() } }))

const optionsState = vi.hoisted(() => ({
  loadError: '',
  loading: false,
  departments: [] as Array<{ label: string; value: string }>,
  loadFilterOptions: vi.fn(),
}))
vi.mock('@/composables/useTaskFilterOptions', async () => {
  const { computed, ref } = await import('vue')
  return {
    useTaskFilterOptions: () => ({
      participantOptions: ref([]),
      creatorOptions: ref([]),
      auditorOptions: ref([]),
      assigneeOptions: ref([]),
      ownerDepartmentOptions: computed(() => optionsState.departments),
      ownerTeamOptions: ref([]),
      loadFilterOptions: optionsState.loadFilterOptions,
      loadError: computed(() => optionsState.loadError),
      loading: computed(() => optionsState.loading),
    }),
  }
})
const filters = (): TaskListFilters => ({
  status: [], taskCategory: '', taskType: '', priority: '', creatorId: '', assigneeId: '',
  dateFrom: '', dateTo: '', overdueOnly: false, ownerDepartment: '', ownerOrgTeam: '',
})

function buttonByText(wrapper: ReturnType<typeof mount>, text: string) {
  const found = wrapper.findAll('button').find((item) => item.text().trim() === text)
  if (!found) throw new Error(`missing button ${text}`)
  return found
}

describe('TaskFilterPanel', () => {
  beforeEach(() => {
    optionsState.loadError = ''
    optionsState.loading = false
    optionsState.departments = []
    optionsState.loadFilterOptions.mockClear()
  })

  it('tells the user why the organization and people dropdowns are empty', async () => {
    const empty = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    expect(empty.get('.options-status').text()).toContain('没有可选的部门、团队或人员')
    expect(empty.find('.options-status.is-error').exists()).toBe(false)
    empty.unmount()

    optionsState.loadError = '加载任务筛选候选失败，请稍后重试'
    const failed = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    const status = failed.get('.options-status.is-error')
    expect(status.text()).toContain('加载任务筛选候选失败')
    await status.get('button').trigger('click')
    expect(optionsState.loadFilterOptions).toHaveBeenCalledTimes(1)
    failed.unmount()

    optionsState.loadError = ''
    optionsState.departments = [{ label: '设计部', value: '1' }]
    const loaded = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    expect(loaded.find('.options-status').exists()).toBe(false)
    loaded.unmount()
  })

  it('keeps edits local and emits one committed snapshot only when applied', async () => {
    const original = filters()
    const wrapper = mount(TaskFilterPanel, { props: { filters: original, keyword: '' } })

    await wrapper.get('.keyword-section input').setValue(' RW-100 ')
    wrapper.findComponent(NCheckbox).vm.$emit('update:checked', true)
    await wrapper.vm.$nextTick()

    expect(wrapper.emitted('apply')).toBeUndefined()
    expect(original.overdueOnly).toBe(false)

    await buttonByText(wrapper, '应用筛选').trigger('click')
    const payload = wrapper.emitted('apply')?.[0] as [TaskListFilters, string]
    expect(payload[0].overdueOnly).toBe(true)
    expect(payload[1]).toBe('RW-100')
    expect(wrapper.emitted('apply')).toHaveLength(1)
  })

  it('groups business filters in a drawer-friendly layout and exposes an explicit close action', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    expect(wrapper.findAll('.filter-section h3').map((item) => item.text())).toEqual(['按人员查任务', '任务属性', '部门与人员', '创建时间'])
    await wrapper.get('.filter-heading button').trigger('click')
    expect(wrapper.emitted('close')).toHaveLength(1)
  })

  it('preserves the historical purchase type when applying a list filter', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters() } })
    const select = wrapper.findAllComponents(NSelect).find(s => s.attributes('aria-label') === '任务类型')!
    expect(select.props('options')).toContainEqual({ label: '历史采购任务', value: 'purchase_task' })
    select.vm.$emit('update:value', 'purchase_task')
    await wrapper.vm.$nextTick()
    await buttonByText(wrapper, '应用筛选').trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ taskType: 'purchase_task' })
    wrapper.unmount()
  })

  it('offers searchable action groups and preserves previously selected roles', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: { ...filters(), personId: '7', personRole: 'post_close' } } })
    const scope = wrapper.findAllComponents(NSelect).find(s => s.attributes('aria-label') === '参与方式')!
    const groups = scope.props('options') as Array<{ children: { label: string; value: string }[] }>
    const options = groups.flatMap(group => group.children)
    expect(scope.props('filterable')).toBe(true)
    expect(scope.props('value')).toBe('post_close')
    expect(options.map(x => x.label)).toEqual(expect.arrayContaining(['提交过设计','上传过文件','审核过定制','结单后改过文件','重开过任务']))
    expect(new Set(options.map(x => x.value)).size).toBe(options.length)
    expect(options.some(x => /执行人|替换人/.test(x.label))).toBe(false)
    scope.vm.$emit('update:value', 'submitted')
    await buttonByText(wrapper, '应用筛选').trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ personId: '7', personRole: 'submitted' })
  })

  it('offers ten single nodes and applies audit progress and reviewer as one draft', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters() } })
    expect(wrapper.findAll('.status-option')).toHaveLength(10)
    expect(wrapper.find('.audit-filters').exists()).toBe(false)
    await buttonByText(wrapper, '审核').trigger('click')
    const select = wrapper.findAllComponents(NSelect).find(item => item.attributes('aria-label') === '当前审核人')!
    select.vm.$emit('update:value', '12')
    await wrapper.vm.$nextTick()
    expect(buttonByText(wrapper, '审核中').attributes('aria-pressed')).toBe('true')
    expect(wrapper.emitted('apply')).toBeUndefined()
    await buttonByText(wrapper, '应用筛选').trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[2]).toMatchObject({ progress: 'claimed', reviewer: '12' })
  })

  it('restores the committed reviewer and removes impossible combinations on node changes', async () => {
    const original = filters()
    original.status = ['PendingAudit']
    const wrapper = mount(TaskFilterPanel, { props: { filters: original, node: { stage: '', progress: 'claimed', reviewer: '9' } } })
    expect(buttonByText(wrapper, '审核中').attributes('aria-pressed')).toBe('true')
    for (const name of ['待领取', '交班待接手']) {
      await buttonByText(wrapper, name).trigger('click')
      expect(wrapper.find('.auditor-picker').exists()).toBe(false)
    }
    await buttonByText(wrapper, '修图中').trigger('click')
    expect(wrapper.find('.audit-filters').exists()).toBe(false)
    await buttonByText(wrapper, '应用筛选').trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ status: ['InProgress'] })
    expect(wrapper.emitted('apply')?.[0]?.[2]).toMatchObject({ stage: 'retouch', progress: '', reviewer: '' })
    expect(original.status).toEqual(['PendingAudit'])
  })

  it('keeps the precise handover node when adding a second status', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters() } })
    for (const label of ['审核', '交班待接手', '多选', '已指派', '应用筛选']) {
      await buttonByText(wrapper, label).trigger('click')
    }
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ status: [], nodes: ['handover', 'Assigned'] })
    expect(wrapper.emitted('apply')?.[0]?.[2]).toMatchObject({ progress: '', reviewer: '' })
  })

  it('preserves the selected reviewer as the current handler across multiple nodes', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: { ...filters(), status: ['PendingAudit'] }, node: { stage: '', progress: 'claimed', reviewer: '12' } } })
    for (const name of ['多选', '设计中', '应用筛选']) await buttonByText(wrapper, name).trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ personId: '12', personRole: 'handler', nodes: ['claimed', 'design'] })
  })

  it('keeps design and retouch separate when switching modes and hides all terminal mine nodes', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters(), mine: true } })
    for (const label of ['设计中', '多选', '审核待领取', '应用筛选']) await buttonByText(wrapper, label).trigger('click')
    expect(wrapper.emitted('apply')?.[0]?.[0]).toMatchObject({ nodes: ['design', 'unclaimed'] })
    for (const label of ['已归档','已结单','已终止']) expect(wrapper.text()).not.toContain(label)
  })

  it('prevents contradictory designer filters and reversed dates', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { pool: true, filters: { ...filters(), taskCategory: 'customization', assigneeId: '12' } } })
    expect(wrapper.get('[role="alert"]').text()).toContain('没有设计师')
    await buttonByText(wrapper, '应用筛选').trigger('click')
    expect(wrapper.emitted('apply')).toBeUndefined()
    const dates = mount(TaskFilterPanel, { props: { filters: { ...filters(), dateFrom: '2026-12-21', dateTo: '2026-12-20' } } })
    expect(dates.get('[role="alert"]').text()).toContain('结束日期')
  })

  it('debounces counts, aborts superseded previews and ignores stale responses', async () => {
    vi.useFakeTimers()
    const mock = vi.mocked(tasksApi.nodeCounts)
    let finish!: (value: never) => void
    mock.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    mock.mockResolvedValueOnce({ data: { data: { total: 7, claimed: 4, handover: 3 } } } as never)
    const wrapper = mount(TaskFilterPanel, { props: {
      filters: filters(), countParams: (_, keyword) => ({ keyword }),
    } })
    try {
      await vi.advanceTimersByTimeAsync(251)
      const firstSignal = mock.mock.calls[0][1]
      await wrapper.get('.keyword-section input').setValue('A')
      await wrapper.get('.keyword-section input').setValue('AB')
      expect(firstSignal?.aborted).toBe(true)
      await vi.advanceTimersByTimeAsync(251)
      expect(mock).toHaveBeenCalledTimes(2)
      expect(mock.mock.calls[1][0]).toEqual({ keyword: 'AB' })
      finish({ data: { data: { total: 99 } } } as never)
      await flushPromises()
      expect(wrapper.get('.any-node').text()).toContain('7')
      expect(wrapper.get('.any-node').text()).not.toContain('99')
      expect(wrapper.findAll('.status-option').find(b => b.text().startsWith('审核'))?.text()).toContain('7')
    } finally {
      wrapper.unmount()
      vi.useRealTimers()
    }
  })

  it('uses named node buttons for accessible status filtering', async () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    const pendingAudit = wrapper.findAll('.status-option').find((item) => item.text() === '审核')
    expect(pendingAudit?.attributes('aria-pressed')).toBe('false')

    await pendingAudit!.trigger('click')
    expect(pendingAudit?.attributes('aria-pressed')).toBe('true')
    await buttonByText(wrapper, '应用筛选').trigger('click')

    const payload = wrapper.emitted('apply')?.[0] as [TaskListFilters, string]
    expect(payload[0].status).toEqual(['PendingAudit'])
  })

  it('renders dropdowns inside the drawer stacking context and exposes the three priority choices', () => {
    const wrapper = mount(TaskFilterPanel, { props: { filters: filters(), keyword: '' } })
    expect(wrapper.findAllComponents(NSelect).every((select) => select.props('to') === false)).toBe(true)
    expect(wrapper.findAllComponents(NDatePicker).every((picker) => picker.props('to') === false)).toBe(true)
    const priority = wrapper.findAllComponents(NSelect).find((select) => select.attributes('aria-label') === '优先级')
    expect(priority?.props('options')).toEqual([
      { label: '普通', value: 'normal' },
      { label: '加急', value: 'high' },
      { label: '出单画图', value: 'drawing' },
    ])
  })

  it('resets the local draft without mutating parent props', async () => {
    const original = { ...filters(), status: ['PendingAudit'] as TaskListFilters['status'], ownerDepartment: '10' }
    const wrapper = mount(TaskFilterPanel, { props: { filters: original, keyword: 'SKU-A' } })

    await buttonByText(wrapper, '重置').trigger('click')
    const payload = wrapper.emitted('reset')?.[0] as [TaskListFilters, string]
    expect(payload[0]).toEqual(filters())
    expect(payload[1]).toBe('')
    expect(original.status).toEqual(['PendingAudit'])
    expect(original.ownerDepartment).toBe('10')
  })
})
