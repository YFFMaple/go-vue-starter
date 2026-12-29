<script setup lang="ts">
import { ref } from 'vue'
import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useSession } from '../store/session'
import { feedback, status } from '../api/http'
import { P } from '../api/models'

const props = defineProps<{ keyword: string; manage: boolean }>()
const emit = defineEmits<{ imported: [] }>()
const auth = useSession()
const demo = import.meta.env.MODE === 'demo'
const picker = ref<HTMLInputElement>()
const busy = ref('')
const error = ref('')

async function download(action: 'template' | 'export') {
  error.value = ''
  busy.value = action
  try {
    const blob = await auth.request<Blob>({
      url: `/positions/${action}`,
      params: action === 'export' ? { keyword: props.keyword } : undefined,
      responseType: 'blob',
    })
    const link = document.createElement('a')
    link.download = action === 'template' ? '岗位导入模板.xlsx' : '岗位.xlsx'
    link.href = URL.createObjectURL(blob)
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 30000)
  } catch (e) {
    if (axios.isAxiosError(e) && e.response?.data instanceof Blob) {
      const body = e.response.data
      e.response.data = await new Response(body).json().catch(() => null)
    }
    error.value = feedback(e)
  } finally {
    busy.value = ''
  }
}

async function upload() {
  const file = picker.value?.files?.[0]
  if (!file) return
  picker.value!.value = ''
  if (
    !file.size ||
    file.size > 2 * 1024 * 1024 ||
    !/\.xlsx$/i.test(file.name)
  ) {
    error.value = '请选择不超过 2 MiB 的非空 .xlsx 文件'
    return
  }
  error.value = ''
  busy.value = 'import'
  const data = new FormData()
  data.append('file', file)
  try {
    const { imported } = await auth.request<{ imported: number }>({
      url: '/positions/import',
      method: 'POST',
      data,
    })
    ElMessage.success(`已新增 ${imported} 个岗位`)
    emit('imported')
  } catch (e) {
    error.value = status(e) === 413 ? '文件不能超过 2 MiB' : feedback(e)
  } finally {
    busy.value = ''
  }
}
</script>

<template>
  <div class="excel-actions">
    <span v-if="demo">Excel 模板、导入和导出需连接真实 API。</span>
    <template v-else>
      <template v-if="manage">
        <el-button
          :disabled="!!busy"
          :loading="busy === 'template'"
          @click="download('template')"
          >下载模板</el-button
        >
        <input
          ref="picker"
          hidden
          type="file"
          accept=".xlsx"
          @change="upload"
        />
        <el-button
          :disabled="!!busy"
          :loading="busy === 'import'"
          @click="picker?.click()"
          >导入新增</el-button
        >
      </template>
      <el-button
        v-if="auth.can(P.positions)"
        :disabled="!!busy"
        :loading="busy === 'export'"
        @click="download('export')"
        >导出{{ keyword ? '查询结果' : '全部' }}</el-button
      >
      <span v-if="manage"
        >仅新增，编码或名称重复则整批取消。xlsx ≤ 2 MiB，最多 5000 行。</span
      >
      <el-alert v-if="error" type="error" :title="error" :closable="false" />
    </template>
  </div>
</template>

<style scoped>
.excel-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 16px;
  color: var(--muted);
  font-size: 13px;
}
.excel-actions .el-button {
  margin: 0;
}
</style>
