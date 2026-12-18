<template>
  <section class="resource-rail" :class="{ 'oa-resource-rail': oaEnabled }" aria-label="任务资源链路">
    <header>
      <div><p>任务资源链路</p><h2>参考图、有效源文件与最终成品</h2></div>
      <button type="button" @click="$emit('openResources')">SKU 资源总览 <ArrowRight :size="15" aria-hidden="true" /></button>
    </header>
    <div class="rail-grid">
      <article class="rail-column references">
        <div class="column-head"><span>01</span><div><strong>运营参考图</strong><small>{{ resourceReferences.length }} 个附件</small></div><button v-if="failedThumbnails.size" type="button" @click="retryThumbnails">重试缩略图</button><button type="button" @click="openAllReferences">参考资料总览</button></div>
        <div v-if="resourceReferences.length" class="media-strip">
          <div v-for="(file,index) in resourceReferences.slice(0,4)" :key="referenceKey(file,index)" class="rail-media-cell">
          <div class="rail-media-button">
            <AssetPreviewMedia
              v-if="referencePreviewable(file) && referencePreview(file) && taskAssetID(file)"
              class="resource-preview"
              :task-asset-id="taskAssetID(file)"
              :fallback-src="referencePreview(file)"
              :alt="referenceName(file)"
              img-class="resource-preview-shell"
              inner-img-class="resource-preview-img"
            />
            <template v-else-if="referencePreviewable(file) && referenceThumbnail(file)">
              <span v-if="!failedThumbnails.has(referenceThumbnail(file))" class="resource-preview-shell"><img :src="referenceThumbnail(file)" :alt="referenceName(file)" class="reference-thumbnail" style="height:100%" loading="lazy" decoding="async" @error="thumbnailFailed(referenceThumbnail(file))" /></span>
              <span v-else class="reference-thumbnail-error">缩略图暂不可用</span>
            </template>
            <FileText v-else :size="23" aria-hidden="true" />
            <button type="button" class="rail-media-name" :title="referenceName(file)" @click="openReference(file)">{{ referenceName(file) }}</button>
            <small v-if="oaEnabled && file.file_size">{{ fileSize(file.file_size) }}</small>
          </div>
          <OriginalImageDimensions :name="referenceName(file)" :mime-type="file.mime_type" :download-url="file.download_url" :thumbnail-url="referenceThumbnail(file)" :task-asset-id="taskAssetID(file)" />
          </div>
        </div>
        <p v-else class="empty-copy">暂无参考附件</p>
      </article>

      <ArrowRight class="rail-arrow" :size="20" aria-hidden="true" />

      <article class="rail-column sources">
        <div class="column-head"><span>02</span><div><strong>当前有效源文件</strong><small>{{ sourceSummary }}</small></div></div>
        <div v-if="sources.length" class="file-strip">
          <div v-for="source in sources.slice(0,4)" :key="source.task_asset_id"><FileArchive :size="23" aria-hidden="true" /><span><strong>{{ source.file_name }}</strong><small>{{ sourceStageLabel(source.stage) }}<template v-if="oaEnabled && source.file_size"> · {{ fileSize(source.file_size) }}</template></small><OriginalImageDimensions :name="source.file_name" :mime-type="source.mime_type" :download-url="source.download_url" :task-asset-id="source.task_asset_id" /></span></div>
        </div>
        <p v-else class="empty-copy">{{ sourceEmptyCopy }}</p>
      </article>

      <ArrowRight class="rail-arrow" :size="20" aria-hidden="true" />

      <article class="rail-column finals" :class="{ locked: finalLocked }">
        <div class="column-head"><span>03</span><div><strong>最终成品图</strong><small>{{ finalCount }} 张{{ waivedCount ? ` · ${waivedCount} 个 SKU 无需成品图` : setCount ? ` · ${setCount} 个套装` : ' · 单图成品' }}</small></div><LockKeyhole v-if="finalLocked" :size="16" aria-label="设计阶段暂不可上传" /></div>
        <div v-if="finals.length" class="media-strip">
          <div v-for="item in finals.slice(0,4)" :key="item.id" class="rail-media-cell">
          <div class="rail-media-button">
            <AssetPreviewMedia
              v-if="finalPreviewable(item) && finalPreview(item)"
              class="resource-preview"
              :task-asset-id="String(item.task_asset_id)"
              :fallback-src="finalPreview(item)"
              :alt="item.item_name || item.file?.file_name || '最终成品'"
              img-class="resource-preview-shell"
              inner-img-class="resource-preview-img"
            />
            <Images v-else :size="23" aria-hidden="true" />
            <button type="button" class="rail-media-name" @click="$emit('openResources')">{{ item.item_name || item.file?.file_name || ('成品 ' + (item.sort_order + 1)) }}</button>
            <small v-if="oaEnabled && item.file?.file_size">{{ fileSize(item.file.file_size) }}</small>
          </div>
          <OriginalImageDimensions :name="item.file?.file_name" :mime-type="item.file?.mime_type" :download-url="item.file?.download_url" :task-asset-id="item.task_asset_id" />
          </div>
        </div>
        <div v-else-if="finalLocked" class="locked-copy"><LockKeyhole :size="22" aria-hidden="true" /><span><strong>设计阶段不上传成品</strong><small>审核人员会按设计判定的单图或套装模式完成定稿。</small></span></div>
        <p v-else class="empty-copy">{{ waivedCount ? '审核确认无需成品图' : '等待审核人员上传最终成品' }}</p>
      </article>
    </div>
    <footer v-if="canOperate"><span>{{ actionHint }}</span><button type="button" :disabled="actionBusy" @click="$emit('openWorkflow')">{{ actionLabel }} <ArrowRight :size="15" aria-hidden="true" /></button></footer>

    <ImagePreviewLightbox
      v-model="lightboxOpen"
      :items="lightboxItems"
      :initial-index="lightboxIndex"
      aria-label="参考图预览"
      fallback-title="参考图"
    />
  </section>
