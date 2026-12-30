<template>
  <div class="task-list-view" :class="{ 'oa-task-list': oaEnabled }" @keydown="onPeekKeydown">
    <!-- 顶栏 + 搜索/过滤：统一卡片容器 -->
    <div class="header-card" :class="{ 'yb-page-surface': !oaEnabled }" data-page-header="task-center">
      <div class="page-header" :class="{ 'yb-page-header-row': !oaEnabled }">
        <component :is="oaEnabled ? 'h1' : 'h2'" class="page-title task-list-page-title yb-page-title">任务中心</component>
        <DesktopSlot v-if="!draftsSelected" target="actions">
        <div class="page-header-actions">
          <div v-if="oaEnabled" class="oa-task-views" role="group" aria-label="任务视图">
            <button type="button" :aria-pressed="taskView === 'table'" @click="taskView = 'table'">表格</button>
            <button type="button" :aria-pressed="taskView === 'cards'" @click="taskView = 'cards'">卡片</button>
          </div>
          <BaseButton
            size="sm"
            variant="secondary"
            class="task-list-action-button"
            :loading="refreshingList"
            @click="refreshTaskCenter"
          >
            {{ refreshingList ? '刷新中…' : '刷新列表' }}
          </BaseButton>
          <BaseButton
            v-if="showAuditHandoverEntry && !oaEnabled"
            size="sm"
            variant="secondary"
            class="task-list-action-button"
            :disabled="batchAuditHandoverSubmitting"
            @click="openAuditHandoverCenter()"
          >
            审核交班
          </BaseButton>
          <BaseButton
            v-if="can('task.create')"
            size="sm"
            variant="primary"
            class="task-list-action-button task-list-action-button--primary oa-button-primary"
            @click="goCreate"
          >
            创建任务
          </BaseButton>
        </div>
        </DesktopSlot>
      </div>
      <DesktopSlot target="tabs">
      <TaskCenterTabs :active="visibleTab" @select="openTaskCenterTab" />
      </DesktopSlot>
      <template v-if="!draftsSelected">
      <div class="toolbar">
        <BaseButton v-if="oaEnabled && showAuditHandoverEntry" size="sm" variant="secondary"
          :disabled="batchAuditHandoverSubmitting" @click="openAuditHandoverCenter()">审核交班</BaseButton>
        <div v-if="oaEnabled" class="task-exception-filters" aria-label="任务异常筛选">
          <button type="button" :aria-pressed="filters.overdueOnly" @click="filterOverdue">已逾期</button>
        </div>
        <BaseInput
          v-model="quickKeyword"
          class="quick-search"
          :placeholder="nameOnly ? '搜索任务或子项名称，多个词用空格分隔' : '搜索任务号、SKU 或任务名称'"
          @keyup.enter="applyQuickFilters"
        />
        <label class="name-search-toggle">
          <input v-model="nameOnly" type="checkbox" @change="applyNameScope" />仅搜名称
        </label>
        <BaseSelect
          v-model="quickPriority"
          class="quick-priority"
          :options="quickPriorityOptions"
          placeholder="全部优先级"
          aria-label="快捷优先级筛选"
          clearable
        />
        <BaseSelect
          v-model="sortKey"
          class="task-sort-field"
          :options="sortFieldOptions"
          aria-label="任务排序字段"
        />
        <BaseSelect
          v-model="sortOrder"
          class="task-sort-order"
          :options="sortOrderOptions"
          aria-label="任务排序方向"
        />
        <BaseButton size="sm" variant="primary" class="quick-apply" @click="applyQuickFilters">查询</BaseButton>
        <BaseButton
          size="sm"
          variant="secondary"
          class="advanced-filter-toggle"
          :class="{
            'advanced-filter-toggle--active': advancedFilterOpen || activeAdvancedFilterCount > 0,
          }"
          @click="advancedFilterOpen = true"
        >
          {{
            activeAdvancedFilterCount > 0
                ? `筛选 ${activeAdvancedFilterCount}`
                : '高级筛选'
          }}
        </BaseButton>
        <BaseButton
          v-if="activeAdvancedFilterCount > 0 || searchKeyword || nameOnly"
          size="sm"
          variant="secondary"
          class="clear-all-filter-button"
          @click="clearAllTaskFilters"
        >
          清空全部筛选
        </BaseButton>
      </div>
      <TaskCostSpecificationPanel v-if="can('task.create')" compact />
      <div v-if="activeFilterChips.length" class="active-filter-chips" aria-label="已应用筛选">
        <button v-for="chip in activeFilterChips" :key="chip.key" type="button" @click="removeActiveFilter(chip.key)">{{ chip.label }} <span aria-hidden="true">×</span></button>
      </div>
      <p v-if="tabStatusScopeHint" class="tab-status-scope-hint" role="status">
        {{ tabStatusScopeHint }}
      </p>
      </template>
    </div>

    <MyDraftsView v-if="draftsSelected" :task-center-source="route.fullPath" />
    <template v-else>
    <Teleport to="body">
      <div v-if="advancedFilterOpen" class="task-filter-drawer-layer">
        <button class="task-filter-backdrop" aria-label="关闭高级筛选" @click="advancedFilterOpen = false" />
        <aside ref="filterDialog" class="task-filter-drawer" role="dialog" aria-modal="true" aria-label="高级筛选">
          <TaskFilterPanel
            :filters="drawerFilters"
            :pool="activeTab === 'pool'"
            :scope-hint="drawerScopeHint"
            :options="filterOptions"
            :count-params="previewNodeParams"
            :node="{ stage: processingStage, progress: auditState, reviewer: auditorId, reviewerLabel: reviewerName }"
            :mine="activeTab === 'mine'"
            :keyword="quickKeyword"
            @apply="onFilterApply"
            @reset="onFilterReset"
            @close="advancedFilterOpen = false"
          />
        </aside>
      </div>
    </Teleport>

    <!-- 批量操作条（有选中时滑出） -->
    <Transition name="batch-bar-slide">
      <div v-if="selectedIds.size > 0" class="batch-action-bar">
        <span class="batch-count">已选 {{ selectedIds.size }} 条</span>
        <!-- v0.6 对齐：2026-03-18 批量提醒/指派 -->
        <BaseButton
          v-if="canBatchAssign"
          size="sm"
          variant="secondary"
          :disabled="batchReminding"
          @click="batchRemind"
        >
          {{ batchReminding ? '提醒中...' : '批量提醒' }}
        </BaseButton>
        <BaseButton
          v-if="canBatchAssign"
          size="sm"
          variant="secondary"
          @click="showBatchAssign = true"
        >
          批量指派
        </BaseButton>
        <BaseButton
          v-if="canUseBatchAuditHandover"
          size="sm"
          variant="secondary"
          :disabled="batchAuditHandoverSubmitting || selectedIds.size === 0"
          @click="openBatchAuditHandover"
        >
          {{ batchAuditHandoverSubmitting ? '交班中...' : '批量交班' }}
        </BaseButton>
        <BaseButton
          v-if="canBatchArchive"
          size="sm"
          variant="secondary"
          :disabled="!canArchiveSelection || batchArchiving"
          @click="showBatchArchive = true"
        >
          批量归档
        </BaseButton>
        <span v-if="canBatchArchive && !canArchiveSelection" class="batch-count">
          {{ selectedIds.size > maxArchiveBatch ? '每次最多归档 100 条任务' : '请只选择当前列表中已结单或已取消的任务' }}
        </span>
        <BaseButton size="sm" variant="ghost" @click="selectedIds.clear()">
          取消选中
        </BaseButton>
      </div>
    </Transition>
    <BaseModal
      v-if="canBatchArchive"
      :model-value="showBatchArchive"
      title="批量归档任务"
      panel-max-width="480px"
      @update:model-value="closeBatchArchive"
    >
      <p>确认将选中的 {{ selectedIds.size }} 条已结单或已取消任务移入已归档？已终止的任务归档后仍可在详情页核对恢复资格。</p>
      <p v-if="batchArchiveError" class="list-action-error" role="alert">{{ batchArchiveError }}</p>
      <template #footer>
        <footer class="flex flex-wrap justify-end gap-2 px-5 py-4">
          <BaseButton size="sm" variant="secondary" :disabled="batchArchiving" @click="closeBatchArchive">取消</BaseButton>
          <BaseButton size="sm" variant="primary" :disabled="!canArchiveSelection || batchArchiving" @click="confirmBatchArchive">
            {{ batchArchiving ? '归档中…' : '确认归档' }}
          </BaseButton>
        </footer>
      </template>
    </BaseModal>
    <p v-if="listActionError" class="list-action-error">{{ listActionError }}</p>
    <p v-if="listActionSuccess" class="list-action-success">{{ listActionSuccess }}</p>

    <!-- 主内容区（三态统一包裹） -->
    <div class="task-workspace" :class="{ 'has-inspector': peekTask, 'task-workspace--oa': oaEnabled }">
    <div ref="taskCardsViewport" class="task-results" :class="{ 'desktop-region-scroll': !oaEnabled }" role="region" :aria-busy="tasksStore.loading" aria-label="任务列表" tabindex="0">
      <AsyncStateWrapper
        :loading="tasksStore.loading"
        :error="tasksStore.loadError"
        :empty="filteredList.length === 0"
        :empty-title="searchKeyword ? '没有匹配的任务' : '暂无任务'"
        :empty-description="emptyDescription"
        :skeleton-rows="6"
        @retry="refreshList(true)"
      >
        <template v-if="!oaEnabled" #skeleton>
          <div class="task-cards" aria-hidden="true">
            <div v-for="i in 3" :key="i" class="task-placeholder">
              <div class="placeholder-line">
                <BaseSkeleton :animated="false" width="15px" height="15px" />
                <BaseSkeleton :animated="false" width="32%" height="11px" />
                <BaseSkeleton :animated="false" class="ml-auto" width="21%" height="18px" />
              </div>
              <BaseSkeleton :animated="false" :width="i === 2 ? '46%' : '60%'" height="15px" />
              <div class="placeholder-line"><BaseSkeleton :animated="false" width="14%" height="11px" /><BaseSkeleton :animated="false" width="21%" height="11px" /></div>
              <BaseSkeleton :animated="false" width="30%" height="11px" />
              <BaseSkeleton :animated="false" width="22%" height="11px" />
              <div class="placeholder-line"><BaseSkeleton :animated="false" width="27%" height="11px" /><BaseSkeleton :animated="false" class="ml-auto" width="38%" height="11px" /></div>
              <div class="placeholder-line placeholder-dates">
                <BaseSkeleton :animated="false" v-for="n in 3" :key="n" width="23%" height="23px" />
              </div>
            </div>
          </div>
        </template>
        <template #empty-action>
          <BaseButton
            v-if="can('task.create')"
            variant="primary"
            size="sm"
            @click="goCreate"
          >
            创建任务
          </BaseButton>
        </template>

        <!-- 统一卡片视图 -->
        <table v-if="oaEnabled && taskView === 'table'" class="oa-task-table">
          <colgroup><col class="task-col-select" /><col class="task-col-number" /><col class="task-col-name" /><col class="task-col-sku" /><col class="task-col-type" /><col class="task-col-node" /><col class="task-col-owner" /><col class="task-col-handler" /><col class="task-col-due" /></colgroup>
          <thead><tr>
            <th scope="col"><input type="checkbox" aria-label="选择本页任务" :checked="allPageSelected" :indeterminate="somePageSelected && !allPageSelected" @change="selectTaskPage" /></th>
            <th scope="col">任务单号</th><th scope="col">任务名称</th><th scope="col">SKU</th><th scope="col">类型与优先级</th><th scope="col">当前节点</th><th scope="col">归属</th><th scope="col">当前处理人</th><th scope="col">截止时间</th>
          </tr></thead>
          <tbody><tr v-for="task in pagedList" :key="task.id" :data-task-row="task.id" :class="{ 'is-selected': selectedIds.has(task.id), 'is-inspected': peekId === task.id }" @click="openTaskRow($event, task)">
            <td><input type="checkbox" :aria-label="`选择任务 ${task.taskNo}`" :checked="selectedIds.has(task.id)" @change="toggleSelect(task.id)" /></td>
            <td class="oa-task-number" :title="task.taskNo"><RouterLink :to="detailLocation(task)" @click.stop>{{ task.taskNo }}</RouterLink></td>
            <td><div class="task-name-actions">
              <RouterLink class="oa-task-name" :to="detailLocation(task)" @click.stop>
                <img v-if="task.referenceFileRefs?.[0]?.thumbnail_url" :src="task.referenceFileRefs[0].thumbnail_url" alt="" loading="lazy" />
                <span :title="taskCardTitle(task)">{{ taskCardTitle(task) }}</span>
              </RouterLink>
              <button type="button" class="task-row-action task-preview-link" :aria-label="`速览 ${task.taskNo}`" @click.stop="openPeek(task)">速览</button>
            </div><TaskParticipation :task="task" :person-name="actorLabel" /></td>
            <td><span class="oa-task-number task-sku-text" :title="displaySku(task)">{{ displaySku(task) }}</span><button v-if="canCopyTaskField(displaySku(task))" type="button" class="oa-task-copy" :aria-label="`复制 SKU ${displaySku(task)}`" @click="copyTaskCardText(displaySku(task), 'SKU')"><Copy :size="14" /></button></td>
            <td><div class="task-type-priority"><TaskTypeBadge :type="task.businessType ?? task.taskType" /><span>{{ TASK_PRIORITY_OPTIONS.find((item) => item.value === task.priority)?.label ?? '—' }}</span></div></td>
            <td><button v-if="task.status === 'PendingAssign'" type="button" class="task-row-action" @click.stop="openPeek(task)">{{ getTaskCenterCardStatusLabel(task) ?? '待指派' }}</button><TaskMainStatusBadge v-else-if="task.mainStatus" :status="task.mainStatus" :label-override="getTaskCenterCardStatusLabel(task) ?? undefined" /><TaskStatusTag v-else :status="task.status" /></td>
            <td :title="ownershipPrimary(task)">{{ ownershipPrimary(task) }}</td><td :title="task.currentHandlerName ?? undefined">{{ task.currentHandlerName || '—' }}</td>
            <td :class="{ 'oa-task-overdue': isOverdue(task) }" :title="task.dueAt ? formatDate(task.dueAt) : undefined">{{ task.dueAt ? formatDate(task.dueAt) : '—' }}<small v-if="isOverdue(task)">{{ overdueLabel(task) }}</small></td>
          </tr></tbody>
        </table>
        <div v-else class="task-cards">
          <TaskCard
            v-for="task in pagedList"
            :key="task.id"
            :task="task"
            :person-name="actorLabel"
            :detail-to="detailLocation(task)"
            :selected="selectedIds.has(task.id)"
            :class="{ 'is-inspected': oaEnabled && peekId === task.id }"
            :data-task-row="task.id"
            :overdue="isOverdue(task)"
            :claimable="canClaimTask(task)"
            :customization="isCustomizationTask(task)"
            :title="taskCardTitle(task)"
            :sku="displaySku(task)"
            :ownership="ownershipPrimary(task)"
            :creator="taskCreatorDisplayName(task)"
            :designer="taskDesignerDisplayName(task)"
            :show-designer="shouldShowDesignerMetaOnTaskCenterCard(task)"
            :category-label="taskCategoryLabel(task)"
            :category-kind="isCustomizationTask(task) ? 'custom' : 'normal'"
            :show-lane-tag="shouldShowWorkflowLaneTagOnCard(task)"
            :status-label-override="getTaskCenterCardStatusLabel(task) ?? undefined"
            :is-retouch="isRetouchTask(task)"
            :is-batch="isBatchCard(task)"
            :batch-count="batchItemCount(task)"
            :batch-preview="taskCardBatchPreview(task)"
            :has-more-batch="batchItemCount(task) > 2"
            :claiming="claimingTaskId === task.id"
            :claim-disabled="Boolean(claimingTaskId)"
            :claim-label="taskCenterClaimButtonLabel(task, claimingTaskId === task.id)"
            :can-copy-no="canCopyTaskField(task.taskNo)"
            :can-copy-title="canCopyTaskField(taskCardTitle(task))"
            :can-copy-sku="canCopyTaskField(displaySku(task))"
            :due-text="task.dueAt ? formatDate(task.dueAt) : '-'"
            @pointerdown="onTaskCardPointerDown"
            @pointermove="onTaskCardPointerMove"
            @click="onTaskCardClick($event, task)"
            @peek="openPeek(task)"
            @toggle-select="toggleSelect(task.id)"
            @copy="copyTaskCardText"
            @claim="claimTask(task)"
            @open-batch="openBatchItemsModal(task)"
          />
        </div>
      </AsyncStateWrapper>
    </div>

      <Teleport to="body" :disabled="!overlayPeek">
      <component :is="overlayPeek ? 'dialog' : 'aside'" v-if="oaEnabled && peekTask" ref="peekPanel"
        class="oa-task-peek" aria-labelledby="oa-task-peek-title" tabindex="-1"
        @cancel.prevent="closePeek" @click="closePeekFromBackdrop" @keydown="onPeekKeydown">
          <header>
            <h2 id="oa-task-peek-title">任务速览</h2>
            <RouterLink :to="detailLocation(peekTask)" target="_blank" rel="noopener">新标签页打开完整详情 ↗</RouterLink>
            <button type="button" aria-label="关闭任务速览" @click="closePeek()">×</button>
          </header>
          <section class="oa-task-peek-body">
            <p>{{ peekTask.taskNo }}</p><h3>{{ taskCardTitle(peekTask) }}</h3>
            <TaskParticipation :task="peekTask" :person-name="actorLabel" full />
            <dl>
              <dt>SKU</dt><dd>{{ displaySku(peekTask) }}</dd>
              <dt>状态</dt><dd><TaskMainStatusBadge v-if="peekTask.mainStatus" :status="peekTask.mainStatus" :label-override="getTaskCenterCardStatusLabel(peekTask) ?? undefined" /><TaskStatusTag v-else :status="peekTask.status" /></dd>
              <dt>归属</dt><dd>{{ ownershipPrimary(peekTask) }}</dd>
              <dt>当前处理人</dt><dd>{{ peekTask.currentHandlerName || '—' }}</dd>
              <dt>截止时间</dt><dd>{{ peekTask.dueAt ? formatDate(peekTask.dueAt) : '—' }}</dd>
              <dt v-if="peekRequirement">设计要求</dt><dd v-if="peekRequirement">{{ peekRequirement }}</dd>
            </dl>
            <p v-if="canClaimPeek">接单后由当前账号处理任务。</p>
            <p v-if="peekActionError" class="task-peek-error" role="alert">{{ peekActionError }}</p>
            <p v-if="peekLoading" role="status">正在读取任务资料…</p>
            <p v-if="peekError" role="status">{{ peekError }}</p>
            <section v-if="peekReferences.length || peekFinals.length" class="task-peek-previews" aria-label="文件预览">
              <h3>文件预览</h3>
              <div>
                <figure v-for="file in peekReferences" :key="file.ref_id || file.asset_id || file.thumbnail_url!">
                  <img :src="file.thumbnail_url!" :alt="file.filename || '运营参考图'" loading="lazy" />
                  <figcaption :title="file.filename">参考图 · {{ file.filename || '未命名' }}</figcaption>
                </figure>
                <figure v-for="file in peekFinals" :key="file.task_asset_id">
                  <img :src="file.preview_url!" :alt="file.file_name || '成品图'" loading="lazy" />
                  <figcaption :title="file.file_name">成品图 · {{ file.file_name || '未命名' }}</figcaption>
                </figure>
              </div>
            </section>
          </section>
          <footer>
            <button type="button" :disabled="peekIndex <= 0" @click="stepPeek(-1)">上一单 ↑</button>
            <button type="button" :disabled="peekIndex >= pagedList.length - 1" @click="stepPeek(1)">下一单 ↓</button>
            <form v-if="canClaimPeek" class="task-peek-action" @submit.prevent="claimTask(peekTask, true)">
              <button type="submit" class="task-peek-primary" :disabled="Boolean(claimingTaskId) || tasksStore.loading" title="接单并处理下一条" aria-keyshortcuts="Enter">
                {{ claimingTaskId ? '保存中…' : '保存并下一条' }}
              </button>
            </form>
          </footer>
      </component>
      </Teleport>
    </div>

    <nav v-if="filteredList.length > 0" class="footer-card" aria-label="任务分页">
      <span class="text-xs text-[rgb(var(--yb-text-muted))]">共 {{ tasksStore.listTotal }} 条</span>
      <div class="footer-controls">
        <label class="flex items-center gap-1 text-xs text-[rgb(var(--yb-text-muted))]">
          每页
          <BaseSelect
            v-model="pageSize"
            class="task-page-size-select"
            :options="pageSizeOptions"
          />
          条
        </label>
        <div class="pagination flex items-center gap-2">
          <BaseButton
            type="button"
            variant="ghost"
            size="sm"
            class="pager-btn"
            :disabled="page <= 1 || refreshingList"
            @click="goToPage(page - 1)"
          >
            上一页
          </BaseButton>
          <span class="pager-info text-xs text-[rgb(var(--yb-text-muted))]">
            第 {{ page }} / {{ totalPages }} 页
          </span>
          <label class="page-jump text-xs text-[rgb(var(--yb-text-muted))]">
            跳至
            <BaseInput
              v-model="jumpPage"
              type="number"
              class="page-jump-input"
              :disabled="refreshingList"
              @keyup.enter="jumpToPage"
            />
            页
          </label>
          <BaseButton
            type="button"
            variant="ghost"
            size="sm"
            class="pager-btn"
            :disabled="refreshingList"
            @click="jumpToPage"
          >
            跳转
          </BaseButton>
          <BaseButton
            type="button"
            variant="ghost"
            size="sm"
            class="pager-btn"
            :disabled="page >= totalPages || refreshingList"
            @click="goToPage(page + 1)"
          >
            下一页
          </BaseButton>
        </div>
      </div>
    </nav>

    <!-- v0.6 批量指派弹窗 -->
    <DesignerSelectDialog
      v-model="showBatchAssign"
      :designers="batchDesignerOptions"
      :loading="batchDesignersLoading"
      @confirm="onBatchAssignConfirm"
    />

    <BaseModal
      v-model="showBatchAuditHandover"
      title="审核交班"
      :show-confirm="false"
      panel-class="max-w-[min(1040px,96vw)]"
    >
      <section class="batch-audit-handover-dialog">
        <div class="batch-audit-handover-section">
          <div class="batch-audit-handover-section-head">
            <h3>筛选</h3>
            <span>我的可交班 {{ auditHandoverEligibleCount }} 条</span>
          </div>
          <p class="batch-audit-handover-hint">
            仅显示当前由我处理、尚未发起交班的常规待审核任务；未认领待审任务不属于交班范围。
          </p>
          <div class="batch-audit-handover-filters">
            <BaseInput
              v-model="auditHandoverFilters.keyword"
              label="关键词"
              placeholder="任务号、SKU、任务名"
              :disabled="auditHandoverCandidateLoading || batchAuditHandoverSubmitting"
              @keyup.enter="applyAuditHandoverFilters"
            />
            <BaseSelect
              v-model="auditHandoverFilters.status"
              label="审核状态"
              :options="auditHandoverStatusOptions"
              :disabled="auditHandoverCandidateLoading || batchAuditHandoverSubmitting"
            />
            <BaseInput
              v-model="auditHandoverFilters.owner_org_team"
              label="所属小组"
              placeholder="例如：天猫二组"
              :disabled="auditHandoverCandidateLoading || batchAuditHandoverSubmitting"
              @keyup.enter="applyAuditHandoverFilters"
            />
            <div class="batch-audit-handover-filter-actions">
              <BaseButton
                size="sm"
                variant="secondary"
                :loading="auditHandoverCandidateLoading"
                :disabled="batchAuditHandoverSubmitting"
                @click="applyAuditHandoverFilters"
              >
                查询
              </BaseButton>
              <BaseButton
                size="sm"
                variant="ghost"
                :disabled="auditHandoverCandidateLoading || batchAuditHandoverSubmitting"
                @click="resetAuditHandoverFilters"
              >
                重置
              </BaseButton>
            </div>
          </div>
        </div>

        <div class="batch-audit-handover-section">
          <div class="batch-audit-handover-section-head">
            <h3>任务预览</h3>
            <span>
              已选 {{ auditHandoverSelectedCount }} / 上限 {{ auditHandoverSelectedLimit }}
            </span>
          </div>
          <div class="batch-audit-handover-selection-tools">
            <BaseButton
              size="sm"
              variant="secondary"
              :disabled="auditHandoverEligibleCount === 0 || batchAuditHandoverSubmitting"
              @click="selectAllAuditHandoverMatching"
            >
              全选全部符合条件任务
            </BaseButton>
            <BaseButton
              size="sm"
              variant="secondary"
              :disabled="auditHandoverPreviewCandidates.length === 0 || batchAuditHandoverSubmitting"
              @click="selectAuditHandoverCurrentPage"
            >
              选中当前显示
            </BaseButton>
            <BaseButton
              size="sm"
              variant="ghost"
              :disabled="auditHandoverSelectedCount === 0 || batchAuditHandoverSubmitting"
              @click="clearAuditHandoverSelection"
            >
              清空选择
            </BaseButton>
          </div>
          <p v-if="auditHandoverSelectionMode === 'all_matching'" class="batch-audit-handover-preview">
            当前将按服务端筛选条件提交全部 {{ auditHandoverEligibleCount }} 条，不受当前页限制。
          </p>
          <p v-if="auditHandoverCandidateError" class="batch-audit-handover-error">
            {{ auditHandoverCandidateError }}
          </p>
          <div class="batch-audit-handover-table-wrap">
            <table class="batch-audit-handover-table">
              <thead>
                <tr>
                  <th>选择</th>
                  <th>任务号</th>
                  <th>SKU</th>
                  <th>状态</th>
                  <th>小组</th>
                  <th>更新</th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="auditHandoverCandidateLoading">
                  <td colspan="6">正在加载可交班任务...</td>
                </tr>
                <tr v-else-if="auditHandoverPreviewCandidates.length === 0">
                  <td colspan="6">当前没有符合条件的可交班任务</td>
                </tr>
                <template v-else>
                  <tr
                    v-for="candidate in auditHandoverPreviewCandidates"
                    :key="candidate.task_id"
                  >
                    <td>
                      <input
                        type="checkbox"
                        :checked="isAuditHandoverCandidateSelected(candidate.task_id)"
                        :disabled="batchAuditHandoverSubmitting"
                        @change="toggleAuditHandoverCandidate(candidate.task_id)"
                      />
                    </td>
                    <td>{{ candidate.task_no }}</td>
                    <td>{{ candidate.primary_sku_code || candidate.sku_code || '-' }}</td>
                    <td>{{ formatAuditHandoverCandidateStatus(candidate.task_status) }}</td>
                    <td>{{ candidate.owner_org_team || '-' }}</td>
                    <td>{{ formatTaskRecordDateBeijing(candidate.updated_at) }}</td>
                  </tr>
                </template>
              </tbody>
            </table>
          </div>
          <div class="batch-audit-handover-pagination">
            <BaseButton
              size="sm"
              variant="ghost"
              :disabled="auditHandoverCandidatePagination.page <= 1 || auditHandoverCandidateLoading"
              @click="goAuditHandoverCandidatePage(auditHandoverCandidatePagination.page - 1)"
            >
              上一页
            </BaseButton>
            <span>
              第 {{ auditHandoverCandidatePagination.page }} / {{ auditHandoverCandidateTotalPages }} 页，
              当前显示 {{ auditHandoverPreviewCandidates.length }} / {{ auditHandoverCandidatePagination.total }} 条
            </span>
            <BaseButton
              size="sm"
              variant="ghost"
              :disabled="auditHandoverCandidatePagination.page >= auditHandoverCandidateTotalPages || auditHandoverCandidateLoading"
              @click="goAuditHandoverCandidatePage(auditHandoverCandidatePagination.page + 1)"
            >
              下一页
            </BaseButton>
          </div>
        </div>

        <div class="batch-audit-handover-section">
          <div class="batch-audit-handover-section-head">
            <h3>交班信息</h3>
          </div>
          <BaseSelect
            v-model="batchAuditHandoverToId"
            label="接手审核人"
            placeholder="请选择常规审核人员"
            :options="batchAuditAssigneeOptions"
            :disabled="batchAuditAssigneesLoading || batchAuditHandoverSubmitting"
            filterable
            filter-placeholder="输入姓名或账号筛选"
          />
          <p v-if="batchAuditAssigneesLoading" class="batch-audit-handover-hint">正在加载审核人员...</p>
          <p v-else-if="!batchAuditAssigneeOptions.length" class="batch-audit-handover-error">
            暂无可选常规审核人员，请先在用户管理中配置常规审核角色。
          </p>
          <BaseTextarea
            v-model="batchAuditHandoverReason"
            label="原因"
            :rows="3"
            placeholder="例如：当前审核人休息，需交由其他常规审核继续处理"
            :disabled="batchAuditHandoverSubmitting"
          />
          <BaseTextarea
            v-model="batchAuditHandoverJudgement"
            label="当前判断"
            :rows="2"
            placeholder="可填写已发现的问题或当前审核判断"
            :disabled="batchAuditHandoverSubmitting"
          />
          <BaseTextarea
            v-model="batchAuditHandoverRisk"
            label="风险备注"
            :rows="2"
            placeholder="可填写接手人需要注意的风险"
            :disabled="batchAuditHandoverSubmitting"
          />
          <p class="batch-audit-handover-warning">
            {{ auditHandoverSubmitConfirmText }}
          </p>
        </div>

        <p v-if="batchAuditHandoverError" class="batch-audit-handover-error">
          {{ batchAuditHandoverError }}
        </p>
        <div v-if="batchAuditHandoverResultItems.length" class="batch-audit-handover-results">
          <p>{{ batchAuditHandoverResultSummary }}</p>
          <ul v-if="batchAuditHandoverFailedResults.length">
            <li v-for="result in batchAuditHandoverFailedResults" :key="`${result.task_id}-${result.status}`">
              {{ result.task_no || result.task_id }}：{{ result.message || '交班失败' }}
            </li>
          </ul>
        </div>
      </section>
      <template #footer>
        <footer class="batch-audit-handover-footer">
          <BaseButton
            size="sm"
            variant="secondary"
            :disabled="batchAuditHandoverSubmitting"
            @click="closeBatchAuditHandover"
          >
            取消
          </BaseButton>
          <BaseButton
            size="sm"
            variant="primary"
            :loading="batchAuditHandoverSubmitting"
            :disabled="!auditHandoverCanSubmit"
            @click="submitBatchAuditHandover"
          >
            确认交班
          </BaseButton>
        </footer>
      </template>
    </BaseModal>

    <BaseModal
      v-model="batchItemsModalOpen"
      title="批量任务明细"
      :show-confirm="false"
      cancel-text="关闭"
      panel-class="max-w-[min(780px,94vw)]"
    >
      <div v-if="batchItemsModalTask" class="batch-items-modal">
        <div class="batch-items-modal-header">
          <p class="batch-items-modal-title">{{ taskCardTitle(batchItemsModalTask) }}</p>
          <span class="batch-count-pill">共 {{ batchItemCount(batchItemsModalTask) }} 项</span>
        </div>
        <div class="batch-items-modal-list">
          <div
            v-for="(item, index) in batchModalItems"
            :key="batchItemKey(item, index)"
            class="batch-items-modal-row"
          >
            <span class="batch-modal-index">{{ item.sequenceNo ?? index + 1 }}</span>
            <div class="batch-modal-main">
              <p class="batch-modal-name">{{ batchItemDisplayName(item) }}</p>
              <p v-if="batchItemSubText(item)" class="batch-modal-sub">{{ batchItemSubText(item) }}</p>
            </div>
            <span class="batch-modal-sku">{{ item.skuCode || '-' }}</span>
          </div>
        </div>
      </div>
    </BaseModal>
    </template>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onMounted, onActivated, onDeactivated, nextTick, reactive, watch, defineAsyncComponent } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useTasksStore } from '@/stores/tasks'
