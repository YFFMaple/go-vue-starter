import type { DemoContext } from './demoContext'
import type { Task, TaskRun } from './src/api/tasks'
import { P } from './src/api/models'

const task: Task = {
  id: '1',
  code: 'user_counts',
  name: '账号统计',
  enabled: false,
  intervalSeconds: 3600,
  nextRunAt: null,
  lastRunAt: null,
  lastSuccess: null,
  lastResult: '',
  version: 1,
}
const runs: TaskRun[] = []

export function demoTasks(ctx: DemoContext): boolean {
  const { pathname, method, body, send, searchParams, keyword, record, users } =
    ctx
  const match = /^\/tasks(?:\/([^/]+)(?:\/(run|runs))?)?$/.exec(pathname)
  if (!match) return false
  const [, id, action] = match
  function fail(code: number, message: string) {
    send(null, code, message)
    return true
  }
  const invalid = () => fail(400, '请求参数不合法')
  const conflict = () => fail(409, '记录已变更，请刷新后重试')
  if (
    id &&
    (!/^\d+$/.test(id) ||
      BigInt(id) === 0n ||
      BigInt(id) > 18446744073709551615n)
  )
    return invalid()
  const found = id && BigInt(id).toString() === task.id
  if (method === 'GET' && (!id || action === 'runs')) {
    const num = searchParams.get('pageNum') || '1',
      size = searchParams.get('pageSize') || '20'
    if (
      !/^\d+$/.test(num) ||
      Number(num) < 1 ||
      Number(num) > 10000000 ||
      !/^\d+$/.test(size) ||
      Number(size) < 1 ||
      Number(size) > 100 ||
      [...keyword].length > 64
    )
      return invalid()
    searchParams.set('pageSize', size)
    const has = (value: string) =>
      value.toLowerCase().includes(keyword.toLowerCase())
    ctx.page(
      id
        ? runs.filter((r) => found && (has(r.username) || has(r.result)))
        : [task].filter((t) => has(t.code) || has(t.name)),
    )
    return true
  }
  const manual = method === 'POST' && action === 'run'
  if (!id || (!manual && (method !== 'PUT' || action))) return false
  if (
    !Number.isInteger(body?.version) ||
    body.version < 1 ||
    body.version > 4294967295
  )
    return invalid()
  if (manual) {
    if (Object.keys(body).length !== 1) return invalid()
    if (!found) return fail(404, '记录不存在')
    if (body.version !== task.version) return conflict()
    const result = `演示账号总数 ${users.length}，已启用 ${users.filter((u) => u.status === 1).length}`
    const run: TaskRun = {
      id: String(runs.length + 1),
      taskId: task.id,
      source: 'manual',
      username: 'admin',
      finishedAt: new Date().toISOString(),
      success: true,
      result,
    }
    runs.unshift(run)
    task.lastRunAt = run.finishedAt
    task.lastSuccess = true
    task.lastResult = result
    task.version++
    record(P.manageTasks, task.id, `手动执行账号统计，${result}`)
    send(run)
  } else {
    const { enabled, intervalSeconds } = body
    if (
      Object.keys(body).length !== 3 ||
      typeof enabled !== 'boolean' ||
      !Number.isInteger(intervalSeconds) ||
      intervalSeconds < 10 ||
      intervalSeconds > 86400
    )
      return invalid()
    if (!found || body.version !== task.version) return conflict()
    task.enabled = enabled
    task.intervalSeconds = intervalSeconds
    task.version++
    record(
      P.manageTasks,
      task.id,
      `${enabled ? '启用' : '停用'}账号统计，间隔 ${intervalSeconds} 秒`,
    )
    send(task)
  }
  return true
}
