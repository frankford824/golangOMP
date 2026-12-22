import { archiveTileRendition, archivePreviewHint, hasEmbeddedPreview, usesTIFFEmbeddedPreview } from './archiveThumbnails'
import { assetWorkbenchApi, type ArchiveVirtualFile } from '@aw/shared/api/assetWorkbenchApi'

// Key by the authorized listing row, so new listings and login sessions
// cannot retrieve another row's cached content. Retain at most 6 MiB.
const covers = new Map<ArchiveVirtualFile, Blob>()

export async function createArchiveEntryObjectUrl(fileId: number, file: ArchiveVirtualFile, signal?: AbortSignal, rendition?: 'thumbnail' | 'large-jpeg-thumbnail' | 'embedded-preview' | 'display-jpeg'): Promise<string> {
  if (usesTIFFEmbeddedPreview(file) && !hasEmbeddedPreview(file)) throw new Error(archivePreviewHint(file))
  const representation = rendition ?? (usesTIFFEmbeddedPreview(file) ? 'embedded-preview' : undefined)
  const cacheable = file.mime_type === 'image/jpeg' && (rendition === 'thumbnail' || rendition === 'large-jpeg-thumbnail')
  const cached = cacheable && covers.get(file)
  if (cached) return URL.createObjectURL(cached)
  const blob = await assetWorkbenchApi.getArchiveEntryBlob(fileId, file.path, 'inline', signal, representation)
  signal?.throwIfAborted()
  if (cacheable && blob.size <= 256 * 1024) {
    if (covers.size >= 24) covers.delete(covers.keys().next().value!)
    covers.set(file, blob)
  }
  return URL.createObjectURL(blob)
}

export async function loadArchivePreview(fileId: number, file: ArchiveVirtualFile, signal: AbortSignal, show: (url: string, isCover: boolean) => void) {
  const rendition = archiveTileRendition(file)
  let hasCover = false
  if (file.mime_type === 'image/jpeg' && rendition && (covers.has(file) || file.file_size > 4096)) {
    try {
      const url = await createArchiveEntryObjectUrl(fileId, file, signal, rendition)
      if (signal.aborted) { URL.revokeObjectURL(url); return }
      show(url, true)
      hasCover = true
    } catch {
      signal.throwIfAborted()
    }
  }
  const displayJPEG = file.mime_type === 'image/jpeg' && file.preview_url?.endsWith('&rendition=display-jpeg')
  const original = await createArchiveEntryObjectUrl(fileId, file, signal, displayJPEG ? 'display-jpeg' : undefined)
  try {
    signal.throwIfAborted()
    if (hasCover) {
      const image = new Image()
      image.src = original
      await image.decode()
      signal.throwIfAborted()
    }
    show(original, false)
  } catch (err) {
    URL.revokeObjectURL(original)
    throw err
  }
}

export async function downloadArchiveEntryBlob(fileId: number, file: ArchiveVirtualFile, signal?: AbortSignal): Promise<void> {
  const blob = await assetWorkbenchApi.getArchiveEntryBlob(fileId, file.path, 'attachment', signal)
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = file.name || 'archive-entry'
  document.body.appendChild(link)
  link.click()
  link.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 0)
}
