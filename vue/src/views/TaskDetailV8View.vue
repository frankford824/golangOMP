<template>
  <main ref="detailPage" class="task-page task-detail-view" :aria-busy="loading && !task" :class="{ 'oa-task-detail': oaEnabled }">
    <DetailBreadcrumb v-if="oaEnabled" module="任务中心" :identifier="task?.task_no">
      <OAPageReturn inline :to="returnTarget">{{ backButtonLabel }}</OAPageReturn>
    </DetailBreadcrumb>
    <div v-if="loading && !task" role="status" class="detail-placeholder">
      <span class="sr-only">正在打开任务…</span>
      <div class="task-hero" aria-hidden="true">
        <BaseSkeleton width="28%" height="14px" />
        <BaseSkeleton width="55%" height="28px" />
        <BaseSkeleton width="80%" height="12px" />
      </div>
      <div class="detail-placeholder-body" aria-hidden="true">
        <BaseSkeleton width="32%" height="18px" />
        <BaseSkeleton width="75%" height="13px" />
        <BaseSkeleton width="58%" height="13px" />
      </div>
    </div>
    <div v-else-if="error && !task" class="state error" role="alert">
      {{ error }}
    </div>
    <template v-else-if="task">
      <section class="task-hero" :class="{ 'is-terminal': isTerminal }">
        <TaskDetailAtmosphere v-if="!oaEnabled" />
        <div class="hero-content">
          <nav class="hero-nav" aria-label="页面位置">
            <button v-if="!oaEnabled" class="back-button" :aria-label="backButtonLabel" :title="backButtonLabel" @click="goBack"><ArrowLeft :size="16" :stroke-width="1.9" aria-hidden="true" /><span>{{ backButtonLabel }}</span></button>
            <div class="hero-actions">
              <TaskStatusTag :status="task.task_status" />
              <button v-if="bundle?.groups.length" type="button" class="default-style-entry"
                @click="openWorkspace('defaultStyle')">
                <Image :size="16" aria-hidden="true" />{{ defaultStyleActionLabel }}
              </button>
              <button class="refresh-button" :disabled="loading" aria-label="刷新任务" @click="load"><RefreshCw :size="16" :stroke-width="1.9" aria-hidden="true" /><span>刷新</span></button>
            </div>
          </nav>
          <div class="hero-main">
            <div class="hero-identity">
              <h1>{{ task.product_name_snapshot || task.primary_sku_code || task.task_no }}</h1>
              <p class="task-number"><span>{{ task.task_no }}</span><i aria-hidden="true" /><span>{{ task.primary_sku_code || task.sku_code || '尚未生成 SKU' }}</span></p>
              <div class="identity-badges" aria-label="任务身份">
                <span v-if="!isCustomization" class="identity-badge task-kind"><Tag :size="14" aria-hidden="true" />{{ taskTypeLabel }}</span>
                <span class="identity-badge lane" :class="{ customization: isCustomization }"><Layers3 :size="14" aria-hidden="true" />{{ isCustomization ? `${taskTypeLabel} · ${businessLaneLabel}` : `${businessLaneLabel}任务` }}</span>
                <span class="identity-badge sku-scope"><Boxes :size="14" aria-hidden="true" />{{ skuScopeLabel }}</span>
              </div>
            </div>
            <dl class="hero-facts">
              <div v-for="fact in heroFacts" :key="fact.label"><dt>{{ fact.label }}</dt><dd :class="{ 'is-empty': fact.tone === 'empty', 'is-danger': fact.tone === 'danger' }">{{ fact.value }}</dd></div>
            </dl>
          </div>
          <div class="hero-progress"><WorkflowProgress variant="horizontal" :task="task" /></div>
        </div>
      </section>

      <TaskCostSpecificationPanel v-if="!isPlanning" :task-id="task.id" @saved="load" />
      <section v-if="visibleSkuCodes.length > 1" class="sku-visibility-strip" aria-label="本任务全部 SKU">
        <div><span>本任务全部 SKU</span><strong>{{ visibleSkuCodes.length }} 个</strong></div>
        <ol><li v-for="sku in visibleSkuCodes" :key="sku">{{ sku }}</li></ol>
      </section>

      <div v-if="error" class="message error" role="alert">{{ error }}</div>
      <div v-if="referenceStatus" class="message success" role="status">{{ referenceStatus }}</div>
      <div v-if="auditNotice" class="message success" role="status">{{ auditNotice }}</div>
      <div v-if="restoreStatus" class="message success" role="status">{{ restoreStatus }}</div>

      <TaskResourceRail
        v-if="bundle && !isPlanning"
        :bundle="bundle"
        :task-status="task.task_status"
        :task-type="task.task_type"
        :task-references="displayReferenceFiles"
        :can-operate="canOperateResources && !supportsAuditCollaboration"
        :action-label="workflowButtonLabel"
        @open-resources="openWorkspace('resources')"
        @open-attachments="openWorkspace('attachments')"
        :action-busy="loading || handoverBusy"
        @open-workflow="enterWorkflow"
        @refresh-references="refreshReferencePreviews"
      />

      <section class="command-strip" :class="{ 'is-complete': completedStage }" aria-label="当前阶段操作">
        <div class="stage-summary">
          <span class="stage-orb" :class="{ 'is-complete': completedStage, 'is-terminated': task.task_status === 'Cancelled' }" aria-hidden="true">
            <CheckCircle2 v-if="completedStage" :size="20" /><Ban v-else-if="task.task_status === 'Cancelled'" :size="19" /><PanelTopOpen v-else :size="19" />
          </span>
          <div class="stage-copy"><p class="stage-label">当前节点</p><h2>{{ currentStageTitle }}</h2><p>{{ currentStageDescription }}</p></div>
          <dl class="stage-context" aria-label="当前协作信息">
            <div><dt>当前指派</dt><dd>{{ currentOwner }}</dd></div>
            <div><dt>最近动态</dt><dd>{{ latestEventTitle }}</dd></div>
          </dl>
        </div>
        <div class="command-actions">
          <button v-if="supportsAuditCollaboration && canOperateResources" type="button"
            class="primary-button audit-workspace-entry"
            :disabled="loading || handoverBusy || !bundle" @click="enterWorkflow">
            <PanelTopOpen :size="16" aria-hidden="true" />{{ workflowButtonLabel }}
          </button>
          <button v-if="isPlanning && bundle" class="secondary-button" @click="openWorkspace('resources')">查看 SKU 资源</button>
          <button v-if="isPlanning" class="primary-button" :disabled="planningExporting" @click="downloadPlanningResult"><Download :size="16" aria-hidden="true" />{{ planningExporting ? '正在导出…' : '导出策划结果' }}</button>
          <button v-if="canEditTaskBusinessInfo" :class="supportsAuditCollaboration ? 'secondary-button' : 'primary-button'" @click="openTaskEditor"><PencilLine :size="16" aria-hidden="true" />编辑任务信息</button>
          <button v-if="canRestoreTask" type="button" class="primary-button" @click="openRestoreDialog">
            <RotateCcw :size="16" aria-hidden="true" />恢复任务
          </button>
          <button v-if="canReleaseAudit" type="button" class="secondary-button" :disabled="handoverBusy || loading" @click="releaseOwnAudit">释放领取</button>
          <button v-if="canManageAudit" type="button" class="secondary-button" :disabled="handoverBusy || loading" @click="openWorkspace('collaboration')">管理审核人</button>
          <button v-if="canTerminateTask" class="secondary-button danger-button" :disabled="cancelLoading" @click="openTerminateDialog"><Ban :size="16" aria-hidden="true" />{{ cancelLoading ? '正在终止…' : '终止任务' }}</button>
          <button class="secondary-button" @click="openWorkspace('details')"><FileText :size="16" aria-hidden="true" />完整任务信息</button>
        </div>
      </section>

      <section v-if="isRetouch && retouchMaterialRows.length" class="retouch-materials" aria-label="待修素材">
        <header>
          <div><p class="eyebrow">待修素材</p><h2>设计人员可直接查看和下载</h2></div>
          <div class="retouch-material-actions">
            <strong>{{ retouchMaterialCount }} 个文件</strong>
            <button type="button" :disabled="retouchBatchDownloading" @click="downloadAllRetouchMaterials">
              <Download :size="15" aria-hidden="true" />{{ retouchBatchDownloading ? '正在打包…' : '批量下载全部' }}
            </button>
          </div>
        </header>
        <p v-if="retouchBatchStatus" class="retouch-batch-status" role="status">{{ retouchBatchStatus }}</p>
        <div class="retouch-material-grid desktop-region-scroll" role="region" aria-label="待修文件列表" tabindex="0">
          <article v-for="row in retouchMaterialRows" :key="row.key">
            <img v-if="row.file.imagePreviewUrl" :src="row.file.imagePreviewUrl" :alt="row.file.fileName">
            <span v-else class="retouch-file-mark">{{ row.file.fileName.split('.').pop()?.toUpperCase() || 'FILE' }}</span>
            <div><small>修图要求 {{ row.requirementIndex + 1 }}</small><strong>{{ row.file.fileName }}</strong><p>{{ row.requirement }}</p></div>
            <button type="button" :disabled="retouchDownloadingKey === row.key" @click="downloadRetouchMaterial(row)">
              <Download :size="15" aria-hidden="true" />{{ retouchDownloadingKey === row.key ? '下载中' : '下载素材' }}
            </button>
          </article>
        </div>
      </section>
      <section v-if="bundle && !bundleHasCurrentRevision && legacyAssetRows.length" class="legacy-resource-bridge" role="status">
        <div>
          <p class="eyebrow">迁移前文件</p>
          <h2>这张未完成任务的历史文件仍可使用</h2>
          <p>它们创建于资源修订流程启用前，因此不会伪装成一次新的设计提交；后续提交后会进入正式修订。</p>
        </div>
        <div class="legacy-assets">
          <p class="legacy-assets-title">历史源文件与成品（{{ legacyDownloadableCount }}/{{ legacyAssetRows.length }} 份可下载）</p>
          <ul>
            <li v-for="asset in legacyAssetRows" :key="asset.id">
              <span class="legacy-asset-name">{{ asset.name }}</span>
              <span class="legacy-asset-role">{{ asset.roleLabel }}</span>
              <a v-if="asset.downloadUrl" :href="asset.downloadUrl" target="_blank" rel="noopener">下载</a>
              <span v-else class="legacy-asset-missing">文件已不可用</span>
            </li>
          </ul>
        </div>
      </section>
      <section v-else-if="bundleError" class="bundle-unavailable" role="alert">
        <div>
          <p class="eyebrow">资源区暂不可用</p>
          <h2>源文件与成品这次没能打开</h2>
          <p>{{ bundleError }}</p>
          <p class="bundle-unavailable-hint">任务信息、历史记录和下面的参考附件都还在，可以先照常查看。</p>
          <p v-if="legacyAssetsLoading" class="bundle-unavailable-hint">正在找这个任务已经存档的文件…</p>
          <div v-else-if="legacyAssetRows.length" class="legacy-assets">
            <p class="legacy-assets-title">已存档的源文件与成品（{{ legacyDownloadableCount }}/{{ legacyAssetRows.length }} 份可下载）</p>
            <ul>
              <li v-for="asset in legacyAssetRows" :key="asset.id">
                <span class="legacy-asset-name">{{ asset.name }}</span>
                <span class="legacy-asset-role">{{ asset.roleLabel }}</span>
                <a v-if="asset.downloadUrl" :href="asset.downloadUrl" target="_blank" rel="noopener">下载</a>
                <span v-else class="legacy-asset-missing">文件已不可用</span>
              </li>
            </ul>
          </div>
          <p v-else class="bundle-unavailable-hint">没有找到这个任务已存档的源文件或成品。</p>
        </div>
        <div class="bundle-unavailable-actions">
          <button class="primary-button" :disabled="loading" @click="load"><RefreshCw :size="16" aria-hidden="true" />重新加载</button>
          <button class="secondary-button" @click="openWorkspace('attachments')"><FileText :size="16" aria-hidden="true" />查看参考附件</button>
        </div>
      </section>

      <section v-if="isPlanning" class="planning-results" aria-label="策划 SKU 明细">
        <header>
          <div>
            <p class="eyebrow">策划结果</p>
            <h2>SKU 明细与产品图片</h2>
            <p>产品图片属于策划 SKU 修订，不会重复记入普通任务附件。</p>
          </div>
          <strong>{{ planningItems.length }} 个 SKU</strong>
        </header>
        <div v-if="planningItems.length" class="planning-result-grid desktop-region-scroll" role="region" aria-label="策划结果列表" tabindex="0">
          <article v-for="item in planningItems" :key="item.task_sku_item_id">
            <div class="planning-image">
              <img
                v-if="item.revision?.product_image_url"
                :src="item.revision.product_image_url"
                :alt="item.revision.product_image_name || `${item.sku_code} 产品图片`"
              >
              <span v-else>未上传产品图片</span>
            </div>
            <div class="planning-result-copy">
              <p>第 {{ item.sequence_no }} 项</p>
              <h3>{{ item.sku_code }}</h3>
              <strong>{{ item.revision?.description_spec || '未填写产品描述' }}</strong>
              <dl>
                <div><dt>数量</dt><dd>{{ item.quantity }}</dd></div>
                <div><dt>目标价</dt><dd>{{ item.revision?.target_price ? `¥${item.revision.target_price}` : '—' }}</dd></div>
                <div><dt>图片</dt><dd>{{ item.revision?.product_image_name || '无' }}</dd></div>
              </dl>
            </div>
          </article>
        </div>
        <p v-else class="muted-copy">当前任务没有可展示的策划 SKU 明细。</p>
      </section>

      <section class="overview-grid" aria-label="任务关键信息">
        <article class="brief-card mission-card">
          <header><div class="card-heading"><span class="heading-icon"><ClipboardList :size="18" aria-hidden="true" /></span><div><h2>{{ requirementHeading }}</h2><p>需求与运营交代</p></div></div></header>
          <div class="mission-copy">
            <section><span class="section-label">需求说明</span><p class="clamped-copy">{{ requirementText }}</p></section>
            <aside><span class="section-label">运营备注</span><p class="clamped-copy">{{ operationNote }}</p></aside>
          </div>
          <div v-if="specSummary.length" class="detail-chips"><span v-for="item in specSummary" :key="item">{{ item }}</span></div>
        </article>

        <article class="brief-card collaboration-card">
          <header><div class="card-heading"><span class="heading-icon"><Activity :size="18" aria-hidden="true" /></span><div><h2>处理与动态</h2><p>当前协作状态</p></div></div><button @click="openWorkspace('history')"><History :size="15" aria-hidden="true" />历史记录 · {{ events.length }}</button></header>
          <div class="assignment-snapshot">
            <span class="person-avatar" aria-hidden="true">{{ ownerInitial }}</span>
            <div><small>当前处理人</small><strong>{{ currentOwner }}</strong><p>{{ ownerOrg }}</p></div>
          </div>
          <div v-if="latestEvent" class="current-event">
            <span class="event-dot" />
            <div><small>最新动态</small><strong>{{ eventTitle(latestEvent) }}</strong><p>{{ eventActor(latestEvent) }} · {{ displayEventTime(latestEvent) }}</p></div>
          </div>
          <p v-else class="muted-copy">任务刚刚创建，等待首次处理。</p>
          <div class="collaboration-actions">
            <button v-if="canAssignDesigner" @click="openAssignDialog">{{ task.designer_name ? '改派设计' : '指派设计' }}</button>
            <button v-if="supportsAuditCollaboration" @click="openWorkspace('collaboration')">审核协作</button>
          </div>
        </article>
      </section>

      <Teleport to="body">
      <div v-if="workspaceMode" class="workspace-backdrop" @mousedown.self="closeWorkspace">
        <section ref="workspaceDialog" class="workspace-dialog" :class="{ 'default-style-dialog': workspaceMode === 'defaultStyle' }" role="dialog" aria-modal="true" :aria-label="workspaceTitle" tabindex="-1" @keydown="handleWorkspaceKeydown">
          <header class="workspace-head">
            <div><p class="eyebrow">{{ task.task_no }}</p><h2>{{ workspaceTitle }}</h2><p>{{ workspaceSubtitle }}</p></div>
            <button class="close-button" aria-label="关闭" :disabled="defaultStyleBusy" @click="closeWorkspace">×</button>
          </header>

          <div v-if="workspaceMode === 'workflow' && bundle" class="workspace-body workflow-body">
            <ResourceWorkflowPanel
              :task-id="task.id"
              :task-type="task.task_type"
              :business-lane="task.business_lane"
              :bundle="bundle"
              :reference-count="displayReferenceFiles.length"
              :task-references="displayReferenceFiles"
              :sku-mode-hints="skuModeHints"
              :retouch-requirements="retouchRequirements"
              :allowed-actions="task.allowed_actions || []"
              @updated="onWorkflowUpdated"
              @dirty-change="workflowDirty = $event"
              @refresh-references="refreshReferencePreviews"
            />
          </div>

          <div v-else-if="workspaceMode === 'resources' && bundle" class="workspace-body">
            <SkuResourceMatrix :bundle="bundle" :sku-items="skuItems" :task-references="displayReferenceFiles"
              :enable-revision-history="can('asset.view')" show-default-style @refresh-references="refreshReferencePreviews"
              @default-style-busy="defaultStyleBusy = $event" @default-style-dirty="defaultStyleDirty = $event" />
          </div>
          <div v-else-if="workspaceMode === 'defaultStyle' && bundle" class="workspace-body">
            <DefaultStyleWorkspace :groups="bundle.groups" :editable="bundle.can_manage_default_style"
              :history-enabled="can('asset.view')"
              @updated="updateDefaultStyleGroup" @busy="defaultStyleBusy = $event" @dirty-change="defaultStyleDirty = $event" />
          </div>

          <div v-else-if="workspaceMode === 'attachments'" class="workspace-body attachment-body">
            <TaskAttachmentWorkspace
              :files="displayReferenceFiles"
              :can-upload="canManageReferences"
              :can-replace="canManageReferences"
              :replaceable-ref-ids="replaceableReferenceIDs"
              :uploading="referenceUploading"
              :replacing="referenceReplacing"
              @upload="referenceInput?.click()"
              @replace="requestReferenceReplacement"
            />
          </div>

          <div v-else-if="workspaceMode === 'details'" class="workspace-body detail-sections">
            <TaskBusinessInfoEditor v-if="canEditTaskBusinessInfo" :task-id="task.id" :task="task" @saved="load" />
            <section v-if="canEditTaskBusinessInfo" class="edit-attachment-hint">
              <div>
                <strong>要补充或更换参考图？</strong>
                <p v-if="canManageReferences">“补充附件”只追加；需要替换时先打开“查看全部附件”，选中旧图后点“替换当前参考图”。</p>
                <p v-else>图片不在上面这张表单里改。当前账号没有补充附件的权限，可以让任务创建人或资产管理员上传。</p>
              </div>
              <div class="edit-attachment-actions">
                <button v-if="canManageReferences" type="button" class="primary-button" :disabled="referenceUploading" @click="referenceInput?.click()">
                  <Upload :size="16" aria-hidden="true" />{{ referenceUploading ? '上传中…' : '补充附件（追加）' }}
                </button>
                <button type="button" class="secondary-button" @click="openWorkspace('attachments')"><FileText :size="16" aria-hidden="true" />查看全部附件</button>
              </div>
            </section>
            <section class="detail-summary-strip"><div><span>当前状态</span><strong>{{ currentStageTitle }}</strong></div><div><span>任务类型</span><strong>{{ taskTypeLabel }} · {{ businessLaneLabel }}</strong></div><div><span>当前指派</span><strong>{{ currentOwner }}</strong></div><div><span>{{ isRetouch ? '运营参考图' : '任务级附件' }}</span><strong>{{ displayReferenceFiles.length }} 个</strong></div><div><span>更新时间</span><strong>{{ displayTaskUpdate(task.updated_at) }}</strong></div></section>
            <section v-if="isPlanning" class="planning-detail-section">
              <p class="eyebrow">策划 SKU 明细</p>
              <div class="planning-detail-list">
                <article v-for="item in planningItems" :key="item.task_sku_item_id">
                  <img v-if="item.revision?.product_image_url" :src="item.revision.product_image_url" :alt="item.revision.product_image_name || `${item.sku_code} 产品图片`">
                  <span v-else class="planning-image-empty">无图片</span>
                  <div><strong>{{ item.sku_code }}</strong><p>{{ item.revision?.description_spec || '未填写产品描述' }}</p><small>数量 {{ item.quantity }} · 图片 {{ item.revision?.product_image_name || '无' }}</small></div>
                </article>
              </div>
            </section>
            <section class="detail-requirement"><p class="eyebrow">需求与运营交代</p><div class="detail-copy-grid"><div><h3>{{ requirementHeading }}</h3><p class="long-copy">{{ requirementText }}</p></div><aside><h3>运营备注</h3><p class="long-copy">{{ operationNote }}</p></aside></div></section>
            <section><p class="eyebrow">人员与组织</p><dl class="detail-list"><div><dt>创建人</dt><dd>{{ task.creator_name || '—' }}</dd></div><div><dt>设计人员</dt><dd>{{ task.designer_name || '—' }}</dd></div><div><dt>当前处理人</dt><dd>{{ currentOwner }}</dd></div><div><dt>归属组织</dt><dd>{{ ownerOrg }}</dd></div></dl></section>
            <section><p class="eyebrow">产品与规格</p><dl class="detail-list"><div><dt>主 SKU</dt><dd>{{ task.primary_sku_code || task.sku_code || '—' }}</dd></div><div><dt>产品名称</dt><dd>{{ task.product_name_snapshot || '—' }}</dd></div><div><dt>规格</dt><dd>{{ detailValue('spec_text') }}</dd></div><div><dt>尺寸</dt><dd>{{ detailValue('size_text') }}</dd></div><div><dt>材质</dt><dd>{{ detailValue('material') }}</dd></div><div><dt>工艺</dt><dd>{{ detailValue('craft_text') }}</dd></div></dl></section>
            <section v-if="resourceSKUProfiles.length"><p class="eyebrow">SKU 规格与成本</p><div class="detail-sku-costs"><article v-for="item in resourceSKUProfiles" :key="item.groupId"><div><strong>{{ item.sku }}</strong><span>{{ item.product }}</span></div><dl><div><dt>规格</dt><dd>{{ item.specification }}</dd></div><div><dt>面积</dt><dd>{{ item.area }}</dd></div><div><dt>成本</dt><dd>{{ item.cost }}</dd></div><div><dt>规则</dt><dd>{{ item.rule }}</dd></div></dl></article></div></section>
            <section><p class="eyebrow">业务与时效</p><dl class="detail-list"><div v-for="item in businessDetailItems" :key="item.label"><dt>{{ item.label }}</dt><dd>{{ item.value }}</dd></div></dl></section>
            <section><p class="eyebrow">文案与同步</p><dl class="detail-list"><div v-for="item in contentDetailItems" :key="item.label"><dt>{{ item.label }}</dt><dd>{{ item.value }}</dd></div></dl></section>
            <section v-if="retouchRequirements.length"><p class="eyebrow">逐项修图要求</p><ol class="retouch-requirement-list"><li v-for="(item,index) in retouchRequirements" :key="String(item.id || index)"><span>{{ index + 1 }}</span><div><strong>{{ item.description || `修图要求 ${index + 1}` }}</strong><p v-if="item.remark">{{ item.remark }}</p><small>{{ item.sourceAssets?.length || 0 }} 个待修素材</small></div></li></ol></section>
            <section class="reference-summary"><p class="eyebrow">{{ isRetouch ? '运营参考图' : '任务级参考附件' }}</p><div><strong>{{ displayReferenceFiles.length }} 个文件</strong><p>{{ isRetouch ? '集中展示任务级附件与逐项修图需求所绑定的参考图。' : '任务级参考资料已集中到独立附件工作台；SKU 范围的参考图仍以资源组版本为准。' }}</p><button type="button" @click="openWorkspace('attachments')">{{ isRetouch ? '打开运营参考图' : '打开任务级附件工作台' }}</button></div></section>
            <section v-if="skuItems.length" class="sku-item-section">
              <div class="sku-item-heading">
                <div><p class="eyebrow">逐 SKU 运营信息</p><h3>规格、数量、修改要求与成本</h3></div>
                <span>{{ skuEditAccessLabel }}</span>
              </div>
              <div class="sku-list"><span v-for="item in skuItems" :key="String(item.id || item.sku_code)">{{ item.sku_code || `子项 ${item.sequence_no || ''}` }}<em v-if="item.set_mode_hint || item.setModeHint">运营建议套装 · 设计可调整</em></span></div>
              <TaskSkuItemEditor :task-id="task.id" :items="skuItems" :can-edit="canEditSKUItems" :can-edit-cost="canEditSKUCosts" @saved="load" />
              <div class="sku-cost-preview-list">
                <CostExplanationPanel
                  v-for="item in skuItems"
                  :key="`cost-${String(item.id || item.sku_code || item.sequence_no)}`"
                  :title="`${String(item.sku_code || `子项 ${item.sequence_no || ''}`)} 成本规则试算与解释`"
                  :seed="skuCostPreviewSeed(item)"
                  :task-id="task.id"
                  :task-sku-item-id="numberValue(item.id)"
                  :sku-code="String(item.sku_code || '')"
                  :resource-id="String(item.id || item.sku_code || '')"
                />
              </div>
            </section>
          </div>

          <div v-else-if="workspaceMode === 'history'" class="workspace-body history-body">
            <div v-if="latestEvent" class="history-now"><span class="event-dot" /><div><p class="eyebrow">当前动态</p><h3>{{ eventTitle(latestEvent) }}</h3><p>{{ eventActor(latestEvent) }} · {{ displayEventTime(latestEvent) }}</p></div></div>
            <header class="history-heading"><div><p class="eyebrow">历史动态</p><h3>完整处理轨迹</h3></div><span>{{ events.length }} 条记录</span></header>
            <ol v-if="groupedEvents.length" class="full-timeline"><li v-for="item in groupedEvents" :key="item.key"><span class="event-dot" /><div><strong>{{ item.title }}<em v-if="item.count > 1" class="event-count">×{{ item.count }}</em></strong><p>{{ item.actor }} · {{ item.timeRange }}</p><small v-if="item.note">{{ item.note }}</small></div></li></ol>
            <p v-else class="muted-copy">暂无任务动态。</p>
          </div>

          <div v-else-if="workspaceMode === 'collaboration'" class="workspace-body collaboration-body">
            <p v-if="auditError" class="message error" role="alert">{{ auditError }}</p>
            <p v-if="(canManageAudit || canHandover) && !auditorsLoading && !auditorCandidates.length" class="muted-copy">
              暂无可选审核人员。<button type="button" class="secondary-button" @click="loadAuditorCandidates()">重新加载</button>
            </p>
            <form v-if="canManageAudit" class="handover-form" @submit.prevent="manageAudit">
              <strong>管理审核人 · {{ currentOwner }}</strong>
              <label>操作
                <select v-model="adminAction">
                  <option value="reassign">指定审核人</option>
                  <option v-if="hasReviewer || pendingHandover" value="release">退回待领取</option>
                </select>
              </label>
              <label v-if="adminAction === 'reassign'">新审核人
                <select v-model="adminTarget" required>
                  <option :value="null" disabled>{{ auditorsLoading ? '正在加载审核人员…' : '请选择审核人员' }}</option>
                  <option v-for="person in auditorCandidates" :key="person.id" :disabled="Number(person.id) === Number(task.current_handler_id)" :value="Number(person.id)">{{ person.name }}</option>
                </select>
              </label>
              <label>调整原因<textarea v-model.trim="adminReason" required maxlength="512" placeholder="请填写本次调整原因"></textarea></label>
              <p class="muted-copy">{{ pendingHandover ? '本次调整会取消尚未接手的交班。' : '调整后原审核人将不能继续提交。' }}已上传的文件不会被删除。</p>
              <button class="primary-button" :disabled="handoverBusy || !adminReason || (adminAction === 'reassign' && !adminTarget)">{{ adminAction === 'release' ? '确认退回待领取' : '确认指定审核人' }}</button>
            </form>
            <form v-if="canHandover" class="handover-form" @submit.prevent="submitHandover">
              <label>交给哪位审核人员
                <select v-model="handoverUserId" required>
                  <option :value="null" disabled>{{ auditorsLoading ? '正在加载审核人员…' : '请选择接手的审核人员' }}</option>
                  <option v-for="person in auditorCandidates" :key="person.id" :disabled="Number(person.id) === Number(task.current_handler_id)" :value="Number(person.id)">{{ person.name }}</option>
                </select>
              </label>
              <label>交班原因<textarea v-model.trim="handoverReason" maxlength="1000" placeholder="例如：今天请假，请同事接手继续审核" required /></label>
              <button class="primary-button" :disabled="handoverBusy || !handoverUserId || !handoverReason">{{ handoverBusy ? '提交中…' : '确认交班' }}</button>
            </form>
            <div class="handover-side">
              <div v-if="handovers.length" class="handover-list"><article v-for="item in handovers" :key="item.id"><div><strong>{{ item.handover_no || `交班 ${item.id}` }}</strong><p>{{ handoverStatusLabel(item.status) }}</p><p v-if="item.reason">{{ item.reason }}</p></div><button v-if="item.allowed_actions?.includes('task.audit.takeover')" class="secondary-button" :disabled="handoverBusy" @click="takeover(item.id)">接手</button></article></div>
              <p v-else class="muted-copy">暂无交班记录。</p>
              <p v-if="!canHandover && !canManageAudit && !canTakeOver" class="muted-copy">只有当前正在审核这张任务的人员可以发起交班；如需批量交班，请到任务中心列表右上角的「审核交班」入口。</p>
            </div>
          </div>
        </section>
      </div>
      </Teleport>

      <ReassignDesignerDialog
        v-model="assignDialogOpen"
        :designers="assignDesigners"
        :loading="assignDesignersLoading"
        :submitting="assignSubmitting"
        :submit-error="assignError"
        :current-assignee-id="currentDesignerId"
        :current-assignee-name="task.designer_name || null"
        :has-design-output-hint="Boolean(bundle?.groups.some((group) => group.working_revision || group.finalized_revision))"
        @confirm="submitAssign"
      />
      <Teleport to="body">
        <div v-if="terminateDialogOpen" class="terminate-backdrop" @click.self="closeTerminateDialog">
          <section
            ref="terminateDialog"
            class="terminate-dialog"
            role="dialog"
            aria-modal="true"
            aria-labelledby="terminate-dialog-title"
            tabindex="-1"
            @keydown.esc.prevent="closeTerminateDialog"
          >
            <span class="terminate-icon" aria-hidden="true"><Ban :size="20" /></span>
            <h2 id="terminate-dialog-title">终止任务 {{ task.task_no }}？</h2>
            <p class="terminate-progress">{{ currentStageTitle }}<template v-if="terminationOwner"> · {{ terminationOwner }}</template></p>
            <p>终止后停止处理，保留已有文件、SKU 和操作记录。</p>
            <label class="terminate-field">
              <span>终止原因</span>
              <textarea
                ref="terminateReasonInput"
                v-model.trim="terminateReason"
                :disabled="cancelLoading"
                @input="terminateStep = null; terminateError = ''"
                maxlength="500"
                rows="3"
                placeholder="例如：客户取消需求"
              />
            </label>
            <p v-if="terminateStep" class="terminate-warning" role="alert">
              {{ terminateStep === 'admin' ? '任务已开始处理，确定要强制终止吗？' : '任务已开始处理，仍要终止吗？' }}
              <template v-if="terminationOwner">系统会通知相关同事。</template>
            </p>
            <p v-if="terminateError" class="terminate-error" role="alert">{{ terminateError }}</p>
            <div class="terminate-actions">
              <button type="button" class="secondary-button" :disabled="cancelLoading" @click="closeTerminateDialog">先不终止</button>
              <button :key="terminateStep || 'initial'" type="button" class="primary-button danger-button" :disabled="cancelLoading || !terminateReason.trim()" @click="confirmTerminate">
                {{ cancelLoading ? '正在终止…' : terminateStep === 'admin' ? '仍然强制终止' : terminateStep === 'creator' ? '仍要终止' : '确认终止' }}
              </button>
            </div>
          </section>
        </div>
      </Teleport>
      <Teleport to="body">
        <div v-if="restoreDialogOpen" class="terminate-backdrop" @click.self="closeRestoreDialog">
          <section ref="restoreDialog" class="terminate-dialog restore-dialog" role="dialog" aria-modal="true"
            aria-labelledby="restore-dialog-title" aria-describedby="restore-dialog-description" tabindex="-1">
            <h2 id="restore-dialog-title">恢复任务 {{ task.task_no }}？</h2>
            <p id="restore-dialog-description">沿用原任务号、SKU 和已有文件。原设计师符合接单条件时继续设计，其他情况回到待指派。</p>
            <form @submit.prevent="confirmRestore">
              <label class="terminate-field">
                <span>恢复原因</span>
                <textarea v-model.trim="restoreReason" rows="3" maxlength="500" required :disabled="restoringTask"
                  placeholder="例如：需求已确认，继续制作" />
              </label>
              <p v-if="restoreError" class="terminate-error" role="alert">{{ restoreError }}</p>
              <div class="terminate-actions">
                <button type="button" class="secondary-button" :disabled="restoringTask" @click="closeRestoreDialog">暂不恢复</button>
                <button type="submit" class="primary-button" :disabled="restoringTask || !restoreReason">{{ restoringTask ? '正在恢复…' : '确认恢复' }}</button>
              </div>
            </form>
          </section>
        </div>
      </Teleport>
      <input v-if="canManageReferences" ref="referenceInput" class="sr-only" type="file" accept="image/*,.pdf,.zip" multiple aria-label="补充任务参考附件" @change="uploadReferenceFiles" />
      <input v-if="canManageReferences" ref="referenceReplaceInput" class="sr-only" type="file" accept="image/*,.pdf,.zip" aria-label="替换当前任务参考附件" @change="replaceReferenceFile" />
    </template>
  </main>
