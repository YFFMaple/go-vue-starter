import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

// Use a newly seeded, disposable database. This test changes role assignments.
const base = process.env.STARTER_API || 'http://127.0.0.1:8080/api/v1'
const password = process.env.ADMIN_PASSWORD
assert.ok(
  password && process.env.STARTER_TEST_DB === 'disposable',
  'Use an isolated test instance',
)
async function request(token, path, method = 'GET', body, expected = 200) {
  const response = await fetch(base + path, {
    method,
    body: JSON.stringify(body),
    headers: {
      Authorization: `Bearer ${token}`,
      'Content-Type': 'application/json',
    },
  })
  assert.equal(
    response.status,
    expected,
    `${method} ${path} returned ${response.status}`,
  )
  return (await response.json()).data
}
const admin = (
  await request('', '/auth/login', 'POST', { username: 'admin', password })
).accessToken
const before = (await request(admin, '/audit-logs')).total
const roles = await request(admin, '/roles')
const member = roles.find((role) => role.code === 'member')
const username = 'review_' + randomBytes(6).toString('hex')
const userPassword = randomBytes(18).toString('hex')
await request(admin, '/users', 'POST', {
  username,
  nickname: '审阅员',
  roleIds: [member.id],
  password: userPassword,
})
const token = (
  await request('', '/auth/login', 'POST', { username, password: userPassword })
).accessToken
const page = await request(token, '/users')
assert.equal(page.total, 1)
assert.equal(page.records[0].username, username)
const id = page.records[0].id
const memberMenu = (await request(token, '/auth/me')).menus
assert.deepEqual(
  memberMenu.map((group) => group.children.map((item) => item.path)),
  [['/users', '/notices']],
)
await request(token, '/menus', 'GET', undefined, 403)
await request(token, '/menus', 'POST', {}, 403)
await request(token, '/audit-logs', 'GET', undefined, 403)
await request(token, '/roles', 'GET', undefined, 403)
await request(token, '/users', 'POST', {}, 403)
await request(admin, '/roles', 'POST', {
  name: '查看全部',
  code: username,
  grants: [{ permission: 'system:user:list', scope: 'ALL' }],
})
const role = (await request(admin, '/roles')).find((r) => r.code === username)
await request(admin, `/users/${id}/roles`, 'PUT', {
  roleIds: [member.id, role.id],
})
assert.ok((await request(token, '/users')).total > 1)
const edit = { name: role.name, version: role.version, grants: [] }
await request(admin, `/roles/${role.id}`, 'PUT', edit)
await request(admin, `/roles/${role.id}`, 'PUT', edit, 409)
assert.equal((await request(token, '/users')).total, 1)
const me = await request(admin, '/auth/me')
await request(admin, `/users/${me.id}/status`, 'PATCH', { status: 0 }, 403)
for (const status of [0, 1]) {
  await request(admin, `/users/${id}/status`, 'PATCH', { status })
  await request(token, '/users', 'GET', undefined, 401)
}
await request(admin, '/audit-logs?pageSize=101', 'GET', undefined, 400)
const logs = await request(admin, '/audit-logs?keyword=admin&pageSize=6')
assert.equal(logs.total, before + 6)
assert.equal(logs.records[0].targetId, id)
assert.equal(logs.records[0].detail, '启用')
assert.equal(logs.records[5].targetId, id)
assert.equal(logs.records[4].targetId, role.id)
assert.ok(!JSON.stringify(logs).includes(userPassword))
const groups = await request(admin, '/menus')
const system = groups.find((group) =>
  group.children?.some((item) => item.path === '/menus'),
)
const users = system.children.find((item) => item.path === '/users')
await request(
  admin,
  `/menus/${system.id}?version=${system.version}`,
  'DELETE',
  undefined,
  400,
)
await request(admin, '/menus', 'POST', { title: username, sortOrder: 1 })
const group = (await request(admin, '/menus')).find(
  (item) => item.title === username,
)
assert.ok(
  !(await request(admin, '/auth/me')).menus.some(
    (item) => item.id === group.id,
  ),
)
const move = {
  title: users.title,
  version: users.version,
  parentId: group.id,
  sortOrder: users.sortOrder,
}
await request(
  admin,
  `/menus/${users.id}`,
  'PUT',
  { ...move, parentId: users.id },
  400,
)
await request(admin, `/menus/${users.id}`, 'PUT', move)
await request(admin, `/menus/${users.id}`, 'PUT', move, 409)
assert.equal((await request(admin, '/auth/me')).menus[0].id, group.id)
await request(admin, `/menus/${users.id}`, 'PUT', {
  ...move,
  version: users.version + 1,
  parentId: system.id,
})
await request(admin, `/menus/${group.id}?version=${group.version}`, 'DELETE')
assert.equal((await request(admin, '/audit-logs')).total, before + 10)
const monitor = me.menus.find((group) =>
  group.children.some((item) => item.path === '/audit'),
)
assert.ok(monitor.children.some((item) => item.path === '/sessions'))
const adminSessions = await request(
  admin,
  '/sessions?keyword=admin&pageSize=100',
)
const current = adminSessions.records.find((item) => item.current)
assert.equal(current.userId, me.id)
await request(
  admin,
  `/sessions/${current.id.toUpperCase()}`,
  'DELETE',
  undefined,
  403,
)
await request(admin, `/sessions/${current.id}`, 'DELETE', undefined, 403)
await request(admin, '/sessions?pageSize=101', 'GET', undefined, 400)
const path = `/sessions?keyword=${username}&pageNum=1&pageSize=1`
assert.equal((await request(admin, path)).total, 0)
const login = await fetch(base + '/auth/login', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ username, password: userPassword }),
})
assert.equal(login.status, 200)
const access = (await login.json()).data.accessToken
const cookie = login.headers.get('set-cookie').split(';')[0]
assert.ok(cookie.startsWith('refreshToken=') && cookie.length > 13)
const online = await request(admin, path)
assert.equal(online.total, 1)
assert.equal(online.pageNum, 1)
assert.equal(online.pageSize, 1)
assert.equal(online.records.length, 1)
const session = online.records[0]
assert.equal(typeof session.id, 'string')
assert.ok(Date.parse(session.expiresAt) > Date.now())
assert.deepEqual(session, {
  id: session.id,
  userId: id,
  username,
  nickname: '审阅员',
  expiresAt: session.expiresAt,
  current: false,
})
assert.deepEqual(
  (await request(admin, path.replace('pageNum=1', 'pageNum=2'))).records,
  [],
)
assert.equal(
  (await request(admin, `/sessions?keyword=${username.slice(0, -1)}`)).total,
  0,
)
const target = `/sessions/${session.id}`
await request(access, '/sessions', 'GET', undefined, 403)
await request(access, target, 'DELETE', undefined, 403)
await request(access, '/auth/me')
await request(admin, target, 'DELETE')
await request(access, '/auth/me', 'GET', undefined, 401)
const refresh = await fetch(base + '/auth/refresh', {
  method: 'POST',
  headers: { Cookie: cookie },
})
assert.equal(refresh.status, 401)
await request(admin, target, 'DELETE', undefined, 404)
assert.equal((await request(admin, path)).total, 0)
const audit = await request(admin, '/audit-logs?pageSize=1')
assert.equal(audit.total, before + 11)
assert.equal(audit.records[0].action, 'system:session:revoke')
assert.equal(audit.records[0].targetId, id)
for (const value of [access, admin, cookie.split('=')[1], session.id]) {
  assert.ok(!JSON.stringify(audit).includes(value))
}
const exportPath = '/users/export'
const exportGrant = { permission: 'system:user:export', scope: 'SELF' }
const viewGrant = { permission: 'system:user:list', scope: 'SELF' }
const fresh = (
  await request('', '/auth/login', 'POST', { username, password: userPassword })
).accessToken
await request(fresh, exportPath, 'POST', {}, 403)
const update = { name: role.name, version: role.version + 1 }
await request(
  admin,
  `/roles/${role.id}`,
  'PUT',
  { ...update, grants: [exportGrant] },
  400,
)
await request(admin, `/roles/${role.id}`, 'PUT', {
  ...update,
  grants: [viewGrant, exportGrant],
})
const own = [{ username, nickname: '审阅员', status: 1 }]
assert.deepEqual(await request(fresh, exportPath, 'POST', {}), own)
assert.deepEqual(
  await request(fresh, exportPath, 'POST', { keyword: 'admin' }),
  [],
)
assert.deepEqual(
  await request(admin, exportPath, 'POST', { keyword: username }),
  own,
)
assert.equal(
  (await request(admin, '/audit-logs?pageSize=1')).records[0].action,
  exportGrant.permission,
)
await request(admin, `/roles/${role.id}`, 'PUT', {
  ...update,
  version: update.version + 1,
  grants: [viewGrant],
})
await request(fresh, exportPath, 'POST', {}, 403)
const departments = '/departments'
const membership = `/users/${id}/department`
await request(fresh, departments, 'GET', undefined, 403)
await request(fresh, departments, 'POST', { name: username }, 403)
await request(fresh, membership, 'DELETE', undefined, 403)
const root = await request(admin, departments, 'POST', { name: username })
assert.equal(typeof root.id, 'string')
await request(admin, departments, 'POST', { name: username }, 409)
const child = await request(admin, departments, 'POST', {
  name: '研发',
  parentId: root.id,
})
const team = await request(admin, departments, 'POST', {
  name: '平台',
  parentId: child.id,
})
const tree = await request(admin, departments)
assert.equal(
  tree.find((d) => d.id === root.id).children[0].children[0].id,
  team.id,
)
await request(
  admin,
  `${departments}/${root.id}`,
  'PUT',
  { ...root, parentId: team.id },
  400,
)
await request(
  admin,
  `${departments}/${root.id}?version=1`,
  'DELETE',
  undefined,
  400,
)
const moveTeam = { ...team, parentId: root.id, name: '平台组' }
const updated = await request(
  admin,
  `${departments}/${team.id}`,
  'PUT',
  moveTeam,
)
assert.equal(updated.version, 2)
await request(admin, `${departments}/${team.id}`, 'PUT', moveTeam, 409)
await request(admin, membership, 'PUT', {}, 400)
await request(admin, membership, 'PUT', { departmentId: team.id })
assert.equal((await request(fresh, '/auth/me')).departmentId, team.id)
assert.equal((await request(fresh, `/users?departmentId=${team.id}`)).total, 1)
assert.equal((await request(fresh, `/users?departmentId=${root.id}`)).total, 0)
assert.deepEqual(
  await request(admin, exportPath, 'POST', { departmentId: team.id }),
  own,
)
assert.deepEqual(
  await request(admin, exportPath, 'POST', { departmentId: root.id }),
  [],
)
await request(
  admin,
  `${departments}/${team.id}?version=2`,
  'DELETE',
  undefined,
  400,
)
await request(admin, membership, 'DELETE')
assert.equal((await request(fresh, '/auth/me')).departmentId, null)
for (const d of [updated, child, root]) {
  await request(admin, `${departments}/${d.id}?version=${d.version}`, 'DELETE')
}
await request(admin, membership, 'PUT', { departmentId: team.id }, 400)
const actions = (await request(admin, '/audit-logs?pageSize=12')).records.map(
  (r) => r.action,
)
assert.ok(actions.includes('system:user:department'))
assert.ok(actions.includes('system:department:manage'))
console.log(
  'RBAC, menu, session, export, department and audit integration passed',
)

