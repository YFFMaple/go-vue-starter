import { computed, ref, watch, onScopeDispose } from 'vue'

function preference<T extends string>(key: string, choices: readonly T[]) {
  let saved: string | null = null
  try {
    saved = localStorage.getItem(key)
  } catch {
    /* 浏览器禁用存储时仅在当前页生效 */
  }
  const value = ref<T>(choices.find((item) => item === saved) ?? choices[0])
  watch(value, (item) => {
    try {
      localStorage.setItem(key, String(item))
    } catch {
      /* 仍允许切换 */
    }
  })
  return value
}

export function useAppearance() {
  const layout = preference('starter.layout', ['side', 'top'] as const)
  const theme = preference('starter.theme', [
    'light',
    'dark',
    'system',
  ] as const)
  const system = window.matchMedia('(prefers-color-scheme: dark)')
  const dark = ref(false)
  function apply() {
    dark.value =
      theme.value === 'dark' || (theme.value === 'system' && system.matches)
    document.documentElement.classList.toggle('dark', dark.value)
  }
  watch(theme, apply, { immediate: true })
  system.addEventListener('change', apply)
  onScopeDispose(() => system.removeEventListener('change', apply))
  const mobile = window.matchMedia('(max-width: 720px)')
  const compact = ref(mobile.matches)
  const expanded = ref(!compact.value)
  function resetSidebar() {
    compact.value = mobile.matches
    expanded.value = !compact.value
  }
  mobile.addEventListener('change', resetSidebar)
  onScopeDispose(() => mobile.removeEventListener('change', resetSidebar))
  watch(layout, resetSidebar)
  const drawer = computed(() => layout.value === 'side' && compact.value)
  return { layout, theme, dark, drawer, expanded }
}
