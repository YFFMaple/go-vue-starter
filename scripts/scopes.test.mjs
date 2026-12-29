import assert from 'node:assert/strict'
import { randomBytes } from 'node:crypto'

const base = process.env.STARTER_API || 'http://127.0.0.1:8080/api/v1'
assert.ok(
  process.env.ADMIN_PASSWORD && process.env.STARTER_TEST_DB === 'disposable',
)
const tag = randomBytes(6).toString('hex')
const password = randomBytes(18).toString('hex')
async function call(token, path, method = 'GET', body, expected = 200) {
  const res = await fetch(base + path, {
    method,
    headers: {
      Authorization: `Bearer ${token}`,
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(body),
  })
  const json = await res.json()
  const requestId = res.headers.get('x-request-id')
  assert.ok(requestId)
  if (expected >= 400) {
    assert.equal(json.code, expected)
    assert.equal(json.requestId, requestId)
    assert.ok(json.errorCode)
    assert.equal(json.data, null)
  }
  assert.equal(
    res.status,
    expected,
    `${method} ${path}: ${res.status} ${json.message}`,
  )
  return json.data
}
const login = async (username, password) =>
  (await call('', '/auth/login', 'POST', { username, password })).accessToken
const admin = await login('admin', process.env.ADMIN_PASSWORD)
const createDept = (name, parentId) =>
  call(admin, '/departments', 'POST', { name: tag + name, parentId })
const root = await createDept('root')
const child = await createDept('child', root.id)
const leaf = await createDept('leaf', child.id)
const other = await createDept('other')
const outside = await createDept('outside', other.id)
const list = 'system:user:list',
  exp = 'system:user:export'
const grants = (scope) =>
  [list, exp].map((permission) => ({ permission, scope }))
const roles = () => call(admin, '/roles')
async function role(suffix, grants, departmentIds) {
  const code = tag + suffix
  await call(admin, '/roles', 'POST', {
    code,
    name: code,
    grants,
    departmentIds,
  })
  return (await roles()).find((r) => r.code === code)
}
const local = await role('local', grants('DEPT'))
const tree = await role('tree', grants('DEPT_TREE'))
const custom = await role('custom', grants('CUSTOM'), [other.id])
const customRead = await role(
  'read',
  [{ permission: list, scope: 'CUSTOM' }],
  [outside.id],
)
const allRead = await role('all', [{ permission: list, scope: 'ALL' }])
assert.deepEqual(custom.departmentIds, [other.id])
const user = async (suffix, department) => {
  const username = tag + suffix
  await call(admin, '/users', 'POST', {
    username,
    nickname: username,
    password,
    roleIds: [local.id],
  })
  const {
    records: [u],
  } = await call(admin, `/users?keyword=${username}`)
  if (department)
    await call(admin, `/users/${u.id}/department`, 'PUT', {
      departmentId: department.id,
    })
  return u
}
const actor = await user('actor')
await user('peer', root)
await user('junior', child)
await user('deep', leaf)
await user('other', other)
await user('outside', outside)
const token = await login(actor.username, password)
const previewPath = `/users/${actor.id}/permissions`
const preview = async () => {
  const data = await call(admin, previewPath)
  assert.equal(data.id, actor.id)
  assert.equal(data.username, actor.username)
  assert.equal(data.status, 1)
  assert.ok(
    data.permissions.every((p) => p.name && Array.isArray(p.departmentIds)),
  )
  return Object.fromEntries(data.permissions.map((p) => [p.permission, p]))
}
await call(token, previewPath, 'GET', undefined, 403)
await call(admin, '/users/0/permissions', 'GET', undefined, 400)
await call(
  admin,
  '/users/18446744073709551615/permissions',
  'GET',
  undefined,
  404,
)
assert.deepEqual((await preview())[list].scopes, ['DEPT'])
const assign = (...roles) =>
  call(admin, `/users/${actor.id}/roles`, 'PUT', {
    roleIds: roles.map((r) => r.id),
  })
async function check(view, download = view) {
  const page = await call(token, `/users?keyword=${tag}`)
  const rows = await call(token, '/users/export', 'POST', { keyword: tag })
  const names = (rows) => rows.map((u) => u.username.slice(tag.length)).sort()
  assert.equal(page.total, view.length)
  assert.deepEqual(names(page.records), [...view].sort())
  assert.deepEqual(names(rows), [...download].sort())
}
await check([])
await assign(tree)
await check([])
await call(admin, `/users/${actor.id}/department`, 'PUT', {
  departmentId: root.id,
})
await check(['actor', 'peer', 'junior', 'deep'])
await assign(local)
await check(['actor', 'peer'])
await assign(local, custom, customRead)
const mixed = await preview()
assert.deepEqual(mixed[list].departmentIds, [other.id, outside.id])
assert.deepEqual(mixed[exp].departmentIds, [other.id])
assert.deepEqual(mixed[list].scopes.sort(), ['CUSTOM', 'DEPT'])
await assign(allRead, custom)
const broad = await preview()
assert.deepEqual(broad[list].scopes, ['ALL'])
assert.deepEqual(broad[list].departmentIds, [])
assert.deepEqual(broad[exp].departmentIds, [other.id])
await assign(local, custom, customRead)
await check(['actor', 'peer', 'other', 'outside'], ['actor', 'peer', 'other'])
assert.equal((await call(token, `/users?departmentId=${leaf.id}`)).total, 0)
assert.deepEqual(
  await call(token, '/users/export', 'POST', { departmentId: outside.id }),
  [],
)
await assign(allRead, local)
await check(
  ['actor', 'peer', 'junior', 'deep', 'other', 'outside'],
  ['actor', 'peer'],
)
await assign(tree)
await call(admin, `/departments/${child.id}`, 'PUT', {
  ...child,
  parentId: other.id,
})
await check(['actor', 'peer'])
await assign(custom)
await check(['other'])
const edit = (ids, expected) =>
  call(
    admin,
    `/roles/${custom.id}`,
    'PUT',
    { ...custom, departmentIds: ids },
    expected,
  )
for (const ids of [[], ['0'], [leaf.id, leaf.id], ['18446744073709551615']])
  await edit(ids, 400)
await check(['other'])
await edit([leaf.id, root.id], 200)
await edit([other.id], 409)
await check(['actor', 'peer', 'deep'])
await call(admin, `/users/${actor.id}/department`, 'DELETE')
await check(['peer', 'deep'])
await assign(customRead)
await call(token, '/users/export', 'POST', {}, 403)
await call(token, '/roles', 'GET', undefined, 403)
await call(token, '/departments', 'GET', undefined, 403)
assert.equal((await preview())[exp], undefined)
await call(admin, `/users/${actor.id}/status`, 'PATCH', { status: 0 })
const disabled = await call(admin, previewPath)
assert.equal(disabled.status, 0)
assert.deepEqual(disabled.permissions, [])
await call(admin, `/users/${actor.id}/status`, 'PATCH', { status: 1 })
assert.deepEqual((await preview())[list].departmentIds, [outside.id])
const empty = await createDept('empty')
await role('locked', grants('CUSTOM'), [empty.id])
await call(
  admin,
  `/departments/${empty.id}?version=1`,
  'DELETE',
  undefined,
  400,
)
const left = await createDept('left'),
  right = await createDept('right')
const move = async (d, parentId) =>
  (
    await fetch(`${base}/departments/${d.id}`, {
      method: 'PUT',
      headers: {
        Authorization: `Bearer ${admin}`,
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({ ...d, parentId }),
    })
  ).status
assert.deepEqual(
  (await Promise.all([move(left, right.id), move(right, left.id)])).sort(),
  [200, 400],
)
console.log(
  'Department scopes, role unions, rollback, live revocation and concurrent moves passed',
)