</template>

<script setup lang="ts">
import BaseSkeleton from '@/components/base/BaseSkeleton.vue'
import { useContentReveal } from '@/shared/motion/useContentReveal'
import DetailBreadcrumb from '@/oa/components/DetailBreadcrumb.vue'
import { detailReturnTarget, workspaceOrigin } from '@/oa/returnNavigation'
import { oaReturnLabel } from '@/oa/pageTitle'
import OAPageReturn from '@/oa/components/OAPageReturn.vue'
import { goBackTo } from '@/oa/returnNavigation'
import { assetTaskReturnSource, taskReturnLabel, taskReturnSource } from '@/oa/taskNavigation'
import { oaEnabled } from '@/oa/access'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate, useRoute, useRouter } from 'vue-router'
import {
  Activity,
  ArrowLeft,
  Ban,
  Boxes,
  CheckCircle2,
  ClipboardList,
  Download,
  FileText,
  History,
  Image,
  Layers3,
  PanelTopOpen,
  PencilLine,
  RefreshCw,
  RotateCcw,
  Tag,
  Upload,
} from 'lucide-vue-next'
import { tasksApi } from '@/services/api/tasksApi'
import { resourceGroupsApi, type ProductCostReconciliation, type ResourceBundle, type ResourceGroup } from '@/services/api/resourceGroupsApi'
import { mergeDetailEnvelopeIntoTaskRaw } from '@/domain/mappers/task-detail-envelope'
import { useDesignerOptions } from '@/composables/useDesignerOptions'
import { usePermission } from '@/composables/usePermission'
import { useModalA11y } from '@/composables/useModalA11y'
import { useTaskCancel } from '@/composables/useTaskCancel'
import { usePermissionsStore } from '@/stores/permissions'
import WorkflowProgress from '@/components/task/WorkflowProgress.vue'
import TaskStatusTag from '@/components/task/TaskStatusTag.vue'
import SkuResourceMatrix from '@/components/task/SkuResourceMatrix.vue'
import DefaultStyleWorkspace from '@/components/task/DefaultStyleWorkspace.vue'
import ResourceWorkflowPanel from '@/components/task/ResourceWorkflowPanel.vue'
import TaskAttachmentWorkspace from '@/components/task/TaskAttachmentWorkspace.vue'
import TaskResourceRail from '@/components/task/TaskResourceRail.vue'
import TaskDetailAtmosphere from '@/components/task/TaskDetailAtmosphere.vue'
import TaskSkuItemEditor from '@/components/task/TaskSkuItemEditor.vue'
import TaskCostSpecificationPanel from '@/components/cost/TaskCostSpecificationPanel.vue'
import TaskBusinessInfoEditor from '@/components/task/TaskBusinessInfoEditor.vue'
import CostExplanationPanel from '@/components/cost/CostExplanationPanel.vue'
import type { CostInput } from '@/domain/cost-model'
import ReassignDesignerDialog from '@/components/task/ReassignDesignerDialog.vue'
import { uploadReferenceFileRef } from '@/services/upload/assetUploadFlow'
import { planningSkuApi, type PlanningSKUCreateResult } from '@/services/api/planningSkuApi'
import { handoverStatusLabel, taskDetailDisplayValue } from '@/domain/task-detail-display'
import { dedupeReferenceFileRefs } from '@/domain/mappers/reference-file-refs'
import { mapRetouchRequirementsFromApi } from '@/domain/mappers/retouch-requirements-from-api'
import { retouchSourceAssetsToDisplayItems, type RetouchSourceFileDisplayItem } from '@/domain/retouch-requirement-assets'
import {
  buildRetouchBatchDownloadPlan,
  resolveRetouchBatchZipPrefix,
  runRetouchBatchDownload,
} from '@/domain/retouch-requirement-batch-download'
import { assetKindLabelCn } from '@/domain/mappers/read-model-labels-cn'
import { assetsApi } from '@/services/api/assetsApi'
import type { BackendAsset } from '@/services/apiTypes'
import { fetchAssetDownloadMetaResolved } from '@/domain/asset-access'
import { resolveApiUserMessage } from '@/utils/api-message-zh'
import { formatDateBeijing, formatDateBeijingOffsetAware, formatTaskRecordDateBeijing } from '@/utils/date'
import { downloadAssetFileWithOriginalFilename } from '@/utils/assetFileDownload'

