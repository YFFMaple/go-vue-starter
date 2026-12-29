<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import { Search } from '@lucide/vue'
import { permissionNames } from '../api/models'

const targets: Record<string, string> = {
  department: '部门',
  position: '岗位',
  menu: '菜单',
  role: '角色',
  dictionary: '字典',
  parameter: '参数',
  file: '文件',
  user: '用户',
  session: '用户',
}
interface Entry {
  id: string
  username: string
  action: string
  targetId: string
  detail: string
  createdAt: string
}
const list = useList<Entry>('/audit-logs')
</script>
<template>
  <div class="title"><h1>操作日志</h1></div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        clearable
        maxlength="64"
        placeholder="输入完整操作账号"
        aria-label="操作账号"
        @clear="list.filter"
      />
      <el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="还没有操作记录"
      no-match-text="未找到匹配的操作"
    >
      <el-table-column label="操作时间" min-width="190"
        ><template #default="{ row }">{{
          formatDateTime(row.createdAt)
        }}</template></el-table-column
      >
      <el-table-column
        label="操作账号"
        prop="username"
        min-width="120"
        show-overflow-tooltip
      />
      <el-table-column label="操作" min-width="120"
        ><template #default="{ row }">{{
          permissionNames[row.action] ?? row.action
        }}</template></el-table-column
      >
      <el-table-column label="对象" min-width="120"
        ><template #default="{ row }"
          >{{ targets[row.action.split(':')[1]] ?? '记录' }} #{{
            row.targetId
          }}</template
        ></el-table-column
      >
      <el-table-column
        label="摘要"
        prop="detail"
        min-width="140"
        show-overflow-tooltip
      />
    </ListTable>
  </section>
</template>
