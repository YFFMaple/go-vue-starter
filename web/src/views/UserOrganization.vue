<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { feedback } from '../api/http'
import type { Department, Page, User } from '../api/models'
import { useSession } from '../store/session'
import type { Position, UserPositions } from './organization'
const props = defineProps<{ departments: Department[] }>()
const emit = defineEmits<{ changed: [] }>()
const auth = useSession()
const user = ref<User>(),
  department = ref(false),
  departmentId = ref<string | null>(null)
const visible = ref(false),
  saving = ref(false),
  loading = ref(false),
  error = ref('')
const options = ref<Position[]>([]),
  assignment = ref<UserPositions>()
const allowed = computed(() =>
  department.value
    ? auth.can('system:user:department') && auth.can('system:department:list')
    : auth.can('system:user:position') && auth.can('system:position:list'),
)
let sequence = 0
async function open(row: User, kind: 'department' | 'positions') {
  if (saving.value) return
  const current = ++sequence
  department.value = kind === 'department'
  user.value = row
  departmentId.value = row.departmentId ?? null
  error.value = ''
  visible.value = true
  loading.value = false
  if (department.value) return
  assignment.value = undefined
  options.value = []
  loading.value = true
  try {
    const data = await auth.request<UserPositions>({
      url: `/users/${row.id}/positions`,
    })
    const rows: Position[] = []
    for (let pageNum = 1; current === sequence && visible.value; pageNum++) {
      const page = await auth.request<Page<Position>>({
        url: '/positions',
        params: { pageNum, pageSize: 100 },
      })
      rows.push(...page.records)
      if (rows.length >= page.total || !page.records.length) break
    }
    if (current !== sequence || !visible.value) return
    options.value = rows
    assignment.value = {
      version: data.version,
      positionIds: [...(data.positionIds ?? [])],
    }
  } catch (e) {
    if (current === sequence) error.value = feedback(e)
  } finally {
    if (current === sequence) loading.value = false
  }
}
async function save() {
  if (
    !user.value ||
    saving.value ||
    loading.value ||
    (!department.value && !assignment.value)
  )
    return
  if (!allowed.value) {
    error.value = '操作权限已变更'
    return
  }
  const url = `/users/${user.value.id}`
  saving.value = true
  error.value = ''
  try {
    if (department.value) {
      await auth.request(
        departmentId.value
          ? {
              url: `${url}/department`,
              method: 'PUT',
              data: { departmentId: departmentId.value },
            }
          : { url: `${url}/department`, method: 'DELETE' },
      )
      emit('changed')
    } else {
      await auth.request({
        url: `${url}/positions`,
        method: 'PUT',
        data: assignment.value,
      })
    }
    visible.value = false
    ElMessage.success(department.value ? '部门已更新' : '岗位已更新')
  } catch (e) {
    error.value = feedback(e)
  } finally {
    saving.value = false
  }
}
defineExpose({ open })
</script>
<template>
  <el-dialog
    v-model="visible"
    :title="`${department ? '分配部门' : '分配岗位'} · ${user?.username}`"
    width="460px"
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
  >
    <el-form label-position="top" :disabled="saving" @submit.prevent="save">
      <el-form-item v-if="department" label="所属部门（清空后移出部门）">
        <el-tree-select
          v-model="departmentId"
          :data="props.departments"
          node-key="id"
          :props="{ label: 'name' }"
          clearable
          check-strictly
          filterable
          placeholder="未分配"
        />
      </el-form-item>
      <div v-else-if="loading">正在加载岗位…</div>
      <el-form-item
        v-else-if="assignment"
        :label="`岗位（已选 ${assignment.positionIds.length}，最多 100 项）`"
      >
        <el-select
          v-model="assignment.positionIds"
          multiple
          :multiple-limit="100"
          clearable
          filterable
          placeholder="选择岗位"
          no-data-text="暂无可选岗位"
        >
          <el-option
            v-for="item in options"
            :key="item.id"
            :label="item.name"
            :value="item.id"
          />
        </el-select>
      </el-form-item>
      <el-alert v-if="error" type="error" :closable="false"
        >{{ error }}
        <el-button
          v-if="user && !department"
          link
          @click="open(user, 'positions')"
          >重新加载</el-button
        ></el-alert
      >
    </el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button
        type="primary"
        :loading="saving"
        :disabled="loading || !allowed || (!department && !assignment)"
        @click="save"
        >保存</el-button
      ></template
    >
  </el-dialog>
</template>
