<script setup lang="ts">
import { computed } from 'vue'
import { Folder, ChevronDown } from '@lucide/vue'
import { useRoute, useRouter } from 'vue-router'
import { navigation } from './router'
import { useSession } from './store/session'

defineProps<{ layout: 'side' | 'top' }>()
defineEmits<{ select: [] }>()
const auth = useSession(),
  route = useRoute(),
  router = useRouter()
const groups = computed(() => navigation(auth.profile))
const active = computed(() =>
  groups.value.find((g) => g.children.some((item) => item.path === route.path)),
)
</script>
<template>
  <nav aria-label="主导航" v-if="groups.length">
    <template v-if="layout === 'side'">
      <details
        v-for="group in groups"
        :key="group.id"
        :open="active?.id === group.id"
        class="side-group"
      >
        <summary>
          <el-icon><Folder /></el-icon
          ><span class="menu-name" :title="group.title">{{ group.title }}</span
          ><el-icon><ChevronDown /></el-icon>
        </summary>
        <router-link
          v-for="item in group.children"
          :key="item.path"
          :to="item.path"
          @click="$emit('select')"
        >
          <el-icon><component :is="item.icon" /></el-icon
          ><span class="menu-name" :title="item.title">{{ item.title }}</span>
        </router-link>
      </details>
    </template>
    <el-menu
      v-else
      mode="horizontal"
      :default-active="route.path"
      menu-trigger="click"
      @select="(path: string) => router.push(path)"
    >
      <el-sub-menu
        v-for="group in groups"
        :key="group.id"
        :index="group.id"
        popper-class="module-popup"
      >
        <template #title
          ><el-icon><Folder /></el-icon
          ><span class="menu-name" :title="group.title">{{
            group.title
          }}</span></template
        >
        <el-menu-item
          v-for="item in group.children"
          :key="item.path"
          :index="item.path"
        >
          <el-icon><component :is="item.icon" /></el-icon
          ><span class="menu-name" :title="item.title">{{ item.title }}</span>
        </el-menu-item>
      </el-sub-menu>
    </el-menu>
  </nav>
</template>
<style>
.layout nav {
  flex: 1;
  min-width: 0;
  align-self: stretch;
}
.layout nav .el-menu,
.module-popup .el-menu {
  --el-menu-bg-color: var(--surface);
  --el-menu-hover-bg-color: var(--canvas);
  --el-menu-text-color: var(--muted);
  --el-menu-active-color: var(--el-color-primary);
  --el-menu-item-height: 44px;
  --el-menu-sub-item-height: 42px;
  --el-menu-base-level-padding: 12px;
  --el-menu-level-padding: 16px;
  border: 0;
}
.layout nav .el-menu--horizontal {
  height: 100%;
  --el-menu-horizontal-height: 100%;
}
.layout nav .el-sub-menu__title {
  font-weight: 600;
}
.side-group {
  margin-bottom: 6px;
}
.side-group summary,
.side-group a {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 16px;
  min-height: 44px;
  color: var(--muted);
  cursor: pointer;
  font-weight: 600;
  border-radius: 8px;
}
.side-group summary::-webkit-details-marker {
  display: none;
}
.side-group summary .el-icon:last-child {
  margin-left: auto;
  font-size: 14px;
}
.side-group[open] summary .el-icon:last-child {
  transform: rotate(180deg);
}
.side-group[open] summary {
  color: var(--ink);
}
.side-group a {
  padding-left: 32px;
  min-height: 42px;
  text-decoration: none;
  font-weight: 500;
}
.side-group summary:hover,
.side-group a:hover {
  background: var(--canvas);
}
.side-group a.router-link-active,
.module-popup .el-menu-item.is-active {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-weight: 600;
}
.module-popup .el-menu-item {
  border-radius: 8px;
}
.layout nav .el-icon,
.module-popup .el-icon {
  font-size: 16px;
}
.menu-name {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 152px;
}
.side-group .el-icon {
  flex: none;
}
.module-popup .el-menu--popup {
  padding: 8px;
  box-shadow: var(--shadow);
  border-radius: 12px;
}
@media (max-width: 720px) {
  .layout nav {
    flex-basis: 100%;
  }
  .layout nav .el-menu--horizontal {
    --el-menu-base-level-padding: 8px;
  }
}
</style>
