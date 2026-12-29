import { beforeEach, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { feedback, http } from '../src/api/http'

import { useSession } from '../src/store/session'
import { P } from '../src/api/models'
const denied = {
  isAxiosError: true,
  response: { status: 401, data: { message: '登录失效' } },
}
const me = {
  id: '9007199254740999',
  username: 'test',
  nickname: '测试',
  permissions: [P.users],
}
let handle: ReturnType<typeof vi.fn<(path: string, auth: unknown) => unknown>>
beforeEach(() => {
  setActivePinia(createPinia())
  handle = vi.fn((path: string, auth: unknown): unknown => {
    if (path === '/auth/login') return { accessToken: 'old' }
    if (path === '/auth/refresh') return { accessToken: 'new' }
    if (path === '/auth/me') return me
    if (path === '/auth/logout') return null
    if (auth === 'Bearer old') throw denied
    return auth
  })
  http.defaults.adapter = async (config) => ({
    config,
    status: 200,
    statusText: 'OK',
    headers: {},
    data: {
      code: 0,
      data: await handle(config.url!, config.headers.Authorization),
    },
  })
})
it('并发 401 和延迟到达的旧令牌响应只刷新一次', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  let reject!: (reason: unknown) => void
  const slow = new Promise((_, fail) => {
    reject = fail
  })
  handle.mockImplementationOnce(() => slow)
  const delayed = auth.request({ url: '/late' })
  expect(
    await Promise.all(['/users', '/roles'].map((url) => auth.request({ url }))),
  ).toEqual(['Bearer new', 'Bearer new'])
  reject(denied)
  expect(await delayed).toBe('Bearer new')
  expect(handle.mock.calls.filter(([p]) => p === '/auth/refresh')).toHaveLength(
    1,
  )
  expect(auth.profile?.id).toBe(me.id)
})
it('刷新失败时所有等待者结束且登录状态清空', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  handle.mockImplementation(() => {
    throw denied
  })
  const results = await Promise.allSettled(
    ['/users', '/roles'].map((url) => auth.request({ url })),
  )
  expect(results.map((r) => r.status)).toEqual(['rejected', 'rejected'])
  expect(auth.profile).toBeNull()
  expect(handle.mock.calls.filter(([p]) => p === '/auth/refresh')).toHaveLength(
    1,
  )
})
it('重试仍为 401 时停止，不循环刷新', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  handle
    .mockImplementationOnce(() => {
      throw denied
    })
    .mockImplementationOnce(() => ({ accessToken: 'new' }))
    .mockImplementationOnce(() => me)
    .mockImplementationOnce(() => {
      throw denied
    })
  await expect(auth.request({ url: '/users' })).rejects.toBe(denied)
  expect(auth.profile).toBeNull()
})
it('文件下载在令牌刷新后保留原始二进制内容', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  const blob = new Blob([new Uint8Array([0, 255, 42])])
  const adapter = http.defaults.adapter
  http.defaults.adapter = async (config) => {
    if (config.url === '/auth/refresh' || config.url === '/auth/me') {
      if (typeof adapter !== 'function') throw new Error('未配置测试请求')
      return adapter(config)
    }
    if (config.headers.Authorization === 'Bearer old') throw denied
    expect(config.headers.Authorization).toBe('Bearer new')
    return { config, status: 200, statusText: 'OK', headers: {}, data: blob }
  }
  const data = await auth.request({
    url: '/files/42/download',
    responseType: 'blob',
  })
  expect(data).toBe(blob)
})
it('403 不触发令牌刷新', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  const forbidden = { ...denied, response: { status: 403 } }
  handle.mockImplementationOnce(() => {
    throw forbidden
  })
  await expect(auth.request({ url: '/users' })).rejects.toBe(forbidden)
  expect(handle).toHaveBeenCalledTimes(3)
})
it('注销期间返回的刷新结果不会恢复会话', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  let resolve!: (v: unknown) => void
  handle.mockImplementationOnce(
    () =>
      new Promise((done) => {
        resolve = done
      }),
  )
  const refreshing = auth.refresh()
  const logout = auth.logout()
  resolve({ accessToken: 'late' })
  await expect(refreshing).rejects.toThrow('会话已变更')
  await logout
  expect(auth.profile).toBeNull()
  expect(handle).toHaveBeenLastCalledWith('/auth/logout', 'Bearer old')
})

it('服务异常展示可核对的请求编号，输入错误直接显示校验信息', () => {
  const response = {
    status: 500,
    headers: { 'x-request-id': 'trace-1' },
    data: { message: '服务异常' },
  }
  expect(feedback({ isAxiosError: true, response })).toBe(
    '服务异常（请求编号 trace-1）',
  )
  expect(
    feedback({
      isAxiosError: true,
      response: {
        ...response,
        status: 400,
        data: { message: '用户名不能为空' },
      },
    }),
  ).toBe('用户名不能为空')
})

it('昵称提交失败保留旧资料，成功后更新当前会话', async () => {
  const auth = useSession()
  await auth.login('test', 'password')
  auth.profile = { ...me }
  handle.mockRejectedValueOnce(new Error('保存失败'))
  await expect(auth.updateNickname('新名称')).rejects.toThrow('保存失败')
  expect(auth.profile.nickname).toBe(me.nickname)
  await auth.updateNickname('新名称')
  expect(auth.profile.nickname).toBe('新名称')
  expect(handle).toHaveBeenLastCalledWith('/auth/me', 'Bearer old')
})