import { usePermissionsStore } from '@/stores/permissions'
import TaskCostSpecificationPanel from '@/components/cost/TaskCostSpecificationPanel.vue'
import type { ActiveTaskStatus, Task, TaskAuditState, TaskSkuItem } from '@/domain/types/task'
import { isDoneStatus, shouldShowDesignerMetaOnTaskCenterCard } from '@/domain/task-actions'
import { usePermission } from '@/composables/usePermission'
import type { NodeFilters, TaskListFilters } from '@/components/task/TaskFilterPanel.vue'
import TaskFilterPanel from '@/components/task/TaskFilterPanel.vue'
import { oaEnabled, useOAAccess } from '@/oa/access'
import DesktopSlot from '@/oa/components/DesktopSlot.vue'
import { listTabFromQuery, taskCenterTabLocation, taskDetailLocation, type TaskCenterTab, type TaskListTab } from '@/oa/taskNavigation'
import TaskCenterTabs from '@/oa/components/TaskCenterTabs.vue'
import { errorText, send } from '@/oa/api'
import { Copy } from 'lucide-vue-next'
import TaskTypeBadge from '@/components/task/TaskTypeBadge.vue'
import TaskMainStatusBadge from '@/components/business/TaskMainStatusBadge.vue'
import TaskStatusTag from '@/components/task/TaskStatusTag.vue'
import TaskParticipation from '@/components/task/TaskParticipation.vue'
import TaskCard from '@/components/task/TaskCard.vue'
import { useModalA11y } from '@/composables/useModalA11y'
import AsyncStateWrapper from '@/components/base/AsyncStateWrapper.vue'
import BaseSkeleton from '@/components/base/BaseSkeleton.vue'
import { useContentReveal } from '@/shared/motion/useContentReveal'
import BaseButton from '@/components/base/BaseButton.vue'
import BaseInput from '@/components/base/BaseInput.vue'
import BaseModal from '@/components/base/BaseModal.vue'
import BaseSelect, { type BaseSelectOption } from '@/components/base/BaseSelect.vue'
import BaseTextarea from '@/components/base/BaseTextarea.vue'
import DesignerSelectDialog from '@/components/task/DesignerSelectDialog.vue'
import { tasksApi } from '@/services/api/tasksApi'
import type {
  AuditHandoverCandidateFilters,
  AuditHandoverCandidateItem,
  BatchAuditHandoverPayload,
  BatchAuditHandoverResultItem,
} from '@/services/api/tasksApi'
import { resourceGroupsApi, type ResourceFile } from '@/services/api/resourceGroupsApi'
import type { ReferenceFileRef } from '@/services/api/assetsApi'
import type { TaskListParams } from '@/services/apiTypes'
import { useDesignerOptions } from '@/composables/useDesignerOptions'
import {
  formatTaskRecordDateBeijing,
  formatDateBeijing,
  formatTaskDueAtDisplay,
  taskCreatedDateBoundary,
  isOverdueByTimestamp as checkOverdue,
} from '@/utils/date'
import { getTaskOwnershipDisplay } from '@/domain/task-ownership'
import { formatTaskActionDenyMessage } from '@/domain/task-action-deny'
import { taskCreatorDisplayName, taskDesignerDisplayName } from '@/domain/task-actors'
import { getTaskCenterCardStatusLabel } from '@/domain/task-center-card-status'
import { useTaskFilterOptions } from '@/composables/useTaskFilterOptions'
import { personRoles, preciseNodeLabels, auditProgressOptions, expandTaskListStatusFilter, taskNodeLabels, taskTypeOptions, type ProcessingStage } from '@/domain/task-list-status-filter'
import { TASK_PRIORITY_OPTIONS } from '@/domain/task-priority'
import {
  canClaimTaskFromCenter,
  taskCenterClaimButtonLabel,
} from '@/domain/task-center-claim'
const router = useRouter()
const route = useRoute()
const tasksStore = useTasksStore()
const permissionsStore = usePermissionsStore()
const { can, canAccessAction } = usePermission()

// ── 列表初始状态：只接受当前路由 query；避免登录落地页恢复旧筛选 ─────────────
const MyDraftsView = defineAsyncComponent(() => import('@/views/profile/MyDraftsView.vue'))
type TaskOperationalBucket =
  | 'active_tasks'
  | 'design_pending'
  | 'pending_audit'
  | 'handover'
  | 'customization_in_progress'
  | 'overdue'
  | 'due_today'
  | 'today_created'

const operationalBucketLabels: Record<TaskOperationalBucket, string> = {
  active_tasks: '全局进行中',
  design_pending: '设计待办',
  pending_audit: '待审核',
  handover: '交班待接手',
  customization_in_progress: '定制处理中',
  overdue: '已逾期',
  due_today: '今日截止',
  today_created: '今日新建',
}
const operationalBucket = ref<TaskOperationalBucket | ''>(parseOperationalBucket(route.query.operational_bucket))

const canUseDrafts = computed(() => oaEnabled && can('task.create'))
const draftsSelected = computed(() => canUseDrafts.value && route.name === 'TaskList' && route.query.tab === 'drafts')
const visibleTab = computed<TaskCenterTab>(() => draftsSelected.value ? 'drafts' : activeTab.value)

const emptyDescription = computed(() => {
  if (searchKeyword.value) return nameOnly.value
    ? '试试去掉一个词，或关闭「仅搜名称」查找设计要求和素材文件名。'
    : '可勾选「仅搜名称」，用空格分开年份、图案或品类，例如「2027 金羊纳福 门头」。'
  if (activeTab.value === 'terminated') return '当前暂无已终止任务'
  if (activeTab.value !== 'pool') return '当前筛选条件下没有任务'
  return '当前暂无可接单任务'
})

