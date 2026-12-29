import type { Connect } from 'vite'
import {
  P,
  permissionNames,
  type Role,
  type User,
  type Menu,
} from './src/api/models'

import { demoPermissions } from './demoPermissions'
import { demoOrg } from './demoOrg'
import { demoFiles } from './demoFiles'
import { demoSettings } from './demoSettings'
import { demoTasks } from './demoTasks'
import { demoNotices } from './demoNotices'
const permissions = [
  ...Object.values(P),
  'system:user:permissions',
  'system:user:reset-password',
  'system:department:manage',
  'system:user:department',
  'system:position:manage',
  'system:position:members',
  'system:user:position',
  'system:dictionary:manage',
  'system:parameter:manage',
  'system:file:upload',
  'system:file:download',
  'system:file:delete',
]
const loginLogs: {
  id: string
  username: string
  ip: string
  success: boolean
  createdAt: string
}[] = []
let nextId = 16
const menuItems: Menu[] = [
  {
    id: '14',
    title: '定时任务',
    path: '/tasks',
    parentId: '2',
    permission: P.tasks,
    sortOrder: 40,
    version: 1,
  },
  {
    id: '15',
    title: '站内通知',
    path: '/notices',
    parentId: '1',
    permission: P.notices,
    sortOrder: 90,
    version: 1,
  },
  {
    id: '13',
    title: '登录日志',
    path: '/login-logs',
    parentId: '2',
    permission: P.loginLogs,
    sortOrder: 30,
    version: 1,
  },
  {
    id: '8',
    title: '部门管理',
    path: '/departments',
    parentId: '1',
    permission: P.departments,
    sortOrder: 40,
    version: 1,
  },
  {
    id: '9',
    title: '岗位管理',
    path: '/positions',
    parentId: '1',
    permission: P.positions,
    sortOrder: 50,
    version: 1,
  },
  {
    id: '10',
    title: '数据字典',
    path: '/dictionaries',
    parentId: '1',
    permission: P.dictionaries,
    sortOrder: 60,
    version: 1,
  },
  {
    id: '11',
    title: '系统参数',
    path: '/parameters',
    parentId: '1',
    permission: P.parameters,
    sortOrder: 70,
    version: 1,
  },
  {
    id: '12',
    title: '文件管理',
    path: '/files',
    parentId: '1',
    permission: P.files,
    sortOrder: 80,
    version: 1,
  },
  {
    id: '7',
    title: '在线会话',
    path: '/sessions',
    parentId: '2',
    permission: P.sessions,
    sortOrder: 20,
    version: 1,
  },
  { id: '1', title: '系统管理', parentId: null, sortOrder: 10, version: 1 },
  { id: '2', title: '系统监控', parentId: null, sortOrder: 20, version: 1 },
  {
    id: '3',
    title: '用户管理',
    path: '/users',
    parentId: '1',
    permission: P.users,
    sortOrder: 10,
    version: 1,
  },
  {
    id: '4',
    title: '角色管理',
    path: '/roles',
    parentId: '1',
    permission: P.roles,
    sortOrder: 20,
    version: 1,
  },
  {
    id: '5',
    title: '菜单管理',
    path: '/menus',
    parentId: '1',
    permission: P.menus,
    sortOrder: 30,
    version: 1,
  },
  {
    id: '6',
    title: '操作日志',
    path: '/audit',
    parentId: '2',
    permission: P.audit,
    sortOrder: 10,
    version: 1,
  },
]
function menus() {
  const items = [...menuItems].sort(
    (a, b) => a.sortOrder - b.sortOrder || Number(a.id) - Number(b.id),
  )
  return items
    .filter((m) => !m.parentId)
    .map((m) => ({
      ...m,
      children: items.filter((child) => child.parentId === m.id),
    }))
}
const roles: Role[] = [
  {
    id: '1',
    code: 'admin',
    name: '系统管理员',
    version: 1,
    grants: permissions.map((permission) => ({ permission, scope: 'ALL' })),
  },
  {
    id: '2',
    code: 'member',
    name: '普通成员',
    version: 1,
    grants: [
      { permission: P.users, scope: 'SELF' },
      { permission: P.notices, scope: 'ALL' },
    ],
  },
  {
    id: '3',
    code: 'reader',
    name: '只读角色',
    version: 1,
    grants: [
      { permission: P.users, scope: 'ALL' },
      { permission: P.roles, scope: 'ALL' },
    ],
  },
]
const users: User[] = [
  {
    id: '1',
    username: 'admin',
    nickname: '系统管理员',
    roleIds: ['1'],
    status: 1,
  },
  { id: '2', username: 'lin', nickname: '林晓', roleIds: ['2'], status: 1 },
  {
    id: '3',
    username: 'chen',
    nickname: '陈雨',
    roleIds: ['2', '3'],
    status: 1,
  },
  { id: '4', username: 'zhou', nickname: '周宁', roleIds: ['2'], status: 0 },
]
const sessions = users
  .filter((u) => u.status === 1)
  .map((u, index) => ({
    id: `demo-${u.id}`,
    userId: u.id,
    username: u.username,
    nickname: u.nickname,
    current: index === 0,
    expiresAt: new Date(Date.now() + (7 - index) * 86400000).toISOString(),
  }))
