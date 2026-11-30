import { archivePreviewHint, hasEmbeddedPreview, usesTIFFEmbeddedPreview } from './archiveThumbnails'
import { assetWorkbenchApi, type ArchiveVirtualFile } from '@aw/shared/api/assetWorkbenchApi'

export async function createArchiveEntryObjectUrl(fileId: number, file: ArchiveVirtualFile, signal?: AbortSignal, rendition?: 'thumbnail' | 'large-jpeg-thumbnail' | 'embedded-preview'): Promise<string> {
  if (usesTIFFEmbeddedPreview(file) && !hasEmbeddedPreview(file)) throw new Error(archivePreviewHint(file))
  const representation = rendition ?? (usesTIFFEmbeddedPreview(file) ? 'embedded-preview' : undefined)
  const blob = await assetWorkbenchApi.getArchiveEntryBlob(fileId, file.path, 'inline', signal, representation)
  return URL.createObjectURL(blob)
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
