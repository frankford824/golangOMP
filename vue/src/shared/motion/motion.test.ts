// @vitest-environment jsdom
import { effectScope, h, nextTick, ref, shallowRef } from 'vue'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { useContentReveal } from './useContentReveal'
import { useRouteProgress } from './useRouteProgress'
import { useSearchTransition } from './useSearchTransition'

afterEach(() => {
  document.body.replaceChildren()
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('workspace motion', () => {
  it('keeps slow-route feedback owned by the newest navigation and removes it on failure', async () => {
    vi.useFakeTimers()
    const router = createRouter({
      history: createMemoryHistory(),
      routes: ['/', '/a', '/b', '/failed'].map(path => ({ path, component: { template: '<div />' } })),
    })
    await router.push('/')
    const scope = effectScope()
    const visible = scope.run(() => useRouteProgress(router))!
    const release = new Map<string, () => void>()
    router.beforeResolve(to => {
      if (to.path === '/failed') throw Error('chunk load failed')
      return new Promise<void>(resolve => release.set(to.fullPath, resolve))
    })

    const query = router.push('/?filter=one')
    await vi.advanceTimersByTimeAsync(300)
    expect(visible.value).toBe(false)
    release.get('/?filter=one')!()
    await query

    const first = router.push('/a')
    await vi.advanceTimersByTimeAsync(100)
    expect(visible.value).toBe(false)
    const second = router.push('/b')
    await vi.advanceTimersByTimeAsync(151)
    expect(visible.value).toBe(true)
    release.get('/a')!()
    await first
    expect(visible.value).toBe(true)
    release.get('/b')!()
    await second
    expect(visible.value).toBe(false)

    await expect(router.push('/failed')).rejects.toThrow('chunk load failed')
    await vi.advanceTimersByTimeAsync(200)
    expect(visible.value).toBe(false)
    scope.stop()
  })

  it('interrupts reveals on reloading, reduced motion and teardown without hiding the content', async () => {
    const media = Object.assign(new EventTarget(), { matches: false })
    vi.stubGlobal('matchMedia', () => media)
    const element = document.createElement('section')
    document.body.append(element)
    const animations = Array.from({ length: 3 }, () => ({ cancel: vi.fn() }))
    let index = 0
    const animate = vi.fn(() => animations[index++] as unknown as Animation)
    element.animate = animate
    const ready = ref(false)
    const wrapper = mount({
      setup() {
        useContentReveal(shallowRef(element), () => ready.value)
        return () => h('div')
      },
    })
    async function change(value: boolean) {
      ready.value = value
      await nextTick()
    }
    await change(true)
    await change(false)
    expect(animations[0].cancel).toHaveBeenCalledOnce()
    await change(true)
    media.matches = true
    media.dispatchEvent(new Event('change'))
    expect(animations[1].cancel).toHaveBeenCalledOnce()
    await change(false)
    await change(true)
    expect(animate).toHaveBeenCalledTimes(2)
    media.matches = false
    await change(false)
    await change(true)
    wrapper.unmount()
    expect(animations[2].cancel).toHaveBeenCalledOnce()
    expect(element.style.opacity).toBe('')
  })

  it('disables stale results on leave and restores keyboard focus without stealing it', () => {
    const hooks = useSearchTransition()
    const opener = document.createElement('button')
    const dialog = document.createElement('div')
    const input = document.createElement('input')
    const other = document.createElement('button')
    dialog.append(input)
    document.body.append(opener, dialog, other)
    opener.focus()
    hooks.onBeforeEnter(dialog)
    hooks.onEnter(dialog)
    expect(document.activeElement).toBe(input)
    hooks.onBeforeLeave(dialog)
    expect(dialog.hasAttribute('inert')).toBe(true)
    expect(document.activeElement).toBe(opener)
    hooks.onBeforeEnter(dialog)
    hooks.onEnter(dialog)
    expect(dialog.hasAttribute('inert')).toBe(false)
    other.focus()
    hooks.onBeforeLeave(dialog)
    expect(document.activeElement).toBe(other)
  })
})
