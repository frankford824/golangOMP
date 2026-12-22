import { computed, ref } from 'vue'
import type { ErpIidOption } from '@/domain/erp-iid-presets'
import { fetchErpIidOptions } from '@/services/erpIidCatalog'

export function useErpIidOptions() {
  const loading = ref(false)
  const items = ref<ErpIidOption[]>([])
  const total = ref(0)
  const error = ref('')
  const hasLoaded = ref(false)
  let seq = 0
  let activeAbort: AbortController | null = null

  function reset() {
    seq += 1
    activeAbort?.abort()
    activeAbort = null
    items.value = []
    total.value = 0
    error.value = ''
    hasLoaded.value = false
    loading.value = false
  }

  async function loadIids(keyword = ''): Promise<void> {
    reset()
    const requestSeq = seq
    const controller = new AbortController()
    activeAbort = controller
    loading.value = true
    try {
      const options = await fetchErpIidOptions(keyword, controller.signal)
      if (controller.signal.aborted || requestSeq !== seq) return
      items.value = options.items
      total.value = options.total
      hasLoaded.value = true
    } catch {
      if (controller.signal.aborted || requestSeq !== seq) return
      error.value = 'ERP 款式查询失败，请重试；当前未提供可选项'
    } finally {
      if (requestSeq === seq) {
        loading.value = false
        activeAbort = null
      }
    }
  }

  const selectOptions = computed(() => items.value.map((item) => ({
    value: item.i_id,
    label: item.category_name && item.category_name !== item.i_id
      ? `${item.i_id}（ERP 分类：${item.category_name}）` : item.i_id,
  })))

  return { loading, items, total, error, hasLoaded, selectOptions, loadIids, reset }
}
