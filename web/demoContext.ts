import type { User } from './src/api/models'

export interface DemoContext {
  pathname: string
  method: string
  body: any
  searchParams: URLSearchParams
  keyword: string
  users: User[]
  send: (data: unknown, code?: number, message?: string) => void
  page: (items: unknown[]) => void
  record: (action: string, targetId: string, detail: string) => void
}
