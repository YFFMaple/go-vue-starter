import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, it, expect, vi } from 'vitest'
import { useSession } from '../src/store/session'
import { vPermission } from '../src/permission'
import { P, type Role } from '../src/api/models'
import { demoPermissions } from '../demoPermissions'
import Users from '../src/views/Users.vue'

const preview = 'system:user:permissions'
const user = {
  id: '987654321098765432',
  username: 'lin',
  nickname: '测试成员',
  status: 1 as const,
  roleIds: ['1', '2'],
}
const department = '9007199254740993'
const roles: Role[] = [
  {
    id: '1',
    name: '只读',
    code: 'reader',
    version: 1,
    grants: [{ permission: P.users, scope: 'ALL' }],
  },
  {
    id: '2',
    name: '导出',
    code: 'export',
    version: 1,
    departmentIds: [department],
    grants: [
      { permission: P.users, scope: 'CUSTOM' },
      { permission: P.exportUsers, scope: 'CUSTOM' },
    ],
  },
]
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
it('指令响应授权、绑定值变化和退出，并恢复原来的布局', async () => {
  const auth = useSession()
  const wrapper = mount(
    {
      directives: { permission: vPermission },
      props: ['code'],
      template: `<button style="display:inline-flex" v-permission="code">操作</button>`,
    },
    { attachTo: document.body, props: { code: P.users } },
  )
  expect(wrapper.isVisible()).toBe(false)
  auth.profile = { ...user, permissions: [P.users] }
  await flushPromises()
  expect(wrapper.element.style.display).toBe('inline-flex')
  await wrapper.setProps({ code: preview })
  expect(wrapper.isVisible()).toBe(false)
  auth.profile.permissions.push(preview)
  await flushPromises()
  expect(wrapper.isVisible()).toBe(true)
  auth.clear()
  await flushPromises()
  expect(wrapper.isVisible()).toBe(false)
  wrapper.unmount()
})
it('演示按操作合并范围，禁用账号没有生效权限', () => {
  expect(demoPermissions(user, roles)).toMatchObject([
    { permission: P.users, scopes: ['ALL'], departmentIds: [] },
    {
      permission: P.exportUsers,
      scopes: ['CUSTOM'],
      departmentIds: [department],
    },
  ])
  expect(demoPermissions({ ...user, status: 0 }, roles)).toEqual([])
})
it.each([true, false])('仅在授权后预览，部门查看权限 %s', async (canList) => {
  const auth = useSession()
  auth.profile = {
    ...user,
    permissions: canList ? [P.users, P.departments] : [P.users],
  }
  const request = vi
    .spyOn(auth, 'request')
    .mockImplementation(async ({ url }) => {
      if (url === '/users') return { records: [user], total: 1 }
      if (url === '/departments')
        return [
          {
            id: '1',
            name: '总部',
            children: [{ id: department, name: '研发部' }],
          },
        ]
      return { ...user, permissions: demoPermissions(user, roles) }
    })
  const wrapper = mount(Users)
  await flushPromises()
  expect(wrapper.text()).not.toContain('权限预览')
  auth.profile.permissions.push(preview)
  await flushPromises()
  await wrapper.get('.el-table__row button').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({ url: `/users/${user.id}/permissions` })
  const text = wrapper.get('.el-dialog').text()
  expect(text).toContain('查看用户全部用户')
  expect(text).toContain('导出用户指定部门')
  expect(text).toContain(canList ? '总部 / 研发部' : '1 个部门')
  expect(text).not.toMatch(/system:|CUSTOM|9007199254740993/)
  if (!canList)
    expect(request).not.toHaveBeenCalledWith({ url: '/departments' })
  auth.profile.permissions = [P.users]
  await flushPromises()
  expect(wrapper.find('.el-dialog').exists()).toBe(false)
  wrapper.unmount()
})