const pageSizeOptions: BaseSelectOption[] = [
  { value: 20, label: '20' },
  { value: 50, label: '50' },
  { value: 100, label: '100' },
]
const sortFieldOptions: BaseSelectOption[] = [
  { value: 'updatedAt', label: '按业务更新时间' },
  { value: 'createdAt', label: '按创建时间' },
  { value: 'dueAt', label: '按截止时间' },
  { value: 'taskNo', label: '按任务号' },
]
const sortOrderOptions: BaseSelectOption[] = [
  { value: 'desc', label: '最新在前' },
  { value: 'asc', label: '最早在前' },
]

function queryString(value: unknown): string {
  return Array.isArray(value) ? String(value[0] ?? '') : String(value ?? '')
}

function parseStatusQuery(value: unknown): ActiveTaskStatus[] {
  const raw = queryString(value).trim()
  if (!raw) return []
  return raw
    .split(',')
    .map((token) => token.trim())
    .filter(Boolean) as ActiveTaskStatus[]
}

const searchKeyword = ref(queryString(route.query.q))
const nameOnly = ref(route.query.name_only === 'true')
const activeTab = ref<TaskListTab>(listTabFromQuery(route.query, canUseDrafts.value))
type TaskSortKey = 'taskNo' | 'updatedAt' | 'createdAt' | 'dueAt'
const sortKey = ref<TaskSortKey>('updatedAt')
const sortOrder = ref<'asc' | 'desc'>('desc')
function queryPage(value: unknown) {
  const n = Number(queryString(value))
  return Number.isSafeInteger(n) && n > 0 ? n : 1
}
function queryPageSize(value: unknown) {
  const n = Number(queryString(value))
  return pageSizeOptions.some((option) => option.value === n) ? n : 20
}
let restoringListQuery = false
const page = ref(queryPage(route.query.page))
const taskCardsViewport = ref<HTMLElement | null>(null)
useContentReveal(taskCardsViewport, () => !oaEnabled && !tasksStore.loading)
const pageSize = ref(queryPageSize(route.query.page_size))
const showBatchAssign = ref(false)
const showBatchAuditHandover = ref(false)
const batchReminding = ref(false)
const batchAuditHandoverSubmitting = ref(false)
const batchAuditHandoverToId = ref<string | number>('')
const batchAuditHandoverReason = ref('')
const batchAuditHandoverJudgement = ref('')
const batchAuditHandoverRisk = ref('')
const batchAuditHandoverError = ref('')
const auditHandoverFilters = reactive({
  keyword: '',
  status: '' as '' | 'PendingAudit',
  owner_org_team: '',
})
const auditHandoverStatusOptions: BaseSelectOption[] = [
  { label: '全部', value: '' },
  { label: '待审核', value: 'PendingAudit' },
]
const auditHandoverCandidates = ref<AuditHandoverCandidateItem[]>([])
const auditHandoverCandidateLoading = ref(false)
const auditHandoverCandidateError = ref('')
const auditHandoverCandidatePagination = reactive({
  page: 1,
  page_size: 100,
  total: 0,
})
const auditHandoverEntryEligibleCount = ref(0)
const auditHandoverEligibleCount = ref(0)
const auditHandoverSelectedLimit = ref(300)
const auditHandoverSelectionMode = ref<'explicit' | 'all_matching'>('explicit')
const auditHandoverSelectedCandidateIds = reactive(new Set<number>())
const batchAuditHandoverResultItems = ref<BatchAuditHandoverResultItem[]>([])
const refreshingList = ref(false)
const advancedFilterOpen = ref(false)
const filterDialog = ref<HTMLElement | null>(null)
useModalA11y(advancedFilterOpen, filterDialog, { onEsc: () => { advancedFilterOpen.value = false } })
const claimingTaskId = ref<string | null>(null)
const batchItemsModalTask = ref<Task | null>(null)
const batchItemsModalOpen = computed({
  get: () => batchItemsModalTask.value != null,
  set: (open: boolean) => {
    if (!open) batchItemsModalTask.value = null
  },
})
const batchModalItems = computed(() => batchSkuItems(batchItemsModalTask.value))
const jumpPage = ref<number | string>(page.value)
const {
  designers: batchDesignerOptions,
  loading: batchDesignersLoading,
  loadDesigners: loadBatchDesigners,
} = useDesignerOptions({
  includeEmpty: false,
  autoLoad: false,
  requiredActions: ['task.assign', 'task.assign.team', 'task.assign.department'],
})
const {
  assigneeOptions: batchAuditAssigneeOptions,
  loading: batchAuditAssigneesLoading,
  loadDesigners: loadBatchAuditAssignees,
} = useDesignerOptions({
  includeEmpty: false,
  autoLoad: false,
  workflowLane: 'audit',
  requiredActions: ['task.audit', 'task.audit.decision'],
})
const listActionError = ref('')
const listActionSuccess = ref('')
let listActionSuccessTimer: ReturnType<typeof setTimeout> | null = null
let listActionSeq = 0
const taskCardPointerState = {
  x: 0,
  y: 0,
  moved: false,
}

const canBatchAssign = computed(
  () =>
    can('task.assign') ||
    canAccessAction('task.assign.department') ||
    canAccessAction('task.assign.team'),
)
const canUseBatchAuditHandover = computed(() => can('task.audit') || can('task.audit.decision'))
const showAuditHandoverEntry = computed(
  () => canUseBatchAuditHandover.value && auditHandoverEntryEligibleCount.value > 0,
)

const selectedIds = reactive(new Set<string>())
const selectedTasks = computed(() => tasksStore.list.filter((task) => selectedIds.has(task.id)))
const maxArchiveBatch = 100
const oaAccess = useOAAccess()
const canBatchArchive = computed(() => oaEnabled && oaAccess.can('task.archive'))
const canArchiveSelection = computed(() =>
  !refreshingList.value && selectedIds.size > 0 && selectedIds.size <= maxArchiveBatch &&
  selectedIds.size === selectedTasks.value.length &&
  selectedTasks.value.every((task) => task.status === 'Completed' || task.status === 'Cancelled'),
)
const showBatchArchive = ref(false)
const batchArchiving = ref(false)
const batchArchiveError = ref('')

const currentUserIdForBatchAuditHandover = computed(() =>
  String(permissionsStore.currentUser?.id ?? '').trim(),
)
const batchAuditHandoverTasks = computed(() =>
  selectedTasks.value.filter((task) => {
    if (task.status !== 'PendingAudit') return false
    const currentUserId = currentUserIdForBatchAuditHandover.value
    if (!currentUserId) return false
    return String(task.currentHandlerId ?? '').trim() === currentUserId
  }),
)
function taskToAuditHandoverCandidate(task: Task): AuditHandoverCandidateItem | null {
  const taskID = Number.parseInt(String(task.id), 10)
  if (!Number.isSafeInteger(taskID) || taskID <= 0) return null
  const handlerIDRaw = String(task.currentHandlerId ?? '').trim()
  const handlerID = handlerIDRaw ? Number.parseInt(handlerIDRaw, 10) : null
  return {
    task_id: taskID,
    task_no: task.taskNo,
    sku_code: displaySku(task) || undefined,
    primary_sku_code: task.sku ?? undefined,
    product_name: taskCardTitle(task),
    task_status: task.status,
    owner_org_team: task.ownerOrgTeam || task.groupName || undefined,
    current_handler_id: Number.isSafeInteger(handlerID) ? handlerID : null,
    current_handler_name: task.currentHandlerName ?? undefined,
    updated_at: task.updatedAt,
  }
}
const auditHandoverPreviewCandidates = computed(() => {
  const merged = new Map<number, AuditHandoverCandidateItem>()
  for (const task of batchAuditHandoverTasks.value) {
    const item = taskToAuditHandoverCandidate(task)
    if (item) merged.set(item.task_id, item)
  }
  for (const item of auditHandoverCandidates.value) {
    merged.set(item.task_id, item)
  }
  return Array.from(merged.values())
})
const auditHandoverCandidateTotalPages = computed(() =>
  Math.max(1, Math.ceil(auditHandoverCandidatePagination.total / auditHandoverCandidatePagination.page_size)),
)
const auditHandoverSelectedCount = computed(() =>
  auditHandoverSelectionMode.value === 'all_matching'
    ? auditHandoverEligibleCount.value
    : auditHandoverSelectedCandidateIds.size,
)
const auditHandoverSelectedAssigneeName = computed(() => {
  const selectedValue = String(batchAuditHandoverToId.value ?? '').trim()
  if (!selectedValue) return ''
  const option = batchAuditAssigneeOptions.value.find((item) => String(item.value) === selectedValue)
  return option?.label ?? selectedValue
})
const auditHandoverSubmitConfirmText = computed(
  () =>
    `将交班 ${auditHandoverSelectedCount.value} 条任务给 ${auditHandoverSelectedAssigneeName.value || '接手审核人'}，接手人确认后才能继续审核`,
)
const auditHandoverCanSubmit = computed(
  () =>
    !batchAuditHandoverSubmitting.value &&
    !batchAuditAssigneesLoading.value &&
    auditHandoverSelectedCount.value > 0 &&
    auditHandoverSelectedCount.value <= auditHandoverSelectedLimit.value,
)
const batchAuditHandoverFailedResults = computed(() =>
  batchAuditHandoverResultItems.value.filter((item) => item.status === 'failed'),
)
const batchAuditHandoverResultSummary = computed(() => {
  const successCount = batchAuditHandoverResultItems.value.filter((item) => item.status === 'success').length
  const failureCount = batchAuditHandoverFailedResults.value.length
  return `已成功 ${successCount} 条，失败 ${failureCount} 条`
})

/** 后端 batch 接口要求 task_ids 为 JSON 数字数组 ([]int64)，不能为字符串 */
function selectedIdsAsNumericOrError(): number[] | null {
  const ids = Array.from(selectedIds)
  const nums = ids.map((id) => parseInt(id, 10))
  if (nums.some((n) => Number.isNaN(n))) {
    listActionError.value = '选择的任务无效，请刷新后重试'
    return null
  }
  return nums
}

const defaultTaskFilters: TaskListFilters = {
  personId: '',
  personRole: 'related',
  nodes: [],
  status: [],
  taskCategory: '',
  taskType: '',
  priority: '',
  creatorId: '',
  assigneeId: '',
  dateFrom: '',
  dateTo: '',
  overdueOnly: false,
  ownerDepartment: '',
  ownerOrgTeam: '',
}

/**
 * 主站保留历史已结束范围。OA 的“已归档”默认只展示 Archived：
 * - Archived: 严格归档
 * - Completed: 已结单
 * - Cancelled: 已取消
 */
const ARCHIVED_TAB_DEFAULT_STATUSES: ActiveTaskStatus[] = [
  'Completed',
  'Archived',
  'Cancelled',
]
function readListFilters(query: Record<string, unknown>): TaskListFilters {
  const personId = queryString(query.person_id)
  const status = parseStatusQuery(query.status)
  const nodes = queryString(query.nodes).split(',').filter(Boolean)
  if (!status.length && !nodes.length && !query.operational_bucket) {
    if (query.auditor_id || query.audit_state) status.push('PendingAudit')
    else if (processingNode(query.node)) status.push('InProgress')
  }
  return {
    ...defaultTaskFilters,
    personId,
    personRole: personId ? queryString(query.person_role) || 'related' : 'related',
    nodes, status,
    ownerDepartment: query.owner_department_id ? 'id:' + queryString(query.owner_department_id) : queryString(query.owner_department),
    ownerOrgTeam: query.owner_team_id ? 'id:' + queryString(query.owner_team_id) : queryString(query.owner_org_team),
    taskCategory: queryString(query.task_category),
    taskType: queryString(query.task_type),
    creatorId: queryString(query.creator_id),
    assigneeId: queryString(query.designer_id),
    priority: queryString(query.priority),
    dateFrom: queryString(query.date_from),
    dateTo: queryString(query.date_to),
    overdueOnly: parseOverdueQuery(query),
  }
}
const filters = ref<TaskListFilters>(readListFilters(route.query))
const filterOptions = useTaskFilterOptions(false, '全部', () => '', false)
watch(() => {
  const f = filters.value
  if (advancedFilterOpen.value) return 'open'
  return (f.personId || f.creatorId || f.assigneeId || f.ownerDepartment || f.ownerOrgTeam || route.query.auditor_id) ? 'labels' : ''
}, (needed) => {
  if (needed === 'open' || (needed && !filterOptions.participantOptions.value.length)) void filterOptions.loadFilterOptions()
}, { immediate: true })
function actorLabel(id: string) {
  return filterOptions.participantOptions.value.find(o => o.value === id)?.label || '#' + id
}
const quickKeyword = ref(searchKeyword.value)
const quickPriority = ref('')
function processingNode(value: unknown): ProcessingStage {
  return value === 'design' || value === 'retouch' ? value : ''
}
const processingStage = ref(processingNode(route.query.node))
const currentNode = computed(() => {
  const statuses = filters.value.status
  if (statuses.length === 0) return ['pending_audit','handover'].includes(operationalBucket.value) ? 'PendingAudit' : ''
  if (statuses.length !== 1) return null
  if (statuses[0] === 'InProgress') return processingStage.value || null
  return statuses[0]
})
function auditFiltersFromQuery(query: Record<string, unknown>) {
  const rawID = queryString(query.auditor_id)
  const id = /^[1-9]\d*$/.test(rawID) && Number.isSafeInteger(Number(rawID)) ? rawID : ''
  const state = queryString(query.audit_state) || (query.operational_bucket === 'handover' ? 'handover' : '')
  let progress: TaskAuditState | '' = ''
  if (id) progress = 'claimed'
  else if (state === 'unclaimed' || state === 'claimed' || state === 'handover') progress = state
  return { progress, id }
}
const reviewerName = ref('')
const drawerFilters = computed<TaskListFilters>(() => ({
  ...filters.value,
  priority: quickPriority.value,
  status: currentNode.value === 'PendingAudit' ? ['PendingAudit'] : filters.value.status,
}))
function refreshTaskCenter() {
  void refreshList(true)
}
const initialAudit = auditFiltersFromQuery(route.query)
const auditState = ref(initialAudit.progress)
const auditorId = ref(initialAudit.id)
function resetAuditFilters() {
  reviewerName.value = ''
  auditState.value = ''
  auditorId.value = ''
}
const quickPriorityOptions: BaseSelectOption[] = [
  { label: '全部优先级', value: '' },
  ...TASK_PRIORITY_OPTIONS,
]
type ActiveFilterKey = 'keyword' | 'operationalBucket' | 'auditState' | 'auditorId' | keyof TaskListFilters
const activeFilterChips = computed(() => {
  const chips: Array<{ key: ActiveFilterKey; label: string }> = []
  const f = filters.value
  if (operationalBucket.value) chips.push({ key: 'operationalBucket', label: `来自看板：${operationalBucketLabels[operationalBucket.value]}` })
  if (searchKeyword.value) chips.push({ key: 'keyword', label: `${nameOnly.value ? '名称' : '关键词'}：${searchKeyword.value}` })
  if (f.nodes?.length) chips.push({ key: 'status', label: '当前节点：' + f.nodes.map(k => preciseNodeLabels[k] || k).join('、') })
  if (f.personId) chips.push({ key: 'personId', label: actorLabel(f.personId) + ' · ' + (personRoles.find(o => o.value === f.personRole)?.label || '全部关联') })
  if (f.status.length) {
    const label = currentNode.value === 'design' || currentNode.value === 'retouch'
      ? taskNodeLabels[currentNode.value] : f.status.map(item => taskNodeLabels[item] || item).join('、')
    const auditLabel = currentNode.value === 'PendingAudit' && auditState.value
      ? auditProgressOptions.find(item => item.value === auditState.value)?.label : ''
    chips.push({ key: 'status', label: auditLabel ? (auditLabel === '待领取' ? '审核待领取' : auditLabel) : '当前节点：' + label })
  }
  if (currentNode.value === 'PendingAudit') {
    const state = auditProgressOptions.find(item => item.value === auditState.value)
    if (!f.status.length && state?.value && operationalBucket.value !== 'handover') chips.push({ key: 'auditState', label: state.label })
    if (auditorId.value) {
      const reviewer = tasksStore.list.find(t => String(t.currentHandlerId) === auditorId.value)?.currentHandlerName
      chips.push({ key: 'auditorId', label: '审核人：' + (reviewerName.value || reviewer || actorLabel(auditorId.value)) })
    }
  }
  if (f.taskCategory) chips.push({ key: 'taskCategory', label: `分组：${f.taskCategory === 'customization' ? '定制' : '常规'}` })
  if (f.taskType) chips.push({ key: 'taskType', label: `类型：${taskTypeOptions.find(item => item.value === f.taskType)?.label || f.taskType}` })
  if (f.priority) {
    const label = ({ normal: '普通', high: '加急', drawing: '出单画图' } as Record<string, string>)[f.priority] || f.priority
    chips.push({ key: 'priority', label: `优先级：${label}` })
  }
  if (f.ownerDepartment) chips.push({ key: 'ownerDepartment', label: `部门：${filterOptions.ownerDepartmentOptions.value.find(o => o.value === f.ownerDepartment)?.label || f.ownerDepartment}` })
  if (f.ownerOrgTeam) chips.push({ key: 'ownerOrgTeam', label: `团队：${filterOptions.ownerTeamOptions.value.find(o => o.value === f.ownerOrgTeam)?.label || f.ownerOrgTeam}` })
  if (f.creatorId) chips.push({ key: 'creatorId', label: '创建人：' + actorLabel(f.creatorId) })
  if (f.assigneeId) chips.push({ key: 'assigneeId', label: '设计师：' + actorLabel(f.assigneeId) })
  if (f.dateFrom || f.dateTo) chips.push({ key: 'dateFrom', label: `创建时间：${f.dateFrom || '不限'} 至 ${f.dateTo || '不限'}` })
  if (f.overdueOnly) chips.push({ key: 'overdueOnly', label: '仅逾期' })
  return chips
})

function applyNameScope() {
  searchKeyword.value = quickKeyword.value.trim()
  void refreshList(true)
}

function applyQuickFilters() {
  searchKeyword.value = quickKeyword.value.trim()
  filters.value = {
    ...filters.value,
    priority: quickPriority.value,
  }
  page.value = 1
  void refreshList(true)
}

