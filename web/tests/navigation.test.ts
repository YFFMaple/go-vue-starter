import { it, expect } from 'vitest'
import { navigation, destination, findModules } from '../src/router'
import { P } from '../src/api/models'

it('菜单按服务端顺序选择首页，忽略权限不符、未知路由和空目录', () => {
  const group = {
    id: '1',
    parentId: null,
    title: '系统管理',
    sortOrder: 10,
    version: 1,
  }
  const user = {
    ...group,
    id: '3',
    parentId: '1',
    path: '/users',
    permission: P.users,
    title: '成员',
  }
  const role = {
    ...user,
    id: '4',
    path: '/roles',
    permission: P.roles,
    title: '角色',
  }
  const profile = {
    id: '9',
    username: 'member',
    nickname: '成员',
    permissions: [P.users, P.roles] as string[],
    menus: [
      { ...group, children: [role, user] },
      {
        ...group,
        id: '2',
        children: [
          { ...user, path: '/unknown' },
          { ...user, path: '/menus' },
        ],
      },
    ],
  }
  expect(destination(profile, '/')).toBe('/roles')
  expect(destination(profile, '/users')).toBe('/users')
  expect(findModules(profile, '')).toEqual([])
  expect(findModules(profile, '   ')).toEqual([])
  expect(findModules(profile, '系统管理').map((m) => m.path)).toEqual([
    '/roles',
    '/users',
  ])
  expect(findModules(profile, ' /USERS ')).toMatchObject([{ title: '成员' }])
  expect(findModules(profile, '成 系管')).toMatchObject([{ title: '成员' }])
  expect(findModules(profile, 'RLS')).toMatchObject([{ title: '角色' }])
  expect(findModules(profile, '员成')).toEqual([])
  profile.permissions = [P.users]
  expect(findModules(profile, 'RLS')).toEqual([])
  expect(findModules(profile, '角色')).toEqual([])
  expect(navigation(profile)).toMatchObject([{ children: [{ title: '成员' }] }])
  expect(destination(profile, '/roles')).toBe('/users')
  profile.permissions = []
  expect(destination(profile, '/users')).toBe('/empty')
})
