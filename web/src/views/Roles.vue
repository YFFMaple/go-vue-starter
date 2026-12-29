<script setup lang="ts">
import { computed, onMounted, ref, reactive } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Lock, Folder, ChevronDown } from '@lucide/vue'
import { useSession } from '../store/session'
import { vPermission } from '../permission'
import { feedback, status } from '../api/http'
import {
  P,
  roleSummary,
  grants,
  scopeNames,
  type Department,
  type Grant,
  type Permission,
  type Role,
} from '../api/models'
const auth = useSession(),
  loading = ref(false),
  error = ref(''),
  roles = ref<Role[]>([]),
  permissions = ref<Permission[]>([])
const departments = ref<Department[]>([])
const hasDepartments = computed(() => auth.can('system:department:list'))
const pagePermissions = computed(() =>
  permissions.value.filter((p) => p.code !== P.exportUsers),
)
const allowExport = computed(() =>
  permissions.value.some((p) => p.code === P.exportUsers),
)
const tree = computed(() => {
  const available = new Set(permissions.value.map((p) => p.code))
  const groups = (auth.profile?.menus ?? []).map((group) => ({
    id: group.id,
    title: group.title,
    items: (group.children ?? []).map((page) => ({
      title: page.title,
      code: page.permission ?? '',
    })),
  }))
  const pages = new Set(groups.flatMap((g) => g.items.map((item) => item.code)))
  const extra = pagePermissions.value
    .filter((p) => !pages.has(p.code))
    .map((p) => ({ title: p.name, code: p.code }))
  if (extra.length)
    groups.push({ id: 'extra', title: '其他操作', items: extra })
  return groups.map((group) => {
    const codes = group.items
      .map((item) => item.code)
      .filter((code) => available.has(code))
    return {
      ...group,
      codes,
      count: codes.filter(checked).length,
      items: group.items.map((item) => ({
        ...item,
        allowed: available.has(item.code),
      })),
    }
  })
})
function checked(code: string) {
  return code === P.users ? !!form.scope : form.selected.includes(code)
}
function toggle(codes: string[], value: boolean) {
  for (const code of codes) {
    if (code === P.users) {
      form.scope = value ? form.scope || 'SELF' : ''
      if (!value)
        form.selected = form.selected.filter((c) => c !== P.exportUsers)
    } else if (value && !checked(code)) form.selected.push(code)
    else if (!value) form.selected = form.selected.filter((c) => c !== code)
  }
}
async function load() {
  loading.value = true
  error.value = ''
  try {
    ;[roles.value, permissions.value, departments.value] = await Promise.all([
      auth.request<Role[]>({ url: '/roles' }),
      auth.can(P.add) || auth.can(P.edit)
        ? auth.request<Permission[]>({ url: '/permissions' })
        : Promise.resolve([]),
      hasDepartments.value && (auth.can(P.add) || auth.can(P.edit))
        ? auth.request<Department[]>({ url: '/departments' })
        : Promise.resolve([]),
    ])
  } catch (e) {
    error.value = feedback(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)
const editing = ref<Role>(),
  visible = ref(false),
  saving = ref(false),
  formError = ref(''),
  conflict = ref(false)
const form = reactive({
  departmentIds: [] as string[],
  name: '',
  selected: [] as string[],
  scope: '' as Grant['scope'] | '',
})
const copying = ref(false)
function open(role?: Role, copy = false) {
  if (role?.code === 'admin' || !auth.can(role && !copy ? P.edit : P.add))
    return
  copying.value = copy
  editing.value = copy ? undefined : role
  form.departmentIds = [...(role?.departmentIds ?? [])]
  form.name =
    role && copy
      ? [...role.name].slice(0, 61).join('') + ' 副本'
      : (role?.name ?? '')
  form.selected =
    role?.grants
      .filter((g) => g.permission !== P.users)
      .map((g) => g.permission) ?? []
  form.scope = role?.grants?.find((g) => g.permission === P.users)?.scope ?? ''
  conflict.value = false
  formError.value = ''
  visible.value = true
}
async function save() {
  const role = editing.value,
    name = form.name.trim()
  if (saving.value || conflict.value) return
  if (!auth.can(role ? P.edit : P.add)) {
    formError.value = '操作权限已变更'
    return
  }
  if (!name) {
    formError.value = '请填写角色名称'
    return
  }
  if (roles.value.some((r) => r.id !== role?.id && r.name.trim() === name)) {
    formError.value = '角色名称已存在，请换一个名称'
    return
  }
  if (form.scope === 'CUSTOM' && !form.departmentIds.length) {
    formError.value = '请至少选择一个部门'
    return
  }
  const data = {
    ...(form.scope === 'CUSTOM' ? { departmentIds: form.departmentIds } : {}),
    name,
    grants: grants(permissions.value, form.scope, form.selected),
  }
  saving.value = true
  formError.value = ''
  try {
    await auth.request(
      role
        ? {
            url: `/roles/${role.id}`,
            method: 'PUT',
            data: { ...data, version: role.version },
          }
        : {
            url: '/roles',
            method: 'POST',
            data: {
              ...data,
              code:
                'role_' +
                Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) =>
                  b.toString(16).padStart(2, '0'),
                ).join(''),
            },
          },
    )
    visible.value = false
    ElMessage.success(role ? '角色已更新' : '角色已创建')
    await load()
  } catch (e) {
    conflict.value = !!role && status(e) === 409
    formError.value = conflict.value
      ? '保存冲突，请关闭后重新编辑。' + feedback(e)
      : feedback(e)
    if (conflict.value) await load()
  } finally {
    saving.value = false
  }
}
</script>
<template>
  <div class="title">
    <h1>角色管理</h1>
    <el-button
      v-permission="P.add"
      type="primary"
      :icon="Plus"
      :disabled="loading || !!error"
      @click="open()"
      >新建角色</el-button
    >
  </div>
  <section>
    <el-alert v-if="error" type="error" :closable="false"
      >{{ error }} <el-button link @click="load">重试</el-button></el-alert
    >
    <el-table
      v-loading="loading"
      :data="roles"
      row-key="id"
      empty-text="暂无角色"
    >
      <el-table-column prop="name" label="角色名称" min-width="140" />
      <el-table-column label="可用权限" min-width="156"
        ><template #default="{ row }">{{
          roleSummary(row as Role)
        }}</template></el-table-column
      >
      <el-table-column
        v-if="auth.can(P.edit) || auth.can(P.add)"
        label="操作"
        width="176"
        ><template #default="{ row }"
          ><el-tag v-if="row.code === 'admin'" type="info"
            ><el-icon><Lock /></el-icon> 内置</el-tag
          ><template v-else>
            <el-button
              v-if="auth.can(P.edit)"
              link
              :disabled="loading || !!error"
              @click="open(row as Role)"
              >编辑权限</el-button
            >
            <el-button
              v-if="auth.can(P.add)"
              link
              :disabled="loading || !!error"
              @click="open(row as Role, true)"
              >复制角色</el-button
            >
          </template></template
        ></el-table-column
      ></el-table
    >
  </section>
  <el-dialog
    v-model="visible"
    :title="editing ? '编辑角色' : copying ? '复制角色' : '新建角色'"
    width="560px"
    top="5vh"
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
  >
    <el-form
      label-position="top"
      :disabled="saving || conflict"
      @submit.prevent="save"
    >
      <el-form-item label="角色名称" required
        ><el-input v-model="form.name" maxlength="64"
      /></el-form-item>
      <div class="tree-title">
        <strong>菜单权限</strong
        ><span class="hint"
          >已选 {{ form.selected.length + Number(!!form.scope) }} /
          {{ permissions.length }}</span
        >
      </div>
      <div class="permission-tree">
        <details
          v-for="group in tree"
          :key="group.id"
          :open="!!group.codes.length"
        >
          <summary>
            <ChevronDown class="arrow" :size="16" /><Folder
              :size="17"
            /><strong>{{ group.title }}</strong
            ><span class="hint">{{
              group.codes.length
                ? `${group.count} / ${group.codes.length}`
                : '仅管理员'
            }}</span>
          </summary>
          <div v-if="group.codes.length" class="bulk">
            <el-checkbox
              :model-value="group.count === group.codes.length"
              :indeterminate="
                group.count > 0 && group.count < group.codes.length
              "
              @change="toggle(group.codes, !!$event)"
              >全选可查看页面</el-checkbox
            >
          </div>
          <div v-for="item in group.items" :key="item.code" class="leaf">
            <el-checkbox
              v-if="item.allowed"
              :model-value="checked(item.code)"
              @change="toggle([item.code], !!$event)"
              >{{ item.title }}</el-checkbox
            >
            <template v-else
              ><span class="restricted"
                ><Lock :size="14" />{{ item.title }}</span
              ><small>仅管理员</small></template
            >
            <template
              v-if="item.code === P.users && item.allowed && form.scope"
            >
              <el-select
                v-model="form.scope"
                size="small"
                aria-label="用户可见范围"
                style="width: 150px"
              >
                <el-option
                  v-for="(label, value) in scopeNames"
                  :key="value"
                  :value="value"
                  :label="label"
                  :disabled="
                    !hasDepartments && value !== 'SELF' && value !== 'ALL'
                  "
                />
              </el-select>
              <el-tree-select
                v-if="form.scope === 'CUSTOM' && hasDepartments"
                v-model="form.departmentIds"
                multiple
                check-strictly
                show-checkbox
                filterable
                node-key="id"
                :props="{ label: 'name' }"
                :data="departments"
                placeholder="选择部门，不含下级"
                aria-label="指定部门"
                empty-text="暂无部门"
              />
              <small v-else-if="form.scope === 'CUSTOM'"
                >保留已指定的 {{ form.departmentIds.length }} 个部门</small
              >
            </template>
            <span v-else-if="item.allowed && group.id !== 'extra'" class="hint"
              >仅查看</span
            >
            <div
              v-if="item.code === P.users && item.allowed && allowExport"
              class="export-option"
            >
              <el-checkbox
                :model-value="checked(P.exportUsers)"
                @change="toggle([P.exportUsers], !!$event)"
                :disabled="!form.scope"
                >导出用户</el-checkbox
              ><small>{{
                form.scope ? scopeNames[form.scope] : '请先勾选用户管理'
              }}</small>
            </div>
          </div>
        </details>
      </div>
      <p v-if="!form.scope && !form.selected.length" class="hint">
        未选择权限，此角色不会提供任何菜单。
      </p>
      <el-alert
        v-if="formError"
        type="error"
        :title="formError"
        :closable="false"
    /></el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button
        type="primary"
        :disabled="conflict"
        :loading="saving"
        @click="save"
        >{{ editing ? '保存' : '创建' }}</el-button
      ></template
    ></el-dialog
  >
