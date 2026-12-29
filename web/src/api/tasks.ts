export interface Task {
  id: string
  code: string
  name: string
  enabled: boolean
  intervalSeconds: number
  nextRunAt: string | null
  lastRunAt: string | null
  lastSuccess: boolean | null
  lastResult: string
  version: number
}

export interface TaskRun {
  id: string
  taskId: string
  source: 'manual' | 'scheduled'
  username: string
  finishedAt: string
  success: boolean
  result: string
}
