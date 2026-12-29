<script setup lang="ts">
import { shallowRef, ref } from 'vue'
import DictionaryList from './DictionaryList.vue'
import type { Dictionary } from './settings'
const selected = shallowRef<Dictionary>()
const visible = ref(false)
function showItems(row: Dictionary) {
  selected.value = row
  visible.value = true
}
</script>
<template>
  <DictionaryList @items="showItems" />
  <el-drawer
    v-model="visible"
    title="字典条目"
    size="min(800px, 100%)"
    destroy-on-close
  >
    <template v-if="selected">
      <p class="category">{{ selected.name }} · {{ selected.code }}</p>
      <el-alert
        v-if="!selected.enabled"
        title="分类已停用，所有条目暂不对外提供。"
        type="info"
        :closable="false"
      />
      <DictionaryList :key="selected.id" :dictionary="selected" />
    </template>
  </el-drawer>
</template>
<style scoped>
.category {
  margin: 0 0 16px;
  color: var(--muted);
  overflow-wrap: anywhere;
}
.el-alert {
  margin-bottom: 16px;
}
</style>
