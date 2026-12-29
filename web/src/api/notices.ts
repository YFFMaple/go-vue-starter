export interface Notice {
  id: string
  title: string
  content: string
  publisherId: string
  createdAt: string
  isRead: boolean
}

export function noticeError(title: string, content: string) {
  if (!title || [...title].length > 120) return '通知标题须为 1 至 120 个字符'
  if (!content || [...content].length > 2000)
    return '通知正文须为 1 至 2000 个字符'
  return ''
}
