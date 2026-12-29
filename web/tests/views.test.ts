import { mount, flushPromises } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { beforeEach, it, expect, vi } from 'vitest'
import { userCsv } from '../src/api/userCsv'
import { P, grants, validPassword } from '../src/api/models'
import { useSession } from '../src/store/session'
import Users from '../src/views/Users.vue'
import Audit from '../src/views/Audit.vue'
import Roles from '../src/views/Roles.vue'
import PasswordAction from '../src/PasswordAction.vue'
const permissions = [
  { code: P.users, name: '查看用户' },
  { code: P.roles, name: '查看角色' },
  { code: P.edit, name: '编辑角色' },
]
const profile = {
  id: '100',
  username: 'test',
  nickname: '测试',
  permissions: [P.users] as string[],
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
it.each([true, false])(
  '密码确认一致后按操作提交，管理员重置模式 %s',
  async (reset) => {
    const request = vi.spyOn(useSession(), 'request').mockResolvedValue(null)
    const user = { id: '9007199254740993', username: 'member' }
    const wrapper = mount(PasswordAction, {
      props: reset ? { user } : { modelValue: true },
      global: { stubs: { teleport: true } },
    })
    try {
      if (reset) await wrapper.get('button').trigger('click')
      await flushPromises()
      const fields = wrapper.findAll('input[type=password]')
      if (!reset) await fields[0].setValue('original-value')
      await fields.at(-2)!.setValue('updated-value')
      await fields.at(-1)!.setValue('wrong-value')
      await wrapper.get('form').trigger('submit')
      expect(request).not.toHaveBeenCalled()
      await fields.at(-1)!.setValue('updated-value')
      await wrapper.get('form').trigger('submit')
      await flushPromises()
      expect(request).toHaveBeenCalledWith({
        method: 'PUT',
        url: reset ? `/users/${user.id}/password` : '/auth/password',
        data: reset
          ? { newPassword: 'updated-value' }
          : { oldPassword: 'original-value', newPassword: 'updated-value' },
      })
      expect(!!wrapper.emitted('changed')).toBe(!reset)
    } finally {
      wrapper.unmount()
    }
  },
)
it('仅向可分配的读取权限提交合法数据范围', () => {
  expect(grants(permissions, 'SELF', [P.roles])).toEqual([
    { permission: P.users, scope: 'SELF' },
    { permission: P.roles, scope: 'ALL' },
  ])
  expect(grants(permissions.slice(1), 'ALL', [P.roles])).toEqual([
    { permission: P.roles, scope: 'ALL' },
  ])
  expect(grants(permissions, '', [])).toEqual([])
  const extra = { code: 'mall:product:list', name: '查看商品' }
  expect(grants([...permissions, extra], '', [extra.code, 'unknown'])).toEqual([
    { permission: extra.code, scope: 'ALL' },
  ])
})
it('只读用户不能操作，搜索时传递分页和去空格的关键词', async () => {
  const auth = useSession()
  auth.profile = { ...profile }
  const request = vi
    .spyOn(auth, 'request')
    .mockResolvedValue({ records: [], total: 0 })
  const wrapper = mount(Users)
  await flushPromises()
  expect(request).toHaveBeenCalledTimes(1)
  expect(wrapper.text()).not.toMatch(/新建用户|分配角色|禁用/)
  await wrapper.get('input').setValue(' 测试 ')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/users',
    params: { keyword: '测试', pageNum: 1, pageSize: 10 },
  })
  wrapper.unmount()
})
it('管理员不能修改自己的角色或状态，其他用户支持多角色', async () => {
  const auth = useSession()
  auth.profile = { ...profile, permissions: Object.values(P) }
  const roles = [
    { id: '987654321098765432', name: '访客' },
    { id: '2', name: '主管' },
  ]
  vi.spyOn(auth, 'request').mockImplementation(async (config) =>
    config.url === '/roles'
      ? roles
      : {
          total: 2,
          records: ['100', '200'].map((id) => ({
            ...profile,
            id,
            status: 1,
            roleIds: roles.map((r) => r.id),
          })),
        },
  )
  const wrapper = mount(Users)
  await flushPromises()
  const rows = wrapper.findAll('.el-table__row')
  expect(rows[0].text()).not.toMatch(/分配角色|禁用/)
  expect(rows[1].text()).toMatch(/访客主管.*分配角色禁用/)
  wrapper.unmount()
})
it('内置管理员不可编辑', async () => {
  const auth = useSession()
  auth.profile = { ...profile, permissions: Object.values(P) }
  vi.spyOn(auth, 'request').mockImplementation(async (config) =>
    config.url === '/roles'
      ? [{ id: '1', name: '管理员', code: 'admin', grants: [], version: 1 }]
      : permissions,
  )
  const wrapper = mount(Roles)
  await flushPromises()
  expect(wrapper.get('.el-table__row').text()).not.toMatch(/编辑|复制/)
  wrapper.unmount()
})

