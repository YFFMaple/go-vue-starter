<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search, Download } from '@lucide/vue'
import { useSession } from '../store/session'
import { feedback } from '../api/http'
import {
  P,
  roleSummary,
  validPassword,
  type User,
  type Role,
  type Department,
} from '../api/models'
import { userCsv, type ExportRow } from '../api/userCsv'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import PasswordAction from '../PasswordAction.vue'
import UserOrganization from './UserOrganization.vue'
import UserPermissions from './UserPermissions.vue'
import { vPermission } from '../permission'
const auth = useSession()
const preview = ref<InstanceType<typeof UserPermissions>>()
const canPreview = computed(() => auth.can('system:user:permissions'))
const organization = ref<InstanceType<typeof UserOrganization>>()
const departments = ref<Department[]>([]),
  departmentError = ref(''),
  departmentLoading = ref(false)
const departmentFilter = ref<string>()
const canListDepartments = computed(() => auth.can('system:department:list'))
const canDepartment = computed(
  () => canListDepartments.value && auth.can('system:user:department'),
)
const canPositions = computed(
  () => auth.can('system:position:list') && auth.can('system:user:position'),
)
const actions = computed(
  () =>
    canPreview.value ||
    auth.can(P.assign) ||
    auth.can(P.status) ||
    canDepartment.value ||
    canPositions.value ||
    auth.can('system:user:reset-password'),
)
const departmentNames = computed(() => {
  const names = new Map<string, string>()
  function visit(nodes: Department[], prefix = '') {
    for (const node of nodes) {
      const path = prefix + node.name
      names.set(node.id, path)
      if (node.children) visit(node.children, path + ' / ')
    }
  }
  visit(departments.value)
  return names
})
async function loadDepartments() {
  departmentLoading.value = true
  departmentError.value = ''
  try {
    const tree = await auth.request<Department[]>({ url: '/departments' })
    if (!Array.isArray(tree)) throw new Error('部门数据格式异常')
    departments.value = tree
  } catch (e) {
    departmentError.value = feedback(e)
  } finally {
    departmentLoading.value = false
  }
}
const exporting = ref(false)
async function downloadUsers() {
  if (!auth.can(P.exportUsers) || exporting.value) return
  exporting.value = true
  try {
    const rows = await auth.request<ExportRow[]>({
      url: '/users/export',
      method: 'POST',
      data: {
        keyword: list.keyword,
        ...list.applied,
      },
    })
    if (!rows.length) {
      ElMessage.info('没有可导出的用户')
      return
    }
    const url = URL.createObjectURL(
      new Blob([userCsv(rows)], { type: 'text/csv;charset=utf-8' }),
    )
    const link = document.createElement('a')
    link.href = url
    link.download = '用户列表.csv'
    link.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    exporting.value = false
  }
}
const roleSearch = ref('')
const choices = computed(() =>
  roles.value.filter((r) =>
    r.name.toLowerCase().includes(roleSearch.value.trim().toLowerCase()),
  ),
)
const list = useList<User>('/users', () =>
  departmentFilter.value ? { departmentId: departmentFilter.value } : {},
)
const roles = ref<Role[]>([]),
  roleError = ref(''),
  roleLoading = ref(false)
const names = computed(() => new Map(roles.value.map((r) => [r.id, r.name])))
async function loadRoles() {
  roles.value = []
  roleError.value = ''
  if (!auth.can(P.roles)) return
  roleLoading.value = true
  try {
    roles.value = await auth.request<Role[]>({ url: '/roles' })
  } catch (e) {
    roleError.value = feedback(e)
  } finally {
    roleLoading.value = false
  }
}
watch(
  canListDepartments,
  (can) => {
    if (can) void loadDepartments()
    else {
      departments.value = []
      departmentFilter.value = undefined
      if (list.applied.departmentId) list.filter()
    }
  },
  { immediate: true },
)
watch(() => auth.can(P.roles), loadRoles, { immediate: true })
const target = ref<User>(),
  visible = ref(false),
  saving = ref(false),
  formError = ref('')