</template>

<script setup lang="ts">
import OriginalImageDimensions from '@/components/media/OriginalImageDimensions.vue'
import { oaEnabled } from '@/oa/access'
import { computed, ref } from 'vue'
import { ArrowRight, FileArchive, FileText, Images, LockKeyhole } from 'lucide-vue-next'
import AssetPreviewMedia from '@/components/media/AssetPreviewMedia.vue'
import ImagePreviewLightbox from '@/components/media/ImagePreviewLightbox.vue'
import type { ImagePreviewLightboxItem } from '@/components/media/imagePreviewLightbox'
import type { ResourceBundle, ResourceFile, ResourceReference, ResourceRevisionItem } from '@/services/api/resourceGroupsApi'
import type { ReferenceFileRef } from '@/services/api/assetsApi'

type SourceWithStage = ResourceFile & { stage: string }
type RailReference = (ResourceReference | ReferenceFileRef) & { source?: 'task' | 'resource'; preview_url?: string | null }
const props = defineProps<{ bundle: ResourceBundle; taskStatus: string; taskType: string; taskReferences?: ReferenceFileRef[]; canOperate?: boolean; actionBusy?: boolean; actionLabel?: string }>()
const emit = defineEmits<{ openResources: []; openAttachments: []; openWorkflow: []; refreshReferences: [] }>()
const failedThumbnails = ref(new Set<string>())
function fileSize(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 ** 2) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 ** 2).toFixed(1)} MB`
}
function referenceThumbnail(file: RailReference): string {
  return file.source === 'task' && 'thumbnail_url' in file && typeof file.thumbnail_url === 'string' ? file.thumbnail_url.trim() : ''
}
function thumbnailFailed(url: string) { failedThumbnails.value = new Set([...failedThumbnails.value, url]) }
function retryThumbnails() { failedThumbnails.value = new Set(); emit('refreshReferences') }
const groups = computed(() => props.bundle.groups || [])
const resourceReferences = computed<RailReference[]>(() => {
  const seen = new Set<string>()
  const references: RailReference[] = []
  ;(props.taskReferences || []).forEach((reference, referenceIndex) => {
    const normalized = { ...reference, source: 'task' as const }
    const identity = referenceIdentity(normalized, -1, referenceIndex)
    if (seen.has(identity)) return
    seen.add(identity)
    references.push(normalized)
  })
  groups.value.forEach((group, groupIndex) => {
    const revision = group.finalized_revision || group.working_revision
    const ordered = [...(revision?.references || [])].sort((left, right) =>
      Number(left.sort_order || 0) - Number(right.sort_order || 0)
      || Number(left.id || 0) - Number(right.id || 0),
    )
    ordered.forEach((reference, referenceIndex) => {
      const normalized = { ...reference, source: 'resource' as const }
      const identity = referenceIdentity(normalized, groupIndex, referenceIndex)
      if (seen.has(identity)) return
      seen.add(identity)
      references.push(normalized)
    })
  })
  return references
})
const sources = computed<SourceWithStage[]>(() => groups.value.flatMap((group) => {
  const revision = group.finalized_revision || group.working_revision
  return revision?.source_file ? [{ ...revision.source_file, stage: revision.source_stage }] : []
}))
const isRetouch = computed(() => ['retouch', 'retouch_task'].includes(props.taskType))
const sourceSummary = computed(() => isRetouch.value
  ? `${sources.value.length} 个源文件 · ${groups.value.length} 个修图范围`
  : `${sources.value.length} / ${groups.value.length} 个 SKU 已提交`)
const sourceEmptyCopy = computed(() => isRetouch.value
  ? '修图任务无需独立源文件，以参考图与最终成品为准'
  : '设计人员尚未提交源文件')
const finals = computed<ResourceRevisionItem[]>(() => groups.value.flatMap((group) => group.finalized_revision?.items || []))
const finalCount = computed(() => finals.value.length)
const setCount = computed(() => groups.value.filter((group) => (group.finalized_revision || group.working_revision)?.mode === 'set').length)
const waivedCount = computed(() => groups.value.filter((group) => group.finalized_revision?.final_output_waived).length)
const finalLocked = computed(() => props.taskStatus === 'InProgress' && !finalCount.value && !waivedCount.value)
const actionHint = computed(() => {
  if (props.taskStatus === 'Completed') return isRetouch.value
    ? '按修图范围提交最终成品；独立源文件可选。需要更换结单文件时，重开到修图阶段后重新提交。'
    : '需要更换结单文件时，先重开到审核或设计阶段；现有资源会保留并形成可追溯的新版本。'
  if (props.taskStatus === 'PendingAudit') return '审核人员在这里确认模式、上传成品并决定是否替换源文件。'
  if (isRetouch.value) return '修图任务以参考图为输入，按修图范围提交最终成品；独立源文件可选。'
  return '设计人员先判定单图或套装，再为每个 SKU 提交可编辑源文件。'
})

function referenceIdentity(file: RailReference, groupIndex: number, referenceIndex: number) {
  if (file.ref_id) return `ref:${file.ref_id}`
  if ('asset_id' in file && file.asset_id) return `asset:${file.asset_id}`
  if (file.reference_file_ref_id != null) return `reference-file-ref:${file.reference_file_ref_id}`
  if (file.formal_task_asset_id != null) return `task-asset:${file.formal_task_asset_id}`
  if (file.id != null) return `revision-reference:${file.id}`
  if ('storage_key' in file && file.storage_key) return `storage:${file.storage_key}`
  return `fallback:${groupIndex}:${referenceIndex}:${referenceName(file)}`
}
function referenceName(file: RailReference) { return String(file.file_name || ('filename' in file ? file.filename : '') || file.ref_id || '参考附件') }
function referencePreview(file: RailReference) { return String(file.preview_url || file.download_url || '') }
function taskAssetID(file: RailReference) { return file.formal_task_asset_id ? String(file.formal_task_asset_id) : null }
function referenceKey(file: RailReference, index: number) { return referenceIdentity(file, 0, index) }
function referencePreviewable(file: RailReference) { return String(file.mime_type || '').startsWith('image/') || /\.(png|jpe?g|webp|gif)$/i.test(referenceName(file)) }
// 缩略图只有 58px，之前点击直接跳到弹层，用户永远看不到大图。可预览的图片就地放大。
const lightboxOpen = ref(false)
const lightboxIndex = ref(0)
const previewableReferences = computed(() => resourceReferences.value
  .filter((file) => referencePreviewable(file) && referencePreview(file)))
const lightboxItems = computed<ImagePreviewLightboxItem[]>(() => previewableReferences.value.map((file) => ({
  src: referencePreview(file),
  title: referenceName(file),
  alt: referenceName(file),
  downloadUrl: String(file.download_url || '') || undefined,
  fallbackAssetId: taskAssetID(file) || undefined,
})))
function openReference(file: RailReference) {
  const position = previewableReferences.value.indexOf(file)
  if (position >= 0) {
    lightboxIndex.value = position
    lightboxOpen.value = true
    return
  }
  if (file.source === 'task') emit('openAttachments')
  else emit('openResources')
}
function openAllReferences() {
  if (resourceReferences.value.some((file) => file.source === 'resource')) emit('openResources')
  else emit('openAttachments')
}
function finalPreview(item: ResourceRevisionItem) { return String(item.file?.preview_url || item.file?.download_url || '') }
function finalPreviewable(item: ResourceRevisionItem) { return String(item.file?.mime_type || '').startsWith('image/') || /\.(png|jpe?g|webp|gif)$/i.test(item.file?.file_name || item.item_name || '') }
function sourceStageLabel(stage: string) { return stage === 'audit' ? '审核确认的源文件' : stage === 'retouch' ? '修图源文件' : '设计师提交的源文件' }
</script>

<style scoped>
.rail-media-cell { min-width: 0; }
.rail-media-button { width: 100%; }
.reference-thumbnail { display:block;width:100%;object-fit:contain;border-radius:inherit; }
.reference-thumbnail-error { display:grid;place-items:center;height:58px;font-size:11px;color:rgb(var(--yb-text-muted)); }
.resource-rail{overflow:hidden;border:1px solid rgb(var(--yb-border));border-radius:15px;background:rgb(var(--yb-surface));box-shadow:0 5px 18px rgb(var(--yb-shadow)/.045)}.resource-rail>header{display:flex;align-items:center;justify-content:space-between;gap:14px;padding:13px 15px;border-bottom:1px solid rgb(var(--yb-border))}.resource-rail header p{margin:0;color:rgb(var(--yb-brand));font-size:10px;font-weight:850;letter-spacing:.08em}.resource-rail h2{margin:3px 0 0;font-size:16px}.resource-rail header button,.resource-rail>footer button,.column-head button{display:inline-flex;align-items:center;justify-content:center;gap:6px;min-height:34px;border:1px solid rgb(var(--yb-border));border-radius:9px;padding:0 10px;background:rgb(var(--yb-surface));color:rgb(var(--yb-text));font-size:11px;font-weight:720;cursor:pointer}.rail-grid{display:grid;grid-template-columns:minmax(0,1fr) auto minmax(0,1fr) auto minmax(0,1fr);align-items:stretch}.rail-column{min-width:0;padding:12px 14px}.rail-column+.rail-arrow+.rail-column{border-left:1px solid rgb(var(--yb-border))}.rail-arrow{align-self:center;color:rgb(var(--yb-text-faint))}.column-head{min-height:37px;display:flex;align-items:center;gap:9px}.column-head>span:first-child{display:grid;flex:0 0 auto;width:28px;height:28px;place-items:center;border-radius:8px;background:rgb(var(--yb-brand-soft));color:rgb(var(--yb-brand));font:800 11px var(--yb-font-data)}.column-head>div{min-width:0;display:grid}.column-head strong{font-size:12px}.column-head small{color:rgb(var(--yb-text-muted));font-size:10px}.column-head button,.column-head>svg{margin-left:auto}.media-strip{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:6px;margin-top:9px}.media-strip .rail-media-button{min-width:0;display:grid;grid-template-rows:58px auto;gap:5px;border:0;padding:0;background:transparent;color:rgb(var(--yb-text));text-align:left;cursor:pointer}.media-strip :deep(.resource-preview-shell),.media-strip .rail-media-button>svg{width:100%;height:58px;border-radius:7px;background:rgb(var(--yb-surface-muted));object-fit:cover}.media-strip :deep(.resource-preview-img){width:100%;height:100%;border-radius:inherit;object-fit:cover}.resource-preview{pointer-events:none}.media-strip .rail-media-button>svg{padding:16px;color:rgb(var(--yb-text-muted))}.media-strip .rail-media-button span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;font-size:9px}.file-strip{display:grid;gap:6px;margin-top:9px}.file-strip>div{min-width:0;display:flex;align-items:center;gap:8px;border:1px solid rgb(var(--yb-border));border-radius:8px;padding:7px;background:rgb(var(--yb-surface-soft));color:rgb(var(--yb-brand))}.file-strip>div>span{min-width:0;display:grid}.file-strip strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:rgb(var(--yb-text));font-size:10px}.file-strip small{color:rgb(var(--yb-text-muted));font-size:9px}.locked{background:rgb(var(--yb-surface-soft))}.locked-copy{display:flex;align-items:center;gap:9px;margin-top:9px;border:1px dashed rgb(var(--yb-border-strong));border-radius:8px;padding:11px;color:rgb(var(--yb-text-muted))}.locked-copy>span{display:grid}.locked-copy strong{color:rgb(var(--yb-text));font-size:11px}.locked-copy small{font-size:9px;line-height:1.45}.empty-copy{margin:13px 0 0;color:rgb(var(--yb-text-muted));font-size:10px}.resource-rail>footer{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:10px 15px;border-top:1px solid rgb(var(--yb-border));background:rgb(var(--yb-brand-soft)/.36);color:rgb(var(--yb-text-muted));font-size:11px}.resource-rail>footer button{border-color:rgb(var(--yb-brand));background:rgb(var(--yb-brand));color:rgb(var(--yb-text-inverse))}@media(max-width:1000px){.rail-grid{grid-template-columns:1fr}.rail-arrow{transform:rotate(90deg);justify-self:center}.rail-column+.rail-arrow+.rail-column{border-top:1px solid rgb(var(--yb-border));border-left:0}.media-strip .rail-media-button{grid-template-rows:72px auto}.media-strip :deep(.resource-preview-shell),.media-strip .rail-media-button>svg{height:72px}}@media(max-width:620px){.resource-rail>header,.resource-rail>footer{align-items:flex-start;flex-direction:column}.resource-rail>header button,.resource-rail>footer button{width:100%}.media-strip{grid-template-columns:repeat(2,minmax(0,1fr))}.media-strip .rail-media-button{grid-template-rows:86px auto}.media-strip :deep(.resource-preview-shell),.media-strip .rail-media-button>svg{height:86px}}
.oa-resource-rail .column-head > span { font-size: 12px; font-weight: 600; }
.oa-resource-rail strong { font-weight: 600; }
.oa-resource-rail header h2 { font-size: 15px; font-weight: 600; }
.oa-resource-rail .media-strip .rail-media-button > span:not(.resource-preview-shell), .oa-resource-rail .file-strip strong { font-size: 12px; }
.oa-resource-rail .media-strip small { font-size: 12px; color: rgb(var(--yb-text-muted-strong)); }
.oa-resource-rail .media-strip { grid-template-columns: repeat(2, minmax(0, 1fr)); }
.oa-resource-rail .media-strip .rail-media-button { grid-template-rows: clamp(88px, 11vw, 172px) auto; }
.oa-resource-rail .media-strip :deep(.resource-preview-shell), .oa-resource-rail .media-strip .rail-media-button > svg { height: 100%; }
.oa-resource-rail .media-strip :deep(.resource-preview-img) { object-fit: contain; }
.resource-rail > header button > svg { width: 18px; height: 18px; }
.rail-media-button { position: relative; }
.rail-media-name { width: 100%; padding: 0; border: 0; background: transparent; color: inherit; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; text-align: start; }
.rail-media-name::after { content: ''; position: absolute; inset: 0; }
.rail-media-cell :deep(.original-dimensions) { position: relative; }
.oa-resource-rail .media-strip .rail-media-button > svg { height: 100%; min-height: 0; }
</style>
