<script setup lang="ts">
import { ref } from 'vue'
import { useSession } from '../store/session'
import { feedback } from '../api/http'
import { P, scopeNames, type User } from '../api/models'

interface Entry {
  permission: string
  name: string
  scopes: string[]
  departmentIds: string[]
}
interface Preview {
  id: string
  username: string
  status: number
  permissions: Entry[]
}
const props = defineProps<{ departments?: Map<string, string> }>()
const auth = useSession()
const visible = ref(false),
  target = ref<User>(),
  result = ref<Preview>(),
  error = ref('')
let sequence = 0
async function open(user: User) {
  if (!auth.can('system:user:permissions')) return
  const current = ++sequence
  target.value = user
  result.value = undefined
  error.value = ''
  visible.value = true
  try {
    const data = await auth.request<Preview>({
      url: `/users/${user.id}/permissions`,
    })
    if (data.id !== user.id || !Array.isArray(data.permissions))
      throw new Error('权限数据格式异常')
    if (current === sequence) result.value = data
  } catch (e) {
    if (current === sequence) error.value = feedback(e)
  }
}
function range(entry: Entry) {
  if (entry.scopes.includes('ALL'))
    return entry.permission === P.users || entry.permission === P.exportUsers
      ? '全部用户'
      : '全部范围'
  return (
    entry.scopes
      .map((scope) => {
        if (scope === 'DEPT' || scope === 'DEPT_TREE') {
          const id = target.value?.departmentId
          if (!id) return `${scopeNames[scope]}（未分配部门，范围为空）`
          const name = props.departments?.get(id)
          return name ? `${scopeNames[scope]}（${name}）` : scopeNames[scope]
        }
        if (scope === 'CUSTOM') {
          const names = entry.departmentIds
            .map((id) => props.departments?.get(id))
            .filter(Boolean)
          const missing = entry.departmentIds.length - names.length
          if (missing) names.push(`${missing} 个部门（名称不可用）`)
          return `指定部门（不含下级）${names.join('、')}`
        }
        return Object.hasOwn(scopeNames, scope)
          ? scopeNames[scope as keyof typeof scopeNames]
          : '未知范围'
      })
      .join('、') || '未指定范围'
  )
}
defineExpose({ open })
</script>
<template>
  <el-dialog v-model="visible" title="权限预览" width="560px" top="8vh">
    <div class="preview">
      <strong>{{ result?.username ?? target?.username }}</strong>
      <el-alert v-if="error" type="error" :closable="false"
        >{{ error }}
        <el-button link @click="target && open(target)"
          >重试</el-button
        ></el-alert
      >
      <span v-else-if="!result" role="status">正在加载权限…</span>
      <el-alert
        v-else-if="!result.status"
        type="warning"
        :closable="false"
        title="账号已禁用，当前没有生效的权限。"
      />
      <span v-else-if="!result.permissions.length" class="hint"
        >该用户暂无权限</span
      >
      <template v-else>
        <span class="hint"
          >已合并所有角色的权限，每项操作的数据范围单独计算。</span
        >
        <dl>
          <div v-for="item in result.permissions" :key="item.permission">
            <dt>{{ item.name || '其他业务权限' }}</dt>
            <dd>{{ range(item) }}</dd>
          </div>
        </dl>
      </template>
    </div>
    <template #footer
      ><el-button @click="visible = false">关闭</el-button></template
    >
  </el-dialog>
</template>
<style scoped>
.preview {
  display: grid;
  gap: 12px;
  overflow-wrap: anywhere;
  color: var(--ink);
}
dl {
  margin: 0;
  overflow: auto;
  max-height: 50vh;
}
dl div {
  display: grid;
  grid-template-columns: 2fr 3fr;
  gap: 12px;
  padding: 12px 0;
  border-top: 1px solid var(--line);
}
dd {
  margin: 0;
  color: var(--muted);
}
</style>