</template>

<style scoped>
.tree-title,
summary,
.leaf,
.restricted {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--ink);
}
.tree-title {
  justify-content: space-between;
  margin-bottom: 10px;
}
.permission-tree {
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: auto;
  max-height: 46vh;
}
summary {
  cursor: pointer;
  list-style: none;
  background: var(--canvas);
  padding: 12px;
  overflow-wrap: anywhere;
}
summary:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
summary span {
  margin-left: auto;
  white-space: nowrap;
  font-size: 12px;
}
summary svg {
  flex: none;
}
details:not([open]) .arrow {
  transform: rotate(-90deg);
}
details + details {
  border-top: 1px solid var(--line);
}
.bulk {
  padding: 4px 16px 0 42px;
}
.leaf {
  margin-left: 24px;
  position: relative;
  justify-content: space-between;
  flex-wrap: wrap;
  padding: 8px 16px 8px 18px;
  min-height: 46px;
  font-size: 14px;
}
.leaf:before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  width: 12px;
  height: 50%;
  border-left: 1px solid var(--line);
  border-bottom: 1px solid var(--line);
  border-bottom-left-radius: 5px;
}
.leaf:not(:last-child):after {
  content: '';
  position: absolute;
  top: 50%;
  bottom: 0;
  left: 0;
  border-left: 1px solid var(--line);
}
.restricted,
.leaf small,
.leaf .hint {
  color: var(--muted);
}
.leaf .hint {
  font-size: 12px;
}
.leaf :deep(.el-checkbox),
.restricted {
  height: auto;
  white-space: normal;
  overflow-wrap: anywhere;
  max-width: 100%;
}
.leaf :deep(.el-checkbox__label) {
  line-height: 22px;
}
.export-option {
  flex-basis: 100%;
  padding-left: 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
