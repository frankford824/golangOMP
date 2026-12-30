<script setup lang="ts">
import { computed } from 'vue'
import { RouterView, useRoute, useRouter } from 'vue-router'
import { NConfigProvider, NDialogProvider, NMessageProvider, type GlobalThemeOverrides } from 'naive-ui'

import { useRouteProgress } from '@/shared/motion/useRouteProgress'
import ShellGate from './shell/ShellGate.vue'

const route = useRoute()
const navigating = useRouteProgress(useRouter())
const isPublicRoute = computed(() => route.meta.public === true)

const themeOverrides: GlobalThemeOverrides = {
  common: {
    fontFamily: 'var(--aw-font-sans)',
    fontFamilyMono: 'var(--aw-font-mono)',
    primaryColor: 'var(--aw-accent)',
    primaryColorHover: 'var(--aw-accent-hover)',
    primaryColorPressed: 'var(--aw-accent-pressed)',
    textColorBase: 'var(--aw-ink)',
    borderColor: 'var(--aw-hairline)',
    borderRadius: 'var(--aw-radius-sm)',
    heightMedium: 'var(--aw-row-sm)',
  },
  Button: {
    borderRadiusMedium: 'var(--aw-radius-sm)',
    fontWeight: '600',
  },
  Card: {
    borderRadius: 'var(--aw-radius-md)',
  },
  DataTable: {
    thColor: 'var(--aw-surface-muted)',
    tdColor: 'var(--aw-surface)',
    borderColor: 'var(--aw-hairline)',
  },
}
</script>

<template>
  <NConfigProvider :theme-overrides="themeOverrides">
    <NMessageProvider>
      <NDialogProvider>
        <div v-if="isPublicRoute" class="aw-root aw-root--auth">
          <RouterView v-slot="{ Component, route: activeRoute }">
            <div :key="activeRoute.path" class="aw-route-view">
              <component :is="Component" />
            </div>
          </RouterView>
        </div>
        <ShellGate v-else />
        <div v-if="navigating" class="aw-token-scope aw-route-progress" role="status">
          <span class="aw-visually-hidden">正在切换页面</span>
        </div>
      </NDialogProvider>
    </NMessageProvider>
  </NConfigProvider>
</template>
