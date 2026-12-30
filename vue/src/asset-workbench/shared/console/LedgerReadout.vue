<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { Maximize2 } from 'lucide-vue-next'
import { DialogClose, DialogContent, DialogDescription, DialogOverlay, DialogPortal, DialogRoot, DialogTitle } from 'reka-ui'

import IconfontActionIcon from '@aw/shared/icons/IconfontActionIcon.vue'
import { ledgerOpenMotion, ledgerCloseMotion } from '@aw/shared/motion/useFlip'
import { prefersReducedMotion } from '@aw/shared/motion/tokens'
import { useScrollLock } from '@aw/shared/motion/useScrollLock'

interface LedgerSegment {
  key?: string
  label: string
  value: string | number
  hint?: string
  money?: boolean
  expandable?: boolean
}

defineProps<{
  eyebrow: string
  title: string
  payroll?: boolean
  segments: LedgerSegment[]
}>()

const activeSegment = ref<LedgerSegment | null>(null)
const layerRef = ref<HTMLElement | null>(null)
function panelElements() {
  return {
    surface: layerRef.value?.querySelector<HTMLElement>('.aw-ledger-sheet'),
    backdrop: layerRef.value?.querySelector<HTMLElement>('.aw-ledger-sheet__backdrop') ?? null,
  }
}
const { lock, unlock } = useScrollLock('aw-ledger-locked')

let originEl: HTMLElement | null = null
let closing = false
let animations: Animation[] = []

function segmentId(segment: LedgerSegment, index: number) {
  return segment.key || `seg-${index}`
}

function openSegment(segment: LedgerSegment, event: MouseEvent) {
  if (activeSegment.value || closing) return
  originEl = event.currentTarget as HTMLElement
  activeSegment.value = segment
  lock()
}

// The portal mounts after the state change. Measure the actual panel only
// once its DOM ref exists, including when the dialog is opened by keyboard.
watch(layerRef, () => {
  const { surface, backdrop } = panelElements()
  if (!surface || !originEl || closing || prefersReducedMotion() || !surface.animate) return
  animations = ledgerOpenMotion(surface, originEl, backdrop)
}, { flush: 'post' })

function onDialogOpenChange(open: boolean) {
  if (!open) void closeSegment()
}

function focusCloseButton() {
  layerRef.value?.querySelector<HTMLButtonElement>('.aw-ledger-sheet__close')?.focus({ preventScroll: true })
}

function cancelMotion() {
  for (const animation of animations) animation.cancel()
  animations = []
}

async function closeSegment() {
  if (!activeSegment.value || closing) return
  closing = true
  const { surface, backdrop } = panelElements()
  const origin = originEl
  if (surface?.animate && origin?.isConnected && !prefersReducedMotion()) {
    if (animations.some(a => a.playState === 'running')) {
      // Continue from the visible frame on an early Escape.
      for (const animation of animations) animation.reverse()
    } else {
      cancelMotion()
      animations = ledgerCloseMotion(surface, origin, backdrop)
    }
    await Promise.allSettled(animations.map(a => a.finished))
  }
  if (!closing) return
  activeSegment.value = null
  unlock()
  await nextTick()
  cancelMotion()
  originEl = null
  closing = false
  if (origin?.isConnected) origin.focus({ preventScroll: true })
}

onBeforeUnmount(() => {
  closing = false
  cancelMotion()
})
</script>

<template>
  <section class="aw-console-hero" :class="{ 'aw-payroll-readout': payroll }">
    <div class="aw-console-hero__head">
      <div>
        <p class="aw-eyebrow">{{ eyebrow }}</p>
        <h2 class="aw-console-hero__title">{{ title }}</h2>
      </div>
      <div class="aw-console-hero__actions">
        <slot name="actions" />
      </div>
    </div>

    <div class="aw-ledger">
      <component
        :is="segment.expandable ? 'button' : 'div'"
        v-for="(segment, index) in segments"
        :key="segmentId(segment, index)"
        class="aw-ledger__cell"
        :class="{
          'aw-ledger__cell--money': segment.money,
          'aw-ledger__cell--expandable': segment.expandable,
        }"
        :type="segment.expandable ? 'button' : undefined"
        @click="segment.expandable ? openSegment(segment, $event) : undefined"
      >
        <span class="aw-ledger__label">
          {{ segment.label }}
          <Maximize2 v-if="segment.expandable" :size="12" class="aw-ledger__expand-hint" aria-hidden="true" />
        </span>
        <span class="aw-ledger__value">
          {{ segment.value }}
        </span>
        <span v-if="segment.hint" class="aw-ledger__hint">{{ segment.hint }}</span>
      </component>
    </div>
  </section>

  <Teleport to="body">
    <DialogRoot :open="Boolean(activeSegment)" @update:open="onDialogOpenChange">
      <DialogPortal>
        <div v-if="activeSegment" ref="layerRef" class="aw-token-scope aw-ledger-sheet-layer">
          <DialogOverlay as-child>
            <div class="aw-ledger-sheet__backdrop" @click="closeSegment" />
          </DialogOverlay>
          <DialogContent
            as-child
            :aria-label="`${activeSegment.label} 明细`"
            @open-auto-focus.prevent="focusCloseButton"
            @close-auto-focus.prevent
          >
            <div class="aw-ledger-sheet">
              <header class="aw-ledger-sheet__head">
                <div class="aw-ledger-sheet__head-copy">
                  <DialogTitle as-child>
                    <p class="aw-eyebrow">{{ eyebrow }} · {{ activeSegment.label }}</p>
                  </DialogTitle>
                  <p class="aw-ledger-sheet__value" :class="{ 'is-money': activeSegment.money }">
                    {{ activeSegment.value }}
                  </p>
                  <p v-if="activeSegment.hint" class="aw-ledger-sheet__hint">{{ activeSegment.hint }}</p>
                  <DialogDescription as-child>
                    <p class="aw-visually-hidden">{{ activeSegment.hint || `${activeSegment.label} 明细` }}</p>
                  </DialogDescription>
                </div>
                <DialogClose as-child>
                  <button class="aw-ledger-sheet__close" type="button" aria-label="收起明细" autofocus>
                    <IconfontActionIcon name="close" :size="18" />
                  </button>
                </DialogClose>
              </header>
              <div class="aw-ledger-sheet__body">
                <slot name="detail" :segment="activeSegment">
                  <p class="aw-copy">这一项暂无展开明细。</p>
                </slot>
              </div>
            </div>
          </DialogContent>
        </div>
      </DialogPortal>
    </DialogRoot>
  </Teleport>
</template>
