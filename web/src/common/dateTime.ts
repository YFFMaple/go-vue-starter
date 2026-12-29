const formatter = new Intl.DateTimeFormat('zh-CN', {
  dateStyle: 'medium',
  timeStyle: 'medium',
  hour12: false,
})

export function formatDateTime(value: string | null) {
  return value ? formatter.format(new Date(value)) : '—'
}