function removeActiveFilter(key: ActiveFilterKey) {
  if (key === 'operationalBucket') {
    operationalBucket.value = ''
    if (currentNode.value !== 'PendingAudit') resetAuditFilters()
  }
  else if (key === 'auditorId') { auditorId.value = ''; reviewerName.value = '' }
  else if (key === 'auditState') {
    if (operationalBucket.value === 'handover') operationalBucket.value = ''
    resetAuditFilters()
  }
  else if (key === 'keyword') { searchKeyword.value = ''; quickKeyword.value = '' }
  else if (key === 'personId') filters.value = { ...filters.value, personId: '', personRole: 'related' }
  else if (key === 'status') {
    filters.value = { ...filters.value, status: [], nodes: [] }
    processingStage.value = ''
    resetAuditFilters()
  }
  else if (key === 'priority') { filters.value = { ...filters.value, priority: '' }; quickPriority.value = '' }
  else if (key === 'dateFrom' || key === 'dateTo') filters.value = { ...filters.value, dateFrom: '', dateTo: '' }
  else if (key === 'overdueOnly') filters.value = { ...filters.value, overdueOnly: false }
  else filters.value = { ...filters.value, [key]: '' }
  page.value = 1
  void refreshList(true)
}

function clearAllTaskFilters() {
  resetAuditFilters()
  processingStage.value = ''
  nameOnly.value = false
  searchKeyword.value = ''
  quickKeyword.value = ''
  quickPriority.value = ''
  operationalBucket.value = ''
  filters.value = { ...defaultTaskFilters }
  page.value = 1
  void refreshList(true)
}

const activeAdvancedFilterCount = computed(() => {
  const f = filters.value
  let count = 0
  if (operationalBucket.value) count += 1
  if (f.taskCategory) count += 1
  if (f.status.length || f.nodes?.length) count += 1
  if (f.personId) count += 1
  if (!f.status.length && operationalBucket.value !== 'handover' && currentNode.value === 'PendingAudit' && auditState.value) count += 1
  if (currentNode.value === 'PendingAudit' && auditorId.value) count += 1
  if (f.taskType) count += 1
  if (f.priority) count += 1
  if (f.ownerDepartment) count += 1
  if (f.ownerOrgTeam) count += 1
  if (f.creatorId) count += 1
  if (f.assigneeId) count += 1
  if (f.dateFrom || f.dateTo) count += 1
  if (f.overdueOnly) count += 1
  return count
})

if (typeof route.query.sort === 'string') {
  const raw = route.query.sort
  const direction = raw.startsWith('-') ? 'desc' : 'asc'
  const field = raw.startsWith('-') ? raw.slice(1) : raw
  const map: Record<string, typeof sortKey.value> = {
    task_no: 'taskNo',
    updated_at: 'updatedAt',
    created_at: 'createdAt',
    due_at: 'dueAt',
  }
  if (map[field]) {
    sortKey.value = map[field]
    sortOrder.value = direction
  }
}
quickPriority.value = filters.value.priority

function setTaskTab(tab: TaskListTab) {
  if (activeTab.value === tab) return
  resetAuditFilters()
  processingStage.value = ''
  operationalBucket.value = ''
  if (filters.value.status.length || filters.value.nodes?.length) {
    filters.value = { ...filters.value, status: [], nodes: [] }
  }
  if (tab === 'pool' && filters.value.taskCategory === 'customization') {
    const f = filters.value
    filters.value = { ...f, assigneeId: '', ...(f.personRole === 'designer' ? { personId: '', personRole: 'related' } : {}) }
  }
  activeTab.value = tab
}

function openTaskCenterTab(tab: TaskCenterTab) {
  if (tab === visibleTab.value) return
  if (tab === 'drafts') {
    if (peekId.value) closePeek()
    void router.push(taskCenterTabLocation(tab, route.query, activeTab.value, route.hash))
    return
  }
  if (!draftsSelected.value) {
    setTaskTab(tab)
    return
  }
  void router.push(taskCenterTabLocation(tab, route.query, activeTab.value, route.hash))
}

const drawerScopeHint = computed(() => {
  if (activeTab.value === 'mine') return '我的任务仅显示 2026 年 6 月 30 日起我创建或负责的未结束任务。查历史请选「全任务」。'
  if (operationalBucket.value) return '当前来自看板「' + operationalBucketLabels[operationalBucket.value] + '」。手动更换节点将退出看板范围。'
  if (['archived', 'terminated', 'pool'].includes(activeTab.value)) return '不限时按当前页签查询，手动选节点将替换默认状态。'
  return ''
})
const tabStatusScopeHint = computed(() => {
  if (!filters.value.status.length && !filters.value.nodes?.length) return ''
  if (activeTab.value === 'pool') {
    return '当前处于未指派任务页签，手动选择当前节点可能会替换页签默认范围。'
  }
  if (activeTab.value === 'archived' || activeTab.value === 'terminated') {
    return '当前页签默认限定特定状态范围，手动选择当前节点后将按所选状态筛选。'
  }
  return ''
})

function queryHasNonEmptyParam(query: Record<string, unknown>, key: string): boolean {
  if (!(key in query) || query[key] == null) return false
  return queryString(query[key]).trim() !== ''
}

function parseOverdueQuery(query: Record<string, unknown>): boolean {
  if (!queryHasNonEmptyParam(query, 'overdue')) return false
  const raw = queryString(query.overdue).trim().toLowerCase()
  return raw === 'true' || raw === '1'
}

function parseOperationalBucket(value: unknown): TaskOperationalBucket | '' {
  const raw = queryString(value).trim()
  return Object.prototype.hasOwnProperty.call(operationalBucketLabels, raw) ? raw as TaskOperationalBucket : ''
}

/** 方案 B：构建服务端分页 + 搜索参数 */
function buildListParams(opt?: { page?: number; append?: boolean }, preview?: { filters: TaskListFilters; keyword: string }): TaskListParams {
  const kw = preview?.keyword ?? searchKeyword.value.trim()
  const f = preview?.filters ?? filters.value
  const params: TaskListParams = {
    page: opt?.page ?? page.value,
    page_size: pageSize.value,
  }
  if (operationalBucket.value && !preview) params.operational_bucket = operationalBucket.value
  if (kw) params.keyword = kw
  if (kw && nameOnly.value) params.name_only = true
  if (activeTab.value === 'mine') params.filter = 'mine'
  if (activeTab.value === 'pool') {
    if (f.taskCategory === 'customization') {
      params.designer_empty = true
    } else {
      params.status = 'PendingAssign'
    }
  }
  if (activeTab.value === 'archived' && !f.status.length) {
    params.status = oaEnabled ? 'Archived' : ARCHIVED_TAB_DEFAULT_STATUSES.join(',')
  }
  if (activeTab.value === 'terminated') {
    const terminatedStatus = f.status.length ? expandTaskListStatusFilter(f.status).join(',') : 'Cancelled'
    params.status = terminatedStatus
  } else if (f.status.length) {
    params.status = expandTaskListStatusFilter(f.status).join(',')
  }
  if (f.taskType) {
    const map: Record<string, string> = {
      ORIGINAL_PRODUCT_DEV: 'original_product_development',
      NEW_PRODUCT_DEV: 'new_product_development',
      SKU_PLANNING: 'sku_planning',
      RETOUCH_TASK: 'retouch_task',
      CUSTOMER_CUSTOMIZATION: 'customer_customization',
      REGULAR_CUSTOMIZATION: 'regular_customization',
    }
    params.task_type = map[f.taskType] ?? f.taskType
  }
  if (f.nodes?.length) {
    delete params.status
    params.nodes = f.nodes.join(',')
  }
  if (!preview && currentNode.value === 'PendingAudit') {
    if (auditState.value) params.audit_state = auditState.value
    if (auditorId.value) params.auditor_id = auditorId.value
  }
  if (!preview && currentNode.value === 'retouch') params.task_type = 'retouch_task'
  if (!preview && currentNode.value === 'design' && !params.task_type) {
    params.task_type = 'original_product_development,new_product_development'
  }
  if (f.priority) params.priority = f.priority
  if (f.dateFrom) params.date_from = taskCreatedDateBoundary(f.dateFrom, 'from')
  if (f.dateTo) params.date_to = taskCreatedDateBoundary(f.dateTo, 'to')
  if (f.taskCategory === 'normal' || f.taskCategory === 'customization') {
    params.business_lane = f.taskCategory
  }
  const sortMap: Record<typeof sortKey.value, string> = {
    taskNo: 'task_no',
    updatedAt: 'updated_at',
    createdAt: 'created_at',
    dueAt: 'due_at',
  }
  params.sort = `${sortOrder.value === 'desc' ? '-' : ''}${sortMap[sortKey.value]}`
  if (f.creatorId) params.creator_id = f.creatorId
  if (f.assigneeId) params.designer_id = f.assigneeId
  if (f.personId) {
    params.person_id = f.personId
    params.person_role = f.personRole || 'related'
  }
  if (f.ownerDepartment?.startsWith('id:')) params.owner_department_id = f.ownerDepartment.slice(3)
  else if (f.ownerDepartment) params.owner_department = f.ownerDepartment
  if (f.ownerOrgTeam?.startsWith('id:')) params.owner_team_id = f.ownerOrgTeam.slice(3)
  else if (f.ownerOrgTeam) params.owner_org_team = f.ownerOrgTeam
  if (f.overdueOnly) params.overdue = true
  return params
}

// The drawer previews the counts before choosing a node, with the same
// non-node restrictions as the list. Pagination and sorting are irrelevant.
function previewNodeParams(filters: TaskListFilters, keyword: string, reviewer: string) {
  const params = buildListParams(undefined, { filters, keyword })
  for (const key of ['page', 'page_size', 'sort', 'nodes']) delete params[key]
  if (filters.nodes?.length || filters.status.length) delete params.status
  else if (operationalBucket.value && operationalBucket.value !== 'pending_audit' && operationalBucket.value !== 'handover') {
    params.operational_bucket = operationalBucket.value
  }
  if (reviewer) params.auditor_id = reviewer
  return params
}

function ownershipPrimary(task: Task): string {
  return getTaskOwnershipDisplay(task).primary
}

/** 服务端分页 + 搜索；筛选条件全部由后端生效，前端不再二次过滤。 */
const filteredList = computed(() => tasksStore.list)

function onFilterApply(nextFilters: TaskListFilters, nextKeyword: string, node: NodeFilters) {
  const audit = nextFilters.status.length === 1 && nextFilters.status[0] === 'PendingAudit'
  const fromAuditBucket = operationalBucket.value === 'pending_audit'
  if (operationalBucket.value === 'handover' && audit && node.progress === 'handover') nextFilters.status = []
  else if (fromAuditBucket && audit) nextFilters.status = []
  else if (fromAuditBucket || operationalBucket.value === 'handover' || nextFilters.nodes?.length || nextFilters.status.join() !== filters.value.status.join() || node.stage !== processingStage.value) {
    operationalBucket.value = ''
  }
  processingStage.value = node.stage
  auditState.value = audit ? node.progress : ''
  auditorId.value = audit ? node.reviewer : ''
  reviewerName.value = auditorId.value ? node.reviewerLabel || '' : ''
  filters.value = { ...defaultTaskFilters, ...nextFilters, personRole: nextFilters.personId ? nextFilters.personRole || 'related' : 'related' }
  searchKeyword.value = nextKeyword
  quickKeyword.value = nextKeyword
  quickPriority.value = nextFilters.priority
  advancedFilterOpen.value = false
  page.value = 1
  void refreshList(true)
}

function onFilterReset() {
  advancedFilterOpen.value = false
  clearAllTaskFilters()
}

/** 翻页模式：每页固定展示，不追加；total 来自 listTotal */
const totalPages = computed(() => Math.max(1, Math.ceil(tasksStore.listTotal / pageSize.value)))

const pagedList = computed(() => filteredList.value)
const taskView = ref<'table' | 'cards'>(route.query.view === 'cards' ? 'cards' : 'table')
const allPageSelected = computed(() => pagedList.value.length > 0 && pagedList.value.every((task) => selectedIds.has(task.id)))
const somePageSelected = computed(() => pagedList.value.some((task) => selectedIds.has(task.id)))
const peekPanel = ref<HTMLElement>()
const overlayMedia = oaEnabled ? window.matchMedia('(width < 1920px)') : undefined
const overlayPeek = ref(Boolean(overlayMedia?.matches))
function syncPeekMode() { overlayPeek.value = Boolean(overlayMedia?.matches) }
const peekActionError = ref('')
const peekCommittedId = ref('')
const inspectorAutoDismissed = ref(false)
let peekReturnFocus: HTMLElement | null = null
const peekId = ref('')
const peekIndex = computed(() => pagedList.value.findIndex((task) => task.id === peekId.value))
const peekTask = computed(() => pagedList.value[peekIndex.value])
const canClaimPeek = computed(() => Boolean(peekTask.value && peekTask.value.id !== peekCommittedId.value && canClaimTask(peekTask.value)))

const peekDetail = ref<{ design_requirement?: string; reference_file_refs?: ReferenceFileRef[] }>()
const peekFinals = ref<ResourceFile[]>([])
const peekLoading = ref(false)
const peekError = ref('')
const peekRequirement = computed(() => peekDetail.value?.design_requirement || peekTask.value?.designRequirement)
const peekReferences = computed(() => (peekDetail.value?.reference_file_refs ?? peekTask.value?.referenceFileRefs ?? []).filter((file) => file.thumbnail_url))
watch(peekId, async (id, _previous, onCleanup) => {
  peekDetail.value = undefined
  peekFinals.value = []
  peekError.value = ''
  peekActionError.value = ''
  peekLoading.value = Boolean(id)
  if (!id) return
  const controller = new AbortController()
  onCleanup(() => controller.abort())
  if (peekTask.value?.status === 'Completed') {
    void resourceGroupsApi.taskBundle(Number(id)).then((bundle) => {
      if (!controller.signal.aborted) {
        peekFinals.value = bundle.groups.flatMap((group) =>
          group.finalized_revision?.items.flatMap((item) => item.file?.preview_url ? [item.file] : []) ?? [],
        )
      }
    }).catch(() => { /* The available reference thumbnails still render. */ })
  }
  try {
    const { data } = await tasksApi.getById(id, controller.signal)
    if (!controller.signal.aborted) peekDetail.value = data?.data ?? data
  } catch {
    if (!controller.signal.aborted) peekError.value = '任务资料暂时无法读取，可打开完整详情重试。'
  } finally {
    if (!controller.signal.aborted) peekLoading.value = false
  }
})
const wideInspector = oaEnabled ? window.matchMedia('(min-width: 2300px)') : undefined
function syncDefaultPeek() {
  if (!oaEnabled || draftsSelected.value || tasksStore.loading || claimingTaskId.value || route.name !== 'TaskList') return
  if (!peekTask.value) peekId.value = ''
  if (!peekId.value && !inspectorAutoDismissed.value && wideInspector?.matches) {
    peekId.value = pagedList.value[0]?.id ?? ''
  }
}
watch(pagedList, syncDefaultPeek, { flush: 'post' })
watch(taskView, () => {
  if (overlayPeek.value && peekId.value) closePeek()
})
watch(peekPanel, (panel) => {
  if (panel instanceof HTMLDialogElement && !panel.open) panel.showModal()
}, { flush: 'post' })
// KeepAlive preserves filters and pagination. Refresh the results when
// returning from a task, including a claim, release or audit decision.
let returningToList = false
onActivated(() => {
  if (!returningToList) return
  returningToList = false
  void nextTick(() => {
    if (route.name !== 'TaskList' || draftsSelected.value) return
    if (!refreshingList.value) void refreshList(true, page.value)
    void loadAuditHandoverEntryCount()
  })
})
onDeactivated(() => {
  advancedFilterOpen.value = false
  returningToList = true
  if (peekPanel.value instanceof HTMLDialogElement && peekPanel.value.open) {
    peekPanel.value.close()
    peekId.value = ''
  }
})

function selectTaskPage() {
  const clear = allPageSelected.value
  for (const task of pagedList.value) {
    if (clear) selectedIds.delete(task.id)
    else selectedIds.add(task.id)
  }
}

function filterOverdue() {
  operationalBucket.value = ''
  const enable = !filters.value.overdueOnly
  if (enable && (activeTab.value === 'archived' || activeTab.value === 'terminated')) {
    setTaskTab('all')
    filters.value = { ...filters.value, overdueOnly: true }
    return
  }
  filters.value = { ...filters.value, overdueOnly: enable }
  page.value = 1
  void refreshList(true)
}

async function openPeek(task: Task) {
  if (claimingTaskId.value) return
  const activeElement = document.activeElement
  peekReturnFocus = taskCardsViewport.value?.contains(activeElement) ? activeElement as HTMLElement : null
  inspectorAutoDismissed.value = false
  peekId.value = task.id
  await nextTick()
  peekPanel.value?.focus({ preventScroll: true })
}

function openTaskRow(event: MouseEvent, task: Task) {
  if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
  if ((event.target as HTMLElement).closest('input,button,a') || hasActiveTextSelection()) return
  goDetail(task)
}

function closePeekFromBackdrop(event: MouseEvent) {
  const panel = peekPanel.value
  if (overlayPeek.value && event.target === panel && panel && event.clientX < panel.getBoundingClientRect().left) closePeek()
}

function closePeek() {
  if (claimingTaskId.value) return
  if (peekPanel.value instanceof HTMLDialogElement && peekPanel.value.open) peekPanel.value.close()
  inspectorAutoDismissed.value = true
  peekId.value = ''
  if (peekReturnFocus?.isConnected) peekReturnFocus.focus({ preventScroll: true })
  else taskCardsViewport.value?.focus({ preventScroll: true })
}

function stepPeek(offset: number) {
  if (claimingTaskId.value) return
  const task = pagedList.value[peekIndex.value + offset]
  if (!task) return
  peekId.value = task.id
  void nextTick(scrollPeekRow)
}

function scrollPeekRow() {
  const viewport = taskCardsViewport.value
  const row = Array.from(viewport?.querySelectorAll<HTMLElement>('[data-task-row]') ?? [])
    .find((element) => element.dataset.taskRow === peekId.value)
  row?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
}

function onPeekKeydown(event: KeyboardEvent) {
  if (!peekTask.value || event.defaultPrevented || advancedFilterOpen.value ||
      showBatchAssign.value || showBatchArchive.value || showBatchAuditHandover.value || batchItemsModalOpen.value) return
  if (event.key === 'Escape') {
    event.preventDefault()
    closePeek()
    return
  }
  if ((event.target as HTMLElement).closest('input,select,textarea,[contenteditable]')) return
  if (event.key === 'Enter' && event.target === peekPanel.value && canClaimPeek.value) {
    event.preventDefault()
    void claimTask(peekTask.value, true)
    return
  }
  if (event.key === 'ArrowUp' || event.key === 'ArrowDown') {
    event.preventDefault()
    stepPeek(event.key === 'ArrowUp' ? -1 : 1)
  }
}

function overdueLabel(task: Task) {
  if (!task.dueAt) return ''
  const hours = Math.floor((Date.now() - Date.parse(task.dueAt)) / 3600000)
  if (!Number.isFinite(hours) || hours < 1) return '已逾期'
  return hours >= 24 ? `逾期 ${Math.floor(hours / 24)} 天` : `逾期 ${hours} 小时`
}

