<script setup lang="ts">
import { formatDateTime } from '../common/dateTime'
import { ref } from 'vue'
import { RefreshCw, Search } from '@lucide/vue'
import { ElMessage } from 'element-plus'
import { P } from '../api/models'
import { feedback } from '../api/http'
import type { Task, TaskRun } from '../api/tasks'
import FormDialog from '../common/dialog/FormDialog.vue'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import { useSession } from '../store/session'
import TaskRuns from './TaskRuns.vue'

const demo = import.meta.env.MODE === 'demo'
const auth = useSession()
const list = useList<Task>('/tasks')
const selected = ref<Task>()
const editing = ref(false),
  history = ref(false),
  busy = ref(false)
const enabled = ref(false),
  seconds = ref<number | undefined>(),
  error = ref('')
function openHistory(row: Task) {
  selected.value = row
  history.value = true
}
function edit(row: Task) {
  selected.value = row
  enabled.value = row.enabled
  seconds.value = row.intervalSeconds
  error.value = ''
  editing.value = true
}
async function save() {
  const row = selected.value
  if (!row) return
  if (
    seconds.value === undefined ||
    !Number.isInteger(seconds.value) ||
    seconds.value < 10 ||
    seconds.value > 86400
  ) {
    error.value = '执行间隔须为 10 至 86400 秒的整数'
    return
  }
  busy.value = true
  try {
    await auth.request({
      url: `/tasks/${row.id}`,
      method: 'PUT',
      data: {
        enabled: enabled.value,
        intervalSeconds: seconds.value,
        version: row.version,
      },
    })
    editing.value = false
    ElMessage.success('任务配置已保存')
  } catch (e) {
    error.value = feedback(e)
  } finally {
    await list.refresh()
    busy.value = false
  }
}
async function run(row: Task) {
  busy.value = true
  try {
    const result = await auth.request<TaskRun>({
      url: `/tasks/${row.id}/run`,
      method: 'POST',
      data: { version: row.version },
    })
    ElMessage({
      type: result.success ? 'success' : 'error',
      message: result.result,
    })
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    await list.refresh()
    busy.value = false
  }
}
</script>
<template>
  <div class="title">
    <h1>定时任务</h1>
    <el-button :icon="RefreshCw" :loading="list.loading" @click="list.refresh"
      >刷新</el-button
    >
  </div>
  <section>
    <el-alert
      v-if="demo"
      title="演示模式只保存配置，手动执行统计演示账号，不会自动调度。"
      type="info"
      :closable="false"
    />
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        placeholder="任务名称或编码"
        aria-label="任务名称或编码"
        maxlength="64"
        clearable
        @clear="list.filter"
      />
      <el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="暂无内置任务"
      no-match-text="未找到匹配的任务"
    >
      <el-table-column prop="name" label="任务名称" min-width="110" />
      <el-table-column label="定时状态" width="105"
        ><template #default="{ row }"
          ><el-tag :type="row.enabled ? 'success' : 'info'">{{
            row.enabled ? '已启用' : '已停用'
          }}</el-tag></template
        ></el-table-column
      >
      <el-table-column label="间隔（秒）" prop="intervalSeconds" width="110" />
      <el-table-column label="下次执行" min-width="175"
        ><template #default="{ row }">{{
          formatDateTime(row.nextRunAt)
        }}</template></el-table-column
      >
      <el-table-column label="最近结果" min-width="220"
        ><template #default="{ row }"
          ><template v-if="row.lastRunAt"
            ><small>{{ formatDateTime(row.lastRunAt) }}</small>
            <div>
              {{ row.lastSuccess ? '成功' : '失败' }} · {{ row.lastResult }}
            </div></template
          ><span v-else>尚未执行</span></template
        ></el-table-column
      >
      <el-table-column label="操作" width="200"
        ><template #default="{ row }">
          <template v-if="auth.can(P.manageTasks)"
            ><el-button
              link
              type="primary"
              :disabled="busy"
              @click="edit(row as Task)"
              >设置</el-button
            ><el-button
              link
              type="primary"
              :disabled="busy"
              @click="run(row as Task)"
              >立即执行</el-button
            ></template
          >
          <el-button
            link
            type="primary"
            :disabled="busy"
            @click="openHistory(row as Task)"
            >历史</el-button
          >
        </template></el-table-column
      >
    </ListTable>
  </section>
  <FormDialog
    v-model="editing"
    :title="`设置 · ${selected?.name}`"
    :error="error"
    :busy="busy"
    @submit="save"
  >
    <el-form-item label="定时执行"
      ><el-switch v-model="enabled" active-text="启用" inactive-text="停用"
    /></el-form-item>
    <el-form-item label="执行间隔（秒）"
      ><el-input-number v-model="seconds" :min="10" :max="86400"
    /></el-form-item>
    <p v-if="!demo">启用后从保存或执行完成时重新计时。停用后仍可手动执行。</p>
  </FormDialog>
  <el-dialog
    v-model="history"
    :title="`执行历史 · ${selected?.name}`"
    width="min(800px, calc(100vw - 32px))"
    destroy-on-close
    append-to-body
  >
    <TaskRuns v-if="selected" :key="selected.id" :task-id="selected.id" />
  </el-dialog>
</template>
