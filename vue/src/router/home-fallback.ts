import type {
  Router,
  RouteLocationNormalizedLoaded,
  RouteLocationRaw,
  RouteMeta,
  RouteRecordName,
} from 'vue-router'
import type { PermissionEnumValue } from '@/types'

interface PermissionStoreLike {
  currentUser: unknown
  hasMenu: (key: string) => boolean
  hasPermission: (perms: PermissionEnumValue | PermissionEnumValue[]) => boolean
  hasAction?: (key: string) => boolean
}

interface HomeRouteCandidate {
  name: RouteRecordName
  menuKey: string
}

// 登录后/受限回退时的首选落地页次序。与后端 `frontend_access.menus` 对齐：
// 命中哪个菜单就跳到对应首屏，让用户落在自己确实拥有权限的页面，避免 403。
const HOME_ROUTE_CANDIDATES: HomeRouteCandidate[] = [
  { name: 'Dashboard', menuKey: 'dashboard' },
  { name: 'TaskList', menuKey: 'task_list' },
  { name: 'CostRules', menuKey: 'cost_rules' },
  { name: 'AssetsIndex', menuKey: 'resource_management' },
  ...(import.meta.env.VITE_OA_FEATURES === 'true' ? [] : [{ name: 'DataCenter', menuKey: 'report_center' }]),
  { name: 'UserManagement', menuKey: 'user_admin' },
]

const TASK_LIST_LANDING_QUERY_KEYS = [
  'tab',
  'task_category',
  'status',
  'q',
  'task_type',
  'priority',
  'creator_id',
  'owner_department',
  'owner_org_team',
  'date_from',
  'date_to',
  'overdue',
] as const

function queryString(value: unknown): string {
  return Array.isArray(value) ? String(value[0] ?? '') : String(value ?? '')
}

function hasTaskListLandingScope(query: Record<string, unknown>): boolean {
  return TASK_LIST_LANDING_QUERY_KEYS.some((key) => {
    if (!(key in query) || query[key] == null) return false
    return queryString(query[key]).trim() !== ''
  })
}

export function isDashboardEntryRoute(to: RouteLocationNormalizedLoaded): boolean {
  return to.name === 'Dashboard' || to.path === '/'
}

export function resolveFirstAccessibleHomeRoute(
  permissionsStore: PermissionStoreLike,
): RouteLocationRaw | null {
  for (const candidate of HOME_ROUTE_CANDIDATES) {
    if (permissionsStore.hasMenu(candidate.menuKey)) {
      return { name: candidate.name }
    }
  }
  return null
}

function resolveRequiredMenuKeys(meta: RouteMeta | undefined): string[] {
  if (!meta) return []
  const raw = (meta as { requiredMenuKey?: unknown }).requiredMenuKey
  if (typeof raw === 'string' && raw.trim()) return [raw.trim()]
  if (Array.isArray(raw)) {
    return raw
      .map((k) => (typeof k === 'string' ? k.trim() : ''))
      .filter((k) => k.length > 0)
  }
  return []
}

export function canAccessRouteByMeta(
  to: { meta: RouteMeta; path: string; name?: RouteRecordName | null },
  permissionsStore: PermissionStoreLike,
): boolean {
  if (to.meta?.requiresAuth === true && !permissionsStore.currentUser) return false

  const requiredPermissions = (to.meta?.requiredPermissions ?? []) as PermissionEnumValue[]
  if (requiredPermissions.length > 0 && !permissionsStore.hasPermission(requiredPermissions)) {
    return false
  }

  const requiredMenuKeys = resolveRequiredMenuKeys(to.meta)
  if (requiredMenuKeys.length > 0) {
    return requiredMenuKeys.some((key) => permissionsStore.hasMenu(key))
  }

  return true
}

export function resolvePostLoginLandingRoute(
  router: Router,
  permissionsStore: PermissionStoreLike,
  redirectPath?: string,
): RouteLocationRaw {
  const redirect = (redirectPath ?? '').trim()
  if (redirect) {
    const resolvedRedirect = router.resolve(redirect)
    if (resolvedRedirect.matched.length > 0 && canAccessRouteByMeta(resolvedRedirect, permissionsStore)) {
      const isCreateRedirect =
        resolvedRedirect.name === 'TaskCreate' ||
        (resolvedRedirect.name === 'TaskList' && String(resolvedRedirect.query.create ?? '') === '1')
      const hasDraftID = String(resolvedRedirect.query.draft_id ?? '').trim() !== ''
      if (isCreateRedirect && !hasDraftID) {
        return { name: 'TaskList' }
      }
      // A shared advanced-query link is intentional. Keep the legacy bare
      // landing for automatic tab/status redirects without explicit filters.
      if (resolvedRedirect.name === 'TaskList' && [
        'person_id', 'nodes', 'creator_id', 'designer_id', 'auditor_id', 'audit_state',
        'owner_department_id', 'owner_team_id', 'node',
      ].some(key => queryString(resolvedRedirect.query[key]).trim())) return redirect
      if (
        resolvedRedirect.name === 'TaskList' &&
        hasTaskListLandingScope(resolvedRedirect.query as Record<string, unknown>)
      ) {
        return { name: 'TaskList' }
      }
      return redirect
    }
  }

  return resolveFirstAccessibleHomeRoute(permissionsStore) ?? { name: import.meta.env.VITE_OA_FEATURES === 'true' ? 'Me' : 'Forbidden' }
}
