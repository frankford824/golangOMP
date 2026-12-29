// @vitest-environment jsdom
import { mount, RouterLinkStub } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import type { SettlementPayoutIssue } from '@aw/shared/api/assetWorkbenchApi'
import PayoutIssues from './PayoutIssues.vue'

const people: SettlementPayoutIssue[] = [
  { payee_user_id: 15, personnel_no: 'J83', payee_name: '小林', missing_fields: ['id_card'] },
  { payee_user_id: 23, personnel_no: '23', missing_fields: ['real_name', 'alipay_account'] },
]

function render(blocked: boolean, canEdit: boolean) {
  return mount(PayoutIssues, {
    props: { batchNo: 'TEST-100', people, blocked, canEdit },
    global: { stubs: { RouterLink: RouterLinkStub } },
  })
}

describe('batch payout warnings', () => {
  it('identifies each payee and links the correct user ID, including when the name is blank', () => {
    const wrapper = render(true, true)
    expect(wrapper.get('[role="alert"]').text()).toContain('批次未确认，2 人需要补全资料')
    const rows = wrapper.findAll('li')
    expect(rows[0].text()).toContain('小林 · 编号 J83')
    expect(rows[0].text()).toContain('缺少身份证号')
    expect(rows[1].text()).toContain('姓名未填写 · 编号 23')
    expect(rows[1].text()).toContain('缺少姓名、支付宝账号')
    expect(rows[0].getComponent(RouterLinkStub).props('to')).toEqual({ path: '/settings/people', query: { user_id: 15 } })
  })

  it('distinguishes successful generation and does not offer edits without profile permissions', () => {
    const wrapper = render(false, false)
    expect(wrapper.text()).toContain('批次已生成')
    expect(wrapper.text()).toContain('请联系人员管理员')
    expect(wrapper.findComponent(RouterLinkStub).exists()).toBe(false)
  })
})
