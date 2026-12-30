import { onScopeDispose, ref } from 'vue'
import type { Router, RouteLocationNormalized } from 'vue-router'

/** Ignore fast resolutions, query-only updates and late hooks from a superseded route. */
export function useRouteProgress(router: Router) {
  const visible = ref(false)
  let pending: RouteLocationNormalized | undefined
  let timer: ReturnType<typeof setTimeout> | undefined

  function finish(to?: RouteLocationNormalized) {
    if (to && to !== pending) return
    clearTimeout(timer)
    pending = undefined
    visible.value = false
  }

  const removeBefore = router.beforeEach((to, from) => {
    finish()
    if (to.path === from.path) return
    pending = to
    timer = setTimeout(() => { visible.value = true }, 150)
  })
  const removeAfter = router.afterEach(to => finish(to))
  const removeError = router.onError((_, to) => finish(to))
  onScopeDispose(() => {
    finish()
    removeBefore()
    removeAfter()
    removeError()
  })
  return visible
}
