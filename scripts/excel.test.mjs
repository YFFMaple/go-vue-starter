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
const mime = 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'
let admin = ''
async function request(
  path,
  method = 'GET',
  body,
  expected = 200,
  token = admin,
) {
  const multipart = body instanceof FormData
  const headers = { Authorization: `Bearer ${token}` }
  if (!multipart) headers['Content-Type'] = 'application/json'
  const response = await fetch(api + path, {
    method,
    headers,
    redirect: 'error',
    body: multipart ? body : JSON.stringify(body),
  })
  assert.equal(
    response.status,
    expected,
    `${method} ${path} returned ${response.status}`,
  )
  if (expected === 200 && path.startsWith('/positions/') && method === 'GET') {
    assert.equal(response.headers.get('content-type'), mime)
    assert.match(
      response.headers.get('content-disposition'),
      /^attachment;.*\.xlsx/,
    )
    const bytes = Buffer.from(await response.arrayBuffer())
    assert.equal(bytes.subarray(0, 4).toString(), 'PK\x03\x04')
    return bytes
  }
  const result = await response.json()
  if (expected !== 200) {
    assert.equal(result.code, expected)
    assert.ok(result.errorCode && result.requestId)
    assert.equal(result.requestId, response.headers.get('x-request-id'))
  } else assert.equal(result.code, 0)
  return result.data
}
function upload(bytes, expected, filename = 'positions.xlsx') {
  const form = new FormData()
  form.append('file', new Blob([bytes], { type: mime }), filename)
  return request('/positions/import', 'POST', form, expected)
}
const login = async (username, password) =>
  (await request('/auth/login', 'POST', { username, password }, 200, ''))
    .accessToken
admin = await login('admin', ADMIN_PASSWORD)
const suffix = randomBytes(6).toString('hex')
const username = `xls_${suffix}`
const password = randomBytes(18).toString('hex')
const member = (await request('/roles')).find((r) => r.code === 'member')
await request('/users', 'POST', {
  username,
  nickname: '表格测试',
  password,
  roleIds: [member.id],
})
const token = await login(username, password)
const audit = () => request('/audit-logs?pageSize=10')
const initial = (await audit()).total
for (const [path, method] of [
  ['template', 'GET'],
  ['export', 'GET'],
  ['import', 'POST'],
]) {
  await request(`/positions/${path}`, method, undefined, 403, token)
}
const template = await request('/positions/template')
await upload(template, 400)
await upload(template, 400, 'wrong.xls')
await upload(Buffer.from('broken'), 400)
await upload(Buffer.alloc(2 * 1024 * 1024 + 1), 413)
await request(
  `/positions/export?keyword=${'x'.repeat(65)}`,
  'GET',
  undefined,
  400,
)
assert.equal((await audit()).total, initial)

const create = (p) => request('/positions', 'POST', p)
const remove = (p) =>
  request(`/positions/${p.id}?version=${p.version}`, 'DELETE')
const list = () => request(`/positions?keyword=${suffix}`)
const first = await create({
  code: `a_${suffix}`,
  name: `=1+2_${suffix}`,
  sortOrder: 0,
})
const second = await create({
  code: `b_${suffix}`,
  name: `测试${suffix}`,
  sortOrder: 9999,
})
const unrelated = await create({
  code: `other_${username.slice(-8)}`,
  name: `其他${username.slice(-8)}`,
  sortOrder: 1,
})
const data = await request(`/positions/export?keyword=${suffix}`)
const logs = await audit()
assert.equal(logs.records[0].action, 'system:position:list')
assert.match(logs.records[0].detail, /导出 2 个岗位/)
await remove(first)
const before = (await audit()).total
await upload(data, 409)
assert.deepEqual((await list()).records, [second])
assert.equal((await audit()).total, before)
await remove(second)
assert.deepEqual(await upload(data, 200), { imported: 2 })
const after = await audit()
assert.equal(after.total, before + 2)
assert.equal(after.records[0].action, 'system:position:manage')
assert.match(after.records[0].detail, /导入新增 2 个岗位/)
assert.ok(!after.records[0].detail.includes(suffix))
const { records } = await list()
const fields = ({ code, name, sortOrder, version }) => ({
  code,
  name,
  sortOrder,
  version,
})
assert.deepEqual(records.map(fields), [first, second].map(fields))
for (const row of [...records, unrelated]) await remove(row)
console.log('岗位 Excel 权限、模板、限制、筛选导出、冲突回滚、回导与审计通过')