interface V8Task extends Record<string, unknown> {
  id: number; task_no: string; task_type: string; task_status: string; workflow_revision: number; workflow_contract_version: 2; allowed_actions: string[]
  sku_code?: string; primary_sku_code?: string; product_name_snapshot?: string; current_handler_id?: number | string | null; current_handler_name?: string; designer_id?: number | string | null; designer_name?: string; creator_id?: number | string; creator_name?: string; owner_department?: string; owner_org_team?: string; business_lane?: string
  requirement_description?: string; description?: string; design_requirement?: string; change_request?: string; note?: string; remark?: string; operation_note?: string; reference_file_refs?: ReferenceFile[]; updated_at?: string; due_at?: string; deadline_at?: string
}
interface ReferenceFile extends Record<string, unknown> { id?: number; asset_id?: string; ref_id?: string; file_name?: string; filename?: string; mime_type?: string; download_url?: string; preview_url?: string; url?: string }
interface TaskEvent extends Record<string, unknown> { id?: number | string; sequence?: number; event_type?: string; title?: string; operator_name?: string; actor_name?: string; created_at?: string; reason?: string; remark?: string }
interface AuditHandover { id: number; reason?: string; handover_no?: string; status?: string; allowed_actions?: string[] }
type WorkspaceMode = 'workflow' | 'defaultStyle' | 'resources' | 'attachments' | 'details' | 'history' | 'collaboration'

const route = useRoute()
const router = useRouter()
const returnTarget = computed(() => {
  if (oaEnabled) {
    const fallback = workspaceOrigin(router, route.query?.globalFrom)
      || assetTaskReturnSource(route.query?.assetDetailFrom) || taskReturnSource(route.query?.taskFrom)
      || (route.query?.from === 'design-dashboard' ? '/design-dashboard' : '/tasks')
    return detailReturnTarget(router, route.fullPath, fallback)
  }
  return assetTaskReturnSource(route.query?.assetDetailFrom)
    || taskReturnSource(route.query?.taskFrom)
    || assetTaskReturnSource(window.history.state?.back)
    || taskReturnSource(window.history.state?.back)
    || (route.query?.from === 'design-dashboard' ? '/design-dashboard' : undefined)
    || '/tasks'
})
const backButtonLabel = computed(() => oaEnabled ? oaReturnLabel(returnTarget.value) : taskReturnLabel(returnTarget.value))
const { can } = usePermission()
const permissionsStore = usePermissionsStore()
const restoreDialogOpen = ref(false)
const restoreDialog = ref<HTMLElement | null>(null)
const restoreReason = ref('')
const restoreError = ref('')
const restoreStatus = ref('')
const restoringTask = ref(false)
useModalA11y(restoreDialogOpen, restoreDialog, { onEsc: closeRestoreDialog })
const { loading: cancelLoading, cancel } = useTaskCancel()
const terminateStep = ref<'creator' | 'admin' | null>(null)
const terminationSnapshot = ref<{ id: number; status: string; handler: number; revision: number } | null>(null)
const task = ref<V8Task | null>(null)
const detailPage = ref<HTMLElement | null>(null)
useContentReveal(detailPage, () => !oaEnabled && !!task.value)
const isCustomization = computed(() => task.value?.business_lane === 'customization' || ['regular_customization', 'customer_customization'].includes(task.value?.task_type || ''))
const aggregate = ref<Record<string, unknown>>({})
const bundle = ref<ResourceBundle | null>(null)
const costReconciliations = ref<Record<number, ProductCostReconciliation>>({})
const bundleHasCurrentRevision = computed(() => Boolean(bundle.value?.groups.some((group) => group.working_revision || group.finalized_revision)))
const bundleError = ref('')
const legacyAssets = ref<BackendAsset[]>([])
const legacyAssetsLoading = ref(false)
const legacyAssetRows = computed(() => legacyAssets.value
  .filter((asset) => ['source', 'delivery'].includes(String(asset.file_role || asset.asset_kind || asset.asset_type || '').toLowerCase()))
  .map((asset) => ({
  id: String(asset.id),
  name: asset.file_name || asset.original_filename || `资源 ${asset.id}`,
  roleLabel: assetKindLabelCn(asset.asset_kind || asset.asset_type || asset.file_role),
  downloadUrl: typeof asset.download_url === 'string' ? asset.download_url : '',
})))
const legacyDownloadableCount = computed(() => legacyAssetRows.value.filter((asset) => asset.downloadUrl).length)
const loading = ref(false)
const error = ref('')
const events = ref<TaskEvent[]>([])
const handovers = ref<AuditHandover[]>([])
const handoverUserId = ref<number | null>(null)
const handoverReason = ref('')
const handoverBusy = ref(false)
const auditNotice = ref('')
const auditError = ref('')
const handoverUnavailable = ref(false)
const adminAction = ref<'release' | 'reassign'>('reassign')
const adminReason = ref('')
const adminTarget = ref<number | null>(null)
const assignDialogOpen = ref(false)
const assignSubmitting = ref(false)
const terminateDialogOpen = ref(false)
const terminateDialog = ref<HTMLElement | null>(null)
const terminateReasonInput = ref<HTMLTextAreaElement | null>(null)
const terminateReason = ref('')
const terminateError = ref('')
const referenceInput = ref<HTMLInputElement | null>(null)
const referenceUploading = ref(false)
const referenceReplaceInput = ref<HTMLInputElement | null>(null)
const referenceReplaceTarget = ref<ReferenceFile | null>(null)
const referenceReplacing = ref(false)
const referenceStatus = ref('')
const retouchDownloadingKey = ref('')
const retouchBatchDownloading = ref(false)
const retouchBatchStatus = ref('')
const planningExporting = ref(false)
const planningResult = ref<PlanningSKUCreateResult | null>(null)
const assignError = ref('')
const {
  designers: assignDesigners,
  loading: assignDesignersLoading,
  loadDesigners: loadAssignDesigners,
} = useDesignerOptions({
  includeEmpty: false,
  autoLoad: false,
  workflowLane: computed(() => isCustomization.value ? 'customization' : undefined),
  requiredActions: ['task.assign', 'task.assign.team', 'task.assign.department'],
})
const {
  designers: auditorCandidates,
  loading: auditorsLoading,
  loadDesigners: loadAuditorCandidates,
} = useDesignerOptions({ includeEmpty: false, autoLoad: false, workflowLane: 'audit', requiredActions: ['task.audit.decision', 'task.assign', 'task.reassign'] })
const workflowDirty = ref(false)
const defaultStyleBusy = ref(false)
const defaultStyleDirty = ref(false)
const defaultStyleActionLabel = computed(() => {
  if (!bundle.value?.can_manage_default_style) return '查看默认款'
  const hasDefaultStyle = bundle.value.groups.some(group => group.default_style || group.pending_default_style)
  return hasDefaultStyle ? '管理默认款' : '上传默认款'
})

function updateDefaultStyleGroup(updated: ResourceGroup) {
  const group = bundle.value?.groups.find(item => item.id === updated.id)
  if (group) Object.assign(group, updated)
}
const workspaceMode = ref<WorkspaceMode | null>(null)
const workspaceDialog = ref<HTMLElement | null>(null)
const workspaceReturnFocus = ref<HTMLElement | null>(null)
let previousBodyOverflow = ''
const taskId = computed(() => Number(route.params.id))
const isPlanning = computed(() => task.value?.task_type === 'sku_planning')
const planningItems = computed(() => planningResult.value?.items || [])
const isRetouch = computed(() => ['retouch', 'retouch_task'].includes(task.value?.task_type || ''))
const taskTypeLabel = computed(() => ({ original_product_development: '原品开发', new_product_development: '新品开发', retouch_task: '修图任务', sku_planning: '策划 SKU', regular_customization: '常规定制', customer_customization: '客户定制' }[task.value?.task_type || ''] || '其他任务'))
const businessLaneLabel = computed(() => isCustomization.value ? '定制' : '常规')
const requirementHeading = computed(() => isPlanning.value ? '策划说明' : isRetouch.value ? '修图要求' : isCustomization.value ? '定制需求' : '设计需求')
const requirementText = computed(() => task.value?.design_requirement || task.value?.change_request || task.value?.requirement_description || task.value?.description || '未填写需求说明。')
const operationNote = computed(() => task.value?.note || task.value?.operation_note || task.value?.remark || '未填写运营备注。')
const referenceFiles = computed(() => (task.value?.reference_file_refs || []) as ReferenceFile[])
const skuItems = computed(() => (aggregate.value.sku_items || aggregate.value.skuItems || []) as Array<Record<string, unknown>>)
const retouchRequirements = computed(() => mapRetouchRequirementsFromApi(
  aggregate.value.retouch_requirements || aggregate.value.retouchRequirements,
))
const retouchReferenceFiles = computed(() => retouchRequirements.value.flatMap((item) => item.referenceFileRefs || []) as ReferenceFile[])
interface RetouchMaterialRow {
  key: string
  requirementIndex: number
  requirement: string
  file: RetouchSourceFileDisplayItem
}
const retouchMaterialRows = computed<RetouchMaterialRow[]>(() => retouchRequirements.value.flatMap((item, requirementIndex) =>
  retouchSourceAssetsToDisplayItems(item.sourceAssets || []).map((file) => ({
    key: `${item.id}-${file.key}`,
    requirementIndex,
    requirement: item.description,
    file,
  })),
))
const retouchMaterialCount = computed(() => retouchMaterialRows.value.length)
const displayReferenceFiles = computed(() => dedupeReferenceFileRefs(
  [...referenceFiles.value, ...retouchReferenceFiles.value],
) as ReferenceFile[])
const replaceableReferenceIDs = computed(() => referenceFiles.value
  .map((file) => String(file.ref_id || file.asset_id || '').trim())
  .filter(Boolean))
