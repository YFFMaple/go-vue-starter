import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

const { STARTER_API, ADMIN_PASSWORD, STARTER_TEST_DB } = process.env
assert.ok(
  STARTER_TEST_DB === 'disposable' && ADMIN_PASSWORD && STARTER_API,
  'Requires STARTER_API, ADMIN_PASSWORD and STARTER_TEST_DB=disposable',
)
const base = STARTER_API.replace(/\/+$/, '')
assert.match(base, /^https?:\/\/[^?#]+\/api\/v1$/)
async function request(token, path, method = 'GET', body, expected = 200) {
  const response = await fetch(base + path, {
    method,
    redirect: 'error',
    body: JSON.stringify(body),
    headers: {
      'Content-Type': 'application/json',
      ...(token && { Authorization: `Bearer ${token}` }),
    },
  })
  assert.equal(
    response.status,
    expected,
    `${method} ${path} returned ${response.status}, expected ${expected}`,
  )
  const result = await response.json()
  assert.equal(result.code, expected === 200 ? 0 : expected)
  if (!response.ok) {
    assert.ok(result.requestId && result.errorCode)
    assert.equal(result.requestId, response.headers.get('X-Request-ID'))
    if (expected === 403) assert.equal(result.errorCode, 'FORBIDDEN')
    assert.equal(result.data, null)
  }
  return result.data
}
const login = async (username, password) =>
  (await request('', '/auth/login', 'POST', { username, password })).accessToken
const admin = await login('admin', ADMIN_PASSWORD)
const api = (...args) => request(admin, ...args)
const list = 'system:notice:list',
  publish = 'system:notice:publish'
const code = 'notice_' + randomBytes(6).toString('hex')
const password = randomBytes(18).toString('hex')
const member = (await api('/roles')).find((r) => r.code === 'member')
await api('/users', 'POST', {
  username: code,
  password,
  nickname: '通知测试',
  roleIds: [member.id],
})
const user = await login(code, password)
const me = await request(user, '/auth/me')
const actor = await api('/auth/me')
const hasMenu = (profile) =>
  profile.menus.some((group) =>
    group.children?.some((m) => m.path === '/notices' && m.permission === list),
  )
assert.ok(hasMenu(me) && hasMenu(actor))
assert.ok(me.permissions.includes(list) && !me.permissions.includes(publish))
assert.ok(
  actor.permissions.includes(list) && actor.permissions.includes(publish),
)
const permissions = (await api('/permissions')).map((p) => p.code)
assert.ok(permissions.includes(list) && !permissions.includes(publish))
const logs = () => api('/audit-logs?pageSize=10')
const before = (await logs()).total
const body = { title: code, content: `第一行\n<b>${code}正文</b>` }
await request('', '/notices', 'GET', undefined, 401)
await request(user, '/notices', 'POST', body, 403)
await api('/notices?pageSize=101', 'GET', undefined, 400)
for (const invalid of [
  { title: ' ' },
  { content: '\n' },
  { title: '字'.repeat(121) },
  { content: '字'.repeat(2001) },
  { publisherId: me.id },
]) {
  await api('/notices', 'POST', { ...body, ...invalid }, 400)
}
const first = await api('/notices', 'POST', body)
const second = await api('/notices', 'POST', {
  title: `${code}更新`,
  content: '最新通知',
})
assert.match(first.id, /^[1-9]\d*$/)
assert.equal(first.publisherId, actor.id)
assert.equal(first.content, body.content)
assert.equal(first.isRead, false)
assert.ok(Number.isFinite(Date.parse(first.createdAt)))
const page = (token, n) =>
  request(token, `/notices?keyword=${code}&pageNum=${n}&pageSize=1`)
assert.deepEqual(await page(user, 1), {
  records: [second],
  pageNum: 1,
  pageSize: 1,
  total: 2,
})
assert.deepEqual((await page(user, 2)).records, [first])
assert.deepEqual((await page(user, 3)).records, [])
const read = `/notices/${first.id}/read`
await request(user, '/notices/0/read', 'PUT', undefined, 400)
await request(user, '/notices/18446744073709551615/read', 'PUT', undefined, 404)
assert.equal(await request(user, read, 'PUT', { userId: actor.id }), null)
await request(user, read, 'PUT')
assert.deepEqual((await page(user, 2)).records, [{ ...first, isRead: true }])
assert.equal((await page(user, 1)).records[0].isRead, false)
assert.equal((await page(admin, 2)).records[0].isRead, false)
await api(`/notices/${second.id}/read`, 'PUT')
assert.equal((await page(admin, 1)).records[0].isRead, true)
assert.equal((await page(user, 1)).records[0].isRead, false)
const audit = await logs()
assert.equal(audit.total, before + 2)
const changes = audit.records.slice(0, 2)
assert.deepEqual(
  changes.map((r) => r.targetId),
  [second.id, first.id],
)
assert.ok(
  changes.every(
    (r) =>
      r.action === publish &&
      r.actorId === actor.id &&
      !r.detail.includes(code),
  ),
)
const grant = (permission) => ({
  code,
  name: code,
  grants: [{ permission, scope: 'ALL' }],
})
await api('/roles', 'POST', grant(publish), 400)
await api('/roles', 'POST', grant(list))
const role = (await api('/roles')).find((r) => r.code === code)
const assign = (roleIds) => api(`/users/${me.id}/roles`, 'PUT', { roleIds })
await assign([])
await request(user, '/notices', 'GET', undefined, 403)
await request(user, read, 'PUT', undefined, 403)
await assign([role.id])
assert.equal((await page(user, 2)).records[0].isRead, true)
await request(user, '/notices', 'POST', body, 403)
console.log('站内通知 HTTP 验证通过')
