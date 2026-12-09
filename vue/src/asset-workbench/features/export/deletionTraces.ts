import { assetWorkbenchApi, type AssetWorkbenchEventRow } from '@aw/shared/api/assetWorkbenchApi'

const beijingTime = new Intl.DateTimeFormat('sv-SE', {
  timeZone: 'Asia/Shanghai', year: 'numeric', month: '2-digit', day: '2-digit',
  hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23',
})

export function deletionTimeLabel(value: string) {
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : beijingTime.format(date)
}

export async function exportDeletionTraces(filters: Record<string, unknown>, signal: AbortSignal) {
  const { Workbook } = await import('exceljs')
  const book = new Workbook()
  const works = book.addWorksheet('作废作品')
  const files = book.addWorksheet('删除文件')
  for (const sheet of [works, files]) {
    const columns: [string, number][] = [
      ['审计事件编号', 16], ['日志时间（北京时间）', 24], ['操作者', 18], ['操作者编号', 16],
      ['作品编号', 16], ['系统订单号', 32], ['原因', 36], ['提交编号', 32], ['难度分类', 12], ['账期', 12],
    ]
    if (sheet === files) columns.push(['文件编号', 16], ['原始文件名', 48], ['原始相对路径', 55], ['上传目录', 24])
    else columns.push(['作废快照时间（北京时间）', 28])
    sheet.columns = columns.map(([header, width]) => ({ header, width }))
    sheet.getRow(1).font = { bold: true }
    sheet.views = [{ state: 'frozen', ySplit: 1 }]
    sheet.autoFilter = { from: { row: 1, column: 1 }, to: { row: 1, column: columns.length } }
  }

  let beforeID: number | undefined
  for (;;) {
    signal.throwIfAborted()
    const result = await assetWorkbenchApi.listEvents({ ...filters, view: 'deletions', before_id: beforeID, page: 1, page_size: 100 }, signal)
    for (const event of result.items) {
      const trace = event.deletion_trace
      if (!trace || (beforeID !== undefined && event.id >= beforeID) || !['item.voided','file.deleted'].includes(event.event_type)) {
        throw new Error('删除痕迹数据不完整，请刷新后重试。')
      }
      const common = [event.id, deletionTimeLabel(event.created_at), actorLabel(event), event.actor_user_id, trace.work_id, trace.order_no || '', event.reason, trace.submission_no, trace.difficulty_class, trace.business_month]
      if (event.event_type === 'file.deleted') files.addRow([...common, event.entity_id, trace.filename, trace.relative_path, trace.directory])
      else works.addRow([...common, trace.voided_at && deletionTimeLabel(trace.voided_at)])
      beforeID = event.id
    }
    if (result.items.length < 100) break
  }
  if (works.rowCount + files.rowCount === 2) return null
  const buffer = await book.xlsx.writeBuffer()
  signal.throwIfAborted()
  const url = URL.createObjectURL(new Blob([buffer], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' }))
  const link = document.createElement('a')
  link.href = url
  link.download = `工作台删除痕迹-${filters.date || '全部日期'}${filters.actor_user_id ? '-人员'+filters.actor_user_id : ''}.xlsx`
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 0)
  return { works: works.rowCount - 1, files: files.rowCount - 1 }
}

function actorLabel(event: AssetWorkbenchEventRow) {
  return event.actor_display_name || event.actor_username || (event.actor_user_id ? `人员编号 ${event.actor_user_id}` : '系统')
}
