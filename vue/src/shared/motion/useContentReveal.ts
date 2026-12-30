import { onDeactivated, onScopeDispose, watch, type Ref } from 'vue'

/**
 * Animate the stable host after a route commit or a pending → ready change.
 * Never key the host by URL: the router owns reuse, scroll and KeepAlive.
 */
export function useContentReveal(host: Ref<HTMLElement | null>, state: () => string | boolean) {
  let active: Animation | undefined
  function cancel() {
    active?.cancel()
    active = undefined
  }

  watch(state, (value, _, onCleanup) => {
    const el = host.value
    if (!value || !el?.isConnected || !el.animate) return
    const reduced = window.matchMedia?.('(prefers-reduced-motion: reduce)')
    if (!reduced || reduced.matches) return

    // No translation of scroll containers: sticky headers and fixed dialogs
    // must keep their viewport anchor throughout the transition.
    const route = typeof value === 'string'
    const animation = el.animate(
      [{ opacity: route ? 0.76 : 0.58 }, { opacity: 1 }],
      { duration: route ? 160 : 130, easing: 'cubic-bezier(0.2, 0, 0, 1)' },
    )
    active = animation
    const stop = () => animation.cancel()
    const release = () => {
      reduced.removeEventListener('change', stop)
      if (active === animation) active = undefined
    }
    reduced.addEventListener('change', stop)
    animation.onfinish = release
    animation.oncancel = release
    onCleanup(() => {
      if (active === animation) cancel()
      release()
    })
  }, { flush: 'post' })

  onDeactivated(cancel)
  onScopeDispose(cancel)
}
