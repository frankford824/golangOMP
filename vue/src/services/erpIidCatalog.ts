import { erpApi } from '@/services/api/erpApi'
import type { ErpIidOption } from '@/domain/erp-iid-presets'

export const ERP_IID_DISPLAY_LIMIT = 160

function iidKey(value: string): string {
  return value.trim().toLowerCase()
}

/** Each search reads only the visible page. The server ranks an exact i_id first. */
export async function fetchErpIidOptions(keyword = '', signal?: AbortSignal, pageSize = ERP_IID_DISPLAY_LIMIT) {
  const response = await erpApi.getIids({ q: keyword.trim(), page: 1, page_size: pageSize }, signal)
  if (signal?.aborted) throw new Error('ERP 款式查询已取消')
  const payload = response.data
  if (!payload || !Array.isArray(payload.data)) throw new Error('ERP 款式查询返回格式异常')
  const rows: Array<Record<string, unknown>> = payload.data
  const pagination = payload.pagination
  if (!pagination && rows.length >= pageSize && pageSize !== 1) throw new Error('ERP 款式查询缺少分页信息')
  const total = pagination ? Number(pagination.total) : rows.length
  const size = pagination ? Number(pagination.page_size) : pageSize
  if (!Number.isSafeInteger(total) || total < 0 || !Number.isSafeInteger(size) || size <= 0 ||
      (pagination?.page != null && Number(pagination.page) !== 1)) {
    throw new Error('ERP 款式查询分页信息异常')
  }
  if (rows.length < Math.min(size, total)) throw new Error('ERP 款式查询结果不完整，请重试')

  const items = new Map<string, ErpIidOption>()
  for (const row of rows) {
    if (!row || typeof row.i_id !== 'string' || !row.i_id.trim()) continue
    const i_id = row.i_id.trim()
    const category = String(row.category ?? '').trim()
    const category_name = String(row.category_name ?? category).trim()
    items.set(iidKey(i_id), { i_id, label: i_id, category, category_name })
  }
  return { items: [...items.values()], total }
}

export async function isValidErpIid(iid: string): Promise<boolean> {
  if (!iid.trim()) return false
  const { items } = await fetchErpIidOptions(iid, undefined, 1)
  return items.some((item) => iidKey(item.i_id) === iidKey(iid))
}