const skuModeHints = computed<Record<string, boolean>>(() => {
  const hints = Object.fromEntries(
    skuItems.value
      .filter((item) => Boolean(item.set_mode_hint ?? item.setModeHint))
      .map((item) => [String(item.sku_code ?? item.skuCode ?? ''), true])
      .filter(([sku]) => Boolean(sku)),
  )
  if (task.value?.set_mode_hint || task.value?.setModeHint) hints[''] = true
  return hints
})
const actionSet = computed(() => new Set(task.value?.allowed_actions || []))
const canManageReferences = computed(() => actionSet.value.has('task.reference.append'))
const isOwnCreatedTask = computed(() => {
  const actorID = permissionsStore.currentUser?.id
  const creatorID = task.value?.creator_id
  return actorID != null && creatorID != null && String(actorID) === String(creatorID)
})
const canEditOwnSKUItems = computed(() => can('task.create') && isOwnCreatedTask.value)
const canEditTaskBusinessInfo = computed(() => actionSet.value.has('task.business_info.edit') && !isTerminal.value)
const canRestoreTask = computed(() => ['Cancelled', 'Archived'].includes(task.value?.task_status || '') && actionSet.value.has('task.restore'))
const canTerminateTask = computed(() => actionSet.value.has('task.terminate') && !isTerminal.value)
const canEditSKUCosts = computed(() => (can('catalog.manage') || canEditOwnSKUItems.value) && !isTerminal.value)
const canEditSKUItems = computed(() => (canEditSKUCosts.value || canEditOwnSKUItems.value) && !isTerminal.value)
const skuEditAccessLabel = computed(() => {
  if (can('catalog.manage') && !isTerminal.value) return '具备目录维护权限，可修改业务字段与成本'
  if (canEditOwnSKUItems.value && !isTerminal.value) return '自己创建的未结单任务，可修改业务字段与成本；人工改价需填写原因'
  return '当前账号只读'
})
const pendingHandover = computed(() => handovers.value.find(item => item.status === 'pending_takeover'))
const canTakeOver = computed(() => pendingHandover.value?.allowed_actions?.includes('task.audit.takeover'))
const canHandover = computed(() => actionSet.value.has('task.audit.handover'))
const canManageAudit = computed(() => actionSet.value.has('task.audit.manage_owner'))
const canReleaseAudit = computed(() => actionSet.value.has('task.audit.release'))
const ownsAudit = computed(() => actionSet.value.has('task.audit.approve') || actionSet.value.has('task.audit.decision'))
const hasReviewer = computed(() => Number(task.value?.current_handler_id) > 0 || ownsAudit.value)
const canClaimAudit = computed(() => !hasReviewer.value && !pendingHandover.value && !handoverUnavailable.value && actionSet.value.has('task.audit.claim'))
const auditLabel = computed(() => {
  if (ownsAudit.value) return '审核中 · 由你处理'
  if (hasReviewer.value) return (task.value?.current_handler_name || '其他审核人') + '正在审核'
  if (handoverUnavailable.value) return '交班状态加载失败'
  if (pendingHandover.value) return canTakeOver.value ? '交班待你接手' : '交班待接手'
  return '待领取审核'
})
const supportsAuditCollaboration = computed(() => task.value?.task_status === 'PendingAudit' && !isPlanning.value && !isRetouch.value)
const canAssignDesigner = computed(() => {
  if (!task.value || isPlanning.value) return false
  if (['Completed', 'Archived', 'Cancelled'].includes(task.value.task_status)) return false
  return actionSet.value.has('task.assign')
})
const currentDesignerId = computed(() => task.value?.designer_id != null && task.value.designer_id !== '' ? String(task.value.designer_id) : null)
const isTerminal = computed(() => ['Completed', 'Archived', 'Cancelled'].includes(task.value?.task_status || ''))
const completedStage = computed(() => ['Completed', 'Archived'].includes(task.value?.task_status || ''))
const hasOwner = computed(() => Boolean(task.value?.current_handler_name || task.value?.designer_name))
const skuCount = computed(() => skuItems.value.length || (task.value?.primary_sku_code || task.value?.sku_code ? 1 : 0))
const visibleSkuCodes = computed(() => {
  const values = [
    ...skuItems.value.map((item) => item.sku_code ?? item.skuCode),
    ...planningItems.value.map((item) => item.sku_code),
  ].map((value) => String(value || '').trim()).filter(Boolean)
  return [...new Set(values)]
})
const skuScopeLabel = computed(() => {
  if (isRetouch.value) return `修图范围 · ${retouchRequirements.value.length || bundle.value?.groups?.length || 0} 项`
  return skuCount.value > 1 ? `批量 SKU · ${skuCount.value} 项` : '单 SKU'
})
const dueAtRaw = computed(() => task.value?.due_at || task.value?.deadline_at || '')
const dueAtText = computed(() => {
  if (!dueAtRaw.value) return '未设置'
  return formatDateBeijing(dueAtRaw.value).replace(/\//g, '-')
})
const dueSoonOrOverdue = computed(() => {
  if (!dueAtRaw.value || ['Completed', 'Archived', 'Cancelled'].includes(task.value?.task_status || '')) return false
  const dueMs = new Date(String(dueAtRaw.value)).getTime()
  return Number.isFinite(dueMs) && dueMs - Date.now() < 24 * 60 * 60 * 1000
})

function itemVariant(item: Record<string, unknown>): Record<string, unknown> {
  if (item.variant_json && typeof item.variant_json === 'object') return item.variant_json as Record<string, unknown>
  if (typeof item.variant_json !== 'string' || !item.variant_json.trim()) return {}
  try {
    const parsed = JSON.parse(item.variant_json) as unknown
    return parsed && typeof parsed === 'object' ? parsed as Record<string, unknown> : {}
  } catch {
    return {}
  }
}

function itemValue(item: Record<string, unknown>, key: string) {
  const direct = item[key]
  return direct == null || direct === '' ? itemVariant(item)[key] : direct
}

function numberValue(value: unknown) {
  const parsed = Number(value)
  return Number.isFinite(parsed) ? parsed : undefined
}

function skuCostPreviewSeed(item: Record<string, unknown>) {
  const trace = item.cost_trace && typeof item.cost_trace === 'object' ? item.cost_trace as Record<string, unknown> : {}
  return {
    costInput: itemValue(item, 'cost_input') as CostInput | undefined,
    categoryCode: String(itemValue(item, 'category_code') || ''),
    productIID: String(item.product_i_id || ''),
    erpIID: String(item.erp_i_id || ''),
    width: itemValue(item, 'width') as number | string | null,
    height: itemValue(item, 'height') as number | string | null,
    area: itemValue(item, 'area') as number | string | null,
    quantity: item.quantity as number | string | null,
    process: String(itemValue(item, 'process') || itemValue(item, 'craft_text') || ''),
    notes: String(item.design_requirement || itemValue(item, 'spec_text') || ''),
    currentCost: numberValue(item.cost_price),
    currentRuleId: numberValue(item.cost_rule_id),
    currentRuleName: String(item.cost_rule_name || trace.rule_name || ''),
    currentRuleVersion: numberValue(item.matched_rule_version || trace.matched_rule_version),
    requiresManualReview: Boolean(item.requires_manual_review || trace.requires_manual_review),
  }
}
const canOperateResources = computed(() => supportsAuditCollaboration.value
  ? Boolean(ownsAudit.value || canClaimAudit.value || canTakeOver.value)
  : !isPlanning.value && (actionSet.value.has('task.design.submit') || actionSet.value.has('task.reopen')))
const currentOwner = computed(() => task.value?.task_status === 'Cancelled' ? '已终止' : supportsAuditCollaboration.value
  ? (hasReviewer.value ? task.value?.current_handler_name || (ownsAudit.value ? '我' : '审核人 #' + task.value?.current_handler_id) : auditLabel.value)
  : task.value?.current_handler_name || task.value?.designer_name || (isTerminal.value ? '已结单' : '等待指派'))
const ownerOrg = computed(() => [task.value?.owner_department, task.value?.owner_org_team].filter(Boolean).join(' · ') || '未设置')
const ownerInitial = computed(() => ['等待指派', '已结单', '已终止'].includes(currentOwner.value) ? (isTerminal.value ? '✓' : '待') : currentOwner.value.trim().slice(0, 1))
/** Hero 四宫格随任务类型变化：策划类无处理人/截止时间，改展示 SKU 数量与创建信息。 */
const heroFacts = computed<Array<{ label: string; value: string; tone?: 'empty' | 'danger' }>>(() => {
  if (isPlanning.value) return [
    { label: 'SKU 数量', value: skuCount.value ? `${skuCount.value} 个` : '—' },
    { label: '创建人', value: String(task.value?.creator_name || '—') },
    { label: '更新时间', value: displayTaskUpdate(task.value?.updated_at) },
    { label: '归属组织', value: ownerOrg.value },
  ]
  return [
    { label: '当前处理人', value: currentOwner.value, tone: !hasOwner.value && !isTerminal.value ? 'empty' : undefined },
    { label: '截止时间', value: dueAtText.value, tone: dueSoonOrOverdue.value ? 'danger' : undefined },
    { label: '归属组织', value: ownerOrg.value },
    { label: '更新时间', value: displayTaskUpdate(task.value?.updated_at) },
  ]
})
const sortedEvents = computed(() => {
  const rows = [...events.value]
  // Older databases mix local and UTC timestamps. The task sequence is monotonic.
  if (rows.every(row => Number.isSafeInteger(row.sequence) && Number(row.sequence) > 0)) {
    return rows.sort((a, b) => Number(b.sequence) - Number(a.sequence))
  }
  return rows.sort((left, right) => {
    const timeDelta = new Date(String(right.created_at || '')).getTime() - new Date(String(left.created_at || '')).getTime()
    if (Number.isFinite(timeDelta) && timeDelta !== 0) return timeDelta
    return Number(right.id || 0) - Number(left.id || 0)
  })
})
const latestEvent = computed(() => sortedEvents.value[0] || null)
const latestEventTitle = computed(() => latestEvent.value ? eventTitle(latestEvent.value) : '等待首次处理')
/** 连续同类动态折叠成一条（×N），避免“任务信息已更新”刷屏、重点被淹没。 */
const groupedEvents = computed(() => {
  const groups: Array<{ key: string; title: string; actor: string; count: number; timeRange: string; note: string }> = []
  for (const item of sortedEvents.value) {
    const title = eventTitle(item)
    const actor = String(eventActor(item))
    const payload = item.payload as { reason?: unknown } | undefined
    const note = String(item.reason || item.remark || (item.event_type === 'task.cancelled' ? payload?.reason : '') || '')
    const last = groups[groups.length - 1]
    if (last && last.title === title && last.actor === actor && !note) {
      last.count += 1
      last.timeRange = `${displayEventTime(item)} ~ ${last.timeRange.split(' ~ ').pop()}`
      continue
    }
    groups.push({ key: eventKey(item), title, actor, count: 1, timeRange: displayEventTime(item), note })
  }
  return groups
})
const specSummary = computed(() => ['category_name','spec_text','size_text','material','craft_text'].map((key) => String(task.value?.[key] || '')).filter(Boolean).slice(0,4))
const businessDetailItems = computed(() => [
  { label: '优先级', value: detailValue('priority') },
  { label: '截止时间', value: dueAtText.value },
  { label: '数量', value: task.value?.quantity == null ? '—' : `${task.value.quantity}` },
  { label: 'SKU 当前成本', value: resourceCostSummary.value || formatMoney(task.value?.cost_price) },
  { label: '成本方式', value: detailValue('cost_price_mode') },
])
const contentDetailItems = computed(() => [
  { label: '产品简称', value: detailValue('product_short_name') },
  { label: '页面文案', value: detailValue('copy_content') },
  { label: '风格关键词', value: detailValue('style_keywords') },
  { label: '参考链接', value: detailValue('reference_link') },
  { label: 'ERP 建档', value: detailValue('filing_status') },
  { label: '商品资料同步（成本另行核对）', value: task.value?.erp_sync_required === true ? taskDetailDisplayValue('erp_sync_status', task.value?.erp_sync_status, '等待同步') : task.value?.erp_sync_required === false ? '无需同步' : taskDetailDisplayValue('erp_sync_status', task.value?.erp_sync_status) },
])
const resourceSKUProfiles = computed(() => (bundle.value?.groups || []).map((group) => {
  const profile = group.sku_profile
  const area = profile?.area_trace?.area_m2
  const systemCost = profile?.cost_price
  const reconciliation = costReconciliations.value[group.id]
  const erpCost = reconciliation?.erp_cost_price
  const hasSystemCost = typeof systemCost === 'number'
  const hasERPCost = typeof erpCost === 'number'
  const cost = hasERPCost
    ? reconciliation.status === 'matched'
      ? `ERP ¥${erpCost.toFixed(2)}`
      : `ERP ¥${erpCost.toFixed(2)}${hasSystemCost ? ` · 系统 ¥${systemCost.toFixed(2)}` : ''}`
    : hasSystemCost ? `系统 ¥${systemCost.toFixed(2)}` : '成本待计算'
  const rule = reconciliation?.status === 'system_missing'
    ? 'ERP 已有成本，系统规则未匹配'
    : reconciliation?.status === 'mismatched'
      ? 'ERP 与系统成本不一致'
      : profile?.cost_trace?.rule_name || '尚未关联规则'
  return {
    groupId: group.id,
    sku: group.sku_code || '未绑定 SKU',
    product: group.product_name || profile?.product_name || '未命名产品',
    specification: profile?.size_text || profile?.spec_text || '规格待补充',
    area: typeof area === 'number' ? `${area.toFixed(3)} ㎡` : '面积待核对',
    cost,
    rule,
    costValue: hasERPCost ? erpCost : hasSystemCost ? systemCost : null,
  }
}))
const resourceCostSummary = computed(() => {
  const values = resourceSKUProfiles.value.map((item) => item.costValue).filter((value): value is number => value != null)
  if (!values.length) return ''
  const min = Math.min(...values); const max = Math.max(...values)
  return min === max ? `¥${min.toFixed(2)}` : `¥${min.toFixed(2)} ～ ¥${max.toFixed(2)}`
})
const currentStageTitle = computed(() => ({ Draft: '等待完善', PendingAssign: '等待指派', Assigned: '准备开始', InProgress: isRetouch.value ? '修图处理中' : '设计处理中', PendingAudit: auditLabel.value, Completed: '任务已结单', Archived: '任务已归档', Cancelled: '任务已终止', Blocked: '任务被阻塞' }[task.value?.task_status || ''] || '任务处理中'))
const currentStageDescription = computed(() => {
  if (canRestoreTask.value) return '需要继续制作时，可恢复原任务并沿用现有 SKU。'
  if (task.value?.task_status === 'Cancelled' && !isPlanning.value) return '如需继续此任务，请联系终止人或任务管理员核对。'
  if (task.value?.task_status === 'InProgress' && !isRetouch.value) return '设计人员先确定每个 SKU 是单图还是套装，并提交一份可编辑源文件。'
  if (supportsAuditCollaboration.value) {
    if (loading.value) return '正在加载审核工作台…'
    if (!bundle.value) return '审核资料加载失败，请刷新后重试。'
    if (ownsAudit.value) return '你已领取此任务，进入审核工作台即可继续审核。'
    if (canTakeOver.value) return '请先查看交班记录，确认接手后即可继续审核。'
    if (handoverUnavailable.value) return '请刷新任务后再试。'
    if (canClaimAudit.value) return '查看文件不会占用任务。领取后即可上传成品、通过或打回。'
    if (pendingHandover.value) return '等待指定审核人接手，暂时不能领取。'
    if (!hasReviewer.value) return '当前账号没有这张任务的审核权限。'
    return '可查看任务文件和处理记录，只有当前审核人可以提交。'
  }
  if (isPlanning.value) return 'SKU 与策划信息已经生成，可筛选结果或导出留档。'
  if (isRetouch.value && task.value?.task_status === 'InProgress') return '修图人员提交最终成品后，任务直接结单。'
  return '在这里查看任务全貌、资源与最新处理动态。'
})
const workflowButtonLabel = computed(() => {
  if (actionSet.value.has('task.reopen')) return '修改结单文件'
  if (supportsAuditCollaboration.value) {
    if (handoverBusy.value) return '处理中…'
    if (ownsAudit.value) return '进入审核工作台'
    return canTakeOver.value ? '查看交班并接手' : '领取并进入审核工作台'
  }
  if (isRetouch.value) return '提交修图成品'
  if (task.value?.task_status === 'Completed') return '查看结单资源'
  return '进入设计提交'
})
const workspaceTitle = computed(() => ({ workflow: currentStageTitle.value, resources: '任务文件总览', defaultStyle: '默认款', attachments: isRetouch.value ? '运营参考图' : '任务级参考附件', details: '完整任务信息', history: '全部任务动态', collaboration: '审核交班与接手' }[workspaceMode.value || 'details']))
const workspaceSubtitle = computed(() => {
  if (workspaceMode.value === 'workflow') return currentStageDescription.value
  if (workspaceMode.value === 'defaultStyle') return task.value?.task_status === 'Completed' ? '保存后立即生效。' : '保存后将在任务结单时生效。'
  if (workspaceMode.value === 'attachments') return isRetouch.value
    ? '集中预览和下载任务级附件与逐项修图需求所绑定的参考图。'
    : '集中预览和下载运营提供的任务级参考图片与文件。'
  return '看完点右上角关闭，页面还停在这张任务上。'
})

function unwrap<T>(response: { data?: unknown }): T { const body = response.data as Record<string, unknown> | undefined; return (body?.data && typeof body.data === 'object' ? body.data : body) as T }
function unwrapCollection<T>(response: { data?: unknown } | null, fallback: T[] = []): T[] {
  if (!response) return fallback
  const value = unwrap<unknown>(response)
  if (Array.isArray(value)) return value as T[]
  if (value && typeof value === 'object') {
    const envelope = value as Record<string, unknown>
    for (const key of ['items', 'events', 'handovers', 'data']) {
      if (Array.isArray(envelope[key])) return envelope[key] as T[]
    }
  }
  return fallback
}
function displayTaskUpdate(value?: string) {
  return formatTaskRecordDateBeijing(value).replace(/\//g, '-') || '—'
}
function displayEventTime(event: TaskEvent) {
  const stamp = (event.payload as { cancelled_at?: string } | undefined)?.cancelled_at
  if (event.event_type === 'task.cancelled' && stamp && Number.isFinite(Date.parse(stamp))) {
    return formatDateBeijingOffsetAware(stamp)
  }
  const value = event.created_at
  if (!value) return '刚刚'
  return formatTaskRecordDateBeijing(String(value)) || String(value)
}
function detailValue(key: string) { return taskDetailDisplayValue(key, task.value?.[key]) }
function formatMoney(value: unknown) { const amount = Number(value); return Number.isFinite(amount) ? `¥${amount.toFixed(2)}` : '—' }
function eventKey(item: TaskEvent) { return String(item.id || `${item.event_type}-${item.created_at}`) }
const friendlyEventTitles: Record<string, string> = {
  'task.created': '任务已创建',
  'task.batch_items_created': 'SKU 明细已生成',
  'task.assigned': '任务已完成指派',
  'task.reassigned': '任务负责人已调整',
  'task.reference.asset.finalized': '参考资料已关联',
  'task.design.submitted': '设计已提交审核',
  'task.audit.claimed': '已领取审核',
  'task.audit.released': '已释放审核，退回待领取',
  'task.audit.reassigned': '已调整审核人',
  'task.audit.handed_over': '审核已交班',
  'task.audit.taken_over': '已接手审核',
  'task.audit.approved': '审核通过并已结单',
  'task.audit.returned_to_design': '审核已打回设计',
  'task.completed': '任务已结单',
  'task.closed': '任务已结单',
  'task.restored': '任务已恢复',
  'task.cancelled': '任务已终止',
  'task.filing.triggered': '资料已安排同步到 ERP',
  'module.claimed': '处理人已领取任务',
}
function eventTitle(item: TaskEvent) {
  const type = String(item.event_type || '')
  const title = String(item.title || '').trim()
  if (friendlyEventTitles[type]) return friendlyEventTitles[type]
  if (title && title !== type && !title.includes('.')) return title
  return '任务信息已更新'
}
function eventActor(item: TaskEvent) { return item.operator_name || item.actor_name || '系统' }

let referenceRefreshPending = false
async function refreshReferencePreviews() {
  if (referenceRefreshPending) return
  const id = taskId.value
  referenceRefreshPending = true
  try {
    const response = await tasksApi.getDetail(String(id))
    if (id !== taskId.value || !task.value) return
    const envelope = unwrap<Record<string, unknown>>(response) || {}
    if (!Array.isArray(envelope.reference_file_refs)) throw new Error('参考图地址刷新结果异常，已保留原列表。')
    const refreshed = mergeDetailEnvelopeIntoTaskRaw(envelope)
    // Renew only reference locators; leave costs, editing state and resource uploads intact.
    const skuReferenceKey = (row: Record<string, unknown>) => row.id != null ? `id:${row.id}`
      : typeof row.sku_code === 'string' ? `sku:${row.sku_code}` : ''
    const renewedSkuRefs = new Map<string, unknown[]>()
    if (Array.isArray(envelope.sku_items)) {
      for (const item of envelope.sku_items as Record<string, unknown>[]) {
        const key = skuReferenceKey(item)
        if (key && Array.isArray(item.reference_file_refs)) renewedSkuRefs.set(key, item.reference_file_refs)
      }
    }
    const renewedSkuItems = Array.isArray(aggregate.value.sku_items)
      ? (aggregate.value.sku_items as Record<string, unknown>[]).map(item => {
        const refs = renewedSkuRefs.get(skuReferenceKey(item))
        return refs ? { ...item, reference_file_refs: refs } : item
      }) : undefined
    task.value = { ...task.value, reference_file_refs: refreshed.reference_file_refs || [] } as V8Task
    aggregate.value = { ...aggregate.value, reference_file_refs: envelope.reference_file_refs,
      ...(renewedSkuItems ? { sku_items: renewedSkuItems } : {}),
      ...(Array.isArray(envelope.retouch_requirements) ? { retouch_requirements: envelope.retouch_requirements } : {}) }
  } catch (cause) {
    if (id === taskId.value) error.value = resolveApiUserMessage(cause, { fallback: '参考图地址刷新失败，请稍后重试。' })
  } finally { referenceRefreshPending = false }
}

watch(taskId, () => {
  adminReason.value = auditError.value = auditNotice.value = handoverReason.value = ''
  adminTarget.value = handoverUserId.value = null
  handovers.value = []
  restoreDialogOpen.value = false
  restoreStatus.value = ''
  resetTerminateDialog()
})

async function loadCostComparisons(groups: ResourceBundle['groups'], currentRequest: number) {
  const reconciled = await Promise.all(groups.map(async (group) => {
    try {
      return [group.id, await resourceGroupsApi.costReconciliation(group.id)] as const
    } catch {
      return null
    }
  }))
  if (currentRequest !== detailRequest) return
  costReconciliations.value = Object.fromEntries(
    reconciled.filter((item): item is readonly [number, ProductCostReconciliation] => Boolean(item)),
  )
}

let detailRequest = 0
async function load() {
  const currentRequest = ++detailRequest
  if (!Number.isInteger(taskId.value) || taskId.value <= 0) { error.value = '任务 ID 无效。'; return }
  loading.value = true; error.value = ''; bundleError.value = ''; auditNotice.value = ''
  legacyAssets.value = []
  costReconciliations.value = {}
  planningResult.value = null
  try {
    const [detailResponse, taskResponse] = await Promise.all([
      tasksApi.getDetail(String(taskId.value)),
      tasksApi.getById(String(taskId.value)),
    ])
    if (currentRequest !== detailRequest) return
    const envelope = unwrap<Record<string, unknown>>(detailResponse) || {}
    const taskContract = unwrap<Record<string, unknown>>(taskResponse) || {}
    aggregate.value = envelope
    const merged = { ...taskContract, ...mergeDetailEnvelopeIntoTaskRaw(envelope) }
    if (!Array.isArray(merged.allowed_actions) && Array.isArray(taskContract.allowed_actions)) {
      merged.allowed_actions = taskContract.allowed_actions
    }
    if (merged.task_status === 'PendingAudit' && taskContract.task_status === 'PendingAudit' && Array.isArray(taskContract.allowed_actions)) {
      merged.allowed_actions = taskContract.allowed_actions
      merged.workflow_revision = taskContract.workflow_revision
      merged.current_handler_id = taskContract.current_handler_id ?? null
      if (taskContract.current_handler_name) merged.current_handler_name = taskContract.current_handler_name
    }
    task.value = merged as V8Task
    const aggregateEvents = Array.isArray(envelope.events) ? envelope.events as TaskEvent[] : []
    // 资源组接口对历史任务会 fail-closed，单独兜住它，避免连带丢掉事件与协作数据。
    const [nextBundle,eventResponse,handoverResponse,nextPlanningResult] = await Promise.all([
      resourceGroupsApi.taskBundle(taskId.value).catch((cause) => {
          bundleError.value = resolveApiUserMessage(cause, { fallback: '任务资源区暂时打不开，请稍后刷新重试。' })
          if (!isPlanning.value) void loadLegacyAssets()
          return null
        }),
      tasksApi.listTaskEvents(String(taskId.value)).catch(() => null),
      supportsAuditCollaboration.value ? tasksApi.listAuditHandovers(String(taskId.value)).catch(() => null) : Promise.resolve(null),
      task.value.task_type === 'sku_planning' ? planningSkuApi.getTask(taskId.value) : Promise.resolve(null),
    ])
    if (currentRequest !== detailRequest) return
    bundle.value = nextBundle
    // Cost comparisons are independent of reviewer ownership. Large batches
    // must not wait for every SKU comparison before the workspace is usable.
    if (nextBundle) void loadCostComparisons(nextBundle.groups, currentRequest)
    if (nextBundle && !nextBundle.groups.some((group) => group.working_revision || group.finalized_revision)) {
      await loadLegacyAssets()
    }
    if (currentRequest !== detailRequest) return
    planningResult.value = nextPlanningResult
    events.value = unwrapCollection<TaskEvent>(eventResponse, aggregateEvents)
    handoverUnavailable.value = supportsAuditCollaboration.value && handoverResponse == null
    handovers.value = unwrapCollection<AuditHandover>(handoverResponse)
  } catch (cause) {
    if (currentRequest === detailRequest) error.value = cause instanceof Error ? cause.message : '任务加载失败。'
  } finally {
    if (currentRequest === detailRequest) loading.value = false
  }
}
function goBack() { void goBackTo(router, returnTarget.value) }
function openWorkspace(mode: WorkspaceMode) {
  workspaceReturnFocus.value = document.activeElement instanceof HTMLElement ? document.activeElement : null
  workspaceMode.value = mode
  if (mode === 'collaboration') {
    auditError.value = ''
    adminTarget.value = handoverUserId.value = null
    adminReason.value = handoverReason.value = ''
    adminAction.value = 'reassign'
    if ((canHandover.value || canManageAudit.value) && !auditorCandidates.value.length) void loadAuditorCandidates()
  }
  void nextTick(() => focusWorkspaceInitial())
}
function openTaskEditor() {
  openWorkspace('details')
  void nextTick(() => workspaceDialog.value?.querySelector<HTMLElement>('.task-business-editor input, .task-business-editor textarea, .task-business-editor select')?.focus())
}
function focusWorkspaceInitial() {
  const closeButton = workspaceDialog.value?.querySelector<HTMLElement>('.close-button')
  ;(closeButton || workspaceDialog.value)?.focus()
}
function openAssignDialog() {
  assignError.value = ''
  assignDialogOpen.value = true
  if (!assignDesigners.value.length) void loadAssignDesigners()
}
async function uploadReferenceFiles(event: Event) {
  const input = event.target as HTMLInputElement
  const files = Array.from(input.files || [])
  input.value = ''
  if (!task.value || !canManageReferences.value || !files.length || referenceUploading.value) return
  referenceUploading.value = true
  error.value = ''
  referenceStatus.value = ''
  try {
    for (const file of files) {
      await uploadReferenceFileRef(file, {
        taskId: String(task.value.id),
        ownerModuleKey: 'basic_info',
        uploadPolicy: 'append_only',
      })
    }
    await load()
    referenceStatus.value = `已追加 ${files.length} 个参考附件，原附件保持不变。`
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '参考附件上传失败，请稍后重试。'
  } finally {
    referenceUploading.value = false
  }
}
function requestReferenceReplacement(file: ReferenceFile) {
  if (!canManageReferences.value || referenceReplacing.value) return
  const oldRefID = String(file.ref_id || file.asset_id || '').trim()
  if (!oldRefID) {
    error.value = '当前参考附件缺少可替换标识，请刷新页面后重试。'
    return
  }
  referenceReplaceTarget.value = file
  referenceReplaceInput.value?.click()
}
async function replaceReferenceFile(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  const target = referenceReplaceTarget.value
  referenceReplaceTarget.value = null
  if (!task.value || !target || !file || !canManageReferences.value || referenceReplacing.value) return
  const oldRefID = String(target.ref_id || target.asset_id || '').trim()
  if (!oldRefID) return
  referenceReplacing.value = true
  error.value = ''
  referenceStatus.value = ''
  try {
    const uploaded = await uploadReferenceFileRef(file, {
      taskId: String(task.value.id),
      ownerModuleKey: 'basic_info',
      uploadPolicy: 'append_only',
    })
    const newAssetID = Number.parseInt(String(uploaded.asset_id || ''), 10)
    if (!Number.isSafeInteger(newAssetID) || newAssetID <= 0) {
      throw new Error('新参考图上传完成，但缺少可替换的资源编号。')
    }
    await tasksApi.replaceReference(String(task.value.id), { old_ref_id: oldRefID, new_asset_id: newAssetID })
    await load()
    referenceStatus.value = `已将“${String(target.filename || target.file_name || '原参考图')}”替换为“${file.name}”。`
  } catch (cause) {
    const message = cause instanceof Error ? cause.message : '参考图替换失败，请稍后重试。'
    await load()
    error.value = message
  } finally {
    referenceReplacing.value = false
  }
}
async function downloadPlanningResult() {
  if (!task.value || planningExporting.value) return
  planningExporting.value = true
  error.value = ''
  try {
    await planningSkuApi.downloadTask(task.value.id)
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '策划结果导出失败，请稍后重试。'
  } finally {
    planningExporting.value = false
  }
}
async function downloadRetouchMaterial(row: RetouchMaterialRow) {
  if (retouchDownloadingKey.value) return
  retouchDownloadingKey.value = row.key
  error.value = ''
  try {
    const result = await downloadAssetFileWithOriginalFilename({
      assetId: row.file.assetId,
      downloadUrl: row.file.downloadUrl,
      preferredFilename: row.file.fileName,
    })
    if (!result.ok) error.value = result.message || '待修素材下载失败。'
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '待修素材下载失败。'
  } finally {
    retouchDownloadingKey.value = ''
  }
}

async function downloadAllRetouchMaterials() {
  if (!task.value || retouchBatchDownloading.value || !retouchMaterialRows.value.length) return
  retouchBatchDownloading.value = true
  retouchBatchStatus.value = '正在准备待修素材…'
  error.value = ''
  try {
    const plan = buildRetouchBatchDownloadPlan(retouchRequirements.value, 'all_sources')
    const zipPrefix = resolveRetouchBatchZipPrefix(
      retouchRequirements.value,
      'all_sources',
      undefined,
      task.value.product_name_snapshot || task.value.task_no,
    )
    const result = await runRetouchBatchDownload(plan, zipPrefix, (message) => {
      retouchBatchStatus.value = message
    })
    if (!result.ok) {
      error.value = result.message || '待修素材批量下载失败。'
      retouchBatchStatus.value = ''
      return
    }
    retouchBatchStatus.value = result.message || `已打包 ${result.writtenCount || 0} 个待修素材。`
  } catch (cause) {
    error.value = cause instanceof Error ? cause.message : '待修素材批量下载失败。'
    retouchBatchStatus.value = ''
  } finally {
    retouchBatchDownloading.value = false
  }
}
// 资源组读取失败，或迁移前未完成任务只有空壳组时，退回任务资产列表。它直接查
// design_assets，不伪造修订历史，同时确保历史源文件与成品仍可见、可下载。
async function loadLegacyAssets() {
  legacyAssetsLoading.value = true
  try {
    const response = await assetsApi.list(String(taskId.value))
    const payload = unwrap<BackendAsset[]>(response)
    const assets = Array.isArray(payload) ? payload : []
    legacyAssets.value = await Promise.all(assets.map(async (asset) => {
      if (typeof asset.download_url === 'string' && asset.download_url.trim()) return asset
      const assetID = String(asset.id ?? '').trim()
      if (!/^\d+$/.test(assetID) || Number(assetID) <= 0) return asset
      const access = await fetchAssetDownloadMetaResolved(assetID)
      if (access.status !== 'ok') return asset
      return {
        ...asset,
        download_url: access.downloadUrl,
        file_name: asset.file_name || asset.original_filename || access.filename,
      }
    }))
  } catch {
    legacyAssets.value = []
  } finally {
    legacyAssetsLoading.value = false
  }
}
function openRestoreDialog() {
  restoreReason.value = ''
  restoreError.value = ''
  restoreStatus.value = ''
  restoreDialogOpen.value = true
}
function closeRestoreDialog() {
  if (!restoringTask.value) restoreDialogOpen.value = false
}
async function confirmRestore() {
  const current = task.value
  if (!current || !canRestoreTask.value || !restoreReason.value || restoringTask.value) return
  restoringTask.value = true
  restoreError.value = ''
  try {
    const { data: { data: result } } = await tasksApi.restore(String(current.id), {
      reason: restoreReason.value, expected_workflow_revision: current.workflow_revision,
    })
    if (taskId.value !== current.id) return
    restoreDialogOpen.value = false
    restoreStatus.value = result.task_status === 'PendingAssign'
      ? '原任务已恢复，等待指派设计师。'
      : '原任务已恢复，设计师可继续上传并提交。'
    await load()
  } catch (cause) {
    restoreError.value = resolveApiUserMessage(cause, { fallback: '恢复任务失败，请刷新后重试。' })
  } finally {
    restoringTask.value = false
  }
}
const terminationOwner = computed(() => {
  const t = task.value
  if (!t) return ''
  if (t.task_status === 'PendingAudit') {
    return t.current_handler_id ? '审核：' + (t.current_handler_name || '#' + t.current_handler_id)
      : t.designer_name ? '设计：' + t.designer_name : ''
  }
  const owner = t.current_handler_name || t.designer_name || (t.current_handler_id || t.designer_id ? '#' + (t.current_handler_id || t.designer_id) : '')
  return owner ? '负责人：' + owner : ''
})
function resetTerminateDialog() {
  terminateDialogOpen.value = false
  terminateStep.value = null
  terminationSnapshot.value = null
  terminateReason.value = ''
  terminateError.value = ''
}
function openTerminateDialog() {
  const t = task.value
  if (!t || !canTerminateTask.value || cancelLoading.value || t.id !== taskId.value) return
  resetTerminateDialog()
  terminationSnapshot.value = {
    id: t.id, status: t.task_status, handler: Number(t.current_handler_id || 0), revision: t.workflow_revision,
  }
  terminateDialogOpen.value = true
  void nextTick(() => { (terminateReasonInput.value || terminateDialog.value)?.focus() })
}
function closeTerminateDialog() {
  if (!cancelLoading.value) resetTerminateDialog()
}
async function confirmTerminate(event: MouseEvent) {
  const t = task.value
  const snapshot = terminationSnapshot.value
  const reason = terminateReason.value.trim()
  if (!snapshot || !t || !reason || cancelLoading.value || event.detail > 1) return
  if (!canTerminateTask.value || taskId.value !== snapshot.id || t.id !== snapshot.id ||
    t.task_status !== snapshot.status || t.workflow_revision !== snapshot.revision ||
    Number(t.current_handler_id || 0) !== snapshot.handler) {
    terminateStep.value = null
    terminateError.value = '任务状态已变化，请刷新后再试。'
    return
  }
  terminateError.value = ''
  try {
    const result = await cancel(String(snapshot.id), {
      reason, force: terminateStep.value === 'admin',
      ...(terminateStep.value === 'creator' ? { confirm_started: true } : {}),
      expected_status: snapshot.status, expected_workflow_revision: snapshot.revision,
      expected_handler_id: snapshot.handler,
    })
    if (terminationSnapshot.value !== snapshot || taskId.value !== snapshot.id) return
    if (result !== 'done') {
      terminateStep.value = result
      await nextTick()
      terminateDialog.value?.focus()
      return
    }
    resetTerminateDialog()
    restoreStatus.value = '任务已终止，已有文件、SKU 和操作记录均已保留。'
    await load()
  } catch (cause) {
    if (terminationSnapshot.value !== snapshot) return
    terminateStep.value = null
    terminateError.value = cause instanceof Error ? cause.message : '任务终止失败，请稍后重试。'
  }
}
async function submitAssign(payload: { mode: 'reassign' | 'clear'; assigneeId: string | null; assigneeName: string | null; reasonLabel: string; reasonNote: string }) {
  if (assignSubmitting.value || !task.value) return
  assignSubmitting.value = true
  assignError.value = ''
  try {
    await tasksApi.assign(String(taskId.value), {
      designer_id: payload.mode === 'clear' ? null : Number(payload.assigneeId),
      designer_name: payload.mode === 'clear' ? undefined : payload.assigneeName || undefined,
      remark: [payload.reasonLabel, payload.reasonNote].filter(Boolean).join('：'),
    })
    assignDialogOpen.value = false
    await load()
  } catch (cause) {
    assignError.value = cause instanceof Error ? cause.message : '指派失败，请稍后重试。'
  } finally {
    assignSubmitting.value = false
  }
}
function closeWorkspace() {
  if (defaultStyleBusy.value) return
  if ((workflowDirty.value || defaultStyleDirty.value) && !window.confirm('当前上传区还有未提交修改，确定关闭吗？')) return
  defaultStyleDirty.value = false
  workspaceMode.value = null
  void nextTick(() => workspaceReturnFocus.value?.focus())
}
function handleWorkspaceKeydown(event: KeyboardEvent) {
  if (event.key === 'Escape') {
    event.preventDefault()
    closeWorkspace()
    return
  }
  if (event.key !== 'Tab' || !workspaceDialog.value) return
  const focusable = Array.from(workspaceDialog.value.querySelectorAll<HTMLElement>('a[href],button:not([disabled]),input:not([disabled]),textarea:not([disabled]),select:not([disabled]),[tabindex]:not([tabindex="-1"])'))
    .filter((element) => element.getClientRects().length > 0)
  if (!focusable.length) {
    event.preventDefault()
    workspaceDialog.value.focus()
    return
  }
  const first = focusable[0]
  const last = focusable[focusable.length - 1]
  if (!focusable.includes(document.activeElement as HTMLElement)) {
    event.preventDefault()
    ;(event.shiftKey ? last : first).focus()
    return
  }
  if (event.shiftKey && document.activeElement === first) { event.preventDefault(); last.focus() }
  else if (!event.shiftKey && document.activeElement === last) { event.preventDefault(); first.focus() }
}
async function onWorkflowUpdated(next: ResourceBundle) { workflowDirty.value = false; bundle.value = next; closeWorkspace(); await load() }
async function runAuditAction(request: (id: string) => Promise<unknown>, success: string, enter = false) {
  if (handoverBusy.value || loading.value || !supportsAuditCollaboration.value) return
  const id = taskId.value
  handoverBusy.value = true
  auditError.value = auditNotice.value = error.value = ''
  try {
    await request(String(id))
    if (taskId.value !== id) return
    if (workspaceMode.value === 'collaboration') closeWorkspace()
    adminReason.value = handoverReason.value = ''
    adminTarget.value = handoverUserId.value = null
    await load()
    if (taskId.value !== id) return
    auditNotice.value = success
    if (enter && !error.value && ownsAudit.value && bundle.value && bundle.value.workflow_revision === task.value?.workflow_revision) {
      await nextTick()
      openWorkspace('workflow')
    }
  } catch (cause) {
    if (taskId.value !== id) return
    await load()
    if (taskId.value !== id) return
    const message = workspaceMode.value !== 'collaboration' && !ownsAudit.value && hasReviewer.value
      ? auditLabel.value + '，请查看最新状态。'
      : resolveApiUserMessage(cause, { fallback: '审核操作未完成，请确认最新状态后重试。' })
    if (workspaceMode.value === 'collaboration') auditError.value = message
    else error.value = message
  } finally {
    handoverBusy.value = false
  }
}
function enterWorkflow() {
  if (loading.value || handoverBusy.value) return
  if (!supportsAuditCollaboration.value || ownsAudit.value) return openWorkspace('workflow')
  if (canTakeOver.value) return openWorkspace('collaboration')
  if (canClaimAudit.value) void runAuditAction(id => tasksApi.claimModule(id, 'audit'), '已领取审核。关闭工作台后仍由你处理。', true)
}
function releaseOwnAudit() {
  const revision = task.value?.workflow_revision
  if (!canReleaseAudit.value || revision == null || !window.confirm('释放后，其他审核人员可以领取这条任务。已上传的文件不会被删除。确认释放？')) return
  void runAuditAction(id => tasksApi.changeAuditOwner(id, { action: 'release', expected_workflow_revision: revision }), '已释放领取，任务回到待领取列表。')
}
function manageAudit() {
  const revision = task.value?.workflow_revision
  if (!canManageAudit.value || revision == null || !adminReason.value || (adminAction.value === 'reassign' && !adminTarget.value)) return
  void runAuditAction(id => tasksApi.changeAuditOwner(id, {
    action: adminAction.value,
    expected_workflow_revision: revision,
    ...(adminAction.value === 'reassign' && adminTarget.value ? { to_auditor_id: adminTarget.value } : {}),
    reason: adminReason.value,
  }), adminAction.value === 'release' ? '已退回待领取列表。' : '已更新审核人。')
}
function submitHandover() {
  const target = handoverUserId.value
  if (!target || !handoverReason.value || !canHandover.value) return
  void runAuditAction(id => tasksApi.auditHandover(id, { to_auditor_id: target, reason: handoverReason.value }), '已交班，等待指定审核人接手。')
}
function takeover(handoverId: number) {
  void runAuditAction(id => tasksApi.auditTakeover(id, { handover_id: handoverId }), '已接手审核。', true)
}
function confirmWorkflowLeave() {
  if (defaultStyleBusy.value) return false
  return (!workflowDirty.value && !defaultStyleDirty.value) || window.confirm('当前资源区还有未提交修改，确定离开吗？')
}
function warnBeforeUnload(event: BeforeUnloadEvent) {
  if (!workflowDirty.value && !defaultStyleDirty.value && !defaultStyleBusy.value) return
  event.preventDefault()
  event.returnValue = ''
}
watch(workspaceMode, (mode) => {
  if (mode) {
    previousBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
  } else {
    document.body.style.overflow = previousBodyOverflow
  }
})
onBeforeRouteLeave(()=>confirmWorkflowLeave())
onBeforeRouteUpdate(() => {
  if (!confirmWorkflowLeave()) return false
  workspaceMode.value = null
  return true
})
watch(() => route.params.id, () => { void load() })
onMounted(()=>{window.addEventListener('beforeunload',warnBeforeUnload);void load()})
onBeforeUnmount(()=>{window.removeEventListener('beforeunload',warnBeforeUnload);document.body.style.overflow=previousBodyOverflow})
</script>

<style scoped>
.task-page{max-width:1500px;margin:0 auto;padding:18px;display:grid;gap:12px;color:rgb(var(--yb-text))}
.task-hero{position:relative;min-height:210px;overflow:hidden;border-radius:24px;background:rgb(var(--yb-text-navy));box-shadow:0 22px 54px rgb(var(--yb-shadow)/.17)}
.hero-content{position:relative;z-index:1;min-height:210px;display:grid;grid-template-rows:auto 1fr auto;row-gap:16px;padding:22px 26px;color:rgb(var(--yb-text-inverse))}
.hero-nav,.hero-main,.hero-actions,.command-strip,.command-actions,.brief-card header,.resource-story header,.workspace-head{display:flex;align-items:center;justify-content:space-between;gap:14px}
.back-button,.hero-actions button{min-height:34px;padding:0 11px;border:1px solid rgb(var(--yb-text-inverse)/.18);border-radius:10px;background:rgb(var(--yb-text-night)/.16);color:rgb(var(--yb-text-inverse));cursor:pointer}
.hero-main{align-items:end}.hero-main h1{max-width:820px;margin:10px 0 8px;font-size:clamp(28px,3.2vw,42px);line-height:1.12;letter-spacing:-.03em}
.task-number{margin:0;color:rgb(var(--yb-text-inverse)/.78);font-family:var(--yb-font-data)}
.eyebrow{margin:0;color:rgb(var(--yb-brand));font-size:11px;letter-spacing:.14em;font-weight:900;text-transform:uppercase}.eyebrow.light{color:rgb(var(--yb-text-inverse)/.8)}
.hero-facts{display:grid;grid-template-columns:repeat(4,minmax(112px,1fr));gap:1px;margin:0;overflow:hidden;border:1px solid rgb(var(--yb-text-inverse)/.2);border-radius:13px;background:rgb(var(--yb-text-inverse)/.14)}
.hero-facts div{padding:10px 12px;background:rgb(var(--yb-text-night)/.32)}.hero-facts dt{font-size:11px;font-weight:700;color:rgb(var(--yb-text-inverse)/.82)}.hero-facts dd{margin:3px 0 0;font-weight:800;font-size:14px;color:rgb(var(--yb-text-inverse))}
.hero-facts dd.is-empty{color:rgb(var(--yb-warning-bright,255 196 87))}.hero-facts dd.is-danger{color:rgb(var(--yb-danger-bright,255 138 128))}
.hero-progress{padding-top:14px;border-top:1px solid rgb(var(--yb-text-inverse)/.16)}
.hero-progress :deep(.n-step-content-header__title){color:rgb(var(--yb-text-inverse));font-weight:700}
.hero-progress :deep(.n-step-content__description){color:rgb(var(--yb-text-inverse)/.66)}
.hero-progress :deep(.n-step-splitor){background-color:rgb(var(--yb-text-inverse)/.28)}
.hero-progress :deep(.n-step--wait-status .n-step-content-header__title){color:rgb(var(--yb-text-inverse)/.72)}
.hero-progress :deep(.n-step--wait-status .n-step-indicator){background-color:rgb(var(--yb-text-inverse)/.12);border-color:rgb(var(--yb-text-inverse)/.4)}
.hero-progress :deep(.n-step--wait-status .n-step-indicator .n-step-indicator-slot__index){color:rgb(var(--yb-text-inverse)/.88)}
.command-strip,.brief-card,.resource-story{border:1px solid rgb(var(--yb-border));border-radius:18px;background:rgb(var(--yb-surface));box-shadow:0 12px 30px rgb(var(--yb-shadow)/.05)}
.card-actions{display:flex;align-items:center;gap:8px}.card-actions .upload-button{border-color:rgb(var(--yb-brand)/.55);color:rgb(var(--yb-brand-deep));background:rgb(var(--yb-brand-soft));font-weight:800}.card-actions .upload-button:disabled{opacity:.6;cursor:progress}
.command-strip{padding:13px 16px}.stage-summary{min-width:0;display:flex;align-items:center;gap:12px}.stage-copy{min-width:250px}.stage-summary h2,.brief-card h2,.resource-story h2,.workspace-head h2{margin:3px 0}.stage-summary p:last-child,.workspace-head p:last-child{margin:0;color:rgb(var(--yb-text-muted))}
.stage-orb{flex:0 0 auto;display:grid;place-items:center;width:38px;height:38px;border-radius:13px;background:radial-gradient(circle at 35% 30%,rgb(var(--yb-text-inverse)),rgb(var(--yb-brand-bright)) 22%,rgb(var(--yb-brand-deep)) 70%);box-shadow:0 8px 20px rgb(var(--yb-brand)/.24);color:rgb(var(--yb-text-inverse));font-weight:900}.stage-orb.is-terminated{background:rgb(var(--yb-danger-soft));color:rgb(var(--yb-danger-text));box-shadow:none}
.stage-orb.is-complete{background:rgb(var(--yb-success-strong));box-shadow:none}.command-strip.is-complete{border-color:rgb(var(--yb-success-strong)/.4);background:linear-gradient(180deg,rgb(var(--yb-success-soft)/.5),rgb(var(--yb-surface)) 60%)}
.stage-context{display:grid;grid-template-columns:repeat(2,minmax(120px,1fr));gap:1px;margin:0;overflow:hidden;border:1px solid rgb(var(--yb-border));border-radius:11px;background:rgb(var(--yb-border))}.stage-context div{padding:8px 10px;background:rgb(var(--yb-surface-soft))}.stage-context dt{font-size:10px;color:rgb(var(--yb-text-muted))}.stage-context dd{max-width:180px;margin:2px 0 0;overflow:hidden;font-size:12px;font-weight:750;text-overflow:ellipsis;white-space:nowrap}
.primary-button,.secondary-button,.brief-card header button,.resource-story header button,.collaboration-actions button{min-height:38px;padding:0 14px;border-radius:10px;font-weight:750;text-decoration:none;cursor:pointer}
.primary-button{border:0;background:rgb(var(--yb-brand));color:rgb(var(--yb-text-inverse));box-shadow:0 8px 18px rgb(var(--yb-brand)/.16)}
.planning-results{display:grid;gap:14px;padding:16px;border:1px solid rgb(var(--yb-border));border-radius:18px;background:rgb(var(--yb-surface));box-shadow:0 12px 30px rgb(var(--yb-shadow)/.05)}.planning-results>header{display:flex;align-items:flex-start;justify-content:space-between;gap:16px}.planning-results>header h2{margin:3px 0}.planning-results>header p:last-child{margin:4px 0 0;color:rgb(var(--yb-text-muted))}.planning-results>header>strong{padding:6px 10px;border-radius:999px;background:rgb(var(--yb-brand-soft));color:rgb(var(--yb-brand-deep));white-space:nowrap}.planning-result-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:10px}.planning-result-grid>article{display:grid;grid-template-columns:112px minmax(0,1fr);gap:12px;padding:10px;border:1px solid rgb(var(--yb-border));border-radius:14px;background:rgb(var(--yb-surface-soft))}.planning-image{width:112px;height:112px;display:grid;place-items:center;overflow:hidden;border-radius:11px;background:rgb(var(--yb-surface-muted));color:rgb(var(--yb-text-muted));font-size:11px;text-align:center}.planning-image img{width:100%;height:100%;object-fit:cover}.planning-result-copy{min-width:0}.planning-result-copy>p{margin:2px 0;color:rgb(var(--yb-text-muted));font-size:10px}.planning-result-copy h3{margin:2px 0 7px}.planning-result-copy>strong{display:-webkit-box;overflow:hidden;font-size:12px;line-height:1.5;-webkit-box-orient:vertical;-webkit-line-clamp:2}.planning-result-copy dl{display:grid;gap:3px;margin:9px 0 0}.planning-result-copy dl div{display:grid;grid-template-columns:45px minmax(0,1fr);gap:4px}.planning-result-copy dt{color:rgb(var(--yb-text-muted));font-size:10px}.planning-result-copy dd{margin:0;overflow:hidden;font-size:10px;text-overflow:ellipsis;white-space:nowrap}
.retouch-materials{display:grid;gap:14px;padding:18px 20px;border:1px solid rgb(var(--yb-border));border-radius:16px;background:rgb(var(--yb-surface));box-shadow:0 12px 28px rgb(var(--yb-shadow)/.04)}.retouch-materials>header{display:flex;align-items:end;justify-content:space-between;gap:16px}.retouch-materials h2{margin:3px 0 0;font-size:18px}.retouch-material-actions{display:flex;align-items:center;gap:10px}.retouch-material-actions>strong{color:rgb(var(--yb-brand-strong))}.retouch-material-actions>button{display:inline-flex;align-items:center;gap:6px;padding:9px 12px;border:0;border-radius:9px;background:rgb(var(--yb-brand));color:rgb(var(--yb-text-inverse));font-weight:750;cursor:pointer}.retouch-material-actions>button:disabled{opacity:.55;cursor:wait}.retouch-batch-status{margin:0;color:rgb(var(--yb-text-muted));font-size:12px}.retouch-material-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:10px}.retouch-material-grid article{display:grid;grid-template-columns:54px minmax(0,1fr) auto;align-items:center;gap:11px;padding:11px;border:1px solid rgb(var(--yb-border));border-radius:12px;background:rgb(var(--yb-surface-soft))}.retouch-material-grid img,.retouch-file-mark{width:54px;height:54px;border-radius:10px;object-fit:cover}.retouch-file-mark{display:grid;place-items:center;background:rgb(var(--yb-surface-neutral-inverse-deep));color:rgb(var(--yb-text-inverse));font-size:11px;font-weight:850}.retouch-material-grid article>div{display:grid;gap:3px;min-width:0}.retouch-material-grid small,.retouch-material-grid p{margin:0;color:rgb(var(--yb-text-muted));font-size:11px}.retouch-material-grid strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}.retouch-material-grid button{display:inline-flex;align-items:center;gap:5px;padding:8px 10px;border:1px solid rgb(var(--yb-border));border-radius:9px;background:rgb(var(--yb-surface));color:rgb(var(--yb-brand-strong));font-weight:750;cursor:pointer}.retouch-material-grid button:disabled{opacity:.55;cursor:wait}.retouch-requirement-list{display:grid;gap:10px;margin:12px 0 0;padding:0;list-style:none}.retouch-requirement-list li{display:grid;grid-template-columns:30px 1fr;gap:10px;padding:12px;border:1px solid rgb(var(--yb-border));border-radius:12px;background:rgb(var(--yb-surface-soft))}.retouch-requirement-list li>span{display:grid;width:26px;height:26px;place-items:center;border-radius:9px;background:rgb(var(--yb-brand-soft));color:rgb(var(--yb-brand));font-weight:800}.retouch-requirement-list strong{display:block}.retouch-requirement-list p{margin:4px 0 0;color:rgb(var(--yb-text-muted))}
.secondary-button,.brief-card header button,.resource-story header button,.collaboration-actions button{border:1px solid rgb(var(--yb-border));background:rgb(var(--yb-surface));color:rgb(var(--yb-text))}
.overview-grid{display:grid;grid-template-columns:minmax(0,1.55fr) minmax(250px,.8fr) minmax(285px,1fr);align-items:start;gap:12px}.brief-card{min-width:0;padding:16px;display:grid;align-content:start;gap:12px}.brief-card header{align-items:start}.brief-card header button{min-height:30px;padding:0 9px}
.mission-copy{display:grid;grid-template-columns:1.15fr .85fr;gap:10px}.mission-copy>section,.mission-copy>aside{min-width:0;padding:12px;border-radius:12px;background:rgb(var(--yb-surface-soft))}.mission-copy>aside{border-left:3px solid rgb(var(--yb-brand));background:rgb(var(--yb-brand-soft))}.section-label{display:block;margin-bottom:5px;color:rgb(var(--yb-text-muted));font-size:10px;font-weight:800;letter-spacing:.08em}
.clamped-copy{display:-webkit-box;margin:0;overflow:hidden;color:rgb(var(--yb-text-body));line-height:1.65;-webkit-box-orient:vertical;-webkit-line-clamp:3}.detail-chips,.sku-list{display:flex;gap:6px;flex-wrap:wrap}.detail-chips span,.sku-list span{display:inline-flex;align-items:center;gap:6px;padding:5px 8px;border-radius:999px;background:rgb(var(--yb-surface-muted));font-size:11px}.sku-list em{padding:2px 6px;border-radius:999px;background:rgb(var(--yb-warning-soft));color:rgb(var(--yb-warning-strong));font-size:10px;font-style:normal;font-weight:750}
.assignment-snapshot{display:grid;grid-template-columns:42px 1fr;align-items:center;gap:10px;padding:10px;border-radius:12px;background:rgb(var(--yb-surface-soft))}.person-avatar{width:42px;height:42px;display:grid;place-items:center;border-radius:13px;background:rgb(var(--yb-text-night));color:rgb(var(--yb-text-inverse));font-weight:850}.assignment-snapshot small,.current-event small{color:rgb(var(--yb-text-muted));font-size:10px}.assignment-snapshot strong,.current-event strong{display:block;margin-top:2px}.assignment-snapshot p,.current-event p{margin:2px 0 0;color:rgb(var(--yb-text-muted));font-size:11px}
.current-event{display:grid;grid-template-columns:13px 1fr;gap:8px;padding-top:10px;border-top:1px solid rgb(var(--yb-border))}.collaboration-actions{display:flex;gap:7px;margin-top:auto}.collaboration-actions button{min-height:32px;flex:1;padding:0 8px;font-size:12px}
.event-dot{width:9px;height:9px;margin-top:5px;border:2px solid rgb(var(--yb-surface));border-radius:50%;background:rgb(var(--yb-brand));box-shadow:0 0 0 2px rgb(var(--yb-brand-soft))}.activity-list,.full-timeline{display:grid;gap:12px;margin:0;padding:0;list-style:none}.full-timeline li{display:grid;grid-template-columns:14px 1fr;gap:9px}.full-timeline p,.full-timeline small{margin:2px 0 0;color:rgb(var(--yb-text-muted));font-size:12px}.muted-copy{margin:0;color:rgb(var(--yb-text-muted))}
.resource-story{display:grid;grid-template-columns:minmax(260px,.7fr) 1.3fr;align-items:center;gap:16px;padding:13px 16px}.resource-story header{align-items:start}.resource-steps{display:grid;grid-template-columns:1fr auto 1fr auto 1fr;align-items:center;gap:9px}.resource-steps>div{display:grid;grid-template-columns:auto 1fr;gap:1px 8px;padding:10px;border-radius:11px;background:rgb(var(--yb-surface-soft))}.resource-steps span{grid-row:1/3;font:800 17px var(--yb-font-data);color:rgb(var(--yb-brand))}.resource-steps small{color:rgb(var(--yb-text-muted));font-size:11px}.resource-steps i{color:rgb(var(--yb-text-faint));font-style:normal}
.workspace-backdrop{position:fixed;inset:0;z-index:7400;padding:20px;background:rgb(var(--yb-overlay-night)/.56);backdrop-filter:blur(8px)}.workspace-dialog{width:min(1420px,100%);height:calc(100dvh - 40px);margin:0 auto;display:grid;grid-template-rows:auto minmax(0,1fr);overflow:hidden;border:1px solid rgb(var(--yb-border));border-radius:22px;background:rgb(var(--yb-surface));box-shadow:0 32px 90px rgb(var(--yb-shadow)/.3)}.workspace-dialog:focus{outline:none}.workspace-head{padding:16px 20px;border-bottom:1px solid rgb(var(--yb-border));background:rgb(var(--yb-surface-soft))}.close-button{width:40px;height:40px;border:1px solid rgb(var(--yb-border));border-radius:11px;background:rgb(var(--yb-surface));font-size:24px;cursor:pointer}.workspace-body{min-height:0;overflow:auto;padding:18px}.workflow-body{padding:12px}
.detail-sections{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));grid-auto-rows:max-content;align-content:start;gap:13px}.detail-sections>section{padding:16px;border:1px solid rgb(var(--yb-border));border-radius:15px}.detail-summary-strip,.detail-requirement,.sku-item-section,.planning-detail-section,.edit-attachment-hint{grid-column:1/-1}.edit-attachment-hint{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:13px;background:rgb(var(--yb-surface-soft))}.edit-attachment-hint>div:first-child{min-width:min(100%,26ch);flex:1 1 26ch;display:grid;gap:4px}.edit-attachment-hint strong{font-size:14px}.edit-attachment-hint p{margin:0;color:rgb(var(--yb-text-secondary));font-size:12px;line-height:1.6}.edit-attachment-actions{display:flex;flex-wrap:wrap;gap:8px}.planning-detail-list{display:grid;grid-template-columns:repeat(auto-fit,minmax(260px,1fr));gap:9px;margin-top:10px}.planning-detail-list article{display:grid;grid-template-columns:64px minmax(0,1fr);gap:10px;padding:9px;border:1px solid rgb(var(--yb-border));border-radius:11px;background:rgb(var(--yb-surface-soft))}.planning-detail-list img,.planning-image-empty{width:64px;height:64px;border-radius:9px;object-fit:cover}.planning-image-empty{display:grid;place-items:center;background:rgb(var(--yb-surface-muted));color:rgb(var(--yb-text-muted));font-size:10px}.planning-detail-list p{margin:4px 0;color:rgb(var(--yb-text-body))}.planning-detail-list small{color:rgb(var(--yb-text-muted))}.detail-sections>.detail-summary-strip{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));gap:1px;padding:0;overflow:hidden;background:rgb(var(--yb-border))}.detail-summary-strip div{padding:13px;background:rgb(var(--yb-surface-soft))}.detail-summary-strip span{display:block;color:rgb(var(--yb-text-muted));font-size:10px}.detail-summary-strip strong{display:block;margin-top:3px}.detail-copy-grid{display:grid;grid-template-columns:1.15fr .85fr;gap:13px}.detail-copy-grid>aside{padding:13px;border-radius:12px;background:rgb(var(--yb-brand-soft))}.detail-sections h3{margin:9px 0 5px}.sku-item-heading{display:flex;align-items:flex-end;justify-content:space-between;gap:12px}.sku-item-heading h3{margin:3px 0 0}.sku-item-heading>span{color:rgb(var(--yb-text-muted));font-size:11px}.long-copy{margin:0;white-space:pre-wrap;color:rgb(var(--yb-text-body));line-height:1.75}.detail-list{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:1px;margin:10px 0 0;overflow:hidden;border:1px solid rgb(var(--yb-border));border-radius:11px;background:rgb(var(--yb-border))}.detail-list div{padding:10px;background:rgb(var(--yb-surface))}.detail-list dt{font-size:10px;color:rgb(var(--yb-text-muted))}.detail-list dd{margin:3px 0 0}
.reference-detail-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px;margin-top:10px}.reference-detail-grid a{min-width:0;display:grid;grid-template-columns:48px 1fr;align-items:center;gap:8px;padding:8px;border:1px solid rgb(var(--yb-border));border-radius:11px;color:rgb(var(--yb-text));text-decoration:none}.reference-detail-grid img{width:48px;height:48px;border-radius:8px;object-fit:cover}.reference-detail-grid strong{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.history-body{max-width:880px;width:100%;margin:0 auto}.history-now{display:grid;grid-template-columns:18px 1fr;gap:12px;padding:16px;border-radius:15px;background:rgb(var(--yb-brand-soft))}.history-now h3,.history-now p{margin:3px 0}.history-heading{display:flex;align-items:end;justify-content:space-between;margin:22px 0 16px}.history-heading h3{margin:3px 0 0}.history-heading span{color:rgb(var(--yb-text-muted));font-size:12px}.full-timeline{gap:0}.full-timeline li{position:relative;padding:0 0 22px}.full-timeline li:not(:last-child)::before{content:"";position:absolute;left:5px;top:14px;bottom:0;width:1px;background:rgb(var(--yb-border))}
.collaboration-body{display:grid;grid-template-columns:minmax(280px,.75fr) 1.25fr;gap:16px}.handover-form,.handover-list,.handover-side{display:grid;align-content:start;gap:12px}.handover-form{padding:18px;border:1px solid rgb(var(--yb-border));border-radius:16px}.handover-form label{display:grid;gap:6px;font-weight:700;font-size:13px}.handover-form input,.handover-form textarea,.handover-form select{min-height:40px;padding:9px 11px;border:1px solid rgb(var(--yb-border));border-radius:10px;background:rgb(var(--yb-surface));color:rgb(var(--yb-text));font-weight:500}
.event-count{margin-left:6px;padding:1px 7px;border-radius:999px;background:rgb(var(--yb-surface-muted));color:rgb(var(--yb-text-muted));font-size:11px;font-style:normal;font-weight:750}.handover-list article{display:flex;align-items:center;justify-content:space-between;gap:12px;padding:13px;border-radius:12px;background:rgb(var(--yb-surface-soft))}.handover-list p{margin:3px 0 0;color:rgb(var(--yb-text-muted))}.message,.state{padding:18px;border-radius:14px;background:rgb(var(--yb-surface-muted))}.error{background:rgb(var(--yb-danger-soft));color:rgb(var(--yb-danger-text))}.success{background:rgb(var(--yb-success-soft));color:rgb(var(--yb-success-strong))}
@media(max-width:1160px){.hero-main{align-items:start;flex-direction:column}.hero-facts{width:100%}.command-strip{align-items:flex-start;flex-direction:column}.stage-summary{width:100%;flex-wrap:wrap}.stage-context{width:100%;grid-template-columns:repeat(2,minmax(0,1fr))}.command-actions{width:100%;justify-content:flex-start;flex-wrap:wrap}.overview-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.mission-card{grid-column:1/-1}.resource-story{grid-template-columns:1fr}}
@media(max-width:760px){.task-page{padding:10px}.task-hero{min-height:248px;border-radius:19px}.hero-content{min-height:248px;padding:12px}.hero-nav,.command-strip,.workspace-head{align-items:flex-start}.hero-actions{flex-wrap:wrap}.hero-main{gap:8px}.hero-main h1{font-size:27px;line-height:1.02}.hero-facts{grid-template-columns:repeat(2,minmax(0,1fr))}.hero-facts div{min-width:0;padding:7px}.hero-facts dd{overflow:hidden;font-size:11px;line-height:1.35;text-overflow:ellipsis}.overview-grid{grid-template-columns:1fr}.mission-card{grid-column:auto}.mission-copy,.detail-copy-grid{grid-template-columns:1fr}.command-strip{align-items:flex-start;flex-direction:column}.stage-summary{width:100%;display:grid;grid-template-columns:34px 1fr;align-items:start}.stage-orb{width:34px;height:34px}.stage-copy{min-width:0}.stage-context{grid-column:1/-1;width:100%;display:grid;grid-template-columns:repeat(2,minmax(0,1fr))}.stage-context dd{max-width:none}.command-actions{width:100%;display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:8px}.command-actions>*{min-width:0}.command-actions>.primary-button{grid-column:1/-1}.resource-story{display:block}.resource-steps{grid-template-columns:1fr;margin-top:12px}.resource-steps i{transform:rotate(90deg);justify-self:center}.workspace-backdrop{padding:0}.workspace-dialog{height:100dvh;border:0;border-radius:0}.workspace-head{padding:13px}.workspace-body{padding:12px}.detail-sections,.collaboration-body{grid-template-columns:1fr}.detail-summary-strip,.detail-requirement{grid-column:auto}.detail-summary-strip{grid-template-columns:repeat(2,minmax(0,1fr))}.detail-list,.reference-detail-grid{grid-template-columns:1fr}.hero-progress{overflow:auto}}
@media(max-width:420px){.command-actions>*{flex-basis:100%}}
@media(prefers-reduced-motion:reduce){.workspace-backdrop{backdrop-filter:none}}
</style>

<style scoped>
.detail-sku-costs{display:grid;gap:.55rem}.detail-sku-costs article{display:grid;grid-template-columns:minmax(9rem,.85fr) minmax(0,2.2fr);gap:1rem;border:1px solid rgb(var(--yb-border));border-radius:.75rem;padding:.75rem;background:rgb(var(--yb-surface-soft))}.detail-sku-costs article>div{min-width:0;display:grid;align-content:center;gap:.2rem}.detail-sku-costs article>div strong{font:800 .8rem var(--yb-font-data);color:rgb(var(--yb-brand))}.detail-sku-costs article>div span{overflow:hidden;color:rgb(var(--yb-text-muted));font-size:.72rem;text-overflow:ellipsis;white-space:nowrap}.detail-sku-costs dl{display:grid;grid-template-columns:1.2fr .8fr .8fr 1.2fr;margin:0}.detail-sku-costs dl>div{min-width:0;display:grid;gap:.25rem;padding:0 .7rem;border-left:1px solid rgb(var(--yb-border))}.detail-sku-costs dt{color:rgb(var(--yb-text-muted));font-size:.65rem}.detail-sku-costs dd{margin:0;overflow:hidden;font-size:.72rem;text-overflow:ellipsis;white-space:nowrap}@media(max-width:760px){.detail-sku-costs article{grid-template-columns:1fr}.detail-sku-costs dl{grid-template-columns:1fr 1fr}.detail-sku-costs dl>div{padding:.45rem;border-left:0}.detail-sku-costs dl>div:nth-child(n+3){border-top:1px solid rgb(var(--yb-border))}}
</style>

<style scoped>
.detail-placeholder { display: grid; gap: 14px; }
.detail-placeholder .task-hero, .detail-placeholder-body {
  display: grid;
  align-content: center;
  gap: 18px;
  padding: 24px;
}
.detail-placeholder .task-hero :deep(.base-skeleton) {
  background: rgb(var(--yb-text-inverse) / .14);
  opacity: .65;
}
.detail-placeholder-body {
  border-radius: 16px;
  border: 1px solid rgb(var(--yb-border));
  background: rgb(var(--yb-surface));
}

/* Premium task workstation visual system — restrained, legible and state-led. */
.task-page{max-width:none;margin:0;padding:0 0 30px;gap:14px}
.task-hero{min-height:184px;border:1px solid rgb(var(--yb-text-inverse)/.12);border-radius:18px;background:color-mix(in srgb,rgb(var(--yb-text-navy)) 80%,rgb(var(--yb-brand-accent)) 20%);box-shadow:0 12px 30px rgb(var(--yb-shadow)/.14),inset 0 1px rgb(var(--yb-text-inverse)/.045)}
.task-hero::after{position:absolute;inset:0;z-index:0;border-radius:inherit;background:rgb(var(--yb-text-inverse)/.012);content:"";pointer-events:none}
.task-hero.is-terminal::after{background:radial-gradient(circle at 91% 18%,rgb(var(--yb-success-bright)/.06),transparent 48%)}
.hero-content{min-height:184px;row-gap:12px;padding:16px 20px 14px}
.hero-nav{align-items:center}
.back-button,.hero-actions button{display:inline-flex;align-items:center;justify-content:center;gap:7px;min-height:36px;padding:0 12px;border-color:rgb(var(--yb-text-inverse)/.17);border-radius:9px;background:rgb(var(--yb-text-inverse)/.055);box-shadow:inset 0 1px rgb(var(--yb-text-inverse)/.04);font-size:12px;font-weight:750;backdrop-filter:blur(10px)}
.back-button:hover,.hero-actions button:hover{border-color:rgb(var(--yb-text-inverse)/.3);background:rgb(var(--yb-text-inverse)/.09)}
.refresh-button:disabled svg{animation:task-refresh-spin 1s linear infinite}
.hero-main{align-items:center;gap:28px}
.hero-identity{min-width:0;display:grid;align-content:center}
.hero-identity h1{max-width:780px;margin:0;font-size:clamp(29px,2.4vw,36px);font-weight:820;line-height:1.1;letter-spacing:-.025em}
.task-number{display:flex;align-items:center;gap:9px;margin:8px 0 0;color:rgb(var(--yb-text-inverse)/.74);font-size:12px;letter-spacing:.015em}
.task-number i{width:3px;height:3px;border-radius:50%;background:rgb(var(--yb-text-inverse)/.38)}
.identity-badges{display:flex;flex-wrap:wrap;gap:7px;margin-top:12px}
.identity-badge{display:inline-flex;align-items:center;gap:6px;min-height:28px;padding:0 9px;border:1px solid rgb(var(--yb-text-inverse)/.15);border-radius:8px;background:rgb(var(--yb-text-inverse)/.055);color:rgb(var(--yb-text-inverse)/.88);font-size:11px;font-weight:750;backdrop-filter:blur(8px)}
.identity-badge.lane{border-color:rgb(var(--yb-brand-accent)/.3);background:rgb(var(--yb-brand)/.13);color:rgb(var(--yb-text-inverse))}
.identity-badge.lane.customization{border-color:rgb(var(--yb-purple-border-strong)/.44);background:rgb(var(--yb-purple)/.14)}
.hero-facts{flex:0 0 min(460px,42vw);grid-template-columns:repeat(4,minmax(92px,1fr));gap:0;border-color:rgb(var(--yb-text-inverse)/.15);border-radius:11px;background:rgb(var(--yb-text-inverse)/.085);box-shadow:inset 0 1px rgb(var(--yb-text-inverse)/.04);backdrop-filter:blur(14px)}
.hero-facts div{padding:10px;background:transparent}.hero-facts div+div{border-left:1px solid rgb(var(--yb-text-inverse)/.1)}
.hero-facts dt{font-size:10px;font-weight:650;color:rgb(var(--yb-text-inverse)/.62)}
.hero-facts dd{font-size:12px;font-weight:760;color:rgb(var(--yb-text-inverse)/.96)}
.hero-progress{padding-top:12px;border-top-color:rgb(var(--yb-text-inverse)/.11)}
.command-strip,.brief-card,.resource-story{border-radius:15px;box-shadow:0 5px 18px rgb(var(--yb-shadow)/.045)}
.command-strip{min-height:78px;padding:12px 14px}
.stage-summary{gap:11px}
.stage-orb{width:40px;height:40px;border:1px solid rgb(var(--yb-brand-border));border-radius:12px;background:rgb(var(--yb-brand-soft));box-shadow:none;color:rgb(var(--yb-brand))}
.stage-orb.is-terminated{background:rgb(var(--yb-danger-soft));color:rgb(var(--yb-danger-text));box-shadow:none}
.stage-orb.is-complete{border-color:rgb(var(--yb-success-border));background:rgb(var(--yb-success-soft));color:rgb(var(--yb-success-strong))}
.stage-label{margin:0;color:rgb(var(--yb-brand));font-size:10px;font-weight:850;letter-spacing:.08em}
.stage-copy h2{margin:2px 0;font-size:17px;line-height:1.25}
.stage-copy p:last-child{font-size:12px;line-height:1.45}
.stage-context{border-radius:9px}
.stage-context div{padding:7px 9px}
.command-actions{flex-wrap:wrap}
.primary-button,.secondary-button,.brief-card header button,.resource-story header button,.collaboration-actions button{display:inline-flex;align-items:center;justify-content:center;gap:7px;min-height:36px;border-radius:9px;font-size:12px;font-weight:720}
.primary-button{box-shadow:0 4px 12px rgb(var(--yb-brand)/.16)}
.danger-button{border-color:rgb(var(--yb-danger-border));background:rgb(var(--yb-danger-soft));color:rgb(var(--yb-danger-text))}
.bundle-unavailable{display:flex;flex-wrap:wrap;align-items:center;justify-content:space-between;gap:14px;padding:15px 17px;border:1px solid rgb(var(--yb-warning-border,var(--yb-border)));border-radius:15px;background:rgb(var(--yb-warning-soft))}
.legacy-resource-bridge{display:grid;grid-template-columns:minmax(15rem,.8fr) minmax(18rem,1.2fr);gap:14px;padding:15px 17px;border:1px solid rgb(var(--yb-border-context));border-radius:15px;background:rgb(var(--yb-surface-muted))}
.legacy-resource-bridge>div:first-child{display:grid;align-content:start;gap:4px}.legacy-resource-bridge h2,.legacy-resource-bridge p{margin:0}.legacy-resource-bridge h2{font-size:15px}.legacy-resource-bridge>div:first-child>p:last-child{color:rgb(var(--yb-text-secondary));font-size:12px;line-height:1.6}
.bundle-unavailable>div:first-child{display:grid;gap:4px;min-width:min(28rem,100%)}
.bundle-unavailable h2{margin:0;font-size:15px;letter-spacing:-.01em}
.bundle-unavailable p{margin:0;color:rgb(var(--yb-text-secondary));font-size:12px;line-height:1.6}
.bundle-unavailable-hint{color:rgb(var(--yb-text-muted))}
.bundle-unavailable-actions{display:flex;flex-wrap:wrap;gap:8px}
.legacy-assets{display:grid;gap:5px;margin-top:6px;padding:9px 11px;border-radius:11px;background:rgb(var(--yb-surface))}
.legacy-assets-title{margin:0;color:rgb(var(--yb-text-muted));font-size:11px;font-weight:700}
.legacy-assets ul{display:grid;gap:4px;margin:0;padding:0;max-height:13rem;overflow:auto;list-style:none}
.legacy-assets li{display:flex;align-items:center;gap:9px;font-size:12px}
.legacy-asset-name{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.legacy-asset-role{flex:0 0 auto;color:rgb(var(--yb-text-muted));font-size:11px}
.legacy-assets a{flex:0 0 auto;color:rgb(var(--yb-brand));font-weight:700;text-decoration:none}
.legacy-asset-missing{flex:0 0 auto;color:rgb(var(--yb-text-muted));font-size:11px}
.terminate-backdrop{position:fixed;inset:0;z-index:8600;display:grid;place-items:center;padding:19px;background:rgb(var(--yb-overlay-night)/.5);backdrop-filter:blur(6px)}
.terminate-dialog .terminate-progress{color:rgb(var(--yb-text));font-weight:600;overflow-wrap:anywhere}
.terminate-dialog{max-height:90dvh;overflow:auto;width:min(27rem,100%);display:grid;gap:9px;padding:22px;border:1px solid rgb(var(--yb-border-context));border-radius:17px;background:rgb(var(--yb-surface));box-shadow:0 26px 64px rgb(var(--yb-shadow)/.28)}
.terminate-dialog h2{margin:0;font-size:17px;letter-spacing:-.02em}
.terminate-dialog>p{margin:0;color:rgb(var(--yb-text-secondary));font-size:12px;line-height:1.6}
.terminate-icon{display:grid;place-items:center;width:41px;height:41px;border-radius:13px;background:rgb(var(--yb-danger-soft));color:rgb(var(--yb-danger-text))}
.terminate-field{display:grid;gap:5px;margin-top:3px}
.terminate-field span{color:rgb(var(--yb-text-muted));font-size:11px;font-weight:700}
.terminate-field textarea{width:100%;padding:9px 11px;border:1px solid rgb(var(--yb-border));border-radius:9px;background:rgb(var(--yb-surface-muted));color:inherit;font:inherit;font-size:12px;line-height:1.6;resize:vertical}
.terminate-field textarea:focus-visible{outline:2px solid rgb(var(--yb-brand));outline-offset:1px}
.terminate-warning{margin:0;padding:9px 11px;border-radius:9px;background:rgb(var(--yb-warning-soft));color:rgb(var(--yb-warning-strong));font-size:11px;line-height:1.55}
.terminate-error{margin:0;color:rgb(var(--yb-danger-text));font-size:11px}
.terminate-actions{display:flex;justify-content:flex-end;gap:8px;margin-top:3px}
.terminate-actions button{min-height:36px;padding:0 13px}
.restore-dialog .terminate-actions{margin-top:12px}
.sku-visibility-strip{display:grid;grid-template-columns:auto minmax(0,1fr);align-items:center;gap:14px;padding:11px 14px;border:1px solid rgb(var(--yb-border));border-radius:13px;background:rgb(var(--yb-surface))}
.sku-visibility-strip>div{display:grid;gap:2px;white-space:nowrap}.sku-visibility-strip>div span{color:rgb(var(--yb-text-muted));font-size:10px}.sku-visibility-strip>div strong{font-size:13px}
.sku-visibility-strip ol{display:flex;gap:6px;margin:0;padding:0;overflow:auto;list-style:none}.sku-visibility-strip li{flex:0 0 auto;padding:5px 8px;border-radius:7px;background:rgb(var(--yb-brand-soft));color:rgb(var(--yb-brand));font:750 11px var(--yb-font-data)}
.overview-grid{grid-template-columns:minmax(0,1.2fr) minmax(300px,.95fr) minmax(285px,.82fr);gap:14px}
.brief-card{gap:13px;padding:15px}
.brief-card header{align-items:center}
.brief-card header button{min-height:32px;padding:0 9px}
.card-heading{display:flex;align-items:center;gap:9px;min-width:0}
.heading-icon{display:grid;flex:0 0 auto;width:32px;height:32px;place-items:center;border:1px solid rgb(var(--yb-border));border-radius:9px;background:rgb(var(--yb-surface-soft));color:rgb(var(--yb-brand))}
.card-heading h2{margin:0;font-size:15px;line-height:1.25}
.card-heading p{margin:3px 0 0;color:rgb(var(--yb-text-muted));font-size:10px}
.mission-copy{gap:9px}
.mission-copy>section,.mission-copy>aside{padding:11px;border-radius:10px}
.assignment-snapshot{border-radius:10px}
.collaboration-actions button{min-height:31px}
.resource-story{padding:13px 15px}
.resource-steps>div{border:1px solid rgb(var(--yb-border));border-radius:10px;background:rgb(var(--yb-surface))}
.workspace-backdrop{padding:14px;background:rgb(var(--yb-overlay-night)/.68);backdrop-filter:blur(10px)}
.workspace-dialog{width:min(1540px,100%);height:calc(100dvh - 28px);border-radius:18px;box-shadow:0 34px 90px rgb(var(--yb-shadow)/.34)}
.workspace-head{padding:13px 16px;background:rgb(var(--yb-surface))}
/* 面板自己管内部滚动，但之前没被撑满弹层高度，内容超高就直接被裁掉且没有滚动条。
   撑满后由面板内部视口滚动；min-height 兜不住的残余情况再由这里滚。 */
.workflow-body{display:grid;grid-template-rows:minmax(0,1fr);overflow:auto}
.attachment-body{padding:0;overflow:hidden}
.reference-summary>div{display:grid;gap:7px;border:1px solid rgb(var(--yb-border));border-radius:11px;padding:13px;background:rgb(var(--yb-surface-soft))}.reference-summary strong{font-size:14px}.reference-summary p{margin:0;color:rgb(var(--yb-text-muted));font-size:11px;line-height:1.55}.reference-summary button{justify-self:start;min-height:34px;border:1px solid rgb(var(--yb-brand));border-radius:9px;padding:0 11px;background:rgb(var(--yb-brand));color:rgb(var(--yb-text-inverse));font-size:11px;font-weight:720;cursor:pointer}
.workspace-head h2{font-size:19px}
.close-button{display:grid;width:36px;height:36px;place-items:center;border-radius:9px;font-size:21px}
@media(max-width:1160px){.hero-facts{flex-basis:auto}.overview-grid{grid-template-columns:repeat(2,minmax(0,1fr))}.mission-card{grid-column:1/-1}}
@media(max-width:760px){.task-page{padding:0 0 22px;gap:10px}.task-hero{min-height:0;border-radius:14px}.hero-content{min-height:0;padding:12px}.hero-nav{align-items:center}.back-button span,.refresh-button span{display:none}.back-button,.refresh-button{width:36px;padding:0}.hero-main{gap:12px}.hero-identity h1{font-size:26px;line-height:1.12}.identity-badges{margin-top:10px}.identity-badge{min-height:26px;padding-inline:8px}.hero-facts{grid-template-columns:repeat(2,minmax(0,1fr))}.hero-progress{padding-bottom:2px;overflow:visible}.sku-visibility-strip,.legacy-resource-bridge{grid-template-columns:1fr}.command-strip{padding:12px}.overview-grid{grid-template-columns:1fr;gap:10px}.mission-card{grid-column:auto}.card-actions{flex-wrap:wrap;justify-content:flex-end}.workspace-backdrop{padding:0}.workspace-dialog{height:100dvh;border-radius:0}}
@media(prefers-reduced-motion:no-preference){@keyframes task-refresh-spin{to{transform:rotate(360deg)}}}

.hero-actions .default-style-entry {
  white-space: nowrap;
  color: rgb(var(--yb-text-inverse));
  border-color: rgb(var(--yb-text-inverse)/.45);
  background: rgb(var(--yb-text-inverse)/.16);
}
.hero-actions .default-style-entry:hover { background: rgb(var(--yb-text-inverse)/.23); }
.workspace-dialog.default-style-dialog { width: min(690px, 100%); height: auto; max-height: calc(100dvh - 40px); }
.default-style-dialog .workspace-body { min-height: 0; }
@media (min-width: 901px) {
  .retouch-material-grid,
  .planning-result-grid {
    max-block-size: min(40dvh, 24rem);
    align-content: start;
    padding: 0.1rem;
  }
}
.oa-task-detail .task-hero { min-height: 0; border: 1px solid rgb(var(--yb-border)); border-radius: 12px; background: rgb(var(--yb-surface)); color: rgb(var(--yb-text)); box-shadow: none; }
.oa-task-detail .task-hero::after { display: none; }
.oa-task-detail .hero-content { min-height: 0; padding: 12px 16px; }
.oa-task-detail .hero-identity h1 { color: var(--yb-text-primary, var(--oa-ink)); font-size: 18px; font-weight: 600; line-height: 1.4; letter-spacing: 0; }
.oa-task-detail .task-number, .oa-task-detail .hero-facts dt { color: rgb(var(--yb-text-muted-strong)); font-size: 12px; }
.oa-task-detail .hero-facts dd { color: rgb(var(--yb-text-strong)); }
.oa-task-detail .hero-facts dd.is-danger { color: rgb(var(--yb-danger)); }
.oa-task-detail .hero-facts, .oa-task-detail .back-button, .oa-task-detail .hero-actions button, .oa-task-detail .identity-badge { color: rgb(var(--yb-text)); background: rgb(var(--yb-bg-page)); border-color: rgb(var(--yb-border)); box-shadow: none; }
.oa-task-detail .hero-progress, .oa-task-detail .hero-facts div + div { border-color: rgb(var(--yb-border)); }
.oa-task-detail .stage-copy h2, .oa-task-detail .brief-card h2, .oa-task-detail .resource-story h2 { font-size: 13px; font-weight: 500; }
.oa-task-detail .stage-copy, .oa-task-detail .brief-card, .oa-task-detail .resource-story { font-size: 13px; }
.oa-task-detail .hero-facts dd { font-weight: 500; }
.oa-task-detail .hero-facts :is(dt,dd) { white-space: nowrap; }
.oa-task-detail .hero-actions { margin-inline-start: auto; }
.oa-task-detail .brief-card :is(strong,button,.section-label,.detail-chips span),
.oa-task-detail .stage-copy :is(.stage-label,strong),
.oa-task-detail .hero-actions button { font-size: 12px; font-weight: 500; }
.oa-task-detail .brief-card :is(.card-heading p,small,.clamped-copy,.muted-copy) { font-size: 12px; }

@media (min-width: 1280px) {
  .oa-task-detail .overview-grid { grid-template-columns: minmax(0, 1.618fr) minmax(0, 1fr); }
  .oa-task-detail .hero-facts { flex-basis: min(550px, 46vw); grid-template-columns: minmax(90px, 1fr) max-content minmax(90px, 1fr) max-content; }
}
@media (max-width: 1279px) {
  .oa-task-detail .hero-facts dd { white-space: normal; }
}
.oa-task-detail .hero-progress :deep(li) { color: rgb(var(--yb-text-muted-strong)); }
.oa-task-detail .hero-progress :deep(.is-current), .oa-task-detail .hero-progress :deep(.is-done) { color: rgb(var(--yb-text-strong)); }
.oa-task-detail .hero-progress :deep(.step-marker) { font-weight: 500; border-color: rgb(var(--yb-border)); color: rgb(var(--yb-text-muted-strong)); background: rgb(var(--yb-bg-page)); }
.oa-task-detail .hero-progress :deep(.is-current .step-marker), .oa-task-detail .hero-progress :deep(.is-done .step-marker) { color: rgb(var(--yb-text-inverse)); }
.oa-task-detail .hero-progress :deep(.is-current .step-marker) { background: rgb(var(--yb-brand)); border-color: rgb(var(--yb-brand)); }
.oa-task-detail .hero-progress :deep(.is-done .step-marker) { background: rgb(var(--yb-success-strong)); border-color: rgb(var(--yb-success-strong)); }
.oa-task-detail .hero-progress :deep(.step-connector), .oa-task-detail .hero-progress :deep(.step-connector i) { background: rgb(var(--yb-border)); }
:global(html.oa-live-ui #app .content .oa-task-detail :is(.stage-copy,.brief-card,.resource-story) h2) { font-size: 13px; font-weight: 500; }
:global(html.oa-live-ui #app .content .oa-task-detail :is(.stage-copy,.brief-card,.resource-story,.hero-progress) :is(strong,b)) { font-weight: 500; }
:global(html.oa-live-ui #app .content .oa-task-detail :is(button,input:not([type=checkbox],[type=file]))) { border-radius: 6px; }
.oa-task-detail .collaboration-card header button,
.oa-task-detail .command-strip button { white-space: nowrap; }
.oa-task-detail .collaboration-card header button > svg,
.oa-task-detail .command-strip button > svg { width: 18px; height: 18px; }
</style>
