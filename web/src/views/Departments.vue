<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Plus } from '@lucide/vue'
import { useSession } from '../store/session'
import { feedback } from '../api/http'
import type { DepartmentNode } from './organization'
import OrgEditor from './OrgEditor.vue'
const auth = useSession()
const manage = computed(() => auth.can('system:department:manage'))
const editor = ref<InstanceType<typeof OrgEditor>>()
const rows = ref<DepartmentNode[]>([]),
  loading = ref(false),
  error = ref('')
async function load() {
  loading.value = true
  error.value = ''
  try {
    rows.value = await auth.request<DepartmentNode[]>({ url: '/departments' })
  } catch (e) {
    rows.value = []
    error.value = feedback(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)
</script>
<template>
  <div class="title">
    <h1>部门管理</h1>
    <el-button
      v-if="manage"
      type="primary"
      :icon="Plus"
      :disabled="loading || !!error"
      @click="editor?.open()"
      >新建部门</el-button
    >
  </div>
  <section>
    <el-alert v-if="error" type="error" :closable="false"
      >{{ error }} <el-button link @click="load">重试</el-button></el-alert
    >
    <el-table
      v-else
      v-loading="loading"
      :data="rows"
      row-key="id"
      default-expand-all
      :empty-text="loading ? '加载中…' : '还没有部门'"
    >
      <el-table-column
        prop="name"
        label="部门名称"
        min-width="240"
        show-overflow-tooltip
      />
      <el-table-column prop="sortOrder" label="排序" width="90" />
      <el-table-column v-if="manage" label="操作" width="224"
        ><template #default="{ row }">
          <el-button link @click="editor?.open(undefined, row.id)"
            >添加下级</el-button
          >
          <el-button link @click="editor?.open(row as DepartmentNode)"
            >编辑</el-button
          >
          <el-button
            link
            type="danger"
            :disabled="!!row.children?.length"
            @click="editor?.remove(row as DepartmentNode)"
            >删除</el-button
          >
        </template></el-table-column
      >
    </el-table>
  </section>
  <OrgEditor ref="editor" :departments="rows" @changed="load" />
</template>
