import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { expect, it, vi, beforeEach, afterEach } from 'vitest'
import { ElMessageBox } from 'element-plus'
import { useSession } from '../src/store/session'
import Dictionaries from '../src/views/Dictionaries.vue'
import Parameters from '../src/views/Parameters.vue'
import { demoSettings } from '../demoSettings'

const record = vi.fn()
function api(method: string, path: string, body: unknown = {}) {
  const { pathname, searchParams } = new URL(path, 'http://localhost')
  const send = vi.fn(),
    page = vi.fn()
  const handled = demoSettings({
    pathname,
    searchParams,
    method,
    body,
    keyword: searchParams.get('keyword') ?? '',
    users: [],
    record,
    send,
    page,
  })
  return {
    handled,
    data: send.mock.calls[0]?.[0],
    code: send.mock.calls[0]?.[1] ?? 200,
    rows: page.mock.calls[0]?.[0],
  }
}
beforeEach(() => {
  setActivePinia(createPinia())
  record.mockClear()
  vi.stubGlobal(
    'ResizeObserver',
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  )
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.unstubAllGlobals()
})
it('按分类隔离条目，校验版本、排序、启停和级联删除限制', () => {
  expect(api('GET', '/users').handled).toBe(false)
  const category = { code: 'test.status', name: '测试状态', enabled: true }
  const id = api('POST', '/dictionaries', category).data.id
  const path = `/dictionaries/${id}`,
    options = '/dictionary-options/test.status'
  const entry = { label: '已完成', value: 'done', enabled: true, sortOrder: 2 }
  const first = api('POST', `${path}/items`, entry).data
  const second = api('POST', `${path}/items`, {
    ...entry,
    value: 'DONE',
    sortOrder: 1,
  }).data
  expect(
    api('GET', options).data.map((i: { value: string }) => i.value),
  ).toEqual(['DONE', 'done'])
  expect(api('GET', `${path}/items?keyword=don`).rows).toEqual([first])
  expect(api('DELETE', `${path}?version=1`).code).toBe(409)
  expect(
    api('DELETE', `/dictionaries/1/items/${first.id}?version=1`).code,
  ).toBe(409)
  expect(api('POST', `${path}/items`, entry).code).toBe(409)
  expect(record).toHaveBeenCalledTimes(3)
  expect(
    api('PUT', `${path}/items/${first.id}`, { ...first, enabled: false }).data
      .version,
  ).toBe(2)
  expect(api('GET', options).data).toEqual([
    { label: entry.label, value: 'DONE' },
  ])
  api('PUT', path, { ...category, version: 1, enabled: false })
  expect(api('GET', options).data).toEqual([])
  expect(api('DELETE', `${path}/items/${first.id}?version=1`).code).toBe(409)
  api('DELETE', `${path}/items/${first.id}?version=2`)
  api('DELETE', `${path}/items/${second.id}?version=1`)
  expect(api('DELETE', `${path}?version=2`).code).toBe(200)
})
it('参数保留整数精度，拒绝敏感键、无效类型值和并发写入，审计不含参数值', () => {
  const p = {
    key: 'limits.count',
    name: '数量',
    type: 'integer',
    value: '9223372036854775807',
  }
  for (const change of [
    { key: 'api_key' },
    { value: '9223372036854775808' },
    { value: '-0' },
    { type: 'boolean', value: true },
    { type: 'number', value: '1e999' },
  ])
    expect(api('POST', '/parameters', { ...p, ...change }).code).toBe(400)
  const saved = api('POST', '/parameters', p).data
  const path = `/parameters/${saved.id}`
  expect(api('GET', '/parameters/limits.count').data.value).toBe(p.value)
  expect(api('PUT', path, { ...saved, type: 'string' }).code).toBe(409)
  expect(api('PUT', path, { ...saved, key: 'limits.other' }).code).toBe(409)
  expect(
    api('PUT', path, { ...saved, value: '-9223372036854775808' }).data.version,
  ).toBe(2)
  expect(api('PUT', path, saved).code).toBe(409)
  expect(api('DELETE', path + '?version=2').code).toBe(200)
  expect(api('GET', '/parameters/limits.count').code).toBe(404)
  expect(record).toHaveBeenCalledTimes(3)
  expect(JSON.stringify(record.mock.calls)).not.toContain(p.value)
})
const profile = {
  id: '10',
  username: 'reader',
  nickname: '读者',
  permissions: ['system:dictionary:list', 'system:parameter:list'],
}
it('只读用户可查看分类下的条目，不能写入字典或参数', async () => {
  const auth = useSession()
  auth.profile = { ...profile }
  const request = vi
    .spyOn(auth, 'request')
    .mockImplementation(async ({ url }) => ({
      records: api('GET', url!).rows,
      total: 1,
    }))
  const wrapper = mount(Dictionaries)
  await flushPromises()
  await wrapper
    .findAll('button')
    .find((b) => b.text() === '查看条目')!
    .trigger('click')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/dictionaries/1/items',
    params: { pageNum: 1, pageSize: 10, keyword: '' },
  })
  expect(wrapper.text()).not.toMatch(/新增|编辑|删除/)
  wrapper.unmount()
  const params = mount(Parameters)
  await flushPromises()
  expect(params.text()).toContain('ui.page_size')
  expect(params.text()).not.toMatch(/新增|编辑|删除/)
  params.unmount()
})
it('在选定分类下新增条目，提交标签、值、排序和启用状态', async () => {
  const auth = useSession()
  auth.profile = {
    ...profile,
    permissions: [...profile.permissions, 'system:dictionary:manage'],
  }
  const request = vi
    .spyOn(auth, 'request')
    .mockImplementation(async ({ url }) => ({
      records: url === '/dictionaries' ? api('GET', url).rows : [],
      total: url === '/dictionaries' ? 1 : 0,
    }))
  const wrapper = mount(Dictionaries, { global: { stubs: { teleport: true } } })
  const click = (text: string) =>
    wrapper
      .findAll('button')
      .find((b) => b.text() === text)!
      .trigger('click')
  await flushPromises()
  await click('查看条目')
  await flushPromises()
  await click('新增条目')
  await flushPromises()
  const inputs = wrapper.findAll('.el-dialog input')
  await inputs[0].setValue(' 一般 ')
  await inputs[1].setValue(' standard ')
  await click('保存')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({
    url: '/dictionaries/1/items',
    method: 'POST',
    data: { label: '一般', value: 'standard', enabled: true, sortOrder: 0 },
  })
  wrapper.unmount()
})
it('编辑参数锁定键和类型，使用字符串传值，更新和删除携带版本', async () => {
  const auth = useSession()
  auth.profile = {
    ...profile,
    permissions: ['system:parameter:list', 'system:parameter:manage'],
  }
  const row = {
    id: '9007199254740993',
    name: '数量',
    key: 'ui.limit',
    type: 'integer',
    value: '20',
    version: 6,
  }
  const request = vi
    .spyOn(auth, 'request')
    .mockResolvedValue({ records: [row], total: 1 })
  const wrapper = mount(Parameters)
  await flushPromises()
  const click = (text: string) =>
    wrapper
      .findAll('button')
      .find((b) => b.text() === text)!
      .trigger('click')
  await click('编辑')
  await flushPromises()
  const fields = wrapper.findAll('.el-dialog input')
  expect(fields[1].attributes('disabled')).toBeDefined()
  expect(
    wrapper.find('.el-dialog .el-select__wrapper.is-disabled').exists(),
  ).toBe(true)
  await fields.at(-1)!.setValue('01')
  await click('保存')
  expect(request).toHaveBeenCalledTimes(1)
  const value = '9223372036854775807'
  await fields.at(-1)!.setValue(value)
  await click('保存')
  await flushPromises()
  const url = `/parameters/${row.id}`
  expect(request).toHaveBeenCalledWith({
    url,
    method: 'PUT',
    data: { key: row.key, name: row.name, type: row.type, value, version: 6 },
  })
  vi.spyOn(ElMessageBox, 'confirm').mockImplementation(
    vi.fn().mockResolvedValue('confirm'),
  )
  await click('删除')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({
    url,
    method: 'DELETE',
    params: { version: 6 },
  })
  wrapper.unmount()
})
