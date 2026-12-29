<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import { ref } from 'vue'
import { Search, RefreshCw } from '@lucide/vue'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
interface LoginLog {
  id: string
  username: string
  ip: string
  success: boolean
  createdAt: string
}
const result = ref('all')
const list = useList<LoginLog>('/login-logs', () => ({
  success: result.value === 'all' ? undefined : result.value,
}))
</script>
<template>
  <div class="title">
    <h1>登录日志</h1>
    <el-button :icon="RefreshCw" :loading="list.loading" @click="list.refresh"
      >刷新</el-button
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        placeholder="输入登录账号"
        aria-label="登录账号"
        clearable
        maxlength="64"
        @clear="list.filter"
      />
      <el-select
        v-model="result"
        aria-label="登录结果"
        style="flex: 0 0 136px"
        @change="list.filter"
        ><el-option label="全部结果" value="all" /><el-option
          label="登录成功"
          value="true" /><el-option label="登录失败" value="false"
      /></el-select>
      <el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="还没有登录记录"
      no-match-text="未找到匹配的登录记录"
    >
      <el-table-column label="登录时间" min-width="190"
        ><template #default="{ row }">{{
          formatDateTime(row.createdAt)
        }}</template></el-table-column
      >
      <el-table-column
        label="账号"
        prop="username"
        min-width="128"
        show-overflow-tooltip
      />
      <el-table-column
        label="来源 IP"
        prop="ip"
        min-width="150"
        show-overflow-tooltip
      />
      <el-table-column label="登录结果" width="115"
        ><template #default="{ row }"
          ><el-tag :type="row.success ? 'success' : 'danger'">{{
            row.success ? '成功' : '失败'
          }}</el-tag></template
        ></el-table-column
      >
    </ListTable>
  </section>
</template>
<style scoped>
.toolbar {
  flex-wrap: wrap;
}
.toolbar .el-input {
  flex: 1 1 210px;
}
</style>
