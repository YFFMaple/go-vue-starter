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
  return (await response.json()).data
}
const login = async (username, password) =>
  (await request('', '/auth/login', 'POST', { username, password })).accessToken
const admin = await login('admin', ADMIN_PASSWORD)
const api = (...args) => request(admin, ...args)
const code = 'settings_' + randomBytes(6).toString('hex')
const password = randomBytes(18).toString('hex')
const member = (await api('/roles')).find((r) => r.code === 'member')
await api('/users', 'POST', {
  username: code,
  nickname: '配置测试',
  password,
  roleIds: [member.id],
})
const user = await login(code, password)
const uid = (await request(user, '/auth/me')).id
const opts = `/dictionary-options/${code}`
const options = () => request(user, opts)
await request('', opts, 'GET', undefined, 401)
const logs = () => api('/audit-logs?pageSize=100')
const before = (await logs()).total
for (const path of ['/dictionaries', '/dictionaries/1/items', '/parameters']) {
  await request(user, path, 'GET', undefined, 403)
  await request(user, path, 'POST', {}, 403)
  await api(path + '?pageSize=101', 'GET', undefined, 400)
}
await request(user, '/parameters/' + code, 'GET', undefined, 403)
assert.deepEqual(await options(), [])
const dict = { code, name: '测试分类', enabled: true, sortOrder: 9999 }
for (const bad of [
  { code: 'A' },
  { name: ' ' },
  { sortOrder: 10000 },
  { enabled: null },
]) {
  await api('/dictionaries', 'POST', { ...dict, ...bad }, 400)
}
const d = await api('/dictionaries', 'POST', dict)
assert.equal(typeof d.id, 'string')
assert.equal((await api('/dictionaries?keyword=' + code)).records[0].id, d.id)
await api('/dictionaries', 'POST', dict, 409)
const path = `/dictionaries/${d.id}`
const items = path + '/items'
const a = { label: '甲', value: 'a', enabled: true, sortOrder: 10 }
const b = { label: '乙', value: 'b', enabled: true, sortOrder: 0 }
await api(items, 'POST', { ...a, sortOrder: -1 }, 400)
assert.deepEqual(await options(), [])
const first = await api(items, 'POST', a)
assert.deepEqual(await options(), [{ label: '甲', value: 'a' }])
assert.deepEqual(await options(), [{ label: '甲', value: 'a' }])
const second = await api(items, 'POST', b)
await api(items, 'POST', a, 409)
assert.deepEqual(
  (await api(items)).records.map((i) => i.id),
  [second.id, first.id],
)
assert.deepEqual(await options(), [
  { label: '乙', value: 'b' },
  { label: '甲', value: 'a' },
])
await api(path + '?version=1', 'DELETE', undefined, 409)
const item = `${items}/${second.id}`
await api(item, 'PUT', { ...second, enabled: false })
await api(item, 'PUT', second, 409)
await api(item + '?version=1', 'DELETE', undefined, 409)
assert.deepEqual(await options(), [{ label: '甲', value: 'a' }])
await api(path, 'PUT', { ...d, enabled: false, sortOrder: 0 })
assert.deepEqual(await options(), [])
await api(path, 'PUT', d, 409)
await api(item + '?version=2', 'DELETE')
await api(`${items}/${first.id}?version=1`, 'DELETE')
await api(path + '?version=1', 'DELETE', undefined, 409)
await api(path + '?version=2', 'DELETE')
const param = {
  key: code,
  name: '配置测试',
  type: 'integer',
  value: '9223372036854775807',
}
for (const bad of [
  { key: 'app.api_key' },
  { key: 'app.password' },
  { value: '9223372036854775808' },
  { value: '1.5' },
  { type: 'number', value: 'NaN' },
  { type: 'boolean', value: '1' },
  { type: 'string', value: '字'.repeat(1025) },
  { type: 'unknown' },
]) {
  await api('/parameters', 'POST', { ...param, ...bad }, 400)
}
const p = await api('/parameters', 'POST', param)
const byId = '/parameters/' + p.id
const byKey = '/parameters/' + code
assert.equal((await api(byKey)).value, param.value)
await api('/parameters', 'POST', param, 409)
await api(byId, 'PUT', { ...param, value: '0' }, 400)
await api(byId, 'PUT', { ...p, type: 'string' }, 409)
const results = await Promise.all(
  ['42', '43'].map((value) =>
    fetch(base + byId, {
      method: 'PUT',
      redirect: 'error',
      headers: {
        Authorization: `Bearer ${admin}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ ...p, value }),
    }),
  ),
)
assert.deepEqual(results.map((r) => r.status).sort(), [200, 409])
const updated = (await results.find((r) => r.ok).json()).data
assert.equal(updated.version, 2)
assert.equal((await api(byKey)).value, updated.value)
assert.equal((await api('/parameters?keyword=' + code)).records[0].id, p.id)
await api(byId + '?version=1', 'DELETE', undefined, 409)
await api(byId + '?version=2', 'DELETE')
await api(byKey, 'GET', undefined, 404)
const audit = await logs()
assert.equal(audit.total, before + 11)
assert.deepEqual(
  audit.records.slice(0, 11).map((row) => row.action),
  [
    ...Array(3).fill('system:parameter:manage'),
    ...Array(8).fill('system:dictionary:manage'),
  ],
)
assert.equal(audit.records[0].targetId, p.id)
assert.ok(!JSON.stringify(audit.records.slice(0, 11)).includes(param.value))
await api('/roles', 'POST', {
  code,
  name: code,
  grants: [{ permission: 'system:dictionary:list', scope: 'ALL' }],
})
const role = (await api('/roles')).find((r) => r.code === code)
await api(`/users/${uid}/roles`, 'PUT', { roleIds: [member.id, role.id] })
await request(user, '/dictionaries')
await request(user, '/dictionaries', 'POST', dict, 403)
await request(user, '/parameters', 'GET', undefined, 403)
await api(`/roles/${role.id}`, 'PUT', {
  name: code,
  version: role.version,
  grants: [],
})
await request(user, '/dictionaries', 'GET', undefined, 403)
console.log('Settings integration passed')
