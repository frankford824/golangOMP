// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { isValidErpIid } from '@/services/erpIidCatalog'
import IIdSelector from './IIdSelector.vue'
import { erpApi } from '@/services/api/erpApi'

vi.mock('@/services/api/erpApi', () => ({ erpApi: { getIids: vi.fn() } }))

describe('IIdSelector', () => {
  beforeEach(() => { vi.resetAllMocks(); vi.useFakeTimers() })
  afterEach(() => { vi.useRealTimers(); document.body.innerHTML = '' })

  it('shows server matches by SKU, allows selection, and preserves a value during other searches', async () => {
    vi.mocked(erpApi.getIids).mockResolvedValue({ data: { data: [{ i_id: '定制喷绘布' }] } } as never)
    const wrapper = mount(IIdSelector, { props: { modelValue: '常规喷绘布' }, attachTo: document.body })
    await flushPromises()
    expect(wrapper.get('.base-select-trigger-button').text()).toContain('常规喷绘布')
    await wrapper.get('.base-select-trigger-button').trigger('click')
    const input = document.querySelector('input[type="search"]') as HTMLInputElement
    input.value = 'HQT13217'
    input.dispatchEvent(new Event('input', { bubbles: true }))
    await vi.advanceTimersByTimeAsync(300)
    await flushPromises()
    expect(erpApi.getIids).toHaveBeenLastCalledWith({ q: 'HQT13217', page: 1, page_size: 160 }, expect.any(AbortSignal))
    const option = document.querySelector('[role="listbox"] button') as HTMLButtonElement
    expect(option.textContent).toContain('定制喷绘布')
    option.click()
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')?.[0]).toEqual(['定制喷绘布'])
    wrapper.unmount()
  })

  it('shows only the exact style code before and after a category search', async () => {
    const code = 'KT(覆膜)'
    const category = '海报分类'
    vi.mocked(erpApi.getIids).mockResolvedValue({
      data: { data: [{ i_id: code, category_name: category }, { i_id: 'HZS', category: '其他分类' }] },
    } as never)
    const wrapper = mount(IIdSelector, { props: { modelValue: code }, global: { stubs: { teleport: true } } })
    try {
      await flushPromises()
      const trigger = wrapper.get('[aria-haspopup="listbox"]')
      expect(trigger.text()).toContain(code)
      expect(trigger.text()).not.toContain(category)
      await trigger.trigger('click')
      const labels = () => wrapper.findAll('[role="listbox"] button').map(option => option.text())
      expect(labels()).toEqual([code, 'HZS'])
      await wrapper.get('input[type="search"]').setValue(category)
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()
      expect(erpApi.getIids).toHaveBeenLastCalledWith({ q: category, page: 1, page_size: 160 }, expect.any(AbortSignal))
      expect(labels()).toEqual([code, 'HZS'])
      await wrapper.get('[role="listbox"] button').trigger('click')
      expect(wrapper.emitted('update:modelValue')).toEqual([[code]])
      expect(trigger.text()).not.toContain(category)
    } finally {
      wrapper.unmount()
    }
  })

  it('separates query failure from an empty result and exposes a working retry', async () => {
    vi.mocked(erpApi.getIids).mockRejectedValueOnce(new Error('offline')).mockResolvedValueOnce({ data: { data: [] } } as never)
    const wrapper = mount(IIdSelector, { props: { modelValue: '定制喷绘布' }, attachTo: document.body })
    await flushPromises()
    expect(wrapper.text()).toContain('ERP 款式查询失败')
    expect(wrapper.get('.base-select-trigger-button').text()).toContain('定制喷绘布')
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    await wrapper.get('.base-select-trigger-button').trigger('click')
    const retry = document.querySelector('[role="listbox"] button') as HTMLButtonElement
    expect(retry.textContent).toBe('重试查询')
    retry.click()
    await flushPromises()
    expect(wrapper.text()).not.toContain('查询失败')
    expect(wrapper.text()).toContain('未找到已同步的 ERP 款式')
    expect(document.querySelector('[role="listbox"]')).not.toBeNull()
    expect(wrapper.emitted('update:modelValue')).toBeUndefined()
    wrapper.unmount()
  })

  it('renders the visible catalog once and can search, select and validate a rare style', async () => {
    const catalog = Array.from({ length: 4080 }, (_, i) => ({ i_id: 'KT' + i }))
    const requests = vi.mocked(erpApi.getIids).mockImplementation(async (params) => {
      const size = params!.page_size!
      const matches = params!.q ? catalog.filter(row => row.i_id === params!.q) : catalog
      return { data: { data: matches.slice(0, size), pagination: { page: 1, page_size: size, total: matches.length } } } as never
    })
    const wrapper = mount(IIdSelector, { props: { modelValue: 'KT4000' }, global: { stubs: { teleport: true } } })
    try {
      await flushPromises()
      const trigger = wrapper.get('[aria-haspopup="listbox"]')
      expect(trigger.text()).toContain('KT4000')
      await trigger.trigger('click')
      expect(wrapper.findAll('[role="listbox"] button')).toHaveLength(160)
      expect(wrapper.text()).toContain('还有 3920 项')
      expect(requests).toHaveBeenCalledTimes(1)

      const input = wrapper.get('input[type="search"]')
      await input.setValue('KT4')
      await input.setValue('KT4001')
      await vi.advanceTimersByTimeAsync(300)
      await flushPromises()
      expect(requests).toHaveBeenCalledTimes(2)
      expect(wrapper.text()).not.toContain('还有 3920 项')
      const option = wrapper.get('[role="listbox"] button')
      expect(option.text()).toBe('KT4001')
      await option.trigger('click')
      expect(wrapper.emitted('update:modelValue')).toEqual([['KT4001']])
      expect(await isValidErpIid('KT4001')).toBe(true)
      expect(requests).toHaveBeenCalledTimes(3)
    } finally {
      wrapper.unmount()
    }
  })
})
