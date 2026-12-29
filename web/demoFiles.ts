import type { Connect } from 'vite'
import type { DemoContext } from './demoContext'

const files = new Map<string, File>()
let nextId = 1
function info(id: string, file: File) {
  return {
    id,
    name: file.name,
    size: file.size,
    uploaderId: '1',
    createdAt: new Date(file.lastModified).toISOString(),
  }
}
export async function demoFiles(
  req: Connect.IncomingMessage,
  res: import('node:http').ServerResponse,
  { method, pathname, send, page, record, keyword }: DemoContext,
) {
  if (method === 'GET' && pathname === '/files')
    return page(
      [...files]
        .reverse()
        .filter(([, file]) => file.name.includes(keyword))
        .map(([id, file]) => info(id, file)),
    )
  if (method === 'POST' && pathname === '/files') {
    const limit = 10 * 1024 * 1024
    const chunks: Buffer[] = []
    let size = 0
    for await (const chunk of req) {
      size += chunk.length
      if (size > limit + 65536) return send(null, 413, '文件过大')
      chunks.push(chunk)
    }
    const data = await new Response(Buffer.concat(chunks), {
      headers: { 'content-type': req.headers['content-type'] || '' },
    }).formData()
    const file = data.get('file')
    if (!file || typeof file === 'string' || !file.size)
      return send(null, 400, '请选择非空文件')
    if (file.size > limit) return send(null, 413, '文件过大')
    if (
      [...files.values()].reduce((sum, item) => sum + item.size, 0) +
        file.size >
      limit * 4
    )
      return send(null, 400, '演示空间已满，请先删除文件')
    const id = String(nextId++)
    files.set(id, file)
    record('system:file:upload', id, file.name)
    return send(info(id, file))
  }
  const id = pathname.split('/')[2],
    file = files.get(id)
  if (!file) return send(null, 404, '文件不存在')
  if (method === 'GET' && pathname === `/files/${id}/download`) {
    res.writeHead(200, {
      'Content-Type': 'application/octet-stream',
      'Content-Disposition': `attachment; filename*=UTF-8''${encodeURIComponent(file.name)}`,
      'X-Content-Type-Options': 'nosniff',
      'Cache-Control': 'no-store',
    })
    res.end(Buffer.from(await file.arrayBuffer()))
    return
  }
  if (method === 'DELETE' && pathname === `/files/${id}`) {
    files.delete(id)
    record('system:file:delete', id, file.name)
    return send(null)
  }
  send(null, 405, '不支持的操作')
}
