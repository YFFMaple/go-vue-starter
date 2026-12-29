<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import type { TaskRun } from '../api/tasks'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
const props = defineProps<{ taskId: string }>()
const history = useList<TaskRun>(`/tasks/${props.taskId}/runs`)
</script>
<template>
  <form class="toolbar" @submit.prevent="history.filter">
    <el-input
      v-model="history.search"
      placeholder="操作人或执行结果"
      aria-label="操作人或执行结果"
      maxlength="64"
      clearable
      @clear="history.filter"
    />
    <el-button native-type="submit" :loading="history.loading">查询</el-button>
  </form>
  <ListTable
    :list="history"
    empty-text="暂无执行记录"
    no-match-text="未找到匹配的记录"
  >
    <el-table-column label="完成时间" min-width="175"
      ><template #default="{ row }">{{
        formatDateTime(row.finishedAt)
      }}</template></el-table-column
    >
    <el-table-column label="触发方式" min-width="145"
      ><template #default="{ row }">{{
        row.source === 'manual' ? `手动 · ${row.username}` : '自动调度'
      }}</template></el-table-column
    >
    <el-table-column label="状态" width="80"
      ><template #default="{ row }"
        ><el-tag :type="row.success ? 'success' : 'danger'">{{
          row.success ? '成功' : '失败'
        }}</el-tag></template
      ></el-table-column
    >
    <el-table-column label="结果" prop="result" min-width="190" />
  </ListTable>
</template>
