import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

const { STARTER_API, STARTER_TEST_DB, ADMIN_PASSWORD } = process.env
assert.equal(STARTER_TEST_DB, 'disposable')
assert.ok(ADMIN_PASSWORD && STARTER_API?.endsWith('/api/v1'))
async function request(session, path, method = 'GET', body, expected = 200) {
  const headers = { 'Content-Type': 'application/json' }
  if (session?.token) headers.Authorization = `Bearer ${session.token}`
  if (session?.cookie && path === '/auth/refresh')
    headers.Cookie = session.cookie
  const res = await fetch(STARTER_API + path, {
    method,
    headers,
    body: JSON.stringify(body),
    redirect: 'error',
  })
  assert.ok(
    [expected].flat().includes(res.status),
    `${method} ${path} returned ${res.status}`,
  )
  const { data } = await res.json()
  const cookie = res.headers.get('set-cookie')
  if (path === '/auth/login' && res.ok) {
    assert.ok(cookie?.startsWith('refreshToken=') && data.accessToken)
    return { token: data.accessToken, cookie: cookie.split(';')[0] }
  }
  if (path === '/auth/password' && res.ok) assert.match(cookie, /Max-Age=0/i)
  return data
}
const secret = () => randomBytes(16).toString('hex')
const username = `account_${secret()}`
const password = secret(),
  next = secret(),
  reset = secret()
const login = (password, expected = 200) =>
  request(null, '/auth/login', 'POST', { username, password }, expected)
async function revoked(session) {
  await request(session, '/auth/me', 'GET', undefined, 401)
  await request(session, '/auth/refresh', 'POST', undefined, 401)
}
const admin = await request(null, '/auth/login', 'POST', {
  username: 'admin',
  password: ADMIN_PASSWORD,
})
const call = (...args) => request(admin, ...args)
const profile = await call('/auth/me')
assert.ok(
  profile.menus.some((g) => g.children.some((m) => m.path === '/login-logs')),
)
await login(password, 401)
const member = (await call('/roles')).find((r) => r.code === 'member')
await call('/users', 'POST', {
  username,
  nickname: '密码测试',
  password,
  roleIds: [member.id],
})
await login(next, 401)
const first = await login(password),
  second = await login(password)
const me = await request(first, '/auth/me')
const target = `/users/${me.id}/password`
const logs = `/login-logs?keyword=${username}`
const rename = (nickname, expected = 200) =>
  request(first, '/auth/me', 'PUT', { nickname }, expected)
await request(null, '/auth/me', 'PUT', { nickname: '未登录' }, 401)
const original = (await call('/audit-logs')).total
await rename('  ', 400)
await rename('名'.repeat(65), 400)
await rename('  新昵称  ')
await rename('新昵称')
assert.equal((await request(second, '/auth/me')).nickname, '新昵称')
assert.equal((await call('/auth/me')).nickname, profile.nickname)
const nicknameAudit = await call('/audit-logs')
assert.equal(nicknameAudit.total, original + 1)
assert.equal(nicknameAudit.records[0].action, 'system:user:update-nickname')
const before = nicknameAudit.total
for (const permission of [
  'system:user:reset-password',
  'system:login-log:list',
]) {
  assert.ok(
    profile.permissions.includes(permission) &&
      !me.permissions.includes(permission),
  )
  await call(
    '/roles',
    'POST',
    {
      name: '禁止转授',
      code: username,
      grants: [{ permission, scope: 'ALL' }],
    },
    400,
  )
}
await request(first, '/login-logs', 'GET', undefined, 403)
await request(
  first,
  `/users/${profile.id}/password`,
  'PUT',
  { newPassword: reset },
  403,
)
await call(`/users/${profile.id}/password`, 'PUT', { newPassword: reset }, 403)
await call('/login-logs?pageSize=101', 'GET', undefined, 400)
assert.equal((await call(logs.slice(0, -1))).total, 0)
const failed = await call(`${logs}&success=false`)
assert.equal(failed.total, 2)
assert.ok(
  failed.records.every(
    (r) =>
      !r.success && r.username === username && r.ip && Date.parse(r.createdAt),
  ),
)
const pages = await Promise.all(
  [1, 2].map((n) => call(`${logs}&success=true&pageSize=1&pageNum=${n}`)),
)
assert.ok(
  pages.every(
    (p) => p.total === 2 && p.records.length === 1 && p.records[0].success,
  ),
)
assert.ok(BigInt(pages[0].records[0].id) > BigInt(pages[1].records[0].id))
assert.deepEqual(await call(`${logs}&success=true&pageSize=1&pageNum=3`), {
  records: [],
  total: 2,
  pageNum: 3,
  pageSize: 1,
})
const change = (oldPassword, newPassword, status) =>
  request(first, '/auth/password', 'PUT', { oldPassword, newPassword }, status)
await change(next, reset, 400)
await change(password, password, 400)
await change(password, '1234567', 400)
await call(target, 'PUT', { newPassword: '密'.repeat(25) }, 400)
assert.equal((await call('/audit-logs')).total, before)
assert.equal(await change(password, next), null)
await revoked(first)
await revoked(second)
await login(password, 401)
const current = await login(next)
const [racing, result] = await Promise.all([
  login(next, [200, 401]),
  call(target, 'PUT', { newPassword: reset }),
])
assert.equal(result, null)
await revoked(current)
if (racing) await revoked(racing)
await login(next, 401)
await login(reset)
const audit = await call('/audit-logs?pageSize=2')
assert.equal(audit.total, before + 2)
assert.deepEqual(
  audit.records.map((r) => [r.action, r.actorId, r.targetId]),
  [
    ['system:user:reset-password', profile.id, me.id],
    ['system:user:change-password', me.id, me.id],
  ],
)
const history = JSON.stringify([audit, await call(logs)])
for (const value of [
  password,
  next,
  reset,
  first.token,
  first.cookie.split('=')[1],
])
  assert.ok(!history.includes(value))
console.log('Password changes, session revocation and login logs passed')
