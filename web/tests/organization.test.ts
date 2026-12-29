import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, it, expect, vi } from 'vitest'
import { ElTreeSelect, ElSelect } from 'element-plus'
import { useSession } from '../src/store/session'
import Departments from '../src/views/Departments.vue'
import Positions from '../src/views/Positions.vue'
import UserOrganization from '../src/views/UserOrganization.vue'
import Users from '../src/views/Users.vue'
import { demoOrg } from '../demoOrg'
import type { User } from '../src/api/models'

const user: User = {
  id: '9007199254740993',
  username: 'lin',
  nickname: '测试用户',
  status: 1,
  roleIds: [],
  departmentId: '2',
}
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
function session(...permissions: string[]) {
  const auth = useSession()
  auth.profile = { id: '1', username: 'admin', nickname: '管理员', permissions }
  return vi.spyOn(auth, 'request')
}
it('编辑部门排除自身和下级，移到顶级时提交 null 和版本号', async () => {
  const rows = [
    {
      id: '1',
      parentId: null,
      name: '总部',
      version: 1,
      sortOrder: 0,
      children: [
        {
          id: '2',
          parentId: '1',
          name: '分部',
          version: 4,
          sortOrder: 5,
          children: [
            { id: '3', parentId: '2', name: '小组', version: 1, sortOrder: 0 },
          ],
        },
      ],
    },
  ]
  const request = session('system:department:manage').mockResolvedValue(rows)
  const wrapper = mount(Departments)
  await flushPromises()
  await wrapper
    .findAll('button')
    .filter((b) => b.text() === '编辑')[1]
    .trigger('click')
  await flushPromises()
  const tree = wrapper.getComponent(ElTreeSelect)
  expect(tree.props('data')).toMatchObject([{ id: '1', children: [] }])
  tree.vm.$emit('update:modelValue', undefined)
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({
    method: 'PUT',
    url: '/departments/2',
    data: { name: '分部', sortOrder: 5, parentId: null, version: 4 },
  })
  wrapper.unmount()
})
it('岗位成员按独立权限和关键词查询', async () => {
  const request = session('system:position:members')
    .mockResolvedValueOnce({
      records: [
        { id: '6', name: '主管', code: 'lead', version: 1, sortOrder: 1 },
      ],
      total: 1,
    })
    .mockResolvedValue({ records: [user], total: 1 })
  const wrapper = mount(Positions)
  await flushPromises()
  expect(wrapper.text()).not.toMatch(/新建岗位|编辑|删除/)
  await wrapper.get('.el-table__row button').trigger('click')
  await flushPromises()
  await wrapper.get('.el-dialog input').setValue(' lin ')
  await wrapper.get('.el-dialog form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/positions/6/members',
    params: { pageNum: 1, pageSize: 10, keyword: 'lin' },
  })
  expect(wrapper.text()).toContain(user.nickname)
  wrapper.unmount()
})
it('用户岗位跨页回显并以原版本清空', async () => {
  const request = session('system:position:list', 'system:user:position')
    .mockResolvedValueOnce({ positionIds: ['2'], version: 7 })
    .mockResolvedValueOnce({ records: [{ id: '1', name: '工程师' }], total: 2 })
    .mockResolvedValueOnce({ records: [{ id: '2', name: '经理' }], total: 2 })
    .mockResolvedValue({})
  const wrapper = mount(UserOrganization, { props: { departments: [] } })
  await wrapper.vm.open(user, 'positions')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/positions',
    params: { pageNum: 2, pageSize: 100 },
  })
  const select = wrapper.getComponent(ElSelect)
  expect(select.props('modelValue')).toEqual(['2'])
  select.vm.$emit('update:modelValue', [])
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: `/users/${user.id}/positions`,
    method: 'PUT',
    data: { positionIds: [], version: 7 },
  })
  wrapper.unmount()
})
it('清空部门调用移出接口，成功后刷新列表', async () => {
  const request = session(
    'system:department:list',
    'system:user:department',
  ).mockResolvedValue(null)
  const wrapper = mount(UserOrganization, {
    props: { departments: [{ id: '2', name: '研发部' }] },
  })
  await wrapper.vm.open(user, 'department')
  await flushPromises()
  wrapper.getComponent(ElTreeSelect).vm.$emit('update:modelValue', undefined)
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({
    url: `/users/${user.id}/department`,
    method: 'DELETE',
  })
  expect(wrapper.emitted('changed')).toHaveLength(1)
  wrapper.unmount()
})
it('无岗位管理权限时不可提交已打开的岗位表单', async () => {
  const request = session('system:position:manage').mockResolvedValue({
    records: [],
    total: 0,
  })
  const wrapper = mount(Positions)
  await flushPromises()
  await wrapper.get('.title button').trigger('click')
  await flushPromises()
  const fields = wrapper.findAll('.el-dialog input')
  await fields[0].setValue('leader')
  await fields[1].setValue('主管')
  useSession().profile!.permissions = []
  await wrapper.get('.el-dialog form').trigger('submit')
  expect(wrapper.text()).toContain('操作权限已变更')
  expect(request).toHaveBeenCalledTimes(1)
  wrapper.unmount()
})
it('用户按直属部门筛选，仅有权限时允许重置其他人的密码', async () => {
  const request = session(
    'system:department:list',
    'system:user:reset-password',
  ).mockImplementation(async ({ url }) =>
    url === '/departments'
      ? [{ id: '2', name: '研发部' }]
      : { records: [{ ...user, id: '1' }, user], total: 2 },
  )
  const wrapper = mount(Users)
  await flushPromises()
  const rows = wrapper.findAll('.el-table__row')
  expect(rows[0].text()).not.toContain('重置密码')
  expect(rows[1].text()).toContain('重置密码')
  expect(rows[1].text()).toContain('研发部')
  expect(rows[1].text()).not.toMatch(/分配部门|分配岗位/)
  const tree = wrapper.getComponent(ElTreeSelect)
  tree.vm.$emit('update:modelValue', '2')
  tree.vm.$emit('change', '2')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/users',
    params: { departmentId: '2', keyword: '', pageNum: 1, pageSize: 10 },
  })
  useSession().profile!.permissions = ['system:department:list']
  await flushPromises()
  expect(wrapper.text()).not.toContain('重置密码')
  wrapper.unmount()
})
function preview() {
  const users = [{ ...user }],
    send = vi.fn(),
    record = vi.fn(),
    page = vi.fn()
  function call(method: string, path: string, body: unknown = {}) {
    const { pathname, searchParams } = new URL(path, 'http://localhost')
    return demoOrg({
      method,
      pathname,
      searchParams,
      body,
      users,
      keyword: searchParams.get('keyword') ?? '',
      send,
      record,
      page,
    })
  }
  return { call, send, record, page }
}
it('演示阻止部门环和删除有用户的部门，过滤导出仅返回匹配行', () => {
  const { call, send, record, page } = preview()
  expect(call('GET', '/roles')).toBe(false)
  expect(
    call('PUT', '/departments/1', { name: '总部', parentId: '2', version: 1 }),
  ).toBe(true)
  expect(send).toHaveBeenLastCalledWith(null, 400, expect.any(String))
  call('DELETE', '/departments/2?version=1')
  expect(send).toHaveBeenLastCalledWith(null, 400, expect.any(String))
  expect(record).not.toHaveBeenCalled()
  call('PUT', `/users/${user.id}/department`, { departmentId: '3' })
  call('GET', '/users?departmentId=2')
  expect(page).toHaveBeenCalledWith([])
  call('POST', '/users/export', { departmentId: '3', keyword: 'lin' })
  expect(send).toHaveBeenLastCalledWith([
    { username: user.username, nickname: user.nickname, status: 1 },
  ])
})
it('演示用户岗位保留并发更新，关联解除后才能删除岗位', () => {
  const { call, send, record, page } = preview()
  call('POST', '/positions', { name: '测试岗位', code: 'test_role' })
  const { id } = send.mock.calls[0][0]
  const path = `/users/${user.id}/positions`
  call('PUT', path, { positionIds: [id], version: 1 })
  call('PUT', path, { positionIds: [], version: 1 })
  expect(send).toHaveBeenLastCalledWith(null, 409, expect.any(String))
  call('GET', `/positions/${id}/members?keyword=lin`)
  expect(page).toHaveBeenCalledWith([
    {
      username: user.username,
      nickname: user.nickname,
      id: user.id,
      status: 1,
    },
  ])
  call('DELETE', `/positions/${id}?version=1`)
  expect(send).toHaveBeenLastCalledWith(null, 409, expect.any(String))
  expect(record).toHaveBeenCalledTimes(2)
  call('PUT', path, { positionIds: [], version: 2 })
  call('DELETE', `/positions/${id}?version=1`)
  expect(send).toHaveBeenLastCalledWith(null)
  expect(record).toHaveBeenCalledTimes(4)
})

it('岗位翻页失败停留在失败页，重试使用原筛选，每页条数变化只查询一次', async () => {
  const data = { records: [{ id: '1', name: '主管', code: 'lead' }], total: 45 }
  const request = session('system:position:list').mockResolvedValue(data)
  const wrapper = mount(Positions)
  await flushPromises()
  await wrapper.get('form input').setValue('主管')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenCalledTimes(2)
  await wrapper.get('form input').setValue('未提交')
  request.mockRejectedValueOnce(new Error('岗位读取失败'))
  await wrapper.get('.btn-next').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenCalledTimes(3)
  expect(wrapper.text()).toContain('岗位读取失败')
  await wrapper.get('.el-alert button').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/positions',
    params: { keyword: '主管', pageNum: 2, pageSize: 10 },
  })
  const sizes = wrapper.getComponent(ElSelect)
  sizes.vm.$emit('update:modelValue', 20)
  sizes.vm.$emit('change', 20)
  await flushPromises()
  expect(request).toHaveBeenCalledTimes(5)
  expect(request).toHaveBeenLastCalledWith({
    url: '/positions',
    params: { keyword: '主管', pageNum: 1, pageSize: 20 },
  })
  wrapper.unmount()
})
