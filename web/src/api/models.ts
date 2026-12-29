export const P = {
  tasks: 'system:task:list',
  manageTasks: 'system:task:manage',
  notices: 'system:notice:list',
  publishNotices: 'system:notice:publish',
  departments: 'system:department:list',
  positions: 'system:position:list',
  dictionaries: 'system:dictionary:list',
  parameters: 'system:parameter:list',
  files: 'system:file:list',
  loginLogs: 'system:login-log:list',
  sessions: 'system:session:list',
  revoke: 'system:session:revoke',
  menus: 'system:menu:list',
  manageMenus: 'system:menu:manage',
  audit: 'system:audit:list',
  exportUsers: 'system:user:export',
  users: 'system:user:list',
  create: 'system:user:create',
  status: 'system:user:status',
  assign: 'system:user:assign-role',
  roles: 'system:role:list',
  add: 'system:role:create',
  edit: 'system:role:update',
} as const
export interface Menu {
  id: string
  title: string
  parentId: string | null
  sortOrder: number
  version: number
  permission?: string
  path?: string
  children?: Menu[]
}
export interface Profile {
  departmentId?: string | null
  menus?: Menu[]
  id: string
  username: string
  nickname: string
  permissions: string[]
}
export interface User extends Omit<Profile, 'permissions' | 'menus'> {
  status: 0 | 1
  roleIds: string[]
}
export interface Page<T> {
  records: T[]
  total: number
  pageNum: number
  pageSize: number
}
export const scopeNames = {
  SELF: '仅本人',
  DEPT: '本部门',
  DEPT_TREE: '本部门及下级',
  CUSTOM: '指定部门',
  ALL: '全部用户',
}
export interface Department {
  id: string
  name: string
  children?: Department[]
}
export interface Grant {
  permission: string
  scope: keyof typeof scopeNames
}
export interface Permission {
  code: string
  name: string
}
export interface Role {
  departmentIds?: string[]
  id: string
  name: string
  code: string
  grants: Grant[]
  version: number
}
export function grants(
  items: Permission[],
  scope: Grant['scope'] | '',
  selected: string[],
): Grant[] {
  const result: Grant[] = []
  if (scope && items.some((p) => p.code === P.users))
    result.push({ permission: P.users, scope })
  for (const { code } of items) {
    if (code === P.exportUsers) {
      if (
        scope &&
        selected.includes(code) &&
        result.some((g) => g.permission === P.users)
      )
        result.push({ permission: code, scope })
    } else if (code !== P.users && selected.includes(code))
      result.push({ permission: code, scope: 'ALL' })
  }
  return result
}
export const permissionNames: Record<string, string> = {
  [P.tasks]: '查看定时任务',
  [P.manageTasks]: '管理定时任务',
  [P.notices]: '查看站内通知',
  [P.publishNotices]: '发布站内通知',
  [P.departments]: '查看部门',
  [P.positions]: '查看岗位',
  [P.files]: '查看文件',
  [P.dictionaries]: '查看数据字典',
  [P.parameters]: '查看系统参数',
  'system:position:manage': '管理岗位',
  'system:user:position': '调整用户岗位',
  'system:dictionary:manage': '管理数据字典',
  'system:parameter:manage': '管理系统参数',
  'system:file:upload': '上传文件',
  'system:file:download': '下载文件',
  'system:file:delete': '删除文件',
  'system:department:manage': '管理部门',
  'system:user:department': '调整用户部门',
  [P.loginLogs]: '查看登录日志',
  'system:user:reset-password': '重置密码',
  'system:user:change-password': '修改密码',
  'system:user:update-nickname': '修改昵称',
  [P.sessions]: '查看在线会话',
  [P.revoke]: '撤销会话',
  [P.menus]: '查看菜单配置',
  [P.manageMenus]: '管理菜单',
  [P.audit]: '查看操作日志',
  [P.exportUsers]: '导出用户',
  [P.users]: '查看用户',
  [P.roles]: '查看角色',
  [P.create]: '创建用户',
  [P.status]: '启禁用用户',
  [P.assign]: '分配角色',
  [P.add]: '创建角色',
  [P.edit]: '编辑角色',
}

export function roleSummary(role: Role) {
  if (role.code === 'admin') return '全部菜单与管理操作'
  return (
    role.grants
      .map((g) => {
        if (g.permission !== P.users && g.permission !== P.exportUsers)
          return permissionNames[g.permission] ?? '其他业务权限'
        const action = g.permission === P.users ? '查看' : '导出'
        return g.scope === 'SELF'
          ? `仅${action}本人`
          : `${action}${scopeNames[g.scope]}`
      })
      .join('、') || '暂无权限'
  )
}

export function validPassword(value: string) {
  return [...value].length >= 8 && new TextEncoder().encode(value).length <= 72
}
