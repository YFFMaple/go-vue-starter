import { effectScope, nextTick } from 'vue'
import { it, expect, vi } from 'vitest'
import { useAppearance } from '../src/store/appearance'

it('跟随系统时响应变化，手动切换后保留用户选择', async () => {
  const media = Object.assign(new EventTarget(), { matches: false })
  vi.stubGlobal('matchMedia', () => media)
  const storage = new Map<string, string>()
  vi.stubGlobal('localStorage', {
    getItem: (key: string) => storage.get(key),
    setItem: (key: string, value: string) => storage.set(key, value),
  })
  const scope = effectScope()
  try {
    const state = scope.run(useAppearance)!
    state.theme.value = 'system'
    await nextTick()
    media.matches = true
    media.dispatchEvent(new Event('change'))
    expect(document.documentElement.classList.contains('dark')).toBe(true)
    state.theme.value = 'light'
    state.layout.value = 'top'
    await nextTick()
    media.dispatchEvent(new Event('change'))
    expect(state.dark.value).toBe(false)
    const reopened = scope.run(useAppearance)!
    expect(reopened.layout.value).toBe('top')
    expect(reopened.theme.value).toBe('light')
  } finally {
    scope.stop()
    vi.unstubAllGlobals()
    document.documentElement.classList.remove('dark')
  }
})

it('侧栏在窄屏使用抽屉，切换到顶部栏和恢复宽屏时保留导航选择', async () => {
  const media = Object.assign(new EventTarget(), { matches: false })
  vi.stubGlobal('matchMedia', () => media)
  vi.stubGlobal('localStorage', { getItem: () => 'side', setItem: vi.fn() })
  const scope = effectScope()
  try {
    const state = scope.run(useAppearance)!
    expect(state.expanded.value).toBe(true)
    media.matches = true
    media.dispatchEvent(new Event('change'))
    expect(state.drawer.value).toBe(true)
    expect(state.expanded.value).toBe(false)
    state.expanded.value = true
    state.layout.value = 'top'
    await nextTick()
    expect(state.drawer.value).toBe(false)
    state.layout.value = 'side'
    await nextTick()
    expect(state.expanded.value).toBe(false)
    media.matches = false
    media.dispatchEvent(new Event('change'))
    expect(state.drawer.value).toBe(false)
    expect(state.expanded.value).toBe(true)
  } finally {
    scope.stop()
    vi.unstubAllGlobals()
  }
})
