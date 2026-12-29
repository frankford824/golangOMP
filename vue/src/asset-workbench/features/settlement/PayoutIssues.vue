<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import type { SettlementPayoutIssue } from '@aw/shared/api/assetWorkbenchApi'

defineProps<{
  batchNo: string
  blocked: boolean
  people: SettlementPayoutIssue[]
  canEdit: boolean
}>()
const fields: Record<SettlementPayoutIssue['missing_fields'][number], string> = {
  real_name: '姓名',
  id_card: '身份证号',
  alipay_account: '支付宝账号',
}
const panel = ref<HTMLElement>()
onMounted(() => panel.value?.focus())
</script>

<template>
  <section ref="panel" class="aw-inline-alert aw-payout-issues" :class="blocked ? 'aw-inline-alert--error' : 'aw-inline-alert--warning'"
    role="alert" aria-label="批次待补资料" tabindex="-1">
    <strong>{{ blocked ? '批次未确认' : '批次已生成' }}，{{ people.length }} 人需要补全资料</strong>
    <span>{{ batchNo }}</span>
    <ul>
      <li v-for="person in people" :key="person.payee_user_id">
        <strong>{{ person.payee_name || '姓名未填写' }} · 编号 {{ person.personnel_no }}</strong>
        <span>缺少{{ person.missing_fields.map(key => fields[key]).join('、') }}</span>
        <RouterLink v-if="canEdit" class="aw-text-link" target="_blank" rel="noopener"
          :to="{ path: '/settings/people', query: { user_id: person.payee_user_id } }"
          :aria-label="`补全编号 ${person.personnel_no} 的人员资料（新窗口）`">去补全</RouterLink>
      </li>
    </ul>
    <span>{{ canEdit ? '补全资料后' : '请联系人员管理员补全资料后' }}，再确认此批次，无需重新生成。</span>
  </section>
</template>
