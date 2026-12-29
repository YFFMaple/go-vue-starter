<script setup lang="ts">
import { reactive } from 'vue'
import { Plus, Search } from '@lucide/vue'
import ListTable from '../common/list/ListTable.vue'
import { useSettingsPage } from './useSettingsPage'
import {
  parameterTypes,
  keyError,
  valueError,
  validText,
  type Parameter,
} from './settings'
const {
  list,
  canManage,
  target,
  visible,
  busy,
  formError,
  open,
  save,
  remove,
} = useSettingsPage<Parameter>(
  '/parameters',
  '系统参数',
  'system:parameter:manage',
)
const form = reactive<Omit<Parameter, 'id' | 'version'>>({
  name: '',
  key: '',
  type: 'string',
  value: '',
})
function edit(row?: Parameter) {
  form.name = row?.name ?? ''
  form.key = row?.key ?? ''
  form.type = row?.type ?? 'string'
  form.value = row?.value ?? ''
  open(row)
}
function submit() {
  const name = form.name.trim(),
    key = form.key.trim()
  formError.value = !validText(name, 64)
    ? '请填写参数名称，最多 64 个字符'
    : keyError(key) || valueError(form.type, form.value)
  if (!formError.value) void save({ ...form, name, key })
}
</script>
<template>
  <div class="title">
    <h1>系统参数</h1>
    <el-button
      v-if="canManage"
      type="primary"
      :icon="Plus"
      :disabled="busy"
      @click="edit()"
      >新增参数</el-button
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        placeholder="参数名称或参数键"
        aria-label="搜索系统参数"
        clearable
        maxlength="64"
        @clear="list.filter"
      />
      <el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      empty-text="还没有系统参数"
      no-match-text="未找到匹配的参数"
    >
      <el-table-column
        label="参数名称"
        prop="name"
        min-width="140"
        show-overflow-tooltip
      />
      <el-table-column
        label="参数键"
        prop="key"
        min-width="160"
        show-overflow-tooltip
      />
      <el-table-column label="类型" width="90"
        ><template #default="{ row }">{{
          parameterTypes[(row as Parameter).type]
        }}</template></el-table-column
      >
      <el-table-column label="参数值" min-width="180"
        ><template #default="{ row }"
          ><div class="value">{{ row.value }}</div></template
        ></el-table-column
      >
      <el-table-column v-if="canManage" label="操作" width="120"
        ><template #default="{ row }">
          <el-button link :disabled="busy" @click="edit(row as Parameter)"
            >编辑</el-button
          >
          <el-button
            link
            type="danger"
            :disabled="busy"
            @click="remove(row as Parameter, row.key)"
            >删除</el-button
          >
        </template></el-table-column
      >
    </ListTable>
  </section>
  <el-dialog
    v-model="visible"
    :title="target ? '编辑参数' : '新增参数'"
    width="500px"
    :close-on-click-modal="false"
    :show-close="!busy"
    :close-on-press-escape="!busy"
  >
    <el-form label-position="top" :disabled="busy" @submit.prevent="submit">
      <el-form-item label="参数名称" required
        ><el-input v-model="form.name" maxlength="64"
      /></el-form-item>
      <el-form-item label="参数键" required
        ><el-input
          v-model="form.key"
          maxlength="64"
          :disabled="!!target"
          placeholder="例如 ui.page_size，创建后不可修改"
      /></el-form-item>
      <el-form-item label="参数类型" required
        ><el-select
          v-model="form.type"
          :disabled="!!target"
          @change="form.value = form.type === 'boolean' ? 'false' : ''"
          ><el-option
            v-for="(label, type) in parameterTypes"
            :key="type"
            :label="label"
            :value="type" /></el-select
      ></el-form-item>
      <el-form-item label="参数值" required>
        <el-radio-group v-if="form.type === 'boolean'" v-model="form.value"
          ><el-radio-button value="true">真 (true)</el-radio-button
          ><el-radio-button value="false"
            >假 (false)</el-radio-button
          ></el-radio-group
        >
        <el-input
          v-else-if="form.type === 'string'"
          v-model="form.value"
          type="textarea"
          :rows="3"
          maxlength="1024"
        />
        <el-input
          v-else
          v-model="form.value"
          :placeholder="
            form.type === 'integer'
              ? '有符号 64 位整数'
              : '十进制数，支持科学计数法'
          "
          maxlength="1024"
        />
      </el-form-item>
      <p>参数以明文展示，请勿填写密码、令牌或其他凭据。</p>
      <el-alert
        v-if="formError"
        type="error"
        :title="formError"
        :closable="false"
      />
    </el-form>
    <template #footer
      ><el-button :disabled="busy" @click="visible = false">取消</el-button
      ><el-button
        type="primary"
        :loading="busy"
        :disabled="!canManage"
        @click="submit"
        >保存</el-button
      ></template
    >
  </el-dialog>
</template>
<style scoped>
p {
  color: var(--muted);
}
.value {
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  max-height: 8em;
  overflow: auto;
}
</style>
