<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import { ref } from 'vue'
import { Plus, Search } from '@lucide/vue'
import { ElMessage } from 'element-plus'
import { feedback } from '../api/http'
import { P } from '../api/models'
import { noticeError, type Notice } from '../api/notices'
import FormDialog from '../common/dialog/FormDialog.vue'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import { useSession } from '../store/session'

const session = useSession()
const list = useList<Notice>('/notices')
const open = ref(false)
const title = ref('')
const content = ref('')
const error = ref('')
const publishing = ref(false)
const reading = ref('')

function startPublish() {
  title.value = content.value = error.value = ''
  open.value = true
}
async function publish() {
  const data = { title: title.value.trim(), content: content.value.trim() }
  error.value = noticeError(data.title, data.content)
  if (error.value) return
  publishing.value = true
  try {
    await session.request({ method: 'POST', url: '/notices', data })
    open.value = false
    ElMessage.success('已向全员发布通知')
    list.search = ''
    list.filter()
  } catch (e) {
    error.value = feedback(e)
  } finally {
    publishing.value = false
  }
}
async function markRead(id: string) {
  reading.value = id
  try {
    await session.request({ method: 'PUT', url: `/notices/${id}/read` })
    await list.refresh()
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    reading.value = ''
  }
}
</script>
<template>
  <div class="title">
    <h1>站内通知</h1>
    <el-button
      v-if="session.can(P.publishNotices)"
      type="primary"
      :icon="Plus"
      @click="startPublish"
      >发布通知</el-button
    >
  </div>
  <section v-if="session.can(P.notices)">
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        clearable
        maxlength="64"
        :prefix-icon="Search"
        aria-label="搜索通知标题或正文"
        placeholder="搜索通知标题或正文"
        @clear="list.filter"
      />
      <el-button native-type="submit">查询</el-button>
      <el-button @click="list.refresh">刷新</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="还没有站内通知"
      no-match-text="未找到匹配的通知"
    >
      <el-table-column label="通知" min-width="240">
        <template #default="{ row }">
          <strong class="notice-text">{{ row.title }}</strong>
          <div class="notice-text">{{ row.content }}</div>
        </template>
      </el-table-column>
      <el-table-column label="发布时间" width="184">
        <template #default="{ row }">{{
          formatDateTime(row.createdAt)
        }}</template>
      </el-table-column>
      <el-table-column label="阅读状态" width="116">
        <template #default="{ row }">
          <span v-if="row.isRead">已读</span>
          <template v-else>
            <div>未读</div>
            <el-button
              link
              type="primary"
              :disabled="!!reading"
              :loading="reading === row.id"
              @click="markRead(row.id)"
              >标记已读</el-button
            >
          </template>
        </template>
      </el-table-column>
    </ListTable>
  </section>
  <FormDialog
    v-model="open"
    title="发布全员通知"
    submit-text="发布给全员"
    :busy="publishing"
    :error="error"
    @submit="publish"
  >
    <el-form-item label="标题（最多 120 字）"
      ><el-input v-model="title" :disabled="publishing"
    /></el-form-item>
    <el-form-item label="正文（纯文本，最多 2000 字）"
      ><el-input
        v-model="content"
        type="textarea"
        :rows="6"
        :disabled="publishing"
    /></el-form-item>
  </FormDialog>
</template>
<style scoped>
.notice-text {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  color: var(--ink);
}
</style>
