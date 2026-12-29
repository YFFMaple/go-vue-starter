<script setup lang="ts">
import { reactive } from 'vue'
import { Plus, Search } from '@lucide/vue'
import ListTable from '../common/list/ListTable.vue'
import { useSettingsPage } from './useSettingsPage'
import {
  validCode,
  codeHint,
  validText,
  type Dictionary,
  type DictionaryItem,
} from './settings'
const { dictionary } = defineProps<{ dictionary?: Dictionary }>()
defineEmits<{ items: [row: Dictionary] }>()
type Row = Dictionary | DictionaryItem
const resource = dictionary ? '字典条目' : '字典分类'
const name = dictionary ? '标签' : '分类名称'
const identifier = dictionary ? '条目值' : '分类编码'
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
} = useSettingsPage<Row>(
  dictionary ? `/dictionaries/${dictionary.id}/items` : '/dictionaries',
  resource,
  'system:dictionary:manage',
)
const form = reactive({ name: '', identifier: '', enabled: true, sortOrder: 0 })
function edit(row?: Row) {
  form.name = row ? ('label' in row ? row.label : row.name) : ''
  form.identifier = row ? ('value' in row ? row.value : row.code) : ''
  form.enabled = row?.enabled ?? true
  form.sortOrder = row?.sortOrder ?? 0
  open(row)
}
function submit() {
  const label = form.name.trim(),
    value = form.identifier.trim()
  if (!validText(label, 64))
    return (formError.value = `请填写${name}，最多 64 个字符`)
  if (dictionary && !validText(value, 128))
    return (formError.value = '请填写条目值，最多 128 个字符')
  if (!dictionary && !validCode(value))
    return (formError.value = `分类编码须${codeHint}`)
  const { enabled, sortOrder } = form
  if (!Number.isInteger(sortOrder) || sortOrder < 0 || sortOrder > 9999)
    return (formError.value = '排序须为 0 至 9999 的整数')
  void save(
    dictionary
      ? { label, value, enabled, sortOrder }
      : { name: label, code: value, enabled, sortOrder },
  )
}
</script>
<template>
  <div class="title">
    <h2 v-if="dictionary">条目列表</h2>
    <h1 v-else>数据字典</h1>
    <el-button
      v-if="canManage"
      type="primary"
      :icon="Plus"
      :disabled="busy"
      @click="edit()"
      >新增{{ dictionary ? '条目' : '分类' }}</el-button
    >
  </div>
  <component :is="dictionary ? 'div' : 'section'">
    <form class="toolbar" @submit.prevent="list.filter">
      <el-input
        v-model="list.search"
        :prefix-icon="Search"
        :placeholder="`${name}或${identifier}`"
        :aria-label="`搜索${resource}`"
        clearable
        maxlength="64"
        @clear="list.filter"
      />
      <el-button native-type="submit" :loading="list.loading">查询</el-button>
    </form>
    <ListTable
      :list="list"
      :empty-text="`还没有${resource}`"
      :no-match-text="`未找到匹配的${resource}`"
    >
      <el-table-column
        :label="name"
        :prop="dictionary ? 'label' : 'name'"
        min-width="140"
        show-overflow-tooltip
      />
      <el-table-column
        :label="identifier"
        :prop="dictionary ? 'value' : 'code'"
        min-width="150"
        show-overflow-tooltip
      />
      <el-table-column label="排序" prop="sortOrder" width="80" />
      <el-table-column label="状态" width="90"
        ><template #default="{ row }"
          ><el-tag :type="row.enabled ? 'success' : 'info'">{{
            row.enabled ? '启用' : '停用'
          }}</el-tag></template
        ></el-table-column
      >
      <el-table-column
        v-if="!dictionary || canManage"
        label="操作"
        :width="dictionary || !canManage ? 120 : 200"
      >
        <template #default="{ row }">
          <el-button
            v-if="!dictionary"
            link
            type="primary"
            @click="$emit('items', row as Dictionary)"
            >查看条目</el-button
          >
          <template v-if="canManage">
            <el-button link :disabled="busy" @click="edit(row as Row)"
              >编辑</el-button
            >
            <el-button
              link
              type="danger"
              :disabled="busy"
              @click="
                remove(
                  row as Row,
                  row.label ?? row.name,
                  dictionary ? '' : '删除前需先清空分类下的条目。',
                )
              "
              >删除</el-button
            >
          </template>
        </template>
      </el-table-column>
    </ListTable>
  </component>
  <el-dialog
    v-model="visible"
    :title="`${target ? '编辑' : '新增'}${resource}`"
    append-to-body
    width="480px"
    :close-on-click-modal="false"
    :show-close="!busy"
    :close-on-press-escape="!busy"
  >
    <el-form label-position="top" :disabled="busy" @submit.prevent="submit">
      <el-form-item :label="name" required
        ><el-input v-model="form.name" maxlength="64"
      /></el-form-item>
      <el-form-item :label="identifier" required
        ><el-input
          v-model="form.identifier"
          :maxlength="dictionary ? 128 : 64"
          :placeholder="
            dictionary ? '同一分类内唯一，区分大小写' : '例如 order.status'
          "
      /></el-form-item>
      <el-form-item label="排序"
        ><el-input-number v-model="form.sortOrder" :min="0" :max="9999"
      /></el-form-item>
      <el-form-item label="状态"
        ><el-radio-group v-model="form.enabled"
          ><el-radio-button :value="true">启用</el-radio-button
          ><el-radio-button :value="false"
            >停用</el-radio-button
          ></el-radio-group
        ></el-form-item
      >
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
h2 {
  margin: 0;
  font-size: 20px;
}
</style>
