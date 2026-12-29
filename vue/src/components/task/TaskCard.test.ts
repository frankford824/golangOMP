// @vitest-environment jsdom

import { mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import { createMemoryHistory, createRouter } from 'vue-router'

const flags = vi.hoisted(() => ({ oaEnabled: false }))
vi.mock('@/oa/access', () => ({ get oaEnabled() { return flags.oaEnabled } }))

import type { Task } from '@/domain/types/task'
import TaskCard from './TaskCard.vue'

function mountCard(priority: Task['priority'], router?: ReturnType<typeof createRouter>) {
  return mount(TaskCard, {
    global: { plugins: router ? [router] : [] },
    props: {
      task: {
        id: '42',
        taskNo: 'RW-TEST-001',
        createdAt: '2026-07-28T00:05:25Z',
        updatedAt: '2026-07-29T22:57:00Z',
        priority,
        status: 'PendingAssign',
        taskType: 'NEW_PRODUCT_DEV',
      } as Task,
      selected: false,
      overdue: false,
      claimable: false,
      customization: false,
      title: '测试任务',
      sku: 'CGK001067',
      ownership: '运营部',
      creator: '运营测试账号01',
      designer: '-',
      showDesigner: false,
      categoryLabel: '常规任务',
      categoryKind: 'normal',
      showLaneTag: false,
      isRetouch: false,
      isBatch: false,
      batchCount: 0,
      batchPreview: [],
      hasMoreBatch: false,
      claiming: false,
      claimDisabled: false,
      claimLabel: '接单',
      canCopyNo: true,
      canCopyTitle: true,
      canCopySku: true,
      dueText: '2026/07/31 20:00',
    },
  })
}

describe('TaskCard', () => {
  it('shows only selected users, summarizes reasons and expands without opening the task', async () => {
    const wrapper = mountCard('normal')
    expect(wrapper.find('[aria-label="关联原因"]').exists()).toBe(false)
    const task = wrapper.props('task')
    await wrapper.setProps({ personName: (id: string) => id === '7' ? '小周' : '小徐', task: {
      ...task, personMatches: [
        { person_id: 7, reasons: ['custom_review', 'approved', 'delivery', 'delivery', 'reopened'] },
        { person_id: 8, reasons: ['creator'] },
      ],
    } })
    const panel = wrapper.get('[aria-label="关联原因"]')
    expect(panel.text()).toContain('小周')
    expect(panel.text()).toContain('审核过定制')
    expect(panel.text()).toContain('小徐')
    expect(panel.text()).toContain('审核过定制、上传过成品')
    expect(panel.text()).not.toContain('重开过任务')
    expect(panel.get('button').text()).toBe('另有 2 项')
    await panel.get('button').trigger('click')
    expect(panel.text()).toContain('上传过成品、重开过任务')
    expect(panel.text()).not.toMatch(/执行人|替换人/)
    expect(wrapper.emitted('click')).toBeUndefined()
    await wrapper.setProps({ task })
    expect(wrapper.find('[aria-label="关联原因"]').exists()).toBe(false)
  })

  it('keeps each copy action beside its full value without triggering card navigation', async () => {
    const wrapper = mountCard('drawing')
    const taskNo = 'RW-20261229-A-012712'
    await wrapper.setProps({ task: { ...wrapper.props('task'), taskNo } })
    expect(wrapper.get('.tc-no').text()).toBe(taskNo)
    for (const selector of ['.tc-number', '.tc-heading', '.tc-sku']) {
      await wrapper.get(selector + ' button').trigger('click')
    }
    expect(wrapper.emitted('copy')).toEqual([
      [taskNo, '任务号'], ['测试任务', '任务名称'], ['CGK001067', 'SKU'],
    ])
    expect(wrapper.emitted('click')).toBeUndefined()
  })

  it('keeps sync failures visible and opens the full batch from the status row', async () => {
    const wrapper = mountCard('normal')
    const sku = '4个SKU · 已同步3 · 失败1'
    await wrapper.setProps({
      isBatch: true, batchCount: 4, hasMoreBatch: true, sku,
      batchPreview: [{ key: '4', seq: 4, skuCode: 'CGP003015', summary: '新年门贴', matched: true }],
    })
    expect(wrapper.get('.tc-meta-sku').text()).toBe(sku)
    expect(wrapper.get('.tc-batch-row').text()).toContain('匹配 · 新年门贴')
    await wrapper.get('.tc-status .tc-batch-more').trigger('click')
    expect(wrapper.emitted('openBatch')).toHaveLength(1)
    await wrapper.setProps({ hasMoreBatch: false, batchCount: 2 })
    expect(wrapper.find('.tc-batch-more').exists()).toBe(false)
    expect(wrapper.get('.tc-batch-count').text()).toBe('共 2 项')
  })

  it('renders a navigable OA title and separate copy buttons', async () => {
    const router = createRouter({ history: createMemoryHistory(), routes: [
      { path: '/', component: { template: '<div />' } },
      { path: '/tasks/:id', component: { template: '<div />' } },
    ] })
    await router.push('/')
    flags.oaEnabled = true
    const wrapper = mountCard('normal', router)
    try {
      expect(wrapper.get('a.tc-title').attributes('href')).toBe('/tasks/42')
      expect(wrapper.find('.tc-copy-toolbar').exists()).toBe(false)
      await wrapper.get('button[aria-label="复制 SKU"]').trigger('click')
      expect(wrapper.emitted('copy')).toEqual([['CGK001067', 'SKU']])
    } finally {
      wrapper.unmount()
      flags.oaEnabled = false
    }
  })

  it('renders drawing priority prominently and preserves update minutes', () => {
    const wrapper = mountCard('drawing')

    expect(wrapper.get('.tc-priority').text()).toBe('出单画图')
    expect(wrapper.get('.tc-priority').classes()).toContain('tc-priority--drawing')
    expect(wrapper.get('.tc-meta').text()).toContain('创建人')
    expect(wrapper.findAll('.tc-time').map(el => el.text().replace(/-/g, '/'))).toEqual([
      '创建时间 2026/07/28 08:05', '更新 2026/07/29 22:57', '截止 2026/07/31 20:00',
    ])
  })

  it('converts the UTC creation clock across midnight but preserves the business event clock', async () => {
    const wrapper = mountCard('normal')
    await wrapper.setProps({ task: {
      ...wrapper.props('task'), createdAt: '2026-07-28T16:05:25+08:00', updatedAt: '2026-07-29T00:06:00+08:00',
    } })
    expect(wrapper.findAll('.tc-time').slice(0, 2).map(el => el.text().replace(/-/g, '/'))).toEqual([
      '创建时间 2026/07/29 00:05', '更新 2026/07/29 00:06',
    ])
  })

  it('keeps creation time on batch cards and marks unavailable times explicitly', async () => {
    const wrapper = mountCard('normal')
    await wrapper.setProps({ isBatch: true, batchCount: 3, claimable: true, overdue: true })
    expect(wrapper.get('.tc-footer').text()).toMatch(/创建时间 2026[-\/]07[-\/]28 08:05/)
    expect(wrapper.get('.tc-footer button').text()).toBe('接单')
    expect(wrapper.get('.tc-time--overdue').text()).toContain('已逾期')
    await wrapper.setProps({ task: { ...wrapper.props('task'), createdAt: '' } })
    expect(wrapper.get('.tc-footer').text()).toContain('创建时间 —')
  })

  it('renders normal priority without using the urgent tone', () => {
    const wrapper = mountCard('normal')

    expect(wrapper.get('.tc-priority').text()).toBe('普通')
    expect(wrapper.get('.tc-priority').classes()).toContain('tc-priority--normal')
  })
})
