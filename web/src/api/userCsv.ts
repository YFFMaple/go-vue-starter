import type { User } from './models'
export type ExportRow = Pick<User, 'username' | 'nickname' | 'status'>
function cell(text: string) {
  // Prevent spreadsheet applications from evaluating user-supplied formulas.
  const prefix = /^\s*[=+@\-＝＋＠－]/u.test(text) ? "'" : ''
  return `"${prefix}${text.replaceAll('"', '""')}"`
}
export function userCsv(rows: ExportRow[]) {
  return (
    '\uFEFF用户名,昵称,状态\r\n' +
    rows
      .map((row) =>
        [
          cell(row.username),
          cell(row.nickname),
          row.status ? '已启用' : '已禁用',
        ].join(','),
      )
      .join('\r\n')
  )
}