it('日志查询只显示最后一次提交的结果', async () => {
  const auth = useSession()
  let finish!: (data: unknown) => void
  const pending = new Promise((resolve) => {
    finish = resolve
  })
  const request = vi
    .spyOn(auth, 'request')
    .mockReturnValueOnce(pending)
    .mockResolvedValueOnce({ records: [], total: 0 })
  const wrapper = mount(Audit)
  await wrapper.get('input').setValue(' admin ')
  await wrapper.get('form').trigger('submit')
  await flushPromises()
  finish({
    records: [
      { id: '1', username: 'old', createdAt: new Date().toISOString() },
    ],
    total: 1,
  })
  await flushPromises()
  expect(request).toHaveBeenLastCalledWith({
    url: '/audit-logs',
    params: { keyword: 'admin', pageNum: 1, pageSize: 10 },
  })
  expect(wrapper.text()).toContain('未找到匹配的操作')
  expect(wrapper.text()).not.toContain('old')
  wrapper.unmount()
})

it('按目录全选仅提交可分配权限，用户范围默认仅本人', async () => {
  const auth = useSession()
  const menu = { sortOrder: 10, version: 1 }
  auth.profile = {
    ...profile,
    permissions: Object.values(P),
    menus: [
      {
        ...menu,
        id: '1',
        parentId: null,
        title: '组织管理',
        children: [P.users, P.roles, P.menus].map((permission, i) => ({
          ...menu,
          permission,
          parentId: '1',
          title: ['成员', '角色', '菜单'][i],
          id: String(i + 2),
        })),
      },
    ],
  }
  const request = vi
    .spyOn(auth, 'request')
    .mockImplementation(async (config) =>
      config.url === '/permissions' ? permissions.slice(0, 2) : [],
    )
  const wrapper = mount(Roles)
  await flushPromises()
  await wrapper.get('.title button').trigger('click')
  await flushPromises()
  await wrapper.get('.el-dialog input').setValue('部门访客')
  expect(wrapper.get('.permission-tree').text()).toContain('组织管理')
  expect(wrapper.findAll('.leaf input[type=checkbox]')).toHaveLength(2)
  await wrapper.get('.bulk input').setValue(true)
  await wrapper.get('.el-dialog__footer .el-button--primary').trigger('click')
  await flushPromises()
  expect(request).toHaveBeenCalledWith({
    url: '/roles',
    method: 'POST',
    data: {
      name: '部门访客',
      code: expect.any(String),
      grants: [
        { permission: P.users, scope: 'SELF' },
        { permission: P.roles, scope: 'ALL' },
      ],
    },
  })
  wrapper.unmount()
})

it('导出依赖用户查看权限，数据范围与该角色一致', () => {
  const items = [...permissions, { code: P.exportUsers, name: '导出用户' }]
  expect(grants(items, '', [P.exportUsers])).toEqual([])
  expect(grants(items, 'SELF', [P.exportUsers])).toEqual([
    { permission: P.users, scope: 'SELF' },
    { permission: P.exportUsers, scope: 'SELF' },
  ])
})
it('导出文本转义双引号、逗号和公式前缀', () => {
  expect(
    userCsv([{ username: ' =1+2', nickname: '张,"三"', status: 1 }]),
  ).toContain(`"' =1+2","张,""三""",已启用`)
})

it.each([true, false])(
  '指定部门角色保留长 ID 和导出范围，复制模式 %s',
  async (copy) => {
    const auth = useSession()
    auth.profile = {
      ...profile,
      permissions: [P.roles, copy ? P.add : P.edit, 'system:department:list'],
    }
    const id = '987654321098765432'
    const role = {
      id: '10',
      name: '分部',
      code: 'division',
      version: 1,
      departmentIds: [id],
      grants: [P.users, P.exportUsers].map((permission) => ({
        permission,
        scope: 'CUSTOM',
      })),
    }
    const request = vi
      .spyOn(auth, 'request')
      .mockImplementation(async (config) => {
        if (config.url === '/roles') return [role]
        if (config.url === '/departments') return [{ id, name: '广州' }]
        return [...permissions, { code: P.exportUsers, name: '导出用户' }]
      })
    const wrapper = mount(Roles)
    await flushPromises()
    expect(wrapper.text()).toContain('查看指定部门、导出指定部门')
    await wrapper.get('.el-table__row button').trigger('click')
    await flushPromises()
    expect(wrapper.get('.el-dialog').text()).toContain('广州')
    await wrapper.get('.el-dialog__footer .el-button--primary').trigger('click')
    await flushPromises()
    expect(request).toHaveBeenCalledWith({
      url: copy ? '/roles' : '/roles/10',
      method: copy ? 'POST' : 'PUT',
      data: {
        name: copy ? '分部 副本' : role.name,
        ...(copy
          ? { code: expect.stringMatching(/^role_[0-9a-f]{32}$/) }
          : { version: 1 }),
        departmentIds: [id],
        grants: role.grants,
      },
    })
    wrapper.unmount()
  },
)

it('密码下限按字符数，上限按 UTF-8 字节数', () => {
  expect(validPassword('字'.repeat(7))).toBe(false)
  expect(validPassword('字'.repeat(24))).toBe(true)
  expect(validPassword('字'.repeat(25))).toBe(false)
})
