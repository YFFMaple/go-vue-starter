import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { ElSelect } from 'element-plus'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { useSession } from '../src/store/session'
import LoginLogs from '../src/views/LoginLogs.vue'
import Sessions from '../src/views/Sessions.vue'

enableAutoUnmount(afterEach)
beforeEach(() => {
  setActivePinia(createPinia())
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
})
afterEach(() => vi.unstubAllGlobals())

const empty = { records: [], total: 0 }
it('登录日志按已提交条件区分默认空态与筛选空态', async () => {
  const request = vi.spyOn(useSession(), 'request').mockResolvedValue(empty)
  const view = mount(LoginLogs)
  await flushPromises()
  expect(view.text()).toContain('还没有登录记录')
  expect(view.find('.el-pagination').exists()).toBe(false)
  await view.get('input').setValue(' admin ')
  expect(view.text()).toContain('还没有登录记录')
  const select = view.getComponent(ElSelect)
  select.vm.$emit('update:modelValue', 'false')
  select.vm.$emit('change', 'false')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/login-logs',
    params: { keyword: 'admin', success: 'false', pageNum: 1, pageSize: 10 },
  })
  expect(view.text()).toContain('未找到匹配的登录记录')
})

it('旧请求失败不会关闭新查询的加载态或显示错误', async () => {
  let fail!: (error: Error) => void
  let finish!: (data: unknown) => void
  vi.spyOn(useSession(), 'request')
    .mockReturnValueOnce(
      new Promise((_, reject) => {
        fail = reject
      }),
    )
    .mockReturnValueOnce(
      new Promise((resolve) => {
        finish = resolve
      }),
    )
  const view = mount(Sessions)
  await view.get('input').setValue('admin')
  await view.get('form').trigger('submit')
  fail(new Error('过期错误'))
  await flushPromises()
  expect(view.text()).toContain('加载中…')
  expect(view.text()).not.toContain('过期错误')
  finish(empty)
  await flushPromises()
  expect(view.text()).toContain('未找到有效会话')
})

it('翻页失败清除旧行，刷新重试原页，重新查询回到首页', async () => {
  const row = {
    id: '1',
    username: 'admin',
    current: true,
    expiresAt: '2030-01-01',
  }
  const request = vi
    .spyOn(useSession(), 'request')
    .mockResolvedValueOnce({ records: [row], total: 11 })
    .mockRejectedValueOnce(new Error('读取失败'))
    .mockResolvedValue({ records: [row], total: 11 })
  const view = mount(Sessions)
  await flushPromises()
  expect(view.text()).toContain('当前会话')
  await view.get('input').setValue(' new ')
  await view.get('.btn-next').trigger('click')
  await flushPromises()
  expect(view.text()).toContain('读取失败')
  expect(view.find('.el-pagination').exists()).toBe(false)
  expect(view.text()).not.toContain('当前会话')
  await view.get('.title button').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/sessions',
    params: { pageNum: 2, pageSize: 10, keyword: '' },
  })
  expect(view.text()).toContain('当前会话')
  expect(view.text()).not.toContain('读取失败')
  await view.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/sessions',
    params: { pageNum: 1, pageSize: 10, keyword: 'new' },
  })
})

it('另一位管理员删除末页后退回有效页，保留当前关键词', async () => {
  const row = {
    id: '2',
    username: 'admin',
    current: true,
    expiresAt: '2030-01-01',
  }
  const request = vi
    .spyOn(useSession(), 'request')
    .mockResolvedValueOnce(empty)
    .mockResolvedValueOnce({ records: [row], total: 11 })
    .mockResolvedValueOnce({ records: [], total: 10 })
    .mockResolvedValue({ records: [row], total: 10 })
  const view = mount(Sessions)
  await flushPromises()
  await view.get('input').setValue('admin')
  await view.get('form').trigger('submit')
  await flushPromises()
  await view.get('.btn-next').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/sessions',
    params: { pageNum: 1, pageSize: 10, keyword: 'admin' },
  })
  expect(view.text()).toContain('当前会话')
})
