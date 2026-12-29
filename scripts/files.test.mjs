import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

const { STARTER_API, ADMIN_PASSWORD, STARTER_TEST_DB } = process.env
assert.ok(
  STARTER_API && ADMIN_PASSWORD && STARTER_TEST_DB === 'disposable',
  'Set STARTER_API, ADMIN_PASSWORD and STARTER_TEST_DB=disposable',
)
const base = STARTER_API.replace(/\/+$/, '')
assert.ok(new URL(base).pathname.endsWith('/api/v1'))

async function request(token, path, method = 'GET', body, expected = 200) {
  const headers = token ? { Authorization: `Bearer ${token}` } : {}
  if (body && !(body instanceof FormData)) {
    headers['Content-Type'] = 'application/json'
    body = JSON.stringify(body)
  }
  const response = await fetch(base + path, {
    method,
    headers,
    body,
    redirect: 'error',
  })
  assert.equal(
    response.status,
    expected,
    `${method} ${path} returned ${response.status}`,
  )
  if (path.endsWith('/download') && expected === 200) return response
  return (await response.json()).data
}
const login = async (username, password) =>
  (await request('', '/auth/login', 'POST', { username, password })).accessToken
const suffix = randomBytes(8).toString('hex')
const name = `测试-${suffix}.bin`
const bytes = randomBytes(32)
function form(filename = name, content = bytes) {
  const data = new FormData()
  data.append('file', new Blob([content]), filename)
  return data
}
const admin = await login('admin', ADMIN_PASSWORD)
const member = (await request(admin, '/roles')).find((r) => r.code === 'member')
const username = `file_${suffix}`
const password = randomBytes(18).toString('hex')
await request(admin, '/users', 'POST', {
  username,
  password,
  nickname: '文件测试',
  roleIds: [member.id],
})
const token = await login(username, password)
const list = `/files?pageNum=1&pageSize=1&keyword=${suffix}`
await request('', '/files', 'GET', undefined, 401)
await request(token, '/files', 'GET', undefined, 403)
await request(token, '/files', 'POST', form(), 403)
await request(admin, '/files?pageSize=101', 'GET', undefined, 400)
await request(admin, '/files', 'POST', form('../bad.txt'), 400)
await request(admin, '/files', 'POST', form(name, ''), 400)
const f = await request(admin, '/files', 'POST', form())
assert.match(f.id, /^\d+$/)
assert.equal(f.size, bytes.length)
assert.equal(f.name, name)
assert.ok(!('objectKey' in f))
const path = `/files/${f.id}`
const page = await request(admin, list)
assert.equal(page.total, 1)
assert.equal(page.records[0].id, f.id)
assert.equal(
  (await request(admin, list.replace('pageNum=1', 'pageNum=2'))).records.length,
  0,
)
await request('', `${path}/download`, 'GET', undefined, 401)
await request(token, `${path}/download`, 'GET', undefined, 403)
await request(token, path, 'DELETE', undefined, 403)
const response = await request(admin, `${path}/download`)
assert.match(response.headers.get('content-disposition'), /^attachment/)
assert.equal(response.headers.get('x-content-type-options'), 'nosniff')
assert.deepEqual(Buffer.from(await response.arrayBuffer()), bytes)
await request(admin, path, 'DELETE')
await request(admin, path, 'DELETE', undefined, 404)
await request(admin, `${path}/download`, 'GET', undefined, 404)
assert.equal((await request(admin, list)).total, 0)
const logs = await request(admin, '/audit-logs?pageSize=100')
assert.deepEqual(
  logs.records
    .filter((l) => l.targetId === f.id && l.action.startsWith('system:file:'))
    .map((l) => [l.username, l.action]),
  ['delete', 'download', 'upload'].map((a) => ['admin', `system:file:${a}`]),
)
console.log('File management integration passed')