const logs: {
  id: string
  username: string
  action: string
  targetId: string
  detail: string
  createdAt: string
}[] = []
function record(action: string, targetId: string, detail: string) {
  logs.unshift({
    id: String(logs.length + 1),
    username: 'admin',
    action,
    targetId,
    detail,
    createdAt: new Date().toISOString(),
  })
}
export const demo: Connect.NextHandleFunction = async (req, res) => {
  const { pathname, searchParams } = new URL(req.url!, 'http://127.0.0.1')
  const send = (data: unknown, code = 200, message = '操作成功') => {
    res.writeHead(code, {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'no-store',
    })
    res.end(JSON.stringify({ data, code: code === 200 ? 0 : code, message }))
  }
  const route = `${req.method} ${pathname}`
  try {
    if (req.headers['sec-fetch-site'] === 'cross-site')
      return send(null, 403, '仅限本机预览')
    let raw = ''
    const isFile = pathname === '/files' || pathname.startsWith('/files/')
    if (!isFile) {
      req.setEncoding('utf8')
      for await (const chunk of req) {
        raw += chunk
        if (raw.length > 16384) return send(null, 413, '请求过大')
      }
    }
    const body = JSON.parse(raw || '{}')
    if (route === 'POST /auth/logout') {
      res.setHeader('Set-Cookie', 'starterDemo=; Path=/api/v1; Max-Age=0')
      return send(null)
    }
    if (route === 'POST /auth/login') {
      const success = body.username === 'admin' && body.password === 'demo1234'
      loginLogs.unshift({
        id: String(Number(loginLogs[0]?.id || 0) + 1),
        username: String(body.username || '').slice(0, 64),
        ip: req.socket.remoteAddress || '',
        createdAt: new Date().toISOString(),
        success,
      })
      if (loginLogs.length > 500) loginLogs.pop()
      if (!success) return send(null, 401, '演示账号 admin，密码 demo1234')
      res.setHeader(
        'Set-Cookie',
        'starterDemo=yes; HttpOnly; Path=/api/v1; SameSite=Strict',
      )
      return send({ accessToken: 'demo' })
    }
    if (!req.headers.cookie?.includes('starterDemo=yes'))
      return send(null, 401, '请登录')
    const keyword = searchParams.get('keyword') || ''
    function page(items: unknown[]) {
      const pageNum = Number(searchParams.get('pageNum')) || 1,
        pageSize = Number(searchParams.get('pageSize')) || 10
      send({
        records: items.slice((pageNum - 1) * pageSize, pageNum * pageSize),
        total: items.length,
        pageNum,
        pageSize,
      })
    }
    const ctx = {
      method: req.method!,
      pathname,
      body,
      searchParams,
      keyword,
      users,
      send,
      page,
      record,
    }
    if (isFile) return await demoFiles(req, res, ctx)
    if (demoOrg(ctx) || demoSettings(ctx) || demoTasks(ctx) || demoNotices(ctx))
      return
    if (route === 'GET /login-logs') {
      const success = searchParams.get('success')
      return page(
        loginLogs.filter(
          (l) =>
            (!keyword || l.username === keyword) &&
            (!success || String(l.success) === success),
        ),
      )
    }
    if (route === 'GET /sessions')
      return page(sessions.filter((s) => !keyword || s.username === keyword))
    if (route.startsWith('DELETE /sessions/')) {
      const item = sessions.find((s) => s.id === pathname.split('/')[2])
      if (!item) return send(null, 404, '会话已失效')
      if (item.current) return send(null, 403, '不能撤销当前会话')
      sessions.splice(sessions.indexOf(item), 1)
      record(P.revoke, item.userId, item.username)
      return send(null)
    }
    if (pathname === '/menus' || pathname.startsWith('/menus/')) {
      if (route === 'GET /menus') return send(menus())
      const id = pathname.split('/')[2]
      const item = menuItems.find((m) => m.id === id)
      if (!item && route !== 'POST /menus') return send(null, 404, '菜单不存在')
      if (item && req.method === 'DELETE') {
        if (item.path || menuItems.some((m) => m.parentId === id))
          return send(null, 400, '只能删除空目录')
        if (item.version !== Number(searchParams.get('version')))
          return send(null, 409, '请刷新后重试')
        menuItems.splice(menuItems.indexOf(item), 1)
        record(P.manageMenus, id, '删除目录：' + item.title)
        return send(null)
      }
      const { title, sortOrder, parentId } = body
      if (
        !title?.trim() ||
        !Number.isInteger(sortOrder) ||
        sortOrder < 0 ||
        sortOrder > 9999
      )
        return send(null, 400, '请检查名称和排序')
      if (
        item?.path
          ? !menuItems.some((m) => m.id === parentId && !m.path)
          : parentId !== null
      )
        return send(null, 400, '请选择一级目录')
      if (
        menuItems.some(
          (m) =>
            m.id !== id &&
            m.parentId === parentId &&
            m.title.toLowerCase() === title.toLowerCase(),
        )
      )
        return send(null, 400, '同级菜单名称不能重复')
      if (item && req.method === 'PUT') {
        if (item.version !== body.version)
          return send(null, 409, '请刷新后重试')
        Object.assign(item, {
          title,
          sortOrder,
          parentId,
          version: item.version + 1,
        })
        record(P.manageMenus, id, '编辑菜单：' + title)
        return send(null)
      }
      if (route === 'POST /menus') {
        const newId = String(nextId++)
        menuItems.push({
          id: newId,
          title,
          sortOrder,
          parentId: null,
          version: 1,
        })
        record(P.manageMenus, newId, '新增目录：' + title)
        return send(null)
      }
      return send(null, 405, '不支持的操作')
    }
    switch (route) {
      case 'POST /auth/refresh':
        return send({ accessToken: 'demo' })
      case 'PUT /auth/me': {
        const name = typeof body?.nickname === 'string' ? body.nickname : ''
        if (!name.trim() || [...name].length > 64)
          return send(null, 400, '请输入 1 至 64 个字符的昵称')
        if (users[0].nickname !== name.trim()) {
          users[0].nickname = name.trim()
          record('system:user:update-nickname', users[0].id, '修改本人昵称')
        }
        return send(null)
      }
      case 'GET /auth/me':
        return send({
          ...users[0],
          permissions,
          menus: menus().filter((g) => g.children.length),
        })
      case 'GET /permissions':
        return send(
          [
            P.users,
            P.roles,
            P.exportUsers,
            P.dictionaries,
            P.parameters,
            P.notices,
            'system:dictionary:manage',
            'system:parameter:manage',
          ].map((code) => ({
            code,
            name: permissionNames[code],
          })),
        )
      case 'GET /roles':
        return send(roles)
      case 'GET /audit-logs':
        return page(logs.filter((l) => !keyword || l.username === keyword))
      case 'POST /users/export': {
        const term = body.keyword || ''
        const rows = users
          .filter(
            (u) =>
              (!body.departmentId || u.departmentId === body.departmentId) &&
              (u.username.includes(term) || u.nickname.includes(term)),
          )
          .map(({ username, nickname, status }) => ({
            username,
            nickname,
            status,
          }))
        if (rows.length > 5000)
          return send(null, 400, '导出最多支持 5000 条，请缩小查询范围')
        record(P.exportUsers, users[0].id, `导出 ${rows.length} 条用户记录`)
        return send(rows)
      }
      case 'GET /users': {
        const departmentId = searchParams.get('departmentId')
        return page(
          users.filter(
            (u) =>
              (!departmentId || u.departmentId === departmentId) &&
              (u.username.includes(keyword) || u.nickname.includes(keyword)),
          ),
        )
      }
      case 'POST /users': {
        const { username, nickname, roleIds = [] } = body
        if (users.some((u) => u.username === username))
          return send(null, 409, '用户名已存在')
        const id = String(users.length + 1)
        users.push({ id, username, nickname, status: 1, roleIds })
        record(P.create, id, username)
        return send(null)
      }
      case 'POST /roles': {
        const { code, name, grants } = body
        if (roles.some((r) => r.code === code))
          return send(null, 409, '角色编码已存在')
        const id = String(roles.length + 1)
        roles.push({
          id,
          code,
          name,
          grants,
          departmentIds: body.departmentIds,
          version: 1,
        })
        record(P.add, id, name)
        return send(null)
      }
    }
    const [, kind, id, action] = pathname.split('/')
    if (/^GET \/users\/\d+\/permissions$/.test(route)) {
      if (!permissions.includes('system:user:permissions'))
        return send(null, 403, '无权查看用户权限')
      const target = users.find((u) => u.id === id)
      if (!target) return send(null, 404, '用户不存在')
      return send({
        id,
        username: target.username,
        status: target.status,
        permissions: demoPermissions(target, roles),
      })
    }
    if (id === '1') return send(null, 403, '内置管理员受保护')
    if (kind === 'roles' && req.method === 'PUT') {
      const role = roles.find((r) => r.id === id)
      if (!role) return send(null, 404, '角色不存在')
      if (role.version !== body.version) return send(null, 409, '请刷新后重试')
      role.name = body.name
      role.grants = body.grants
      role.departmentIds = body.departmentIds
      role.version++
      record(P.edit, id, role.name)
      return send(null)
    }
    const user = users.find((u) => u.id === id)
    if (kind === 'users' && user) {
      if (action === 'status' && req.method === 'PATCH') {
        user.status = body.status
        if (!user.status) {
          const i = sessions.findIndex((s) => s.userId === id)
          if (i >= 0) sessions.splice(i, 1)
        }
        record(P.status, id, user.status ? '启用' : '禁用')
        return send(null)
      }
      if (action === 'roles' && req.method === 'PUT') {
        user.roleIds = body.roleIds
        record(P.assign, id, `分配 ${user.roleIds.length} 个角色`)
        return send(null)
      }
    }
    send(null, 404, '演示接口不存在')
  } catch {
    send(null, 400, '请检查输入')
  }
}