const form = reactive({
  username: '',
  nickname: '',
  password: '',
  roleIds: [] as string[],
})
function open(row?: User) {
  if (row && row.id === auth.profile?.id) return
  roleSearch.value = ''
  target.value = row
  formError.value = ''
  Object.assign(form, {
    username: row?.username ?? '',
    nickname: '',
    password: '',
    roleIds: [...(row?.roleIds ?? [])],
  })
  visible.value = true
}
async function save() {
  if (saving.value) return
  const row = target.value
  if (row?.id === auth.profile?.id || !auth.can(row ? P.assign : P.create)) {
    formError.value = '操作权限已变更'
    return
  }
  if (
    !row &&
    (!form.username.trim() || !form.nickname.trim() || !form.password)
  ) {
    formError.value = '请填写用户名、昵称和初始密码'
    return
  }
  if (!row && !validPassword(form.password)) {
    formError.value = '初始密码至少 8 个字符，最多 72 个 UTF-8 字节'
    return
  }
  saving.value = true
  formError.value = ''
  try {
    await auth.request(
      row
        ? {
            method: 'PUT',
            url: `/users/${row.id}/roles`,
            data: { roleIds: form.roleIds },
          }
        : {
            method: 'POST',
            url: '/users',
            data: {
              ...form,
              username: form.username.trim(),
              nickname: form.nickname.trim(),
            },
          },
    )
    visible.value = false
    ElMessage.success(row ? '角色已更新' : '用户已创建')

    if (!row) {
      list.search = ''
      departmentFilter.value = undefined
      list.filter()
    } else if (auth.can(P.users)) await list.refresh()
  } catch (e) {
    formError.value = feedback(e)
  } finally {
    saving.value = false
  }
}
const changing = ref('')
async function toggle(row: User) {
  const action = row.status ? '禁用' : '启用'
  try {
    await ElMessageBox.confirm(
      `确定${action}用户“${row.username}”吗？`,
      `${action}用户`,
      { type: 'warning', confirmButtonText: action, cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  if (row.id === auth.profile?.id || !auth.can(P.status) || changing.value)
    return
  changing.value = row.id
  try {
    await auth.request({
      method: 'PATCH',
      url: `/users/${row.id}/status`,
      data: { status: row.status ? 0 : 1 },
    })
    ElMessage.success(`用户已${action}`)
    await list.refresh()
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    changing.value = ''
  }
}
</script>
<template>
  <div class="title">
    <h1>用户管理</h1>
    <el-button
      v-if="auth.can(P.create)"
      type="primary"
      :icon="Plus"
      @click="open()"
      >新建用户</el-button
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        maxlength="64"
        :prefix-icon="Search"
        clearable
        aria-label="搜索用户名或昵称"
        placeholder="搜索用户名或昵称"
        @clear="list.filter"
      />
      <el-tree-select
        v-if="canListDepartments"
        v-model="departmentFilter"
        :data="departments"
        :loading="departmentLoading"
        node-key="id"
        :props="{ label: 'name' }"
        filterable
        clearable
        check-strictly
        aria-label="按部门筛选"
        placeholder="全部部门"
        @change="list.filter"
      />
      <el-button native-type="submit">查询</el-button>
      <el-button
        v-permission="P.exportUsers"
        :icon="Download"
        :loading="exporting"
        :disabled="
          list.loading || !list.total || list.search.trim() !== list.keyword
        "
        title="导出当前查询结果，最多 5000 条"
        @click="downloadUsers"
        >导出</el-button
      >
    </form>
    <el-alert
      v-if="canListDepartments && departmentError"
      type="warning"
      :closable="false"
      >部门加载失败，{{ departmentError }}
      <el-button link @click="loadDepartments">重试</el-button></el-alert
    >
    <el-alert v-if="roleError" type="warning" :closable="false"
      >角色加载失败，{{ roleError }}
      <el-button link @click="loadRoles">重试</el-button></el-alert
    >
    <ListTable
      :list="list"
      resizable
      empty-text="还没有用户"
      no-match-text="未找到匹配的用户"
    >
      <el-table-column
        label="用户名"
        prop="username"
        min-width="148"
        show-overflow-tooltip
      /><el-table-column
        label="昵称"
        prop="nickname"
        min-width="120"
        show-overflow-tooltip
      />
      <el-table-column
        v-if="canListDepartments"
        label="所属部门"
        min-width="152"
        show-overflow-tooltip
        ><template #default="{ row }">{{
          row.departmentId
            ? (departmentNames.get(row.departmentId) ??
              (departmentLoading ? '加载中…' : '部门不可用'))
            : '未分配'
        }}</template></el-table-column
      >
      <el-table-column label="角色" v-if="auth.can(P.roles)" min-width="180"
        ><template #default="{ row }"
          ><div class="tags">
            <el-tag v-for="id in row.roleIds" :key="id" type="info">{{
              names.get(id) ?? id
            }}</el-tag><span v-if="!row.roleIds?.length">未分配</span>
          </div></template
        ></el-table-column
      >
      <el-table-column label="状态" width="96"
        ><template #default="{ row }"
          ><el-tag :type="row.status ? 'success' : 'info'" round>{{
            row.status ? '已启用' : '已禁用'
          }}</el-tag></template
        ></el-table-column
      >
      <el-table-column
        v-if="actions"
        label="操作"
        :width="
          canDepartment ||
          canPositions ||
          auth.can('system:user:reset-password')
            ? 248
            : 168
        "
        ><template #default="{ row }"
          ><div class="user-actions">
            <el-button
              v-if="auth.can(P.assign) && row.id !== auth.profile?.id"
              link
              :disabled="roleLoading || !!roleError"
              @click="open(row as User)"
              >分配角色</el-button
            ><el-button
              v-if="auth.can(P.status) && row.id !== auth.profile?.id"
              link
              :type="row.status ? 'danger' : 'default'"
              :loading="changing === row.id"
              @click="toggle(row as User)"
              >{{ row.status ? '禁用' : '启用' }}</el-button
            >
            <el-button
              v-if="canDepartment"
              link
              :disabled="departmentLoading || !!departmentError"
              @click="organization?.open(row as User, 'department')"
              >分配部门</el-button
            >
            <el-button
              v-if="canPositions"
              link
              @click="organization?.open(row as User, 'positions')"
              >分配岗位</el-button
            >
            <el-button
              v-if="canPreview"
              link
              @click="preview?.open(row as User)"
              >权限预览</el-button
            >
            <PasswordAction
              v-if="
                auth.can('system:user:reset-password') &&
                row.id !== auth.profile?.id
              "
              :user="row as User"
            />
          </div> </template
      ></el-table-column>
    </ListTable>
  </section>
  <UserPermissions
    v-if="canPreview"
    ref="preview"
    :departments="canListDepartments ? departmentNames : undefined"
  />
  <UserOrganization
    ref="organization"
    :departments="departments"
    @changed="list.refresh"
  />
  <el-dialog
    v-model="visible"
    :title="target ? `分配角色 · ${target.username}` : '新建用户'"
    width="460px"
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
    @closed="form.password = ''"
  >
    <el-form label-position="top" :disabled="saving" @submit.prevent="save">
      <template v-if="!target"
        ><el-form-item label="用户名" required
          ><el-input
            v-model="form.username"
            maxlength="64"
            autocomplete="off" /></el-form-item
        ><el-form-item label="昵称" required
          ><el-input v-model="form.nickname" maxlength="64" /></el-form-item
        ><el-form-item label="初始密码" required
          ><el-input
            v-model="form.password"
            placeholder="至少 8 个字符"
            type="password"
            show-password
            autocomplete="new-password" /></el-form-item
      ></template>
      <el-form-item :label="`分配角色（已选 ${form.roleIds.length}）`">
        <el-input
          v-if="roles.length > 5"
          v-model="roleSearch"
          placeholder="搜索角色"
          clearable
          :prefix-icon="Search"
          @keydown.enter.prevent
        />
        <div v-if="roleLoading">正在加载角色…</div>
        <div v-else-if="roleError">{{ roleError }}</div>
        <el-checkbox-group
          v-else
          v-model="form.roleIds"
          class="choices"
          aria-label="可选角色"
        >
          <el-checkbox v-for="r in choices" :key="r.id" :value="r.id"
            >{{ r.name }}<small>{{ roleSummary(r) }}</small></el-checkbox
          >
          <span v-if="!choices.length" class="hint">{{
            roles.length ? '没有匹配的角色' : '暂无可选角色'
          }}</span>
        </el-checkbox-group>
      </el-form-item>
      <el-alert
        v-if="formError"
        type="error"
        :title="formError"
        :closable="false"
    /></el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button type="primary" :loading="saving" @click="save">{{
        target ? '保存' : '创建'
      }}</el-button></template
    ></el-dialog
  >
</template>

<style scoped>
.user-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.user-actions :deep(.el-button) {
  margin: 0;
}
.toolbar {
  flex-wrap: wrap;
}
.toolbar .el-select {
  width: 204px;
  max-width: 100%;
}
.toolbar :deep(.el-select__wrapper) {
  min-height: 40px;
}
.choices {
  display: grid;
  gap: 8px;
  width: 100%;
  max-height: 34vh;
  overflow: auto;
  margin-top: 4px;
}
.choices .el-checkbox {
  margin: 0;
  height: auto;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid var(--line);
  white-space: normal;
  overflow-wrap: anywhere;
}
.choices .is-checked,
.choices .el-checkbox:focus-within {
  border-color: var(--el-color-primary);
  background: var(--canvas);
}
.choices small {
  display: block;
  color: var(--muted);
  margin-top: 4px;
  line-height: 1.5;
}
@media (max-width: 560px) {
  .toolbar .el-button {
    padding-inline: 12px;
    margin-left: 0;
  }
  .toolbar {
    flex-wrap: wrap;
  }
  .toolbar .el-input {
    max-width: 100%;
    flex: 1 1 140px;
  }
}
</style>