// ── 批量选择 ────────────────────────────────────────────────────────────────
function toggleSelect(id: string) {
  if (selectedIds.has(id)) selectedIds.delete(id)
  else selectedIds.add(id)
}

function closeBatchArchive() {
  if (batchArchiving.value) return
  showBatchArchive.value = false
  batchArchiveError.value = ''
}

async function confirmBatchArchive() {
  if (!canBatchArchive.value || !canArchiveSelection.value || batchArchiving.value) return
  const taskIds = Array.from(selectedIds, Number)
  if (taskIds.some((id) => !Number.isSafeInteger(id) || id <= 0)) {
    batchArchiveError.value = '选择的任务无效，请刷新后重新选择'
    return
  }
  batchArchiving.value = true
  batchArchiveError.value = ''
  try {
    const result = await send<{ archived: number; already_archived: number }>('/oa-api/tasks/batch-archive', { task_ids: taskIds })
    showBatchArchive.value = false
    selectedIds.clear()
    await refreshList(true)
    const replay = result.already_archived > 0 ? `，另有 ${result.already_archived} 条此前已归档` : ''
    flashListActionSuccess(`已归档 ${result.archived} 条任务${replay}`)
  } catch (error) {
    const payload = (error as { responseData?: { error?: unknown } })?.responseData?.error
    batchArchiveError.value = typeof payload === 'string' ? payload : errorText(error)
  } finally {
    batchArchiving.value = false
  }
}

async function batchRemind() {
  if (selectedIds.size === 0) return
  const taskIds = selectedIdsAsNumericOrError()
  if (!taskIds) return
  batchReminding.value = true
  listActionError.value = ''
  try {
    await tasksApi.batchRemind({ task_ids: taskIds })
    selectedIds.clear()
    await refreshList(true)
  } catch (error) {
    listActionError.value = error instanceof Error ? error.message : '批量提醒失败，请稍后重试'
  } finally {
    batchReminding.value = false
  }
}

async function onBatchAssignConfirm(payload: { assigneeId: string; assigneeName: string }) {
  if (selectedIds.size === 0) return
  const taskIds = selectedIdsAsNumericOrError()
  if (!taskIds) return
  listActionError.value = ''
  try {
    await tasksApi.batchAssign({
      task_ids: taskIds,
      designer_id: parseInt(payload.assigneeId, 10),
      designer_name: payload.assigneeName,
    })
    showBatchAssign.value = false
    selectedIds.clear()
    await refreshList(true)
  } catch (error) {
    listActionError.value = formatTaskActionDenyMessage(error, '批量指派失败，请稍后重试')
  }
}

function resetBatchAuditHandoverForm() {
  batchAuditHandoverToId.value = ''
  batchAuditHandoverReason.value = ''
  batchAuditHandoverJudgement.value = ''
  batchAuditHandoverRisk.value = ''
  batchAuditHandoverError.value = ''
  batchAuditHandoverResultItems.value = []
}

function resetAuditHandoverSelection() {
  auditHandoverSelectionMode.value = 'explicit'
  auditHandoverSelectedCandidateIds.clear()
}

function buildAuditHandoverCandidateParams(page = auditHandoverCandidatePagination.page): AuditHandoverCandidateFilters {
  const params: AuditHandoverCandidateFilters = {
    page,
    page_size: auditHandoverCandidatePagination.page_size,
  }
  const keyword = auditHandoverFilters.keyword.trim()
  const ownerOrgTeam = auditHandoverFilters.owner_org_team.trim()
  if (keyword) params.keyword = keyword
  if (auditHandoverFilters.status) params.status = auditHandoverFilters.status
  if (ownerOrgTeam) params.owner_org_team = ownerOrgTeam
  return params
}

function buildAuditHandoverAllMatchingFilters(): AuditHandoverCandidateFilters {
  const params = buildAuditHandoverCandidateParams(1)
  delete params.page
  delete params.page_size
  return params
}

async function loadAuditHandoverEntryCount() {
  if (!canUseBatchAuditHandover.value) {
    auditHandoverEntryEligibleCount.value = 0
    return
  }
  try {
    const response = await tasksApi.listAuditHandoverCandidates({ page: 1, page_size: 1 })
    const data = response.data?.data
    auditHandoverEntryEligibleCount.value = Number(data?.eligible_count ?? 0)
    if (typeof data?.selected_limit === 'number') {
      auditHandoverSelectedLimit.value = data.selected_limit
    }
  } catch {
    auditHandoverEntryEligibleCount.value = 0
  }
}

async function loadAuditHandoverCandidates(options: { page?: number; resetSelection?: boolean } = {}) {
  if (!canUseBatchAuditHandover.value) return
  const nextPage = options.page ?? auditHandoverCandidatePagination.page
  auditHandoverCandidateLoading.value = true
  auditHandoverCandidateError.value = ''
  try {
    const response = await tasksApi.listAuditHandoverCandidates(buildAuditHandoverCandidateParams(nextPage))
    const data = response.data?.data
    if (!data) throw new Error('候选任务响应为空')
    auditHandoverCandidates.value = data.items ?? []
    auditHandoverCandidatePagination.page = data.pagination?.page ?? nextPage
    auditHandoverCandidatePagination.page_size = data.pagination?.page_size ?? auditHandoverCandidatePagination.page_size
    auditHandoverCandidatePagination.total = data.pagination?.total ?? data.eligible_count ?? 0
    auditHandoverEligibleCount.value = Number(data.eligible_count ?? 0)
    auditHandoverSelectedLimit.value = Number(data.selected_limit ?? auditHandoverSelectedLimit.value)
    if (options.resetSelection) resetAuditHandoverSelection()
  } catch (error) {
    auditHandoverCandidates.value = []
    auditHandoverCandidatePagination.total = 0
    auditHandoverEligibleCount.value = 0
    auditHandoverCandidateError.value = formatTaskActionDenyMessage(error, '读取可交班任务失败')
  } finally {
    auditHandoverCandidateLoading.value = false
  }
}

function applySelectedTasksToAuditHandoverSelection() {
  resetAuditHandoverSelection()
  for (const task of batchAuditHandoverTasks.value) {
    const taskID = Number.parseInt(String(task.id), 10)
    if (Number.isSafeInteger(taskID) && taskID > 0) {
      auditHandoverSelectedCandidateIds.add(taskID)
    }
  }
}

async function openAuditHandoverCenter(options: { preselectSelected?: boolean } = {}) {
  listActionError.value = ''
  if (options.preselectSelected && batchAuditHandoverTasks.value.length === 0) {
    listActionError.value = '请选择本人当前处理的常规待审核任务后再批量交班'
    return
  }
  resetBatchAuditHandoverForm()
  if (options.preselectSelected) applySelectedTasksToAuditHandoverSelection()
  else resetAuditHandoverSelection()
  showBatchAuditHandover.value = true
  if (batchAuditAssigneeOptions.value.length === 0) {
    void loadBatchAuditAssignees()
  }
  await loadAuditHandoverCandidates({ page: 1, resetSelection: !options.preselectSelected })
}

function openBatchAuditHandover() {
  void openAuditHandoverCenter({ preselectSelected: true })
}

function closeBatchAuditHandover() {
  if (batchAuditHandoverSubmitting.value) return
  showBatchAuditHandover.value = false
  batchAuditHandoverError.value = ''
  void loadAuditHandoverEntryCount()
}

function isAuditHandoverCandidateSelected(taskID: number): boolean {
  if (auditHandoverSelectionMode.value === 'all_matching') return true
  return auditHandoverSelectedCandidateIds.has(taskID)
}

function toggleAuditHandoverCandidate(taskID: number) {
  auditHandoverSelectionMode.value = 'explicit'
  if (auditHandoverSelectedCandidateIds.has(taskID)) auditHandoverSelectedCandidateIds.delete(taskID)
  else auditHandoverSelectedCandidateIds.add(taskID)
}

function selectAllAuditHandoverMatching() {
  if (auditHandoverEligibleCount.value <= 0) return
  auditHandoverSelectionMode.value = 'all_matching'
  auditHandoverSelectedCandidateIds.clear()
}

function selectAuditHandoverCurrentPage() {
  auditHandoverSelectionMode.value = 'explicit'
  auditHandoverSelectedCandidateIds.clear()
  for (const candidate of auditHandoverPreviewCandidates.value) {
    auditHandoverSelectedCandidateIds.add(candidate.task_id)
  }
}

function clearAuditHandoverSelection() {
  resetAuditHandoverSelection()
}

function applyAuditHandoverFilters() {
  void loadAuditHandoverCandidates({ page: 1, resetSelection: true })
}

function resetAuditHandoverFilters() {
  auditHandoverFilters.keyword = ''
  auditHandoverFilters.status = ''
  auditHandoverFilters.owner_org_team = ''
  void loadAuditHandoverCandidates({ page: 1, resetSelection: true })
}

function goAuditHandoverCandidatePage(nextPage: number) {
  const bounded = Math.min(Math.max(1, nextPage), auditHandoverCandidateTotalPages.value)
  if (bounded === auditHandoverCandidatePagination.page) return
  void loadAuditHandoverCandidates({ page: bounded })
}

function formatAuditHandoverCandidateStatus(status: string): string {
  if (status === 'PendingAudit') return '待审核'
  return status || '-'
}

async function submitBatchAuditHandover() {
  if (batchAuditHandoverSubmitting.value) return
  const toAuditorID = Number.parseInt(String(batchAuditHandoverToId.value), 10)
  if (!Number.isSafeInteger(toAuditorID) || toAuditorID <= 0) {
    batchAuditHandoverError.value = '请选择接手审核人'
    return
  }
  const currentUserId = currentUserIdForBatchAuditHandover.value
  if (currentUserId && String(toAuditorID) === currentUserId) {
    batchAuditHandoverError.value = '接手人不能与当前审核人相同'
    return
  }
  const reason = batchAuditHandoverReason.value.trim()
  if (!reason) {
    batchAuditHandoverError.value = '请填写原因'
    return
  }
  if (auditHandoverSelectedCount.value <= 0) {
    batchAuditHandoverError.value = '请选择要交班的任务'
    return
  }
  if (auditHandoverSelectedCount.value > auditHandoverSelectedLimit.value) {
    batchAuditHandoverError.value = `单次最多交班 ${auditHandoverSelectedLimit.value} 条，请缩小筛选范围`
    return
  }

  batchAuditHandoverSubmitting.value = true
  batchAuditHandoverError.value = ''
  batchAuditHandoverResultItems.value = []
  listActionError.value = ''
  const payload: BatchAuditHandoverPayload = {
    mode: auditHandoverSelectionMode.value,
    task_ids: auditHandoverSelectionMode.value === 'explicit'
      ? Array.from(auditHandoverSelectedCandidateIds)
      : undefined,
    filters: auditHandoverSelectionMode.value === 'all_matching'
      ? buildAuditHandoverAllMatchingFilters()
      : undefined,
    to_auditor_id: toAuditorID,
    reason,
    current_judgement: batchAuditHandoverJudgement.value.trim(),
    risk_remark: batchAuditHandoverRisk.value.trim(),
  }
  try {
    const response = await tasksApi.batchAuditHandover(payload)
    const data = response.data?.data
    const results = data?.results ?? []
    batchAuditHandoverResultItems.value = results
    for (const result of results) {
      if (result.status === 'success') {
        selectedIds.delete(String(result.task_id))
        auditHandoverSelectedCandidateIds.delete(result.task_id)
      }
    }
    const successCount = Number(data?.success_count ?? results.filter((item) => item.status === 'success').length)
    const failureCount = Number(data?.failure_count ?? results.filter((item) => item.status === 'failed').length)
    if (successCount > 0) {
      await refreshList(true)
      await loadAuditHandoverCandidates({ page: auditHandoverCandidatePagination.page, resetSelection: false })
      await loadAuditHandoverEntryCount()
      flashListActionSuccess(`已发起 ${successCount} 条审核交班`)
    }
    if (failureCount > 0) {
      batchAuditHandoverError.value = successCount > 0
        ? `已发起 ${successCount} 条，另有 ${failureCount} 条失败`
        : '审核交班失败，请检查失败明细'
    }
  } catch (error) {
    batchAuditHandoverError.value = formatTaskActionDenyMessage(
      error,
      '批量审核交班失败，请检查筛选条件和接手人',
    )
  } finally {
    batchAuditHandoverSubmitting.value = false
  }
}

// ── 工具函数 ────────────────────────────────────────────────────────────────
function isOverdue(task: Task): boolean {
  return checkOverdue(task.dueAt, isDoneStatus(task))
}

function isCustomizationTask(task: Task): boolean {
  const lane = String(task.businessLane ?? '').trim().toLowerCase()
  return task.customizationRequired === true || lane === 'customization'
}

function taskCategoryLabel(task: Task): string {
  return isCustomizationTask(task) ? '定制任务' : '常规任务'
}

/**
 * 分类胶囊已展示「常规任务 / 定制任务」时，不再叠加同语义的 WorkflowLaneTag（常规 / 定制），避免顶部拥挤。
 * 若业务标记为定制但 lane 仍为 normal 等不一致情形，仍保留短标签以免丢失信息。
 */
function shouldShowWorkflowLaneTagOnCard(task: Task): boolean {
  const lane = String(task.businessLane ?? '').trim().toLowerCase()
  if (lane !== 'normal' && lane !== 'customization') return false

  const categoryIsCustomization = isCustomizationTask(task)

  if (categoryIsCustomization && lane === 'customization') return false
  if (!categoryIsCustomization && lane === 'normal') return false
  return true
}

function isRetouchTask(task: Task): boolean {
  const type = task.businessType ?? task.taskType
  return type === 'RETOUCH_TASK'
}

function normalizeCardText(value: unknown): string {
  return String(value ?? '').trim()
}

function batchSkuItems(task: Task | null | undefined): TaskSkuItem[] {
  return Array.isArray(task?.skuItems) ? task.skuItems.filter(Boolean) : []
}

function batchItemCount(task: Task): number {
  const apiCount =
    typeof task.batchItemCount === 'number' && Number.isFinite(task.batchItemCount)
      ? task.batchItemCount
      : 0
  return Math.max(apiCount, batchSkuItems(task).length, task.isBatchTask === true ? 1 : 0)
}

function isBatchCard(task: Task): boolean {
  return task.isBatchTask === true || batchItemCount(task) > 1
}

function batchItemDisplayName(item: TaskSkuItem | null | undefined): string {
  if (!item) return ''
  return (
    normalizeCardText(item.productNameSnapshot) ||
    normalizeCardText(item.productShortName) ||
    normalizeCardText(item.designRequirement) ||
    normalizeCardText(item.skuCode)
  )
}

function batchItemSubText(item: TaskSkuItem | null | undefined): string {
  if (!item) return ''
  const design = normalizeCardText(item.designRequirement)
  const shortName = normalizeCardText(item.productShortName)
  const main = batchItemDisplayName(item)
  if (design && design !== main) return design
  if (shortName && shortName !== main) return shortName
  return ''
}

function batchItemSummary(item: TaskSkuItem): string {
  const name = batchItemDisplayName(item) || `子项 ${item.sequenceNo ?? ''}`.trim()
  const sub = batchItemSubText(item)
  return sub ? `${name} · ${sub}` : name
}

function batchItemKey(item: TaskSkuItem, index: number): string {
  return `${item.id ?? item.skuCode ?? item.sequenceNo ?? index}-${index}`
}

const previewTerms = computed(() => searchKeyword.value.trim().toLowerCase().split(/\s+/u).filter(Boolean))

function matchingPreviewText(item: TaskSkuItem): string {
  const terms = previewTerms.value
  if (!terms.length) return ''
  const fields = [item.productNameSnapshot, item.productShortName]
  if (!nameOnly.value) fields.push(item.skuCode, item.designRequirement)
  return fields.find(text => text && terms.every(term => text.toLowerCase().includes(term))) || ''
}

function taskCardBatchPreview(task: Task) {
  const items = batchSkuItems(task)
  const indices: number[] = []
  if (previewTerms.value.length) {
    for (let i = 0; i < items.length && indices.length < 2; i++) {
      if (matchingPreviewText(items[i]!)) indices.push(i)
    }
  }
  for (let i = 0; i < items.length && indices.length < 2; i++) {
    if (!indices.includes(i)) indices.push(i)
  }
  return indices.map(index => {
    const item = items[index]!
    const match = matchingPreviewText(item)
    return {
      key: batchItemKey(item, index),
      seq: item.sequenceNo ?? index + 1,
      skuCode: normalizeCardText(item.skuCode),
      summary: match && match !== item.skuCode ? match : batchItemSummary(item),
      matched: Boolean(match),
    }
  })
}

function taskCardTitle(task: Task): string {
  const taskName = normalizeCardText(task.productName)
  if (!isBatchCard(task)) return taskName || task.taskNo
  return taskName || batchItemDisplayName(batchSkuItems(task)[0]) || task.taskNo
}

function filingStatusOfItem(item: TaskSkuItem): string {
  return normalizeCardText(item.erp_sync_status || item.filing_status).toLowerCase()
}

function batchSkuSummary(task: Task): string {
  const items = batchSkuItems(task)
  const count = batchItemCount(task)
  const filed = items.filter((item) => filingStatusOfItem(item) === 'filed').length
  const failed = items.filter((item) => filingStatusOfItem(item) === 'filing_failed').length
  if (filed > 0 || failed > 0) {
    return `${count}个SKU · 已同步${filed} · 失败${failed}`
  }
  const firstSku = items.map((item) => normalizeCardText(item.skuCode)).find(Boolean)
  return firstSku ? `${count}个SKU · ${firstSku}等` : `${count}个SKU`
}

function displaySku(task: Task): string {
  if (isBatchCard(task)) return batchSkuSummary(task)
  return task.primarySkuCode ?? task.sku ?? '-'
}

function openBatchItemsModal(task: Task) {
  batchItemsModalTask.value = task
}

function canCopyTaskField(value: string | null | undefined): boolean {
  const text = String(value ?? '').trim()
  return text !== '' && text !== '-' && text !== '—'
}

async function writeClipboardText(text: string): Promise<void> {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text)
    return
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.setAttribute('readonly', 'true')
  textarea.style.position = 'fixed'
  textarea.style.left = '-9999px'
  textarea.style.top = '0'
  document.body.appendChild(textarea)
  textarea.select()
  try {
    const ok = document.execCommand('copy')
    if (!ok) throw new Error('copy command failed')
  } finally {
    document.body.removeChild(textarea)
  }
}

function flashListActionSuccess(message: string) {
  if (listActionSuccessTimer) {
    clearTimeout(listActionSuccessTimer)
    listActionSuccessTimer = null
  }
  listActionSuccess.value = message
  listActionSuccessTimer = setTimeout(() => {
    listActionSuccess.value = ''
    listActionSuccessTimer = null
  }, 1800)
}

