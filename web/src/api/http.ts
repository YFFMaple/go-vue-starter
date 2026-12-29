import axios, { type AxiosRequestConfig } from 'axios'
export const http = axios.create({
  baseURL: '/api/v1',
  timeout: 15000,
  withCredentials: true,
})
export async function send<T>(config: AxiosRequestConfig, token?: string) {
  const { data } = await http.request<{
    code: number
    message: string
    data: T
  }>({ ...config, headers: token ? { Authorization: `Bearer ${token}` } : {} })
  if (config.responseType === 'blob' && data instanceof Blob) return data as T
  if (data && data.code !== 0) throw new Error(data.message || '操作失败')
  return data?.data
}
export function status(e: unknown) {
  return axios.isAxiosError(e) ? e.response?.status : undefined
}
export function feedback(e: unknown) {
  if (axios.isAxiosError(e)) {
    const response = e.response
    if (!response) return '无法连接服务器，请检查网络'
    const message = response.data?.message || '请求失败，请稍后重试'
    const id = response.data?.requestId || response.headers?.['x-request-id']
    return response.status >= 500 && id
      ? `${message}（请求编号 ${id}）`
      : String(message)
  }
  return e instanceof Error ? e.message : '操作失败，请重试'
}
