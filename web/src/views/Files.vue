<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import { ref } from 'vue'
import { Upload, Search } from '@lucide/vue'
import ListTable from '../common/list/ListTable.vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useList } from '../common/list/useList'
import { useSession } from '../store/session'
import { feedback, status } from '../api/http'
interface Entry {
  id: string
  name: string
  size: number
  createdAt: string
  uploaderId: string
}
const auth = useSession()
const list = useList<Entry>('/files')
const picker = ref<HTMLInputElement>()
const busy = ref('')
function size(bytes: number) {
  if (bytes < 1024) return `${bytes} B`
  return bytes < 1048576
    ? `${(bytes / 1024).toFixed(1)} KiB`
    : `${(bytes / 1048576).toFixed(1)} MiB`
}
async function upload() {
  const file = picker.value?.files?.[0]
  if (!file) return
  picker.value!.value = ''
  if (!file.size) return ElMessage.warning('请选择非空文件')
  const data = new FormData()
  data.append('file', file)
  busy.value = 'upload'
  try {
    await auth.request({
      url: '/files',
      method: 'POST',
      data,
      timeout: 120000,
    })
    ElMessage.success('文件已上传')
    list.search = ''
    list.filter()
  } catch (e) {
    ElMessage.error(status(e) === 413 ? '文件超过上传大小限制' : feedback(e))
  } finally {
    busy.value = ''
  }
}
async function download(row: Entry) {
  busy.value = 'get' + row.id
  try {
    const blob = await auth.request<Blob>({
      url: `/files/${row.id}/download`,
      responseType: 'blob',
      timeout: 120000,
    })
    const a = document.createElement('a')
    a.href = URL.createObjectURL(blob)
    a.download = row.name
    a.click()
    setTimeout(() => URL.revokeObjectURL(a.href), 30000)
  } catch (e) {
    ElMessage.error(status(e) === 404 ? '文件已不存在' : feedback(e))
  } finally {
    busy.value = ''
  }
}
async function remove(row: Entry) {
  try {
    await ElMessageBox.confirm(
      `删除文件“${row.name}”？删除后无法恢复。`,
      '删除文件',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  busy.value = 'delete' + row.id
  try {
    await auth.request({ url: `/files/${row.id}`, method: 'DELETE' })
    ElMessage.success('文件已删除')
    await list.refresh()
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    busy.value = ''
  }
}
</script>
<template>
  <div class="title">
    <h1>文件管理</h1>
    <template v-if="auth.can('system:file:upload')"
      ><input ref="picker" type="file" hidden @change="upload" />
      <el-button
        type="primary"
        :icon="Upload"
        :disabled="!!busy"
        :loading="busy === 'upload'"
        @click="picker?.click()"
        >上传文件</el-button
      ></template
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        aria-label="文件名"
        placeholder="搜索文件名"
        clearable
        @clear="list.filter"
      /><el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="还没有文件"
      no-match-text="未找到匹配的文件"
    >
      <el-table-column
        prop="name"
        label="文件名"
        min-width="190"
        show-overflow-tooltip
      />
      <el-table-column label="大小" width="110"
        ><template #default="{ row }">{{
          size(row.size)
        }}</template></el-table-column
      >
      <el-table-column label="上传时间" min-width="190"
        ><template #default="{ row }">{{
          formatDateTime(row.createdAt)
        }}</template></el-table-column
      >
      <el-table-column
        v-if="
          auth.can('system:file:download') || auth.can('system:file:delete')
        "
        label="操作"
        width="126"
        ><template #default="{ row }">
          <el-button
            v-if="auth.can('system:file:download')"
            link
            type="primary"
            :disabled="!!busy"
            :loading="busy === 'get' + row.id"
            @click="download(row as Entry)"
            >下载</el-button
          >
          <el-button
            v-if="auth.can('system:file:delete')"
            link
            type="danger"
            :disabled="!!busy"
            :loading="busy === 'delete' + row.id"
            @click="remove(row as Entry)"
            >删除</el-button
          >
        </template></el-table-column
      >
    </ListTable>
  </section>
</template>