async function copyTaskCardText(value: string | null | undefined, label: string) {
  const text = String(value ?? '').trim()
  if (!canCopyTaskField(text)) return
  listActionError.value = ''
  try {
    await writeClipboardText(text)
    flashListActionSuccess(`已复制${label}`)
  } catch {
    listActionError.value = `复制${label}失败，请手动选择复制`
  }
}

function onTaskCardPointerDown(event: PointerEvent) {
  taskCardPointerState.x = event.clientX
  taskCardPointerState.y = event.clientY
  taskCardPointerState.moved = false
}

function onTaskCardPointerMove(event: PointerEvent) {
  if (taskCardPointerState.moved) return
  const dx = Math.abs(event.clientX - taskCardPointerState.x)
  const dy = Math.abs(event.clientY - taskCardPointerState.y)
  taskCardPointerState.moved = dx > 4 || dy > 4
}

function hasActiveTextSelection(): boolean {
  const selected = window.getSelection?.()?.toString().trim()
  return Boolean(selected)
}

function shouldIgnoreTaskCardClick(event: MouseEvent): boolean {
  if (taskCardPointerState.moved || hasActiveTextSelection()) return true
  const target = event.target instanceof HTMLElement ? event.target : null
  return Boolean(
    target?.closest(
      'button,a,input,label,select,textarea,[role="button"],[contenteditable="true"],[data-card-no-nav="true"]',
    ),
  )
}

function onTaskCardClick(event: MouseEvent, task: Task) {
  if (shouldIgnoreTaskCardClick(event)) return
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return
  goDetail(task)
}

function canClaimTask(task: Task): boolean {
  return canClaimTaskFromCenter(task, can('task.design.submit'))
}

async function claimTask(task: Task, advance = false) {
  if (!canClaimTask(task) || claimingTaskId.value) return
  claimingTaskId.value = task.id
  listActionError.value = ''
  peekActionError.value = ''
  const beforeIds = advance ? pagedList.value.slice(0, peekIndex.value).map((item) => item.id) : []
  const nextIds = advance ? pagedList.value.slice(peekIndex.value + 1).map((item) => item.id) : []
  const claimPage = page.value
  let assigned = false
  try {
    const me = permissionsStore.currentUser
    if (!me) return
    const currentUserId = Number.parseInt(String(me.id ?? ''), 10)
    if (Number.isNaN(currentUserId)) {
      const message = '当前账号信息异常，无法接单，请重新登录后重试'
      if (advance) peekActionError.value = message
      else listActionError.value = message
      return
    }
    await tasksApi.assign(task.id, {
      designer_id: currentUserId,
      designer_name: me.name,
    })
    assigned = true
    if (!advance) {
      await router.push(detailLocation(task))
      return
    }
    peekCommittedId.value = task.id
    if (route.name !== 'TaskList' || claimPage !== page.value) return
    await tasksStore.loadTaskListForView(buildListParams())
    if (route.name !== 'TaskList' || claimPage !== page.value) return
    const next = pagedList.value.find((item) => nextIds.includes(item.id) && canClaimTask(item))
      ?? pagedList.value.find((item) => item.id !== task.id && !beforeIds.includes(item.id) && canClaimTask(item))
    peekId.value = next?.id ?? ''
    if (!next) inspectorAutoDismissed.value = true
    flashListActionSuccess(next ? '已接单' : '已接单；本页没有下一条可接任务')
    await nextTick()
    if (next) {
      peekPanel.value?.focus({ preventScroll: true })
      scrollPeekRow()
    } else {
      taskCardsViewport.value?.focus({ preventScroll: true })
    }
  } catch (error) {
    if (advance && assigned) {
      peekActionError.value = '已接单，但列表刷新失败。请刷新列表后继续处理。'
      return
    }
    const message = formatTaskActionDenyMessage(
      error,
      '任务已被他人接单，请刷新列表后重试',
    )
    if (advance) peekActionError.value = message
    else {
      await refreshList(true)
      listActionError.value = message
    }
  } finally {
    claimingTaskId.value = null
  }
}

