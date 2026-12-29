import type { DemoContext } from './demoContext'
import {
  validText,
  validCode,
  keyError,
  valueError,
  type Dictionary,
  type DictionaryItem,
  type Parameter,
  type Ordered,
} from './src/views/settings'

const dictionaries = new Map<string, Dictionary>([
  [
    '1',
    {
      id: '1',
      code: 'task.priority',
      name: '任务优先级',
      enabled: true,
      sortOrder: 0,
      version: 1,
    },
  ],
])
const items = new Map<string, DictionaryItem>([
  [
    '2',
    {
      id: '2',
      dictionaryId: '1',
      label: '普通',
      value: 'normal',
      enabled: true,
      sortOrder: 10,
      version: 1,
    },
  ],
  [
    '3',
    {
      id: '3',
      dictionaryId: '1',
      label: '紧急',
      value: 'urgent',
      enabled: true,
      sortOrder: 20,
      version: 1,
    },
  ],
])
const parameters = new Map<string, Parameter>([
  [
    '4',
    {
      id: '4',
      key: 'ui.page_size',
      name: '默认每页条数',
      type: 'integer',
      value: '20',
      version: 1,
    },
  ],
])
let nextId = 5
function order(a: Ordered, b: Ordered) {
  return a.sortOrder - b.sortOrder || Number(a.id) - Number(b.id)
}
function validId(id: string) {
  return (
    /^\d+$/.test(id) && BigInt(id) > 0n && BigInt(id) <= 18446744073709551615n
  )
}
function positive(text: string, max: number) {
  return /^\d+$/.test(text) && Number(text) > 0 && Number(text) <= max
}

export function demoSettings(ctx: DemoContext): boolean {
  const { pathname, method, searchParams, keyword, send, record } = ctx
  function fail(code: number, message: string) {
    send(null, code, message)
    return true
  }
  const invalid = () => fail(400, '请求参数不合法')
  const conflict = () => fail(409, '数据已变更或不存在，请刷新后重试')
  const options = /^\/dictionary-options\/([^/]+)$/.exec(pathname)
  if (options && method === 'GET') {
    if (!validCode(options[1])) return invalid()
    const category = [...dictionaries.values()].find(
      (d) => d.code === options[1] && d.enabled,
    )
    send(
      [...items.values()]
        .filter((i) => i.dictionaryId === category?.id && i.enabled)
        .sort(order)
        .map(({ label, value }) => ({ label, value })),
    )
    return true
  }
  const match =
    /^\/(parameters|dictionaries)(?:\/([^/]+)(?:\/(items)(?:\/([^/]+))?)?)?$/.exec(
      pathname,
    )
  if (!match) return false
  const [, collection, segment, child, itemId] = match
  const parameter = collection === 'parameters'
  if (parameter && child) return false
  if (parameter && segment && method === 'GET') {
    if (keyError(segment)) return invalid()
    const row = [...parameters.values()].find((p) => p.key === segment)
    if (!row) return fail(404, '参数不存在')
    send(row)
    return true
  }
  const id = child ? itemId : segment
  if (
    id ? !['PUT', 'DELETE'].includes(method) : !['GET', 'POST'].includes(method)
  )
    return false
  if ((segment && !validId(segment)) || (itemId && !validId(itemId)))
    return invalid()
  const parent = child ? BigInt(segment).toString() : ''
  const children = () =>
    [...items.values()].filter((i) => i.dictionaryId === parent)
  if (method === 'GET') {
    const num = searchParams.get('pageNum') || '1',
      size = searchParams.get('pageSize') || '20'
    if (
      !positive(num, 10000000) ||
      !positive(size, 100) ||
      [...keyword].length > 64
    )
      return invalid()
    const matches = (name: string, code: string) =>
      name.toLowerCase().includes(keyword.toLowerCase()) ||
      code.includes(keyword)
    const rows = parameter
      ? [...parameters.values()]
          .filter((p) => matches(p.name, p.key))
          .sort((a, b) => (a.key < b.key ? -1 : 1))
      : child
        ? children()
            .filter((i) => matches(i.label, i.value))
            .sort(order)
        : [...dictionaries.values()]
            .filter((d) => matches(d.name, d.code))
            .sort(order)
    if (!searchParams.get('pageSize')) searchParams.set('pageSize', size)
    ctx.page(rows)
    return true
  }
  const body = ctx.body ?? {}
  const deleting = method === 'DELETE'
  const queryVersion = searchParams.get('version') || ''
  if (deleting && !positive(queryVersion, 4294967295)) return invalid()
  const version = deleting ? Number(queryVersion) : (body.version ?? 0)
  if (
    !Number.isInteger(version) ||
    (id ? version < 1 || version > 4294967295 : version !== 0)
  )
    return invalid()
  const store = parameter ? parameters : child ? items : dictionaries
  const targetId = id ? BigInt(id).toString() : String(nextId)
  const current = store.get(targetId)
  const stale =
    id &&
    (current?.version !== version ||
      (child && items.get(targetId)?.dictionaryId !== parent))
  const base = { id: targetId, version: version + 1 }
  const resource = parameter ? '系统参数' : child ? '字典条目' : '字典分类'
  if (deleting) {
    if (stale) return conflict()
    if (
      !parameter &&
      !child &&
      [...items.values()].some((i) => i.dictionaryId === targetId)
    )
      return fail(409, '请先清空分类下的条目')
    store.delete(targetId)
  } else if (parameter) {
    const { name, key, type, value } = body
    if (!validText(name, 64) || keyError(key) || valueError(type, value))
      return invalid()
    const previous = parameters.get(targetId)
    if (stale || (previous && (previous.key !== key || previous.type !== type)))
      return conflict()
    if (
      [...parameters.values()].some((p) => p.id !== targetId && p.key === key)
    )
      return fail(409, '参数键已存在')
    parameters.set(targetId, { ...base, name: name.trim(), key, type, value })
  } else {
    const { enabled, sortOrder = 0 } = body
    if (
      typeof enabled !== 'boolean' ||
      !Number.isInteger(sortOrder) ||
      sortOrder < 0 ||
      sortOrder > 9999
    )
      return invalid()
    if (child) {
      const { label, value } = body
      if (!validText(label, 64) || !validText(value, 128)) return invalid()
      if (stale || !dictionaries.has(parent)) return conflict()
      if (children().some((i) => i.id !== targetId && i.value === value.trim()))
        return fail(409, '该分类下已存在相同条目值')
      items.set(targetId, {
        ...base,
        dictionaryId: parent,
        label: label.trim(),
        value: value.trim(),
        enabled,
        sortOrder,
      })
    } else {
      const { name, code } = body
      if (!validText(name, 64) || !validCode(code)) return invalid()
      if (stale) return conflict()
      if (
        [...dictionaries.values()].some(
          (d) => d.id !== targetId && d.code === code,
        )
      )
        return fail(409, '分类编码已存在')
      dictionaries.set(targetId, {
        ...base,
        name: name.trim(),
        code,
        enabled,
        sortOrder,
      })
    }
  }
  if (!id) nextId++
  record(
    parameter ? 'system:parameter:manage' : 'system:dictionary:manage',
    targetId,
    (deleting ? '删除' : id ? '更新' : '新增') + resource,
  )
  send(deleting ? null : store.get(targetId))
  return true
}
