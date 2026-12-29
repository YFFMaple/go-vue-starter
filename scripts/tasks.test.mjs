import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'
import { setTimeout as wait } from 'node:timers/promises'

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
  assert.ok(
    [expected].flat().includes(response.status),
    `${method} ${path} returned ${response.status}, expected ${expected}`,
  )
  const result = await response.json()
  if (!response.ok) {
    assert.equal(result.code, response.status)
    assert.ok(result.errorCode && result.requestId)
    assert.equal(result.requestId, response.headers.get('X-Request-ID'))
    return result.errorCode
  }
  assert.equal(result.code, 0)
  return result.data
}
const login = async (username, password) =>
  (await request('', '/auth/login', 'POST', { username, password })).accessToken
const admin = await login('admin', ADMIN_PASSWORD)
const api = (...args) => request(admin, ...args)
const username = 'task_' + randomBytes(6).toString('hex')
const password = randomBytes(18).toString('hex')
const member = (await api('/roles')).find((r) => r.code === 'member')
await api('/users', 'POST', {
  username,
  nickname: '任务测试',
  password,
  roleIds: [member.id],
})
const user = await login(username, password)
const profile = await api('/auth/me')
const restricted = await request(user, '/auth/me')
const menu = (p) =>
  p.menus
    .flatMap((group) => group.children || [])
    .find((item) => item.path === '/tasks')
assert.equal(menu(profile).permission, 'system:task:list')
assert.equal(menu(restricted), undefined)
const permissions = await api('/permissions')
for (const code of ['system:task:list', 'system:task:manage']) {
  assert.ok(profile.permissions.includes(code))
  assert.ok(!restricted.permissions.includes(code))
  assert.ok(!permissions.some((p) => p.code === code))
}
const current = async () => (await api('/tasks?keyword=user_counts')).records[0]
const original = await current()
assert.equal(typeof original.id, 'string')
assert.equal(original.enabled, false)
const path = `/tasks/${original.id}`
const history = () => api(path + '/runs?pageSize=1')
const logs = async () =>
  (await api('/audit-logs?pageSize=100')).records.filter(
    (l) => l.action === 'system:task:manage' && l.targetId === original.id,
  )
const before = (await logs()).length
const previous = (await history()).total
await request('', '/tasks', 'GET', undefined, 401)
for (const [route, method] of [
  ['/tasks', 'GET'],
  [path + '/runs', 'GET'],
  [path, 'PUT'],
  [path + '/run', 'POST'],
]) {
  await request(user, route, method, method === 'GET' ? undefined : {}, 403)
}
await api('/tasks?pageSize=101', 'GET', undefined, 400)
await api('/tasks/0/runs', 'GET', undefined, 400)
const version = original.version
const config = { enabled: true, intervalSeconds: 10, version }
for (const bad of [
  { enabled: null },
  { intervalSeconds: 9 },
  { intervalSeconds: 86401 },
  { version: 0 },
  { command: 'unsupported' },
]) {
  await api(path, 'PUT', { ...config, ...bad }, 400)
}
await api(path + '/run', 'POST', { version, command: 'unsupported' }, 400)
assert.equal((await logs()).length, before)
const results = await Promise.all(
  [1, 2].map(() => api(path + '/run', 'POST', { version }, [200, 409])),
)
assert.equal(results.filter((r) => r === 'CONFLICT').length, 1)
const manual = results.find((r) => r.success)
assert.equal(manual.source, 'manual')
assert.equal(manual.username, 'admin')
assert.match(manual.result, /账号总数 \d+，已启用 \d+/)
const updated = await current()
assert.equal(updated.nextRunAt, null)
assert.equal(updated.lastResult, manual.result)
assert.equal(updated.lastRunAt, manual.finishedAt)
assert.equal((await history()).records[0].id, manual.id)
await api(path, 'PUT', config, 409)
assert.equal((await logs()).length, before + 1)
const enabled = await api(path, 'PUT', { ...config, version: updated.version })
try {
  assert.ok(enabled.enabled && enabled.nextRunAt)
  const deadline = Date.now() + 25000
  let latest
  do {
    await wait(500)
    latest = await history()
  } while (latest.total === previous + 1 && Date.now() < deadline)
  assert.equal(latest.total, previous + 2, 'expected one scheduled execution')
  const run = latest.records[0]
  assert.equal(run.source, 'scheduled')
  assert.equal(run.success, true)
  assert.ok(Date.parse(run.finishedAt) >= Date.parse(enabled.nextRunAt))
  const after = await current()
  assert.equal(after.lastRunAt, run.finishedAt)
  assert.equal(Date.parse(after.nextRunAt) - Date.parse(run.finishedAt), 10000)
} finally {
  const stopped = await api(path, 'PUT', {
    enabled: false,
    intervalSeconds: original.intervalSeconds,
    version: (await current()).version,
  })
  assert.equal(stopped.nextRunAt, null)
  assert.equal(stopped.enabled, false)
}
const audit = await logs()
assert.equal(audit.length, before + 4)
assert.equal(audit[1].actorId, '0')
assert.equal(audit[1].username, 'scheduler')
console.log('Task HTTP and scheduler checks passed')
