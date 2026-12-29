<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus, Search } from '@lucide/vue'
import { useSession } from '../store/session'
import ListTable from '../common/list/ListTable.vue'
import { useList } from '../common/list/useList'
import PositionMembers from './PositionMembers.vue'
import type { Position } from './organization'
import OrgEditor from './OrgEditor.vue'
import PositionExcel from './PositionExcel.vue'
const auth = useSession()
const manage = computed(() => auth.can('system:position:manage'))
const members = computed(() => auth.can('system:position:members'))
const editor = ref<InstanceType<typeof OrgEditor>>()
const selected = ref<Position>(),
  visible = ref(false)
const positions = useList<Position>('/positions')
function showMembers(row: Position) {
  selected.value = row
  visible.value = true
}
</script>
<template>
  <div class="title">
    <h1>岗位管理</h1>
    <el-button v-if="manage" type="primary" :icon="Plus" @click="editor?.open()"
      >新建岗位</el-button
    >
  </div>
  <section>
    <form class="toolbar" @submit.prevent="positions.filter">
      <el-input
        v-model="positions.search"
        maxlength="64"
        clearable
        :prefix-icon="Search"
        aria-label="搜索岗位名称或编码"
        placeholder="搜索岗位名称或编码"
        @clear="positions.filter"
      /><el-button native-type="submit">查询</el-button>
    </form>
    <PositionExcel
      :keyword="positions.keyword"
      :manage="manage"
      @imported="positions.refresh"
    />
    <ListTable
      :list="positions"
      resizable
      empty-text="还没有岗位"
      no-match-text="未找到匹配的岗位"
    >
      <el-table-column
        prop="name"
        label="岗位名称"
        min-width="160"
        show-overflow-tooltip
      />
      <el-table-column
        prop="code"
        label="岗位编码"
        min-width="148"
        show-overflow-tooltip
      />
      <el-table-column prop="sortOrder" label="排序" width="88" />
      <el-table-column
        v-if="manage || members"
        label="操作"
        :width="manage && members ? 216 : 132"
        ><template #default="{ row }">
          <el-button v-if="members" link @click="showMembers(row as Position)"
            >查看成员</el-button
          >
          <template v-if="manage"
            ><el-button link @click="editor?.open(row as Position)"
              >编辑</el-button
            ><el-button
              link
              type="danger"
              @click="editor?.remove(row as Position)"
              >删除</el-button
            ></template
          >
        </template></el-table-column
      >
    </ListTable>
  </section>
  <OrgEditor ref="editor" @changed="positions.refresh" />
  <el-dialog
    v-if="members"
    v-model="visible"
    :title="`岗位成员 · ${selected?.name}`"
    width="640px"
    destroy-on-close
  >
    <PositionMembers
      v-if="selected"
      :key="selected.id"
      :position-id="selected.id"
    />
  </el-dialog>
</template>
