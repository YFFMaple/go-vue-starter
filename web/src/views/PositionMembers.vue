<script setup lang="ts">
import { Search } from '@lucide/vue'
import type { User } from '../api/models'
import { useList } from '../common/list/useList'
import ListTable from '../common/list/ListTable.vue'
const props = defineProps<{ positionId: string }>()
const people = useList<Pick<User, 'id' | 'username' | 'nickname' | 'status'>>(
  `/positions/${props.positionId}/members`,
)
</script>
<template>
  <form class="toolbar" @submit.prevent="people.filter">
    <el-input
      v-model="people.search"
      maxlength="64"
      clearable
      :prefix-icon="Search"
      aria-label="搜索用户名或昵称"
      placeholder="搜索用户名或昵称"
      @clear="people.filter"
    /><el-button native-type="submit">查询</el-button>
  </form>
  <ListTable
    :list="people"
    empty-text="暂无成员"
    no-match-text="未找到匹配的成员"
  >
    <el-table-column
      prop="username"
      label="用户名"
      min-width="120"
      show-overflow-tooltip
    />
    <el-table-column
      prop="nickname"
      label="昵称"
      min-width="120"
      show-overflow-tooltip
    />
    <el-table-column label="状态" width="96"
      ><template #default="{ row }"
        ><el-tag :type="row.status ? 'success' : 'info'" round>{{
          row.status ? '已启用' : '已禁用'
        }}</el-tag></template
      ></el-table-column
    >
  </ListTable>
</template>