function formatDate(iso: string): string {
  return oaEnabled ? formatDateBeijing(iso).replace(/\//g, '-') : formatTaskDueAtDisplay(iso)
}

function goCreate() {
  if (!can('task.create')) return
  void router.push({ name: 'TaskCreate', query: oaEnabled ? { taskFrom: route.fullPath } : undefined })
}

function detailLocation(task: Task) {
  return taskDetailLocation(task.id, route.fullPath)
}

function goDetail(task: Task) {
  void router.push(detailLocation(task))
}

/** 翻页：请求指定页并替换列表（不追加） */
async function goToPage(p: number) {
  const maxP = Math.max(1, totalPages.value)
  const targetPage = Math.min(maxP, Math.max(1, p))
  if (targetPage === page.value && tasksStore.list.length > 0) return
  page.value = targetPage
  const seq = ++listActionSeq
  refreshingList.value = true
  listActionError.value = ''
  try {
    await tasksStore.loadTaskListForView(buildListParams({ page: targetPage }))
  } catch (error) {
    if (seq === listActionSeq) {
      listActionError.value = error instanceof Error ? error.message : '加载失败'
    }
  } finally {
    if (seq === listActionSeq) {
      refreshingList.value = false
    }
  }
}

function jumpToPage() {
  const targetPage = Number(jumpPage.value)
  if (!Number.isFinite(targetPage)) {
    jumpPage.value = page.value
    return
  }
  void goToPage(Math.trunc(targetPage))
}

/** 方案 B：服务端分页 + 搜索，统一走 loadTaskListForView */
async function refreshList(_force?: boolean, requestedPage = 1) {
  if (draftsSelected.value) return
  const seq = ++listActionSeq
  refreshingList.value = true
  listActionError.value = ''
  try {
    page.value = requestedPage
    await tasksStore.loadTaskListForView(buildListParams({ page: requestedPage }))
    if (seq === listActionSeq && requestedPage > totalPages.value) {
      page.value = totalPages.value
      await tasksStore.loadTaskListForView(buildListParams({ page: page.value }))
    }
  } catch (error) {
    if (seq === listActionSeq) {
      listActionError.value = error instanceof Error ? error.message : '刷新任务列表失败'
    }
  } finally {
    if (seq === listActionSeq) {
      refreshingList.value = false
    }
  }
}

onMounted(async () => {
  wideInspector?.addEventListener('change', syncDefaultPeek)
  overlayMedia?.addEventListener('change', syncPeekMode)
  await refreshList(true, page.value)
  if (!draftsSelected.value) await loadAuditHandoverEntryCount()
})

onBeforeUnmount(() => {
  wideInspector?.removeEventListener('change', syncDefaultPeek)
  overlayMedia?.removeEventListener('change', syncPeekMode)
  listActionSeq += 1
  if (listActionSuccessTimer) clearTimeout(listActionSuccessTimer)
})

watch(showBatchAssign, (open) => {
  if (open && batchDesignerOptions.value.length === 0) loadBatchDesigners()
})

watch(
  canUseBatchAuditHandover,
  (allowed) => {
    if (allowed) void loadAuditHandoverEntryCount()
    else auditHandoverEntryEligibleCount.value = 0
  },
  { immediate: true },
)

watch(
  pageSize,
  () => {
    if (restoringListQuery) return
    page.value = 1
    refreshList(true)
  },
)

watch(page, (value) => {
  jumpPage.value = value
})
watch([page, pageSize, searchKeyword, activeTab, sortKey, sortOrder], () => {
  if (taskCardsViewport.value) taskCardsViewport.value.scrollTop = 0
}, { flush: 'post' })
watch([sortKey, sortOrder], () => {
  if (restoringListQuery) return
  refreshList(true)
})

watch(activeTab, () => {
  if (restoringListQuery) return
  page.value = 1
  refreshList(true)
})

watch(
  () => [filters.value, searchKeyword.value, nameOnly.value, processingStage.value, auditState.value, auditorId.value, activeTab.value, sortKey.value, sortOrder.value, operationalBucket.value, page.value, pageSize.value, taskView.value] as const,
  () => {
    if (route.name !== 'TaskList' || draftsSelected.value || restoringListQuery) return
    const q = { ...route.query } as Record<string, string | string[] | undefined>
    const kw = searchKeyword.value.trim()
    if (nameOnly.value) q.name_only = 'true'
    else delete q.name_only
    if (kw) q.q = kw
    else delete q.q
    if (activeTab.value !== 'all') q.tab = activeTab.value
    else delete q.tab
    if (operationalBucket.value) q.operational_bucket = operationalBucket.value
    else delete q.operational_bucket
    if (currentNode.value === 'design' || currentNode.value === 'retouch') q.node = currentNode.value
    else delete q.node
    if (currentNode.value === 'PendingAudit' && auditState.value) q.audit_state = auditState.value
    else delete q.audit_state
    if (currentNode.value === 'PendingAudit' && auditorId.value) q.auditor_id = auditorId.value
    else delete q.auditor_id
    if (filters.value.status.length) q.status = filters.value.status.join(',')
    else delete q.status
    const f = filters.value
    if (f.nodes?.length) q.nodes = f.nodes.join(',')
    else delete q.nodes
    if (f.personId) {
      q.person_id = f.personId
      q.person_role = f.personRole || 'related'
    } else {
      delete q.person_id
      delete q.person_role
    }
    delete q.owner_department
    delete q.owner_department_id
    delete q.owner_org_team
    delete q.owner_team_id
    if (f.ownerDepartment?.startsWith('id:')) q.owner_department_id = f.ownerDepartment.slice(3)
    else if (f.ownerDepartment) q.owner_department = f.ownerDepartment
    if (f.ownerOrgTeam?.startsWith('id:')) q.owner_team_id = f.ownerOrgTeam.slice(3)
    else if (f.ownerOrgTeam) q.owner_org_team = f.ownerOrgTeam
    if (filters.value.taskCategory) q.task_category = filters.value.taskCategory
    else delete q.task_category
    if (filters.value.taskType) q.task_type = filters.value.taskType
    else delete q.task_type
    if (filters.value.creatorId) q.creator_id = filters.value.creatorId
    else delete q.creator_id
    if (filters.value.assigneeId) q.designer_id = filters.value.assigneeId
    else delete q.designer_id
    if (filters.value.priority) q.priority = filters.value.priority
    else delete q.priority
    if (filters.value.dateFrom) q.date_from = filters.value.dateFrom
    else delete q.date_from
    if (filters.value.dateTo) q.date_to = filters.value.dateTo
    else delete q.date_to
    if (filters.value.overdueOnly) q.overdue = 'true'
    else delete q.overdue
    const sortMap: Record<typeof sortKey.value, string> = {
      taskNo: 'task_no',
      updatedAt: 'updated_at',
      createdAt: 'created_at',
      dueAt: 'due_at',
    }
    q.sort = `${sortOrder.value === 'desc' ? '-' : ''}${sortMap[sortKey.value]}`
    if (page.value > 1) q.page = String(page.value)
    else delete q.page
    if (pageSize.value !== 20) q.page_size = String(pageSize.value)
    else delete q.page_size
    if (oaEnabled && taskView.value === 'cards') q.view = 'cards'
    else delete q.view
    router.replace({ path: route.path, query: q })
  },
  { deep: true },
)

watch(
  () => route.query,
  (query, previousQuery) => {
    if (route.name !== 'TaskList') return
    restoringListQuery = true
    void nextTick(() => { restoringListQuery = false })
    const nextTab = listTabFromQuery(query, canUseDrafts.value)
    const nextOperationalBucket = parseOperationalBucket(query.operational_bucket)
    const nextFilters = readListFilters(query)
    const nextKeyword = queryString(query.q)
    let changed = false
    const nextAudit = auditFiltersFromQuery(query)
    if (auditState.value !== nextAudit.progress || auditorId.value !== nextAudit.id) {
      reviewerName.value = ''
      auditState.value = nextAudit.progress
      auditorId.value = nextAudit.id
      changed = true
    }
    const nextStage = processingNode(query.node)
    if (processingStage.value !== nextStage) {
      processingStage.value = nextStage
      changed = true
    }
    if (activeTab.value !== nextTab) {
      activeTab.value = nextTab
      changed = true
    }
    if (operationalBucket.value !== nextOperationalBucket) {
      operationalBucket.value = nextOperationalBucket
      changed = true
    }
    const nextNameOnly = query.name_only === 'true'
    if (nameOnly.value !== nextNameOnly) {
      nameOnly.value = nextNameOnly
      changed = true
    }
    if (searchKeyword.value !== nextKeyword) {
      searchKeyword.value = nextKeyword
      quickKeyword.value = nextKeyword
      changed = true
    }
    if (typeof query.sort === 'string') {
      const direction = query.sort.startsWith('-') ? 'desc' : 'asc'
      const field = query.sort.startsWith('-') ? query.sort.slice(1) : query.sort
      const sortMap: Record<string, typeof sortKey.value> = {
        task_no: 'taskNo',
        updated_at: 'updatedAt',
        created_at: 'createdAt',
        due_at: 'dueAt',
      }
      if (sortMap[field] && (sortKey.value !== sortMap[field] || sortOrder.value !== direction)) {
        sortKey.value = sortMap[field]
        sortOrder.value = direction
        changed = true
      }
    } else if (sortKey.value !== 'updatedAt' || sortOrder.value !== 'desc') {
      sortKey.value = 'updatedAt'
      sortOrder.value = 'desc'
      changed = true
    }
    if (JSON.stringify(filters.value) !== JSON.stringify(nextFilters)) {
      filters.value = nextFilters
      quickPriority.value = nextFilters.priority
      changed = true
    }
    if (oaEnabled) {
      const nextPage = queryPage(query.page)
      const nextSize = queryPageSize(query.page_size)
      taskView.value = query.view === 'cards' ? 'cards' : 'table'
      if (pageSize.value !== nextSize || page.value !== nextPage) changed = true
      pageSize.value = nextSize
      if (!draftsSelected.value && (changed || previousQuery.tab === 'drafts')) {
        void refreshList(true, nextPage)
        if (previousQuery.tab === 'drafts') void loadAuditHandoverEntryCount()
      }
    } else {
      const nextPage = queryPage(query.page)
      const nextSize = queryPageSize(query.page_size)
      if (changed || page.value !== nextPage || pageSize.value !== nextSize) {
        pageSize.value = nextSize
        void refreshList(true, nextPage)
      }
    }
  },
)

watch(totalPages, (value) => {
  if (!draftsSelected.value && page.value > value) page.value = value
})
</script>

<style scoped>
.task-placeholder {
  position: relative;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  height: 220px;
  background: rgb(var(--yb-surface));
  border: 1px solid rgb(var(--yb-border));
  border-radius: 13px;
  padding: 10px 13px 12px 15px;
}
.task-placeholder::before {
  content: '';
  position: absolute;
  inset: 10px auto 10px 0;
  width: 3px;
  background: rgb(var(--yb-border));
  border-radius: 3px;
}
.placeholder-line { display: flex; gap: 10px; align-items: center; }
.placeholder-dates {
  justify-content: space-between;
  border-top: 1px solid rgb(var(--yb-border));
  padding-top: 10px;
}
@media (prefers-reduced-motion: no-preference) {
  .task-placeholder {
    animation: task-placeholder-pulse 1.1s ease-in-out 180ms infinite alternate;
  }
}
@keyframes task-placeholder-pulse { to { opacity: .68; } }

.task-list-view {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  min-height: 100dvh;
  padding-bottom: 2rem;
}
.header-card {
  background: rgb(var(--yb-surface) / 0.98);
  border: 1px solid rgb(var(--yb-surface) / 0.6);
  border-radius: 1rem;
  box-shadow: 0 4px 24px -4px rgb(var(--yb-shadow-stone) / 0.06);
  padding: 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.filter-bar-wrap {
  border-top: 1px solid rgb(var(--yb-legacy-border));
  padding-top: 0.5rem;
  margin-top: 0.25rem;
}
.tab-status-scope-hint {
  margin: 0;
  font-size: 0.6875rem;
  line-height: 1.4;
  color: var(--tc-muted);
}
.task-tabs,
.task-category-switch {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
  flex-wrap: wrap;
}
.task-category-switch {
  border-top: 1px solid rgb(var(--yb-legacy-border));
  padding-top: 0.75rem;
}
.task-tab-active,
.task-category-active {
  font-weight: 700;
}
.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.page-header-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.page-title {
  margin: 0;
  font-size: 1.5rem;
  font-weight: 800;
  font-family: var(--yb-font-display);
  color: rgb(var(--yb-legacy-text));
}
.toolbar {
  display: flex;
  align-items: center;
  gap: 1rem;
}
.search-input {
  flex-shrink: 0;
}
/* 批量操作条 */
.batch-action-bar {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.5rem 0.75rem;
  background: rgb(var(--yb-surface) / 0.98);
  border: 1px solid rgb(var(--yb-surface) / 0.6);
  border-radius: 1rem;
  font-size: 0.8125rem;
  box-shadow: 0 4px 24px -4px rgb(var(--yb-shadow-stone) / 0.06);
}
.batch-count {
  font-weight: 500;
  color: var(--tc-slate);
  flex: 1;
}
.list-action-error {
  margin: 0;
  padding: 0.625rem 0.875rem;
  border-radius: 0.75rem;
  background: var(--tc-red-soft);
  border: 1px solid var(--tc-red-border);
  color: var(--tc-red);
  font-size: 0.8125rem;
}
.list-action-success {
  margin: 0;
  padding: 0.625rem 0.875rem;
  border-radius: 0.75rem;
  border: 1px solid var(--tc-green-border);
  background: var(--tc-green-ui-soft);
  color: var(--tc-green-deep);
  font-size: 0.8125rem;
  font-weight: 700;
}
.batch-audit-handover-dialog {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.batch-audit-handover-section {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  padding: 0.875rem;
  border: 1px solid rgb(var(--yb-border-quiet));
  border-radius: 0.75rem;
  background: rgb(var(--yb-surface-soft) / 0.72);
}
.batch-audit-handover-section-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}
.batch-audit-handover-section-head h3 {
  margin: 0;
  font-size: 0.875rem;
  font-weight: 700;
  color: rgb(var(--yb-text-strong));
}
.batch-audit-handover-section-head span {
  font-size: 0.75rem;
  color: rgb(var(--yb-text-muted));
}
.batch-audit-handover-filters {
  display: grid;
  grid-template-columns: minmax(180px, 1.4fr) minmax(140px, 0.8fr) minmax(160px, 1fr) auto;
  align-items: end;
  gap: 0.75rem;
}
.batch-audit-handover-filter-actions,
.batch-audit-handover-selection-tools,
.batch-audit-handover-pagination {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.batch-audit-handover-selection-tools {
  flex-wrap: wrap;
}
.batch-audit-handover-table-wrap {
  overflow: auto;
  border: 1px solid rgb(var(--yb-border-quiet));
  border-radius: 0.625rem;
  background: rgb(var(--yb-surface));
}
.batch-audit-handover-table {
  width: 100%;
  min-width: 760px;
  border-collapse: collapse;
  font-size: 0.8125rem;
}
.batch-audit-handover-table th,
.batch-audit-handover-table td {
  padding: 0.55rem 0.625rem;
  border-bottom: 1px solid rgb(var(--yb-border-quiet));
  text-align: left;
  vertical-align: middle;
  color: rgb(var(--yb-text-body));
  white-space: nowrap;
}
.batch-audit-handover-table th {
  font-weight: 700;
  color: rgb(var(--yb-text-muted-strong));
  background: rgb(var(--yb-surface-muted) / 0.54);
}
.batch-audit-handover-table tr:last-child td {
  border-bottom: 0;
}
.batch-audit-handover-table input[type='checkbox'] {
  width: 1rem;
  height: 1rem;
}
.batch-audit-handover-pagination {
  justify-content: flex-end;
  font-size: 0.75rem;
  color: rgb(var(--yb-text-muted));
}
.batch-audit-handover-hint,
.batch-audit-handover-preview,
.batch-audit-handover-warning,
.batch-audit-handover-error {
  margin: 0;
  font-size: 0.8125rem;
  line-height: 1.5;
}
.batch-audit-handover-hint,
.batch-audit-handover-preview {
  color: rgb(var(--yb-text-muted));
}
.batch-audit-handover-warning {
  padding: 0.5rem 0.625rem;
  border-radius: 0.625rem;
  border: 1px solid var(--tc-amber-border);
  background: var(--tc-amber-soft);
  color: var(--tc-amber);
}
.batch-audit-handover-error {
  color: rgb(var(--yb-danger));
}
.batch-audit-handover-results {
  padding: 0.625rem 0.75rem;
  border: 1px solid var(--tc-green-border);
  border-radius: 0.625rem;
  background: var(--tc-green-ui-soft);
  color: var(--tc-green-deep);
  font-size: 0.8125rem;
}
.batch-audit-handover-results p {
  margin: 0;
  font-weight: 700;
}
.batch-audit-handover-results ul {
  margin: 0.5rem 0 0;
  padding-left: 1rem;
  color: rgb(var(--yb-danger));
}
.batch-audit-handover-footer {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
  padding: 1rem 1.25rem;
  border-top: 1px solid rgb(var(--yb-border-quiet));
}
@media (max-width: 860px) {
  .batch-audit-handover-filters {
    grid-template-columns: 1fr;
  }
  .batch-audit-handover-filter-actions {
    justify-content: flex-start;
  }
}
.batch-bar-slide-enter-active,
.batch-bar-slide-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}
.batch-bar-slide-enter-from,
.batch-bar-slide-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

/* 统一卡片视图：列宽约 300px 起，大屏约 320px，同屏约 4～5 列、卡片更宽便于阅读 */
.task-cards {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1rem;
}
@media (min-width: 1600px) {
  .task-cards {
    grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  }
}
/* 分页 */
.footer-card {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0.5rem 1rem;
  background: var(--tc-panel);
  border: 1px solid rgb(var(--yb-surface) / 0.6);
  border-radius: 1rem;
  box-shadow: 0 4px 24px -4px rgb(var(--yb-shadow-stone) / 0.06);
}
.pagination {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.infinite-sentinel {
  width: 100%;
  height: 1px;
}
.pager-btn {
  padding: 0.25rem 0.75rem;
  font-size: 0.75rem;
  border-radius: 9999px;
  border: 1px solid var(--tc-border-slate);
  background: var(--tc-panel);
  color: var(--tc-slate);
  cursor: pointer;
}
.pager-btn:disabled {
  cursor: not-allowed;
  opacity: 0.4;
}
.pager-info {
  font-size: 0.75rem;
  color: var(--tc-muted);
}
.task-page-size-select {
  min-width: 4.75rem;
}
.page-jump {
  display: inline-flex;
  align-items: center;
  gap: 0.25rem;
}
.page-jump-input {
  width: 5rem;
}

/* Light admin task list skin. Style-only. */
.task-list-view {
  color: rgb(var(--yb-text-body));
  background: transparent;
}

.header-card,
.batch-action-bar,
.footer-card {
  border: 1px solid var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
  box-shadow: 0 1px 3px rgb(var(--yb-shadow) / 0.06);
}

.header-card {
  position: relative;
  overflow: hidden;
}

.header-card::before {
  display: none;
}

.page-title {
  position: relative;
  color: var(--tc-text);
  font-size: clamp(1.8rem, 2.6vw, 3rem);
  font-weight: 900;
}

.filter-bar-wrap,
.task-category-switch {
  border-color: var(--tc-border);
}

.task-tabs,
.task-category-switch,
.toolbar,
.filter-bar-wrap,
.page-header {
  position: relative;
}

.task-tab-active,
.task-category-active {
  background: var(--tc-panel);
  border-color: var(--tc-border);
  color: var(--tc-body);
  box-shadow: 0 1px 2px rgb(var(--yb-shadow) / 0.06);
}

.pager-info,
.footer-card,
.page-jump {
  color: var(--tc-muted);
}

.list-action-error {
  background: var(--tc-red-soft);
  border-color: var(--tc-red-border);
  color: var(--tc-red);
}

/* Task center tokens: light admin system. */
.task-list-view {
  --tc-page: rgb(var(--yb-bg-page));
  --tc-panel: rgb(var(--yb-surface));
  --tc-panel-strong: rgb(var(--yb-surface));
  --tc-panel-subtle: rgb(var(--yb-surface-subtle));
  --tc-panel-muted: rgb(var(--yb-surface-muted));
  --tc-card: rgb(var(--yb-surface));
  --tc-card-soft: rgb(var(--yb-surface-soft));
  --tc-border: rgb(var(--yb-border));
  --tc-border-strong: rgb(var(--yb-border-strong));
  --tc-border-subtle: rgb(var(--yb-border-subtle));
  --tc-border-slate: rgb(var(--yb-border-slate));
  --tc-text: rgb(var(--yb-text));
  --tc-text-deep: rgb(var(--yb-text-deep));
  --tc-body: rgb(var(--yb-text-body));
  --tc-slate: rgb(var(--yb-text-slate));
  --tc-muted: rgb(var(--yb-text-muted));
  --tc-soft: rgb(var(--yb-text-soft));
  --tc-faint: rgb(var(--yb-text-faint));
  --tc-disabled: rgb(var(--yb-text-disabled));
  --tc-blue: rgb(var(--yb-brand));
  --tc-blue-strong: rgb(var(--yb-brand-strong));
  --tc-blue-subtle: rgb(var(--yb-brand-subtle));
  --tc-blue-soft: rgb(var(--yb-brand-soft));
  --tc-blue-wash: rgb(var(--yb-brand-wash));
  --tc-blue-border: rgb(var(--yb-brand-border));
  --tc-blue-border-strong: rgb(var(--yb-brand-border-strong));
  --tc-green: rgb(var(--yb-success-strong));
  --tc-green-deep: rgb(var(--yb-success-deep));
  --tc-teal: rgb(var(--yb-success-teal));
  --tc-green-ui-soft: rgb(var(--yb-success-ui-soft));
  --tc-green-soft: rgb(var(--yb-success-soft));
  --tc-green-border: rgb(var(--yb-success-border));
  --tc-amber: rgb(var(--yb-warning-text));
  --tc-amber-accent: rgb(var(--yb-warning-accent));
  --tc-amber-soft: rgb(var(--yb-warning-soft));
  --tc-amber-border: rgb(var(--yb-warning-border));
  --tc-amber-border-soft: rgb(var(--yb-warning-border-soft));
  --tc-red: rgb(var(--yb-danger-text));
  --tc-red-soft: rgb(var(--yb-danger-soft));
  --tc-red-border: rgb(var(--yb-danger-border));
  --tc-pink: rgb(var(--yb-magenta));
  --tc-purple: rgb(var(--yb-purple-text));
  --tc-purple-soft: rgb(var(--yb-purple-soft));
  --tc-purple-border: rgb(var(--yb-purple-border));
  --tc-indigo: rgb(var(--yb-indigo-text));
  --tc-indigo-strong: rgb(var(--yb-indigo-strong));
  --tc-indigo-soft: rgb(var(--yb-indigo-soft));
  background: var(--tc-page);
}

.header-card,
.batch-action-bar,
.footer-card {
  border-color: var(--tc-border);
  background: var(--tc-panel);
  box-shadow: 0 1px 3px rgb(var(--yb-shadow) / 0.06);
}

.header-card {
  border-radius: 1.1rem;
  padding: 1.1rem;
}

.page-title {
  font-size: clamp(1.75rem, 2.4vw, 2.85rem);
  line-height: 1.05;
}

.toolbar {
  align-items: stretch;
}

.search-input {
  width: min(32rem, 100%);
}

.task-category-switch,
.task-tabs {
  gap: 0.4rem;
}

.task-category-switch :deep(button),
.task-tabs :deep(button),
.toolbar :deep(button),
.batch-action-bar :deep(button),
.footer-card :deep(button) {
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
}

.task-tab-active,
.task-category-active {
  background: var(--tc-panel);
  border-color: var(--tc-border);
  color: var(--tc-body);
  box-shadow: 0 1px 2px rgb(var(--yb-shadow) / 0.06);
}

.filter-bar-wrap {
  border-color: var(--tc-border);
  background: var(--tc-panel);
}

.filter-bar-wrap :deep(.filter-bar) {
  gap: 0.65rem;
}

.filter-bar-wrap :deep(.field-label) {
  color: var(--tc-muted);
  font-weight: 750;
}

.task-cards {
  grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
  gap: 0.9rem;
}

@media (min-width: 1600px) {
  .task-cards {
    grid-template-columns: repeat(auto-fill, minmax(390px, 1fr));
  }
}

.footer-card {
  border-radius: 1rem;
}

@media (max-width: 760px) {
  .task-cards {
    grid-template-columns: minmax(0, 1fr);
  }

  .toolbar,
  .page-header,
  .footer-card {
    align-items: stretch;
    flex-direction: column;
  }

  .search-input {
    width: 100%;
  }
}

/* Task center correction: readable density and stable wide-screen columns. */
.task-list-view {
  gap: 1rem;
  padding-inline: clamp(0.75rem, 1vw, 1.25rem);
}

.header-card {
  gap: 0.82rem;
  border-radius: 1rem;
  padding: 1rem;
}

.header-card::before {
  opacity: 0.48;
}

.page-header {
  min-height: 3.1rem;
  border-bottom: 1px solid var(--tc-border);
  padding-bottom: 0.7rem;
}

.page-title {
  font-size: clamp(1.75rem, 1.8vw, 2.25rem);
  line-height: 1.04;
}

.page-header-actions :deep(button) {
  min-height: 2.15rem;
}

.task-category-switch {
  padding-top: 0.55rem;
}

.task-tabs {
  border-bottom: 1px solid var(--tc-border);
  padding-bottom: 0.55rem;
}

.task-category-switch :deep(button),
.task-tabs :deep(button) {
  min-height: 1.85rem;
  padding-inline: 0.72rem;
  font-size: 0.75rem;
}

.toolbar {
  gap: 0.7rem;
}

.search-input {
  width: min(27rem, 100%);
}

.filter-bar-wrap {
  margin-top: 0;
  padding-top: 0.75rem;
}

.filter-bar-wrap :deep(.filter-bar) {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(9.25rem, 1fr));
  gap: 0.68rem;
  align-items: end;
}

.filter-bar-wrap :deep(.filter-field) {
  min-width: 0;
  width: auto;
}

.filter-bar-wrap :deep(.filter-field-wide) {
  min-width: 0;
}

.filter-bar-wrap :deep(.filter-bar-trailing) {
  display: flex;
  min-width: 0;
  align-items: center;
  gap: 0.55rem;
}

.task-cards {
  grid-template-columns: minmax(0, 1fr);
  gap: 1rem;
}

@media (min-width: 900px) {
  .task-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1280px) {
  .task-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (min-width: 1680px) {
  .task-cards {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

/* Task center defect pass: badges, filters, card scale, and icon/button language. */
.toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
}

.advanced-filter-toggle {
  min-width: 6.25rem;
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
}

.advanced-filter-toggle--active {
  border-color: var(--tc-blue-border);
  background: var(--tc-blue-soft);
  color: var(--tc-blue-strong);
}

.clear-all-filter-button {
  white-space: nowrap;
}

.filter-bar-wrap {
  border-top: 1px solid var(--tc-border);
  padding-top: 0.72rem;
  background: var(--tc-panel);
}

.filter-bar-wrap :deep(.filter-bar) {
  grid-template-columns: repeat(auto-fit, minmax(8.75rem, 1fr));
  gap: 0.58rem;
}

.filter-bar-wrap :deep(.field-label) {
  font-size: 0.68rem;
  letter-spacing: 0.02em;
}

.filter-bar-wrap :deep(.filter-overdue) {
  color: var(--tc-disabled);
}

.filter-bar-wrap :deep(.filter-overdue-input) {
  accent-color: var(--tc-blue);
}

.task-cards {
  gap: 0.78rem;
}

.page-header-actions :deep(button),
.toolbar :deep(button),
.footer-card :deep(button) {
  border-radius: 0.62rem;
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
  box-shadow: none;
}

.page-header-actions :deep(button:hover),
.toolbar :deep(button:hover),
.footer-card :deep(button:hover) {
  border-color: var(--tc-border-strong);
  background: var(--tc-panel-muted);
  color: var(--tc-text);
}

.page-header-actions :deep(button svg),
.toolbar :deep(button svg),
.footer-card :deep(button svg) {
  width: 1rem;
  height: 1rem;
  color: var(--tc-muted);
  stroke-width: 2;
}

/* Narrow viewport repair: prevent the left rail from eating content. */
.task-list-view,
.header-card {
  min-width: 0;
}

.task-list-view {
  overflow-x: hidden;
}

@media (max-width: 720px) {
  .task-list-view {
    gap: 0.75rem;
    padding-inline: 0.35rem;
  }

  .header-card {
    border-radius: 0.82rem;
    padding: 0.72rem;
  }

  .page-header {
    gap: 0.65rem;
    align-items: flex-start;
  }

  .page-title {
    font-size: 1.75rem;
  }

  .page-header-actions {
    width: 100%;
    justify-content: flex-start;
  }

  .task-category-switch,
  .task-tabs {
    display: flex;
    width: 100%;
    overflow-x: auto;
    flex-wrap: nowrap;
    scrollbar-width: none;
  }

  .task-category-switch::-webkit-scrollbar,
  .task-tabs::-webkit-scrollbar {
    display: none;
  }

  .toolbar {
    align-items: stretch;
  }

  .search-input {
    width: 100%;
    flex: 1 1 100%;
  }

  .advanced-filter-toggle {
    width: 100%;
  }

  .task-cards {
    grid-template-columns: minmax(0, 1fr);
  }
}

/* Edge and radius repair: keep a consistent gutter so rounded glass corners render cleanly. */
.task-list-view {
  padding-inline: clamp(0.45rem, 0.7vw, 0.75rem);
}

.header-card,
.batch-action-bar,
.footer-card {
  isolation: isolate;
  background-clip: padding-box;
  contain: paint;
  transform: translateZ(0);
}

.header-card::before {
  border-radius: inherit;
}

@media (max-width: 720px) {
  .task-list-view {
    padding-inline: 0.35rem;
  }
}

/* Final task-center layout stabilization under the persistent sidebar. */
.task-list-view {
  padding-inline: 0;
}

.task-cards {
  grid-template-columns: minmax(0, 1fr);
  align-items: stretch;
}

@media (min-width: 900px) {
  .task-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (min-width: 1280px) {
  .task-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (min-width: 1680px) {
  .task-cards {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (min-width: 2200px) {
  .task-cards {
    grid-template-columns: repeat(5, minmax(0, 1fr));
  }
}

.header-card,
.batch-action-bar,
.footer-card {
  overflow: hidden;
  clip-path: inset(0 round 1rem);
}

.batch-action-bar,
.footer-card {
  clip-path: inset(0 round 1rem);
}

/* Legacy dark-corner patches neutralized for light shell. */
.header-card,
.batch-action-bar,
.footer-card {
  border-color: var(--tc-border);
  background: var(--tc-panel);
}

.header-card::before {
  display: none;
}

/* Phase 2: align task center with light shell — final overrides win over legacy dark patches. */
.task-list-view {
  margin: 0;
  min-height: auto;
  padding: 0;
  background: transparent;
}

.header-card,
.batch-action-bar,
.footer-card {
  backdrop-filter: none;
  -webkit-backdrop-filter: none;
}

.header-card::before {
  display: none;
}

.page-header {
  border-bottom-color: var(--tc-border);
}

.filter-bar-wrap {
  background: var(--tc-panel);
}

.advanced-filter-toggle {
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
}

.advanced-filter-toggle--active {
  border-color: var(--tc-blue-border);
  background: var(--tc-blue-soft);
  color: var(--tc-blue-strong);
}

.page-header-actions :deep(button),
.toolbar :deep(button),
.footer-card :deep(button) {
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
  box-shadow: none;
}

.page-header-actions :deep(button:hover),
.toolbar :deep(button:hover),
.footer-card :deep(button:hover) {
  border-color: var(--tc-border-strong);
  background: var(--tc-panel-muted);
  color: var(--tc-text);
}

.page-header-actions :deep(button svg),
.toolbar :deep(button svg),
.footer-card :deep(button svg) {
  color: var(--tc-muted);
}

/* Task center filter tabs: explicit default / hover / active (beats generic :deep(button) resets). */
.task-category-switch :deep(button:not(.task-category-active)),
.task-tabs :deep(button:not(.task-tab-active)) {
  border: 1px solid var(--tc-border-subtle);
  background: var(--tc-panel);
  color: var(--tc-slate);
  font-weight: 500;
  box-shadow: none;
}

.task-category-switch :deep(button:not(.task-category-active):hover),
.task-tabs :deep(button:not(.task-tab-active):hover) {
  border-color: var(--tc-blue-border-strong);
  background: var(--tc-panel-subtle);
  color: var(--tc-text-deep);
  box-shadow: none;
}

.task-category-switch :deep(button.task-category-active),
.task-tabs :deep(button.task-tab-active) {
  border: 1px solid var(--tc-blue);
  background: var(--tc-blue);
  color: rgb(var(--yb-text-inverse));
  font-weight: 700;
  box-shadow: 0 4px 10px rgb(var(--yb-brand) / 0.16);
}

.task-category-switch :deep(button.task-category-active:hover),
.task-tabs :deep(button.task-tab-active:hover) {
  border-color: var(--tc-blue-strong);
  background: var(--tc-blue-strong);
  color: rgb(var(--yb-text-inverse));
  box-shadow: 0 4px 12px rgb(var(--yb-brand-strong) / 0.22);
}

:global(#app .task-list-action-button),
:global(#app .advanced-filter-toggle) {
  border-radius: 0.62rem;
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
}

:global(#app .task-list-action-button--primary) {
  box-shadow: 0 1px 2px rgb(var(--yb-brand) / 0.2);
}

:global(#app .advanced-filter-toggle) {
  box-shadow: none;
}

:global(#app .task-list-action-button:hover),
:global(#app .advanced-filter-toggle:hover) {
  border-color: var(--tc-border-strong);
  background: var(--tc-panel-muted);
  color: var(--tc-text);
}

:global(#app .advanced-filter-toggle.advanced-filter-toggle--active) {
  border-color: var(--tc-blue-border);
  background: var(--tc-blue-soft);
  color: var(--tc-blue-strong);
}

:global(#app .task-category-switch button:not(.task-category-active)),
:global(#app .task-tabs button:not(.task-tab-active)) {
  border: 1px solid var(--tc-border-subtle);
  background: var(--tc-panel);
  color: var(--tc-slate);
  font-weight: 500;
  box-shadow: none;
}

:global(#app .task-category-switch button:not(.task-category-active):hover),
:global(#app .task-tabs button:not(.task-tab-active):hover) {
  border-color: var(--tc-blue-border-strong);
  background: var(--tc-panel-subtle);
  color: var(--tc-text-deep);
  box-shadow: none;
}

:global(#app .task-list-page-title) {
  font-size: clamp(1.75rem, 1.8vw, 2.25rem);
  line-height: 1.04;
}

:global(#app .task-category-active),
:global(#app .task-tab-active) {
  border: 1px solid var(--tc-blue);
  background: var(--tc-blue);
  color: rgb(var(--yb-text-inverse));
  font-weight: 700;
  box-shadow: 0 4px 10px rgb(var(--yb-brand) / 0.16);
}

:global(#app .task-category-active:hover),
:global(#app .task-tab-active:hover) {
  border-color: var(--tc-blue-strong);
  background: var(--tc-blue-strong);
  color: rgb(var(--yb-text-inverse));
  box-shadow: 0 4px 12px rgb(var(--yb-brand-strong) / 0.22);
}

:global(#app .pager-btn) {
  border-radius: 0.62rem;
  border-color: var(--tc-border);
  background: var(--tc-panel);
  color: var(--tc-body);
  box-shadow: none;
}

:global(#app .pager-btn:hover) {
  border-color: var(--tc-border-strong);
  background: var(--tc-panel-muted);
  color: var(--tc-text);
}

@media (max-width: 720px) {
  :global(#app .task-list-page-title) {
    font-size: 1.75rem;
  }
}

.batch-count-pill {
  display: inline-flex;
  flex: 0 0 auto;
  align-items: center;
  min-height: 1.25rem;
  border: 1px solid var(--tc-blue-border);
  border-radius: 999px;
  padding: 0.12rem 0.45rem;
  background: var(--tc-blue-soft);
  color: var(--tc-blue-strong);
  font-size: 0.68rem;
  font-weight: 800;
  line-height: 1;
  white-space: nowrap;
}

.batch-modal-index {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border-radius: 999px;
  background: var(--tc-indigo-soft);
  color: var(--tc-indigo-strong);
  font-family: var(--yb-font-data);
  font-size: 0.65rem;
  font-weight: 800;
}

.batch-items-modal {
  display: grid;
  gap: 0.85rem;
  padding-bottom: 0.75rem;
}

.batch-items-modal-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 0.75rem;
  border-bottom: 1px solid var(--tc-border);
  padding-bottom: 0.75rem;
}

.batch-items-modal-title {
  min-width: 0;
  margin: 0;
  color: var(--tc-text);
  font-size: 0.95rem;
  font-weight: 800;
  line-height: 1.45;
  overflow-wrap: anywhere;
}

.batch-items-modal-list {
  display: grid;
  gap: 0.45rem;
}

.batch-items-modal-row {
  display: grid;
  grid-template-columns: 1.8rem minmax(0, 1fr) minmax(5rem, auto);
  align-items: center;
  gap: 0.65rem;
  border: 1px solid var(--tc-border);
  border-radius: 0.7rem;
  padding: 0.62rem 0.7rem;
  background: var(--tc-panel);
}

.batch-modal-index {
  width: 1.45rem;
  height: 1.45rem;
}

.batch-modal-main {
  min-width: 0;
}

.batch-modal-name,
.batch-modal-sub {
  margin: 0;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.batch-modal-name {
  color: var(--tc-text);
  font-size: 0.82rem;
  font-weight: 800;
}

.batch-modal-sub {
  margin-top: 0.15rem;
  color: rgb(var(--yb-text-secondary));
  font-size: 0.72rem;
}

.batch-modal-sku {
  justify-self: end;
  min-width: 0;
  max-width: 10rem;
  overflow: hidden;
  color: var(--tc-soft);
  font-family: var(--yb-font-data);
  font-size: 0.72rem;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
}

@media (max-width: 720px) {
  .batch-items-modal-header {
    display: grid;
  }

  .batch-items-modal-row {
    grid-template-columns: 1.8rem minmax(0, 1fr);
  }

  .batch-modal-sku {
    grid-column: 2;
    justify-self: start;
    max-width: 100%;
  }
}

.toolbar {
  gap: 0.55rem;
}

.name-search-toggle {
  display: inline-flex;
  align-items: center;
  gap: .35rem;
  white-space: nowrap;
  cursor: pointer;
}

.quick-search {
  flex: 1 1 18rem;
  min-width: min(18rem, 100%);
}

.quick-priority {
  flex: 0 0 10rem;
}

.task-sort-field {
  flex: 0 0 10.5rem;
}

.task-sort-order {
  flex: 0 0 7.5rem;
}

.active-filter-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  margin-top: 0.7rem;
}

.active-filter-chips button {
  min-height: 1.9rem;
  padding: 0 0.65rem;
  border: 0;
  border-radius: 999px;
  background: var(--tc-blue-soft);
  color: var(--tc-blue-strong);
  cursor: pointer;
  font-size: 0.7rem;
  font-weight: 760;
}

.task-filter-drawer-layer {
  position: fixed;
  inset: 0;
  z-index: 9500;
  display: flex;
  justify-content: flex-end;
}

.task-filter-backdrop {
  position: absolute;
  inset: 0;
  border: 0;
  background: rgb(var(--yb-overlay-night) / 0.44);
}

.task-filter-drawer {
  position: relative;
  width: min(31rem, 100vw);
  height: 100%;
  background: rgb(var(--yb-surface));
  box-shadow: -1.2rem 0 3rem rgb(var(--yb-shadow) / 0.18);
}

@media (max-width: 720px) {
  .toolbar {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    align-items: center;
  }
  .quick-search, .clear-all-filter-button {
    grid-column: 1 / -1;
    min-width: 0;
  }
  .name-search-toggle { min-height: 40px; }
  .toolbar > * { width: 100%; }
}
@media (min-width: 769px) {
  .quick-apply { min-block-size: 2.75rem; }

}
@media (min-width: 769px) and (max-width: 900px) {
  .task-results {
    max-block-size: clamp(15rem, calc(100dvh - 23rem), 47rem);
    overflow-y: auto;
    scrollbar-gutter: stable;
    padding-inline-end: 0.35rem;
  }
}

.footer-controls {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.45rem 0.75rem;
}

@media (min-width: 901px) {
  .task-list-view {
    block-size: calc(100dvh - 6rem);
    gap: 0.55rem;
  }

  .task-list-view > :not(.task-workspace) { flex-shrink: 0; }
  .task-workspace { display: flex; flex: 1; min-block-size: 0; }
  .task-results { flex: 1 1 auto; min-block-size: 8rem; padding: 0.125rem; }
  .task-cards { margin-block-start: 0; }
}

.task-results:focus-visible {
  outline: 2px solid rgb(var(--yb-brand));
  outline-offset: 2px;
}
.oa-task-list .task-list-page-title { font-size: 18px; font-weight: 600; }
.oa-task-list :deep(.task-center-drafts) { overflow: auto; min-block-size: 0; }
.oa-task-views { display: inline-flex; border: 1px solid rgb(var(--yb-border)); border-radius: 6px; overflow: hidden; }
.oa-task-views button, .oa-task-peek button { padding: 6px 12px; min-height: 32px; font-size: 13px; font-weight: 500; }
.oa-task-views button[aria-pressed=true] { background: rgb(var(--yb-bg-page)); color: rgb(var(--yb-brand)); }
.oa-task-table { width: 100%; min-width: 1040px; border-collapse: collapse; text-align: left; font-size: 13px; }
.oa-task-table th { background: rgb(var(--yb-bg-page)); color: rgb(var(--yb-text-muted-strong)); white-space: nowrap; font-size: 13px; font-weight: 500; }
.oa-task-table th, .oa-task-table td { height: 44px; padding: 4px 8px; border-bottom: 1px solid rgb(var(--yb-border)); }
.oa-task-table tr.is-selected { background: rgb(var(--yb-bg-page)); }
.oa-task-name { display: flex; align-items: center; gap: 8px; font-weight: 500; }
.oa-task-name:hover, .oa-task-peek a { text-decoration: underline; }
.oa-task-name img { width: 30px; height: 30px; object-fit: cover; border-radius: 4px; flex: none; }
.oa-task-number { font-family: ui-monospace, monospace; }
.oa-task-copy { display: inline-grid; place-items: center; margin-inline-start: 4px; width: 26px; height: 28px; vertical-align: middle; }
.oa-task-overdue { color: rgb(var(--yb-danger)); }
.oa-task-overdue small { display: block; }
.oa-task-list .batch-action-bar { position: sticky; top: 0; z-index: 3; }
.oa-task-peek {
  display: flex; flex-direction: column; min-height: 0; outline: none;
  position: fixed; inset: 0 0 0 auto; z-index: var(--oa-inspector-layer, 140); width: min(420px, 100vw); height: 100dvh; max-height: 100dvh; max-width: 100vw; margin: 0;
  font-size: 13px; background: rgb(var(--yb-surface)); color: rgb(var(--yb-text));
  border: 1px solid rgb(var(--yb-border)); box-shadow: -8px 0 24px rgb(var(--yb-shadow) / .12);
}
dialog.oa-task-peek:not([open]) { display: none; }
dialog.oa-task-peek::backdrop { background: var(--oa-inspector-scrim); }
.oa-task-peek header, .oa-task-peek footer { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; padding: 10px 12px; }
.oa-task-peek header { border-bottom: 1px solid rgb(var(--yb-border)); }
.oa-task-peek footer { border-top: 1px solid rgb(var(--yb-border)); }
.task-peek-action { margin-inline-start: auto; }
.task-peek-primary { background: rgb(var(--yb-brand)); color: rgb(var(--yb-text-inverse)); border-radius: 6px; }
.task-peek-primary:disabled { opacity: .55; }
.task-peek-error { color: rgb(var(--yb-danger)); }
.task-workspace--oa { display: flex; position: relative; min-width: 0; }
.task-workspace--oa .task-results { min-width: 0; flex: 1; overflow: auto; }
.oa-task-peek h2 { margin-right: auto; font-size: 13px; font-weight: 500; }
.oa-task-peek-body { padding: 18px; flex: 1; overflow: auto; }
.oa-task-peek-body h3 { font-size: 13px; font-weight: 500; }
.oa-task-peek-body dl { display: grid; grid-template-columns: max-content 1fr; gap: 10px 16px; margin-block: 16px; }
.oa-task-peek-body dd { white-space: pre-wrap; overflow-wrap: anywhere; }
.task-peek-previews { margin-top: 16px; }
.oa-task-peek-body .task-peek-previews h3 { font-size: 13px; margin-bottom: 8px; }
.task-peek-previews > div { display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: 8px; }
.task-peek-previews figure { min-width: 0; margin: 0; }
.task-peek-previews img { width: 100%; aspect-ratio: 1; object-fit: contain; border-radius: 6px; background: rgb(var(--yb-bg-page)); }
.task-peek-previews figcaption { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; font-size: 12px; }

.oa-task-peek-body { min-height: 0; }
.oa-task-table { table-layout: fixed; min-width: 1266px; border-collapse: separate; border-spacing: 0; background: rgb(var(--yb-surface)); }
.oa-task-table .task-col-select { width: 36px; }
.oa-task-table .task-col-number { width: 176px; }
.oa-task-table .task-col-name { width: auto; }
.oa-task-table .task-col-sku { width: 128px; }
.oa-task-table .task-col-type { width: 156px; }
.oa-task-table .task-col-node { width: 96px; }
.oa-task-table .task-col-owner { width: 184px; }
.oa-task-table .task-col-handler { width: 88px; }
.oa-task-table .task-col-due { width: 142px; }
.oa-task-table th, .oa-task-table td { height: 40px; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.oa-task-table th { position: sticky; top: 0; z-index: 2; }
.oa-task-table tbody tr { cursor: pointer; }
.oa-task-table tbody tr:hover { background: rgb(var(--yb-surface-hover)); }
:global(#app .oa-task-table tbody tr.is-selected),
:global(#app .oa-task-table tbody tr.is-selected td),
:global(#app .oa-task-table tbody tr.is-inspected),
:global(#app .oa-task-table tbody tr.is-inspected td),
.task-cards :deep(.is-inspected) { background: rgb(var(--yb-brand-soft)); }
.oa-task-table tbody tr.is-inspected td:first-child,
.task-cards :deep(.is-inspected) { box-shadow: inset 3px 0 var(--oa-accent); }
.oa-task-table td:nth-child(5) :deep(span) { font-size: 12px; font-weight: 500; }
.oa-task-name span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
.task-sku-text { display: inline-block; max-width: calc(100% - 34px); overflow: hidden; text-overflow: ellipsis; vertical-align: middle; }
.task-row-action, .task-exception-filters button { border: 1px solid rgb(var(--yb-warning-accent) / .35); border-radius: 999px; background: rgb(var(--yb-warning-accent) / .09); color: rgb(var(--yb-warning-text)); padding: 3px 8px; font-size: 12px; white-space: nowrap; }
.task-row-action:hover, .task-exception-filters button:hover, .task-exception-filters button[aria-pressed=true] { background: rgb(var(--yb-warning-accent) / .2); }
.task-exception-filters { display: flex; align-items: center; gap: 6px; flex: none; }
.task-exception-filters button { min-height: 32px; }

@media (min-width: 1280px) {
  .oa-task-list { block-size: 100%; min-block-size: 0; overflow: hidden; gap: 8px; }
  .oa-task-list .header-card, .oa-task-list .footer-card { clip-path: none; box-shadow: none; }
  .oa-task-list .header-card { padding: 0; border: 0; border-radius: 0; background: transparent; gap: 6px; }
  .oa-task-list .page-header { display: contents; }
  .oa-task-list .task-list-page-title { display: none; }
  .oa-task-list .toolbar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; }
  .oa-task-list .toolbar .task-exception-filters button { border-color: rgb(var(--yb-warning-accent) / .35); background: rgb(var(--yb-warning-accent) / .09); color: rgb(var(--yb-warning-text)); }
  .oa-task-list .toolbar .task-exception-filters button:hover, .oa-task-list .toolbar .task-exception-filters button[aria-pressed=true] { background: rgb(var(--yb-warning-accent) / .2); }
  .oa-task-list .toolbar :deep(input), .oa-task-list .toolbar :deep(button) { min-height: 32px; block-size: 32px; }
  .oa-task-list .quick-search { min-width: min(14rem, 100%); max-width: 32rem; flex-basis: 14rem; }
  .oa-task-list :is(.quick-status,.quick-priority) { flex-basis: 8rem; }
  .oa-task-list .task-sort-field { flex-basis: 8.75rem; }
  .oa-task-list .task-sort-order { flex-basis: 7rem; }
  .oa-task-list .task-results { min-block-size: 0; max-block-size: none; padding: 0; border: 1px solid rgb(var(--yb-border)); border-radius: 6px; scroll-padding-top: 40px; }
  .oa-task-list .footer-card { min-block-size: 40px; padding-block: 0; border-radius: 6px; }
  .oa-task-list :is(.toolbar,.footer-card) :deep(.relative > .h-11) { height: 32px; border-radius: 6px; }
  .oa-task-list .toolbar :deep(.base-select-trigger-button) { min-height: 0; block-size: auto; border: 0; }
  .oa-task-list .footer-card :deep(.page-jump-input input) { min-height: 32px; block-size: 32px; }
  .page-header-actions { display: flex; gap: 6px; flex-wrap: nowrap; align-items: center; }
  .page-header-actions :deep(button) { min-height: 28px; padding: 4px 8px; white-space: nowrap; font-size: 12px; font-weight: 500; }
}
@media (min-width: 1920px) {
  .task-workspace--oa.has-inspector { display: grid; grid-template-columns: minmax(0, 1fr) 420px; gap: 12px; }
  .oa-task-peek { position: static; width: auto; height: auto; min-width: 0; border-radius: 6px; box-shadow: none; }
}
.oa-task-list .toolbar :deep(.quick-apply),
:global(html.oa-live-ui #app .oa-bar-page-actions .task-list-action-button--primary) { background: var(--oa-accent); border-color: var(--oa-accent); color: rgb(var(--yb-text-inverse)); }
.oa-task-list .toolbar :deep(.quick-apply:hover),
:global(html.oa-live-ui #app .oa-bar-page-actions .task-list-action-button--primary:hover) { background: rgb(var(--yb-brand-strong)); border-color: rgb(var(--yb-brand-strong)); color: rgb(var(--yb-text-inverse)); }
:global(html.oa-live-ui #app .content .oa-task-list .oa-task-table th),
:global(html.oa-live-ui #app .content .oa-task-list .tc--oa :is(strong,b)) { font-weight: 500; }

.task-name-actions { display:flex; align-items:center; gap:8px; }
.task-name-actions .oa-task-name { flex:1; min-width:0; }
.task-preview-link { flex:none; }
:global(html.oa-live-ui #app .content .oa-task-list :is(button,input:not([type=checkbox],[type=file]))) { border-radius: 6px; }
:global(html.oa-live-ui .oa-task-peek button) { border-radius: 6px; }
.oa-task-list :deep(button.inline-flex > span:last-child) { display: contents; }
:global(html.oa-live-ui #app .oa-bar-page-actions .task-list-action-button > span) { display: contents; }
:global(html.oa-live-ui #app .oa-bar-page-actions .task-list-action-button),
:global(html.oa-live-ui #app .oa-bar-page-actions .oa-task-views button) { border-radius: 6px; }
:global(html.oa-live-ui #app .oa-bar-page-actions .task-list-action-button:not(.oa-button-primary)) { border-color: rgb(var(--yb-border-strong)); }
.oa-task-name span { line-height: 16px; white-space: normal; display: -webkit-box; -webkit-box-orient: vertical; -webkit-line-clamp: 2; }
.task-type-priority { display: flex; align-items: center; gap: 4px; width: max-content; }
.task-type-priority > * { flex: none; white-space: nowrap; }
</style>
