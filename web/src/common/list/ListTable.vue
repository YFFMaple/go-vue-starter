<script setup lang="ts">
import type { useList } from './useList'

defineProps<{
  resizable?: boolean
  list: ReturnType<typeof useList<object>>
  emptyText: string
  noMatchText: string
}>()
</script>
<template>
  <el-alert v-if="list.error" type="error" :closable="false" :title="list.error"
    ><el-button link @click="list.refresh">重试</el-button></el-alert
  >
  <el-table
    v-else
    v-loading="list.loading"
    row-key="id"
    :data="list.rows"
    :empty-text="
      list.loading ? '加载中…' : list.filtered ? noMatchText : emptyText
    "
  >
    <slot />
  </el-table>
  <el-pagination
    v-if="list.total"
    :current-page="list.page"
    :total="list.total"
    :page-size="list.pageSize"
    :page-sizes="[10, 20, 50, 100]"
    :pager-count="5"
    :layout="
      resizable ? 'total, sizes, prev, pager, next' : 'total, prev, pager, next'
    "
    @current-change="list.load"
    @size-change="list.resize"
  />
</template>
