import type { ArchiveVirtualFile } from '@aw/shared/api/assetWorkbenchApi'

// All mounted archive browsers in this tab share the same preview bandwidth.
const concurrency = 3
export const maxAutoThumbnailBytes = 2 * 1024 * 1024
const maxLargeJpegBytes = 48 * 1024 * 1024

export function archiveTileRendition(file: ArchiveVirtualFile) {
  if (!file.preview_url || file.file_size <= 0) return
  if (usesTIFFEmbeddedPreview(file)) return hasEmbeddedPreview(file) ? 'embedded-preview' : undefined
  if (file.file_size <= maxAutoThumbnailBytes && (file.mime_type?.startsWith('image/') || /\.(jpe?g|png|gif|webp|bmp|svg)$/i.test(file.name))) return 'thumbnail'
  if (file.file_size > maxAutoThumbnailBytes && file.file_size <= maxLargeJpegBytes && file.mime_type === 'image/jpeg') return 'large-jpeg-thumbnail'
}

export function usesTIFFEmbeddedPreview(file: ArchiveVirtualFile) {
  return file.mime_type === 'image/tiff' && file.file_size > maxAutoThumbnailBytes
}

export function hasEmbeddedPreview(file: ArchiveVirtualFile) {
  return !!file.preview_url && new URLSearchParams(file.preview_url.split('?')[1]).get('rendition') === 'embedded-preview'
}

export function archivePreviewHint(file: ArchiveVirtualFile) {
  if (usesTIFFEmbeddedPreview(file)) return '此 TIFF 暂无在线预览，请下载原件后查看'
  return '该格式暂不能在线预览，可下载后查看'
}

export function archiveEntryError(err: unknown) {
  if (err instanceof Error && 'status' in err && err.status === 404) return '未找到压缩包或包内文件，请关闭后重新打开压缩包'
  return err instanceof Error ? err.message : '预览加载失败'
}

let active = 0
const waiting = new Set<() => void>()

async function acquire(signal: AbortSignal) {
  signal.throwIfAborted()
  if (active < concurrency) {
    active++
    return
  }
  await new Promise<void>((resolve, reject) => {
    const start = () => {
      waiting.delete(start)
      signal.removeEventListener('abort', abort)
      resolve()
    }
    const abort = () => {
      waiting.delete(start)
      reject(signal.reason)
    }
    waiting.add(start)
    signal.addEventListener('abort', abort, { once: true })
  })
}

export async function loadArchiveThumbnail<T>(fetch: () => Promise<T>, signal: AbortSignal): Promise<T> {
  await acquire(signal)
  try {
    signal.throwIfAborted()
    return await fetch()
  } finally {
    const next = waiting.values().next().value
    if (next) next()
    else active--
  }
}