const newSession = () =>
  fetch(base + '/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ username, password: userPassword }),
  })
const authPost = (path, cookie) =>
  fetch(base + '/auth/' + path, { method: 'POST', headers: { Cookie: cookie } })
const sessionCookie = (response) => {
  const value = response.headers.get('set-cookie')
  assert.ok(value?.includes('HttpOnly') && value.includes('SameSite=Strict'))
  return value.split(';')[0]
}
const original = sessionCookie(await newSession())
const rotations = await Promise.all([
  authPost('refresh', original),
  authPost('refresh', original),
])
assert.deepEqual(rotations.map((r) => r.status).sort(), [200, 401])
const rotated = rotations.find((r) => r.ok)
const nextCookie = sessionCookie(rotated)
assert.ok(nextCookie !== original)
await request(
  (await rotated.json()).data.accessToken,
  '/auth/me',
  'GET',
  undefined,
  401,
)
assert.equal((await authPost('refresh', nextCookie)).status, 401)
const logoutSession = await newSession()
const logoutCookie = sessionCookie(logoutSession)
assert.equal((await authPost('logout', logoutCookie)).status, 200)
await request(
  (await logoutSession.json()).data.accessToken,
  '/auth/me',
  'GET',
  undefined,
  401,
)
assert.equal((await authPost('refresh', logoutCookie)).status, 401)
await request(fresh, '/auth/me')
console.log('Concurrent refresh, replay revocation and logout isolation passed')
