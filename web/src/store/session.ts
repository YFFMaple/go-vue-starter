import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { AxiosRequestConfig } from 'axios'
import { send, status } from '../api/http'
import type { Profile } from '../api/models'
export const useSession = defineStore('session', () => {
  const profile = ref<Profile | null>(null)
  let token = '',
    epoch = 0,
    revision = 0,
    pending: Promise<void> | undefined
  function clear() {
    epoch++
    profile.value = null
    token = ''
    pending = undefined
  }
  function check(id: number) {
    if (epoch !== id) throw new Error('会话已变更，请重新登录')
  }
  function can(code: string) {
    return profile.value?.permissions.includes(code) ?? false
  }
  async function authenticate(credentials?: {
    username: string
    password: string
  }) {
    const id = epoch
    try {
      const { accessToken } = await send<{ accessToken: string }>({
        method: 'POST',
        url: credentials ? '/auth/login' : '/auth/refresh',
        data: credentials,
      })
      check(id)
      const me = await send<Profile>({ url: '/auth/me' }, accessToken)
      check(id)
      token = accessToken
      revision++
      profile.value = me
    } catch (e) {
      if (epoch === id) clear()
      throw e
    }
  }
  function refresh() {
    if (!pending) {
      const id = epoch
      pending = authenticate().finally(() => {
        if (id === epoch) pending = undefined
      })
    }
    return pending
  }
  async function login(username: string, password: string) {
    clear()
    await authenticate({ username, password })
  }
  async function request<T>(config: AxiosRequestConfig): Promise<T> {
    const id = epoch,
      sent = revision
    if (!token) throw new Error('请先登录')
    for (let attempt = 0; ; attempt++) {
      try {
        const data = await send<T>(config, token)
        check(id)
        return data
      } catch (e) {
        check(id)
        if (status(e) !== 401) throw e
        if (attempt) {
          clear()
          throw e
        }
        // A delayed 401 may belong to the token that another request already renewed.
        if (sent === revision) await refresh()
        check(id)
      }
    }
  }
  async function updateNickname(nickname: string) {
    await request({ method: 'PUT', url: '/auth/me', data: { nickname } })
    if (profile.value) profile.value.nickname = nickname
  }
  async function logout() {
    const old = token,
      waiting = pending
    clear()
    await waiting?.catch(() => {})
    await send({ method: 'POST', url: '/auth/logout' }, old)
  }
  return {
    profile,
    can,
    login,
    logout,
    refresh,
    request,
    updateNickname,
    clear,
  }
})
