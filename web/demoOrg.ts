import type { DemoContext } from './demoContext'
import {
  validOrder,
  validCode,
  type DepartmentNode,
  type Position,
  type UserPositions,
  type OrgItem,
} from './src/views/organization'

const departments: DepartmentNode[] = [
  { id: '1', name: '总部', parentId: null, sortOrder: 0, version: 1 },
  { id: '2', name: '研发部', parentId: '1', sortOrder: 10, version: 1 },
  { id: '3', name: '运营部', parentId: '1', sortOrder: 20, version: 1 },
]
const positions: Position[] = [
  { id: '1', name: '工程师', code: 'engineer', sortOrder: 10, version: 1 },
  { id: '2', name: '项目经理', code: 'manager', sortOrder: 20, version: 1 },
]
const assignments = new Map<string, UserPositions>()
let nextId = 4
function order(a: OrgItem, b: OrgItem) {
  return a.sortOrder - b.sortOrder || Number(a.id) - Number(b.id)
}
function tree(parentId: string | null): DepartmentNode[] {
  return departments
    .filter((d) => d.parentId === parentId)
    .sort(order)
    .map((d) => ({ ...d, children: tree(d.id) }))
}
function matches(keyword: string, ...values: string[]) {
  return values.some((value) =>
    value.toLowerCase().includes(keyword.trim().toLowerCase()),
  )
}
function member(userId: string, positionId: string) {
  return assignments.get(userId)?.positionIds.includes(positionId)
}

