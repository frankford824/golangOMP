/** Vue transition hooks for keyboard-operated search and command panels. */
export function useSearchTransition() {
  let opener: HTMLElement | null = null
  return {
    onBeforeEnter(el: Element) {
      const active = document.activeElement
      if (active instanceof HTMLElement && active !== document.body && !el.contains(active)) opener = active
      el.removeAttribute('inert')
    },
    onEnter(el: Element) {
      el.querySelector('input')?.focus({ preventScroll: true })
    },
    onBeforeLeave(el: Element) {
      // Exiting results must no longer receive clicks, Enter or Tab.
      const restore = el.contains(document.activeElement)
      el.setAttribute('inert', '')
      if (restore && opener?.isConnected) opener.focus({ preventScroll: true })
      opener = null
    },
  }
}
