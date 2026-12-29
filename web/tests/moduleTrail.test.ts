import { afterEach, expect, it } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { nextTick } from 'vue'
import { createMemoryHistory, createRouter } from 'vue-router'
import { P } from '../src/api/models'
import ModuleTrail from '../src/common/navigation/ModuleTrail.vue'
import { useSession } from '../src/store/session'

enableAutoUnmount(afterEach)

async function setup() {
  const pinia = createPinia()
  const session = useSession(pinia)
  const group = {
    id: '1',
    title: '系统管理',
    parentId: null,
    sortOrder: 1,
    version: 1,
  }
  const children = [
    { path: '/users', title: '成员', permission: P.users },
    { path: '/roles', title: '角色', permission: P.roles },
    { path: '/menus', title: '菜单', permission: P.menus },
  ].map((page, i) => ({
    ...group,
    ...page,
    id: String(i + 2),
    parentId: group.id,
  }))
  session.profile = {
    id: '9',
    username: 'member',
    nickname: '成员',
    permissions: children.map((page) => page.permission),
    menus: [{ ...group, children }],
  }
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [...children.map((page) => page.path), '/empty'].map((path) => ({
      path,
      component: {},
    })),
  })
  await router.push('/users')
  const wrapper = mount(ModuleTrail, {
    attachTo: document.body,
    global: {
      plugins: [pinia, router],
      stubs: {
        ElPopover: { template: '<div><slot name="reference"/><slot/></div>' },
      },
    },
  })
  const labels = () => wrapper.findAll('a').map((link) => link.text())
  return { session, router, wrapper, labels }
}

it('按访问顺序去重，切换后关闭当前优先选右侧，末尾选左侧，最后一项保留', async () => {
  const { router, wrapper, labels } = await setup()
  await router.push('/roles')
  await router.push('/menus')
  await wrapper.get('a[href="/roles"]').trigger('click')
  await flushPromises()
  expect(labels()).toEqual(['成员', '角色', '菜单'])
  expect(wrapper.get('.history [aria-current="page"]').text()).toBe('角色')
  await wrapper.get('[aria-label="关闭角色"]').trigger('click')
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/menus')
  expect(document.activeElement).toBe(wrapper.get('a[href="/menus"]').element)
  await wrapper.get('a[href="/menus"]').trigger('keydown', { key: 'Delete' })
  await flushPromises()
  expect(router.currentRoute.value.path).toBe('/users')
  expect(wrapper.get('.crumbs [aria-current]').text()).toBe('成员')
  expect(wrapper.find('button').exists()).toBe(false)
})

it('键盘移动焦点，关闭后台页和关闭其他均保留当前路由', async () => {
  const { router, wrapper, labels } = await setup()
  await router.push('/roles')
  await router.push('/menus?from=search')
  await wrapper.get('a').trigger('keydown', { key: 'ArrowDown' })
  expect(document.activeElement).toBe(wrapper.get('a[href="/roles"]').element)
  await wrapper.get('[aria-label="关闭角色"]').trigger('click')
  expect(labels()).toEqual(['成员', '菜单'])
  await wrapper.get('.others').trigger('click')
  expect(wrapper.get('.crumbs [aria-current]').text()).toBe('菜单')
  expect(wrapper.find('.recent').exists()).toBe(false)
  expect(router.currentRoute.value.fullPath).toBe('/menus?from=search')
})

it('同步菜单改名和撤权，重新授权不会恢复旧标签，账号切换和退出清空历史', async () => {
  const { session, router, wrapper, labels } = await setup()
  await router.push('/roles')
  await router.push('/menus')
  const profile = session.profile!
  profile.menus![0].children![0].title = '同事'
  profile.permissions = [P.users, P.menus]
  await nextTick()
  expect(labels()).toEqual(['同事', '菜单'])
  profile.permissions.push(P.roles)
  await nextTick()
  expect(labels()).toEqual(['同事', '菜单'])
  session.profile = { ...profile, id: '10' }
  await nextTick()
  expect(wrapper.get('.crumbs [aria-current]').text()).toBe('菜单')
  expect(wrapper.find('.recent').exists()).toBe(false)
  session.profile.permissions = []
  await nextTick()
  expect(wrapper.find('a').exists()).toBe(false)
  await router.push('/empty')
  session.profile.permissions = [P.users]
  await nextTick()
  expect(labels()).toEqual([])
  await router.push('/users')
  expect(wrapper.get('.crumbs [aria-current]').text()).toBe('同事')
  session.clear()
  await nextTick()
  expect(labels()).toEqual([])
})

it('面包屑跟随授权目录与页面改名，单页不显示访问记录，撤权后隐藏路径', async () => {
  const { session, wrapper } = await setup()
  const group = session.profile!.menus![0]
  group.title = '组织架构'
  group.children![0].title = '成员管理'
  await nextTick()
  expect(wrapper.get('[aria-label="面包屑"]').text()).toBe('组织架构成员管理')
  expect(wrapper.find('.recent').exists()).toBe(false)
  session.profile!.permissions = []
  await nextTick()
  expect(wrapper.find('[aria-label="面包屑"]').exists()).toBe(false)
})