export function demoOrg(ctx: DemoContext): boolean {
  const { pathname, method, searchParams, keyword, users, send, page, record } =
    ctx
  const body = ctx.body ?? {}
  const route = `${method} ${pathname}`
  function fail(code: number, message: string) {
    send(null, code, message)
    return true
  }
  const missing = () => fail(404, '记录不存在')
  const conflict = () => fail(409, '数据已变更，请刷新后重试')
  const invalid = () => fail(400, '请检查输入')
  const exporting = route === 'POST /users/export'
  const filter = exporting
    ? body.departmentId
    : searchParams.get('departmentId')
  if ((exporting || route === 'GET /users') && filter) {
    const term = exporting ? (body.keyword ?? '') : keyword
    const rows = users.filter(
      (u) => u.departmentId === filter && matches(term, u.username, u.nickname),
    )
    if (exporting) {
      if (rows.length > 5000)
        return fail(400, '导出最多支持 5000 条，请缩小查询范围')
      record(
        'system:user:export',
        users[0]?.id ?? '',
        `导出 ${rows.length} 条用户记录`,
      )
      send(
        rows.map(({ username, nickname, status }) => ({
          username,
          nickname,
          status,
        })),
      )
    } else page(rows)
    return true
  }
  const userRoute = /^\/users\/(\d+)\/(department|positions)$/.exec(pathname)
  if (userRoute) {
    const [, userId, action] = userRoute
    const department = action === 'department'
    if (method !== 'PUT' && method !== (department ? 'DELETE' : 'GET'))
      return false
    const user = users.find((u) => u.id === userId)
    if (!user) return missing()
    if (department) {
      const id = method === 'DELETE' ? null : body.departmentId
      if (method === 'PUT' && !departments.some((d) => d.id === id))
        return fail(400, '请选择有效部门')
      user.departmentId = id
      record(
        'system:user:department',
        user.id,
        id ? `调入部门 #${id}` : '移出部门',
      )
      send(null)
    } else {
      const current = assignments.get(user.id) ?? {
        positionIds: [],
        version: 1,
      }
      if (method === 'GET') {
        send(current)
        return true
      }
      const ids = body.positionIds
      if (
        !Array.isArray(ids) ||
        ids.length > 100 ||
        ids.some((id) => typeof id !== 'string' || !/^\d+$/.test(id)) ||
        new Set(ids).size !== ids.length ||
        !Number.isInteger(body.version) ||
        body.version < 1
      )
        return invalid()
      if (body.version !== current.version) return conflict()
      if (ids.some((id) => !positions.some((p) => p.id === id)))
        return missing()
      const updated = {
        positionIds: [...ids].sort((a, b) => Number(a) - Number(b)),
        version: current.version + 1,
      }
      assignments.set(user.id, updated)
      record(
        'system:user:position',
        user.id,
        `用户岗位从 ${current.positionIds.length} 项调整为 ${ids.length} 项`,
      )
      send(updated)
    }
    return true
  }
  if (route === 'GET /departments') {
    send(tree(null))
    return true
  }
  if (route === 'GET /positions') {
    page(positions.filter((p) => matches(keyword, p.name, p.code)).sort(order))
    return true
  }
  const members = /^GET \/positions\/(\d+)\/members$/.exec(route)
  if (members) {
    if (!positions.some((p) => p.id === members[1])) return missing()
    page(
      users
        .filter(
          (u) =>
            member(u.id, members[1]) &&
            matches(keyword, u.username, u.nickname),
        )
        .map(({ id, username, nickname, status }) => ({
          id,
          username,
          nickname,
          status,
        })),
    )
    return true
  }
  const resource = /^\/(departments|positions)(?:\/(\d+))?$/.exec(pathname)
  if (!resource) return false
  const id = resource[2]
  if (id ? method !== 'PUT' && method !== 'DELETE' : method !== 'POST')
    return false
  const department = resource[1] === 'departments'
  const items = department ? departments : positions
  const permission = department
    ? 'system:department:manage'
    : 'system:position:manage'
  const label = department ? '部门' : '岗位'
  const index = items.findIndex((item) => item.id === id)
  const current = items[index]
  if (id && !current) return missing()
  const version =
    method === 'DELETE'
      ? Number(searchParams.get('version'))
      : (body.version ?? 0)
  if (!Number.isInteger(version) || (id ? version < 1 : version !== 0))
    return invalid()
  if (current && current.version !== version) return conflict()
  if (method === 'DELETE') {
    if (
      department &&
      (departments.some((d) => d.parentId === id) ||
        users.some((u) => u.departmentId === id))
    )
      return fail(400, '请先移走下级部门和所属用户')
    if (!department && users.some((u) => member(u.id, id)))
      return fail(409, '请先移走岗位成员')
    items.splice(index, 1)
    record(permission, id, `删除${label}：${current.name}`)
    send(null)
    return true
  }
  const name = typeof body.name === 'string' ? body.name.trim() : ''
  const sortOrder = body.sortOrder ?? 0
  if (!name || [...name].length > 64 || !validOrder(sortOrder)) return invalid()
  const saved = {
    id: id || String(nextId),
    name,
    sortOrder,
    version: version + 1,
  }
  if (department) {
    const parentId = body.parentId ?? null
    for (let parent = parentId; parent !== null;) {
      const node = departments.find((d) => d.id === parent)
      if (!node || parent === id)
        return fail(400, '上级部门无效，不能移到自身或下级部门')
      parent = node.parentId
    }
    if (
      departments.some(
        (d) =>
          d.id !== id &&
          d.parentId === parentId &&
          d.name.toLowerCase() === name.toLowerCase(),
      )
    )
      return fail(409, '同一上级下已有同名部门')
    departments[index < 0 ? departments.length : index] = { ...saved, parentId }
  } else {
    const code = typeof body.code === 'string' ? body.code.trim() : ''
    if (!validCode(code) || /\p{Cc}/u.test(name)) return invalid()
    if (
      positions.some(
        (p) =>
          p.id !== id &&
          (p.code.toLowerCase() === code.toLowerCase() ||
            p.name.toLowerCase() === name.toLowerCase()),
      )
    )
      return fail(409, '岗位名称或编码已存在')
    positions[index < 0 ? positions.length : index] = { ...saved, code }
  }
  if (!id) nextId++
  record(permission, saved.id, `${id ? '更新' : '新增'}${label}：${name}`)
  send(items[index < 0 ? items.length - 1 : index])
  return true
}
