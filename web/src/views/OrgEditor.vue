<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useSession } from '../store/session'
import { feedback } from '../api/http'
import {
  parentOptions,
  validOrder,
  validCode,
  type DepartmentNode,
  type Position,
} from './organization'
const props = defineProps<{ departments?: DepartmentNode[] }>()
const emit = defineEmits<{ changed: [] }>()
const auth = useSession()
const department = computed(() => !!props.departments)
const label = computed(() => (department.value ? '部门' : '岗位'))
const endpoint = computed(() =>
  department.value ? '/departments' : '/positions',
)
const allowed = computed(() =>
  auth.can(
    department.value ? 'system:department:manage' : 'system:position:manage',
  ),
)
const visible = ref(false),
  saving = ref(false),
  error = ref('')
const target = ref<DepartmentNode | Position>()
const parents = computed(() =>
  parentOptions(props.departments ?? [], target.value?.id),
)
const form = reactive({
  name: '',
  code: '',
  parentId: null as string | null,
  sortOrder: 0,
})
function open(row?: DepartmentNode | Position, parentId: string | null = null) {
  if (!allowed.value || saving.value) return
  target.value = row
  form.name = row?.name ?? ''
  form.code = row && 'code' in row ? row.code : ''
  form.parentId = row && 'parentId' in row ? row.parentId : parentId
  form.sortOrder = row?.sortOrder ?? 0
  error.value = ''
  visible.value = true
}
async function save() {
  if (saving.value) return
  const name = form.name.trim(),
    code = form.code.trim(),
    row = target.value
  error.value = ''
  if (!allowed.value) error.value = '操作权限已变更'
  else if (!name) error.value = `请填写${label.value}名称`
  else if (!department.value && !validCode(code))
    error.value = '岗位编码限 1 至 64 位字母、数字、下划线或短横线'
  else if (!validOrder(form.sortOrder))
    error.value = '排序应为 0 至 9999 的整数'
  if (error.value) return
  saving.value = true
  try {
    await auth.request({
      method: row ? 'PUT' : 'POST',
      url: endpoint.value + (row ? `/${row.id}` : ''),
      data: {
        name,
        sortOrder: form.sortOrder,
        ...(department.value ? { parentId: form.parentId || null } : { code }),
        ...(row && { version: row.version }),
      },
    })
    visible.value = false
    ElMessage.success(`${label.value}已${row ? '更新' : '创建'}`)
    emit('changed')
  } catch (e) {
    error.value = feedback(e)
  } finally {
    saving.value = false
  }
}
async function remove(row: DepartmentNode | Position) {
  try {
    await ElMessageBox.confirm(
      `确定删除${label.value}“${row.name}”吗？`,
      `删除${label.value}`,
      { type: 'warning', confirmButtonText: '删除', cancelButtonText: '取消' },
    )
  } catch {
    return
  }
  if (!allowed.value || saving.value) return
  saving.value = true
  try {
    await auth.request({
      method: 'DELETE',
      url: `${endpoint.value}/${row.id}`,
      params: { version: row.version },
    })
    ElMessage.success(`${label.value}已删除`)
    emit('changed')
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    saving.value = false
  }
}
defineExpose({ open, remove })
</script>
<template>
  <el-dialog
    v-model="visible"
    :title="`${target ? '编辑' : '新建'}${label}`"
    width="460px"
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
  >
    <el-form label-position="top" :disabled="saving" @submit.prevent="save">
      <el-form-item v-if="department" label="上级部门">
        <el-tree-select
          v-model="form.parentId"
          node-key="id"
          :props="{ label: 'name' }"
          :data="parents"
          clearable
          check-strictly
          filterable
          placeholder="无上级（顶级部门）"
        />
      </el-form-item>
      <el-form-item v-else label="岗位编码" required
        ><el-input
          v-model="form.code"
          maxlength="64"
          placeholder="字母、数字、下划线或短横线"
      /></el-form-item>
      <el-form-item :label="label + '名称'" required
        ><el-input v-model="form.name" maxlength="64"
      /></el-form-item>
      <el-form-item label="排序"
        ><el-input-number
          v-model="form.sortOrder"
          :min="0"
          :max="9999"
          :precision="0"
      /></el-form-item>
      <el-alert v-if="error" type="error" :title="error" :closable="false" />
    </el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button type="primary" :loading="saving" @click="save"
        >保存</el-button
      ></template
    >
  </el-dialog>
</template>
