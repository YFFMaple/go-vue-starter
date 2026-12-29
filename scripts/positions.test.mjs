import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

const { STARTER_API, ADMIN_PASSWORD, STARTER_TEST_DB } = process.env
assert.equal(
  STARTER_TEST_DB,
  'disposable',
  'Only use an isolated disposable database',
)
assert.ok(ADMIN_PASSWORD && STARTER_API)
const api = STARTER_API.replace(/\/$/, '')
assert.ok(api.endsWith('/api/v1'))
async function request(token, path, method = 'GET', body, expected = 200) {
  const response = await fetch(api + path, {
    method,
    redirect: 'error',
    body: JSON.stringify(body),
    headers: {
      Authorization: `Bearer ${token}`,
      'Content-Type': 'application/json',
    },
  })
  const { data } = await response.json()
  if (expected === null) return response.status
  assert.equal(
    response.status,
    expected,
    `${method} ${path} returned ${response.status}`,
  )
  return data
}
async function login(username, password) {
  return (await request('', '/auth/login', 'POST', { username, password }))
    .accessToken
}
const admin = await login('admin', ADMIN_PASSWORD)
const call = (...args) => request(admin, ...args)
const suffix = randomBytes(6).toString('hex')
const username = `pos_${suffix}`
const password = randomBytes(18).toString('hex')
const member = (await call('/roles')).find((r) => r.code === 'member')
await call('/users', 'POST', {
  username,
  nickname: '岗位测试',
  password,
  roleIds: [member.id],
})
const token = await login(username, password)
const me = await request(token, '/auth/me')
const path = `/users/${me.id}/positions`
const audit = () => call('/audit-logs?pageSize=50')
const before = (await audit()).total
const manage = 'system:position:manage'
const assign = 'system:user:position'
const permissions = [
  'system:position:list',
  'system:position:members',
  manage,
  assign,
]
const profile = await call('/auth/me')
for (const permission of permissions) {
  assert.ok(profile.permissions.includes(permission))
  assert.ok(!me.permissions.includes(permission))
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
const first = { code: `qa_${suffix}`, name: `测试${suffix}`, sortOrder: 20 }
const second = { code: `dev_${suffix}`, name: `开发${suffix}`, sortOrder: 10 }
const a = await call('/positions', 'POST', first)
const b = await call('/positions', 'POST', second)
assert.match(a.id, /^[1-9]\d*$/)
assert.equal(a.version, 1)
const item = `/positions/${a.id}`
const members = `${item}/members`
const edit = { ...first, sortOrder: 0, version: 1 }
const links = { positionIds: [b.id, a.id], version: 1 }
for (const [url, method, body] of [
  ['/positions', 'GET'],
  ['/positions', 'POST', first],
  [item, 'PUT', edit],
  [`${item}?version=1`, 'DELETE'],
  [members, 'GET'],
  [path, 'GET'],
  [path, 'PUT', links],
])
  await request(token, url, method, body, 403)
await call('/positions', 'POST', { ...first, name: '重码' }, 409)
await call('/positions', 'POST', { ...first, code: username }, 409)
await call('/positions', 'POST', { ...first, name: '  ' }, 400)
const page = await call(`/positions?keyword=${suffix}&pageSize=1`)
assert.equal(page.total, 2)
assert.deepEqual(page.records, [b])
assert.deepEqual(await call(item, 'PUT', edit), {
  ...a,
  sortOrder: 0,
  version: 2,
})
await call(item, 'PUT', edit, 409)
await call(`${item}?version=1`, 'DELETE', undefined, 409)
assert.deepEqual(await call(path), { version: 1, positionIds: [] })
const concurrent = await Promise.all(
  [1, 2].map(() => call(path, 'PUT', links, null)),
)
assert.deepEqual(concurrent.sort(), [200, 409])
const saved = { positionIds: [a.id, b.id], version: 2 }
assert.deepEqual(await call(path), saved)
await call(path, 'PUT', { version: 2, positionIds: [a.id, a.id] }, 400)
await call(
  path,
  'PUT',
  { version: 2, positionIds: [a.id, '9223372036854775807'] },
  404,
)
assert.deepEqual(await call(path), saved)
await call(`${item}?version=2`, 'DELETE', undefined, 409)
const result = await call(`${members}?keyword=${username}&pageSize=1`)
assert.equal(result.total, 1)
assert.deepEqual(result.records, [
  { id: me.id, username, nickname: '岗位测试', status: 1 },
])
assert.equal((await call(`${members}?keyword=admin`)).total, 0)
assert.deepEqual((await call(`${members}?pageNum=2&pageSize=1`)).records, [])
assert.deepEqual((await request(token, '/auth/me')).permissions, me.permissions)
assert.deepEqual(await call(path, 'PUT', { version: 2, positionIds: [b.id] }), {
  version: 3,
  positionIds: [b.id],
})
assert.equal((await call(members)).total, 0)
assert.equal((await call(`/positions/${b.id}/members`)).total, 1)
await call(`${item}?version=2`, 'DELETE')
await call(members, 'GET', undefined, 404)
assert.deepEqual(await call(path, 'PUT', { version: 3, positionIds: [] }), {
  version: 4,
  positionIds: [],
})
await call(`/positions/${b.id}?version=1`, 'DELETE')
assert.equal((await call(`/positions?keyword=${suffix}`)).total, 0)
const logs = await audit()
const expected = [
  [manage, a.id],
  [manage, b.id],
  [manage, a.id],
  [assign, me.id],
  [assign, me.id],
  [manage, a.id],
  [assign, me.id],
  [manage, b.id],
]
assert.equal(logs.total - before, expected.length)
const changes = logs.records.slice(0, expected.length).reverse()
assert.deepEqual(
  changes.map((row) => [row.action, row.targetId]),
  expected,
)
assert.ok(
  changes.every(
    (row) =>
      row.actorId === profile.id &&
      row.detail &&
      !row.detail.includes(password),
  ),
)
console.log('岗位管理、成员、权限、版本、关联保护和审计通过')
