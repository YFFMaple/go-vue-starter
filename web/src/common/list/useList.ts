import { computed, onMounted, proxyRefs, ref, shallowRef } from 'vue'
import { useSession } from '../../store/session'
import { feedback } from '../../api/http'
import type { Page } from '../../api/models'

export function useList<T>(
  url: string,
  filters?: () => Record<string, unknown>,
) {
  const session = useSession()
  const rows = shallowRef<T[]>([]),
    total = ref(0),
    page = ref(1),
    search = ref(''),
    loading = ref(false),
    error = ref('')
  const pageSize = ref(10)
  const keyword = ref('')
  const applied = shallowRef<Record<string, unknown>>({})
  const filtered = computed(
    () =>
      !!keyword.value ||
      Object.values(applied.value).some(
        (value) => value != null && value !== '',
      ),
  )
  let sequence = 0
  async function load(n: number): Promise<void> {
    const current = ++sequence
    page.value = n
    loading.value = true
    error.value = ''
    try {
      const result = await session.request<Page<T>>({
        url,
        params: {
          pageNum: n,
          pageSize: pageSize.value,
          keyword: keyword.value,
          ...applied.value,
        },
      })
      if (current !== sequence) return
      const last = Math.max(1, Math.ceil(result.total / pageSize.value))
      if (n > last) return load(last)
      rows.value = result.records
      total.value = result.total
    } catch (e) {
      if (current === sequence) {
        error.value = feedback(e)
        rows.value = []
        total.value = 0
      }
    } finally {
      if (current === sequence) loading.value = false
    }
  }
  function resize(size: number) {
    pageSize.value = size
    return load(1)
  }
  function filter() {
    keyword.value = search.value.trim()
    applied.value = filters?.() ?? {}
    void load(1)
  }
  onMounted(filter)
  return proxyRefs({
    keyword,
    rows,
    total,
    page,
    pageSize,
    search,
    loading,
    error,
    load,
    resize,
    filter,
    filtered,
    applied,
    refresh: () => load(page.value),
  })
}
