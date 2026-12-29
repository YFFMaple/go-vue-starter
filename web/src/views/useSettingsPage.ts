import { computed, ref, shallowRef } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { feedback, status } from '../api/http'
import { useList } from '../common/list/useList'
import { useSession } from '../store/session'
import type { Versioned } from './settings'

export function useSettingsPage<T extends Versioned>(
  url: string,
  resource: string,
  permission: string,
) {
  const auth = useSession()
  const canManage = computed(() => auth.can(permission))
  const list = useList<T>(url)
  const target = shallowRef<T>()
  const visible = ref(false),
    busy = ref(false),
    formError = ref('')
  function open(row?: T) {
    target.value = row
    formError.value = ''
    visible.value = true
  }
  async function save(data: object) {
    if (busy.value || !canManage.value) return
    busy.value = true
    formError.value = ''
    const row = target.value
    try {
      await auth.request(
        row
          ? {
              url: `${url}/${row.id}`,
              method: 'PUT',
              data: { ...data, version: row.version },
            }
          : { url, method: 'POST', data },
      )
      visible.value = false
      ElMessage.success(`${resource}已保存`)
      await list.refresh()
    } catch (e) {
      formError.value = feedback(e)
      if (status(e) === 409) await list.refresh()
    } finally {
      busy.value = false
    }
  }
  async function remove(row: T, name: string, hint = '') {
    try {
      await ElMessageBox.confirm(
        `确定删除${resource}「${name}」？${hint}`,
        `删除${resource}`,
        {
          type: 'warning',
          confirmButtonText: '删除',
          cancelButtonText: '取消',
        },
      )
    } catch {
      return
    }
    if (!canManage.value || busy.value) return
    busy.value = true
    try {
      await auth.request({
        url: `${url}/${row.id}`,
        method: 'DELETE',
        params: { version: row.version },
      })
      ElMessage.success(`${resource}已删除`)
    } catch (e) {
      ElMessage.error(feedback(e))
    } finally {
      await list.refresh()
      busy.value = false
    }
  }
  return {
    list,
    canManage,
    target,
    visible,
    busy,
    formError,
    open,
    save,
    remove,
  }
}
