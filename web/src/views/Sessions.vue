<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import { ref } from 'vue'
import { Search, RefreshCw } from '@lucide/vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import { useSession } from '../store/session'
import { P } from '../api/models'
import { feedback } from '../api/http'
interface OnlineSession {
  id: string
  userId: string
  username: string
  nickname: string
  current: boolean
  expiresAt: string
}
const auth = useSession()
const list = useList<OnlineSession>('/sessions')
const pending = ref('')
async function revoke(item: OnlineSession) {
  try {
    await ElMessageBox.confirm(
      `撤销 ${item.username} 的这次登录？该会话需要重新登录，其他会话不受影响。`,
      '撤销会话',
      { confirmButtonText: '撤销', cancelButtonText: '取消', type: 'warning' },
    )
  } catch {
    return
  }
  pending.value = item.id
  try {
    await auth.request({ url: `/sessions/${item.id}`, method: 'DELETE' })
    ElMessage.success('会话已撤销')
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    pending.value = ''
    await list.refresh()
  }
}
</script>
<template>
  <div class="title">
    <h1>在线会话</h1>
    <el-button :icon="RefreshCw" :loading="list.loading" @click="list.refresh"
      >刷新</el-button
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        placeholder="输入完整账号"
        aria-label="登录账号"
        clearable
        maxlength="64"
        @clear="list.filter"
      /><el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="暂无有效会话"
      no-match-text="未找到有效会话"
    >
      <el-table-column
        label="登录账号"
        prop="username"
        min-width="130"
        show-overflow-tooltip
      />
      <el-table-column
        label="昵称"
        prop="nickname"
        min-width="120"
        show-overflow-tooltip
      />
      <el-table-column label="会话到期时间" min-width="190"
        ><template #default="{ row }">{{
          formatDateTime(row.expiresAt)
        }}</template></el-table-column
      >
      <el-table-column label="操作" width="115"
        ><template #default="{ row }"
          ><el-tag v-if="row.current" type="info">当前会话</el-tag
          ><el-button
            v-else-if="auth.can(P.revoke)"
            link
            type="danger"
            :loading="pending === row.id"
            :disabled="!!pending"
            @click="revoke(row as OnlineSession)"
            >撤销会话</el-button
          ><span v-else>—</span></template
        ></el-table-column
      >
    </ListTable>
  </section>
</template>
