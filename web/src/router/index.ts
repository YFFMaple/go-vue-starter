import { createRouter, createWebHistory } from 'vue-router'
import { P, type Profile } from '../api/models'
import { useSession } from '../store/session'
import { feedback, status } from '../api/http'
import { ref } from 'vue'
import {
  Timer,
  Bell,
  LogIn,
  Network,
  BriefcaseBusiness,
  BookOpenText,
  SlidersHorizontal,
  FolderOpen,
  MonitorSmartphone,
  UsersRound,
  ShieldCheck,
  ScrollText,
  ListTree,
} from '@lucide/vue'
const pages = [
  {
    path: '/login-logs',
    title: '登录日志',
    permission: P.loginLogs,
    icon: LogIn,
    component: () => import('../views/LoginLogs.vue'),
  },
  {
    path: '/departments',
    title: '部门管理',
    permission: P.departments,
    icon: Network,
    component: () => import('../views/Departments.vue'),
  },
  {
    path: '/positions',
    title: '岗位管理',
    permission: P.positions,
    icon: BriefcaseBusiness,
    component: () => import('../views/Positions.vue'),
  },
  {
    path: '/dictionaries',
    title: '数据字典',
    permission: P.dictionaries,
    icon: BookOpenText,
    component: () => import('../views/Dictionaries.vue'),
  },
  {
    path: '/parameters',
    title: '系统参数',
    permission: P.parameters,
    icon: SlidersHorizontal,
    component: () => import('../views/Parameters.vue'),
  },
  {
    path: '/files',
    title: '文件管理',
    permission: P.files,
    icon: FolderOpen,
    component: () => import('../views/Files.vue'),
  },
  {
    path: '/users',
    title: '用户管理',
    permission: P.users,
    icon: UsersRound,
    component: () => import('../views/Users.vue'),
  },
  {
    path: '/roles',
    title: '角色管理',
    permission: P.roles,
    icon: ShieldCheck,
    component: () => import('../views/Roles.vue'),
  },
  {
    path: '/menus',
    title: '菜单管理',
    icon: ListTree,
    permission: P.menus,
    component: () => import('../views/Menus.vue'),
  },
  {
    path: '/audit',
    title: '操作日志',
    icon: ScrollText,
    permission: P.audit,
    component: () => import('../views/Audit.vue'),
  },
  {
    path: '/notices',
    title: '站内通知',
    icon: Bell,
    permission: P.notices,
    component: () => import('../views/Notices.vue'),
  },
  {
    path: '/tasks',
    title: '定时任务',
    icon: Timer,
    permission: P.tasks,
    component: () => import('../views/Tasks.vue'),
  },
  {
    path: '/sessions',
    title: '在线会话',
    icon: MonitorSmartphone,
    permission: P.sessions,
    component: () => import('../views/Sessions.vue'),
  },
]
export function navigation(profile: Profile | null) {
  return (profile?.menus ?? [])
    .map((group) => {
      const children = (group.children ?? []).flatMap((item) => {
        const page = pages.find(
          (p) => p.path === item.path && p.permission === item.permission,
        )
        return page && profile?.permissions.includes(page.permission)
          ? [{ path: page.path, icon: page.icon, title: item.title }]
          : []
      })
      return { id: group.id, title: group.title, children }
    })
    .filter((group) => group.children.length)
}
function matchRank(label: string, word: string) {
  if (label === word) return 0
  if (label.startsWith(word)) return 1
  if (label.includes(word)) return 2
  let start = 0
  for (const char of word) {
    const index = label.indexOf(char, start)
    if (index < 0) return Infinity
    start = index + char.length
  }
  return 3
}
export function findModules(profile: Profile | null, keyword: string) {
  const text = keyword.trim()
  if (!text) return []
  const words = text.toLowerCase().split(/\s+/)
  return navigation(profile)
    .flatMap((group) =>
      group.children.map((item) => {
        const labels = [item.title, group.title, item.path].map((label) =>
          label.toLowerCase(),
        )
        const rank = words.reduce(
          (sum, word) =>
            sum + Math.min(...labels.map((label) => matchRank(label, word))),
          0,
        )
        return { item: { ...item, group: group.title }, rank }
      }),
    )
    .filter((result) => Number.isFinite(result.rank))
    .sort((a, b) => a.rank - b.rank)
    .map((result) => result.item)
}
export function destination(profile: Profile, path: unknown) {
  const allowed = navigation(profile).flatMap((g) => g.children)
  return (
    allowed.find((p) => p.path === path)?.path ?? allowed[0]?.path ?? '/empty'
  )
}
export const restoreError = ref('')
export const router = createRouter({
  history: createWebHistory(),
  routes: [
    ...pages,
    { path: '/login', component: () => import('../views/Login.vue') },
    { path: '/empty', component: () => import('../views/Empty.vue') },
    { path: '/:pathMatch(.*)*', redirect: '/empty' },
  ],
})
let initialized = false
router.beforeEach(async (to) => {
  const auth = useSession()
  if (!initialized) {
    try {
      await auth.refresh()
    } catch (e) {
      if (status(e) !== 401) restoreError.value = feedback(e)
    } finally {
      initialized = true
    }
  }
  if (!auth.profile)
    return to.path === '/login' || { path: '/login', query: { next: to.path } }
  const target = destination(auth.profile, to.path)
  return target === to.path || target
})
