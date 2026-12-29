export interface Versioned {
  id: string
  version: number
}
export interface Ordered extends Versioned {
  enabled: boolean
  sortOrder: number
}
export interface Dictionary extends Ordered {
  name: string
  code: string
}
export interface DictionaryItem extends Ordered {
  dictionaryId: string
  label: string
  value: string
}
export const parameterTypes = {
  string: '文本',
  integer: '整数',
  number: '数值',
  boolean: '布尔值',
}
export interface Parameter extends Versioned {
  key: string
  name: string
  type: keyof typeof parameterTypes
  value: string
}

export function validText(value: unknown, max: number): value is string {
  return typeof value === 'string' && !!value.trim() && [...value].length <= max
}
export function validCode(code: unknown): code is string {
  return (
    typeof code === 'string' &&
    code.length <= 64 &&
    /^[a-z][a-z0-9]*([._-][a-z0-9]+)*$/.test(code)
  )
}
const sensitive =
  /password|passwd|passphrase|pwd|secret|token|credential|apikey|privatekey|accesskey|signingkey|encryptionkey|auth|cookie|session|jwt|dsn|database|redis|smtp|pem|certificate|^db/
export const codeHint =
  '以小写字母开头，仅用小写字母和数字，可用单个点、下划线或连字符分段'
export function keyError(key: string) {
  if (!validCode(key)) return `参数键须${codeHint}`
  return sensitive.test(key.replace(/[._-]/g, ''))
    ? '不能使用涉及凭据或连接配置的敏感参数键'
    : ''
}
export function valueError(type: string, value: string) {
  if (!validText(value, 1024)) return '参数值不能为空或超过 1024 个字符'
  switch (type) {
    case 'string':
      return ''
    case 'boolean':
      return value === 'true' || value === 'false' ? '' : '请选择布尔值'
    case 'integer':
      if (!/^(0|-?[1-9]\d*)$/.test(value))
        return '请输入整数，不允许前导零、正号或负零'
      return BigInt.asIntN(64, BigInt(value)).toString() === value
        ? ''
        : '整数超出有符号 64 位范围'
    case 'number':
      return /^-?(0|[1-9]\d*)(\.\d+)?([eE][+-]?\d+)?$/.test(value) &&
        Number.isFinite(Number(value))
        ? ''
        : '请输入有限十进制数，可使用科学计数法'
    default:
      return '请选择参数类型'
  }
}
