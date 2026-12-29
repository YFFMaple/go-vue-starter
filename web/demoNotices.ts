import type { DemoContext } from './demoContext'
import { P } from './src/api/models'
import { noticeError, type Notice } from './src/api/notices'

const notices: Omit<Notice, 'isRead'>[] = []
const readers = new Map<string, Set<string>>()

export function demoNotices(ctx: DemoContext): boolean {
  const { pathname, method, body, users, searchParams, keyword, send, record } =
    ctx
  const read = /^\/notices\/([^/]+)\/read$/.exec(pathname)
  if (
    read
      ? method !== 'PUT'
      : pathname !== '/notices' || !['GET', 'POST'].includes(method)
  )
    return false
  const user = users[0]
  if (read) {
    const raw = read[1]
    if (
      !/^\d+$/.test(raw) ||
      !BigInt(raw) ||
      BigInt(raw) > 18446744073709551615n
    ) {
      send(null, 400, '通知编号必须是正整数')
    } else {
      const seen = readers.get(BigInt(raw).toString())
      if (!seen) send(null, 404, '通知不存在')
      else {
        seen.add(user.id)
        send(null)
      }
    }
    return true
  }
  if (method === 'GET') {
    const num = searchParams.get('pageNum') || '1'
    const size = searchParams.get('pageSize') || '20'
    const pageNum = Number(num),
      pageSize = Number(size)
    if (
      !/^\d+$/.test(num) ||
      !/^\d+$/.test(size) ||
      pageNum < 1 ||
      pageNum > 10000000 ||
      pageSize < 1 ||
      pageSize > 100 ||
      [...keyword].length > 64
    ) {
      send(null, 400, '请检查分页参数和关键词')
      return true
    }
    const k = keyword.trim().toLowerCase()
    const matches = notices.filter(
      (n) =>
        n.title.toLowerCase().includes(k) ||
        n.content.toLowerCase().includes(k),
    )
    const records = matches
      .slice((pageNum - 1) * pageSize, pageNum * pageSize)
      .map((n) => ({ ...n, isRead: readers.get(n.id)!.has(user.id) }))
    send({ records, total: matches.length, pageNum, pageSize })
    return true
  }
  if (user.username !== 'admin') {
    send(null, 403, '无操作权限')
    return true
  }
  if (
    typeof body?.title !== 'string' ||
    typeof body.content !== 'string' ||
    Object.keys(body).length !== 2
  ) {
    send(null, 400, '请仅提交通知标题和正文，均为纯文本')
    return true
  }
  const title = body.title.trim(),
    content = body.content.trim()
  const error = noticeError(title, content)
  if (error) send(null, 400, error)
  else {
    const id = String(notices.length + 1)
    const notice = {
      id,
      title,
      content,
      publisherId: user.id,
      createdAt: new Date().toISOString(),
    }
    notices.unshift(notice)
    readers.set(id, new Set())
    record(P.publishNotices, id, '发布全员站内通知')
    send({ ...notice, isRead: false })
  }
  return true
}
