// @vitest-environment jsdom
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { assetWorkbenchApi } from '@aw/shared/api/assetWorkbenchApi'
import QualityErrorsPage from './QualityErrorsPage.vue'

vi.mock('@aw/shared/api/assetWorkbenchApi', () => ({
  assetWorkbenchApi: {
    previewQualityImportExcel: vi.fn().mockResolvedValue([{ sheet: '质检', row: 2, match_status: 'matched', payroll_row_type: 'normal_piecework' }]),
    importErrorExcel: vi.fn().mockResolvedValue({ business_month: '2025-11', total_rows: 1, matched_rows: 1, unmatched_rows: 0, ambiguous_rows: 0 }),
  },
}))

async function render() {
  const router = createRouter({ history: createMemoryHistory(), routes: [{ path: '/', component: QualityErrorsPage }] })
  await router.push('/?month=2025-10')
  return mount(QualityErrorsPage, { global: { plugins: [router, createPinia()], stubs: { WorkbenchDataGrid: true, PersonnelPicker: true } } })
}

// jsdom does not implement page scrolling.
Element.prototype.scrollIntoView = vi.fn()
afterEach(() => { vi.clearAllMocks() })

describe('quality import month selection', () => {
  it('requires an explicit month and allows using the displayed period in one click', async () => {
    const wrapper = await render()
    await wrapper.get('#aw-quality-import .aw-primary-button').trigger('click')
    const file = wrapper.get('input[type=file]')
    expect(file.attributes('disabled')).toBeDefined()
    const panel = wrapper.get('[aria-label="选择导入文件"]')
    await panel.findAll('button').find(b => b.text().includes('使用上方账期 2025-10'))!.trigger('click')
    expect(file.attributes('disabled')).toBeUndefined()
    const month = panel.get('input')
    expect((month.element as HTMLInputElement).value).toBe('2025-10')
    for (const invalid of ['2099-01', '']) {
      await month.setValue(invalid)
      expect(file.attributes('disabled')).toBeDefined()
    }
    expect(assetWorkbenchApi.previewQualityImportExcel).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows the worksheet correction and rechecks a replacement in the same month', async () => {
    const message = '工作表「出错记录导入表」：D3「出错张数」填了“测试姓名”，请填写大于或等于 0 的整数。\n请检查 D3 至 D81，共 79 行。'
    vi.mocked(assetWorkbenchApi.previewQualityImportExcel).mockRejectedValueOnce(new Error(message))
    const wrapper = await render()
    await wrapper.get('[aria-label="出错记录月份"]').setValue('2025-11')
    await wrapper.get('#aw-quality-import .aw-primary-button').trigger('click')
    async function choose(selector: string, file: File) {
      const input = wrapper.get(selector)
      Object.defineProperty(input.element, 'files', { configurable: true, value: [file] })
      await input.trigger('change')
      await flushPromises()
    }
    await choose('[aria-label="选择出错记录 Excel"]', new File(['bad'], '质检.xlsx'))
    const alert = wrapper.get('[aria-label="质检导入校对"] [role=alert]')
    expect(alert.findAll('p').map(p => p.text())).toEqual(message.split('\n'))
    const fixed = new File(['corrected'], '质检.xlsx')
    await choose('[aria-label="重新选择质检 Excel"]', fixed)
    expect(assetWorkbenchApi.previewQualityImportExcel).toHaveBeenLastCalledWith('2025-11', fixed, expect.any(AbortSignal))
    expect(wrapper.find('[aria-label="质检导入校对"] [role=alert]').exists()).toBe(false)
    expect(assetWorkbenchApi.importErrorExcel).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('shows unmatched work with its sheet and row and blocks import without offering a manual payroll type', async () => {
    vi.mocked(assetWorkbenchApi.previewQualityImportExcel).mockResolvedValueOnce([{
      sheet: 1, row: 10, payee_name: '测试', occurred_date: '2025-11-01', difficulty_class: 'C', error_count: 1,
      issue_description: '', order_no: 'QA100', file_name: '', payroll_row_type: '', needs_payroll_type: false,
      match_status: 'unmatched', message: '未找到此订单号', blocking: true,
    }])
    const wrapper = await render()
    await wrapper.get('[aria-label="出错记录月份"]').setValue('2025-11')
    await wrapper.get('#aw-quality-import .aw-primary-button').trigger('click')
    const input = wrapper.get('input[type=file]')
    Object.defineProperty(input.element, 'files', { value: [new File(['qa'], '质检.xlsx')] })
    await input.trigger('change')
    await flushPromises()
    const panel = wrapper.get('[aria-label="质检导入校对"]')
    expect(panel.text()).toContain('1 / 10')
    expect(panel.text()).toContain('未找到此订单号')
    expect(panel.find('select').exists()).toBe(false)
    expect(panel.get('.aw-primary-button').attributes('disabled')).toBeDefined()
    expect(panel.text()).toContain('重新选择 Excel')
    expect(assetWorkbenchApi.importErrorExcel).not.toHaveBeenCalled()
    wrapper.unmount()
  })

  it('carries the manually selected history month through review and explicit confirmation', async () => {
    const wrapper = await render()
    await wrapper.get('[aria-label="出错记录月份"]').setValue('2025-11')
    await wrapper.get('#aw-quality-import .aw-primary-button').trigger('click')
    const input = wrapper.get('input[type=file]')
    expect(input.attributes('disabled')).toBeUndefined()
    const file = new File(['fixture'], '质检.xlsx')
    Object.defineProperty(input.element, 'files', { value: [file] })
    await input.trigger('change')
    await flushPromises()
    expect(assetWorkbenchApi.previewQualityImportExcel).toHaveBeenCalledWith('2025-11', file, expect.any(AbortSignal))
    expect(assetWorkbenchApi.importErrorExcel).not.toHaveBeenCalled()
    await wrapper.get('[aria-label="质检导入校对"] .aw-primary-button').trigger('click')
    await flushPromises()
    expect(assetWorkbenchApi.importErrorExcel).toHaveBeenCalledWith('2025-11', file)
    expect(wrapper.text()).toContain('2025-11 已导入 1 行')
    wrapper.unmount()
  })
})
