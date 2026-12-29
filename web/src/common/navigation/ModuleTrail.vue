<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronRight, History, X } from '@lucide/vue'
import { navigation } from '../../router'
import { useSession } from '../../store/session'

const session = useSession()
const route = useRoute()
const router = useRouter()
const historyList = ref<HTMLElement>()
const crumb = ref<HTMLSpanElement>()
const historyOpen = ref(false)
const visited = ref<string[]>([])
const pages = computed(
  () =>
    new Map(
      navigation(session.profile).flatMap((group) =>
        group.children.map(
          (item) => [item.path, { ...item, group: group.title }] as const,
        ),
      ),
    ),
)
const entries = computed(() =>
  visited.value.map((path) => pages.value.get(path)!),
)
const current = computed(() => pages.value.get(route.path))

watch(
  [() => session.profile?.id, pages, () => route.path],
  ([id, available, path], [previousId]) => {
    const paths =
      id === previousId ? visited.value.filter((p) => available.has(p)) : []
    if (available.has(path) && !paths.includes(path)) paths.push(path)
    visited.value = paths
    if (paths.length < 2) historyOpen.value = false
  },
  { immediate: true },
)

async function close(path?: string) {
  const paths = visited.value
  if (path === route.path) {
    const index = paths.indexOf(path)
    const neighbor = paths[index + 1] ?? paths[index - 1]
    if (await router.replace(neighbor)) return
  }
  visited.value = visited.value.filter((p) =>
    path ? p !== path : p === route.path,
  )
  if (visited.value.length === 1) historyOpen.value = false
  await nextTick()
  const target =
    historyList.value?.querySelector<HTMLElement>('[aria-current="page"]') ??
    crumb.value
  target?.focus()
}

function move(event: KeyboardEvent, index: number) {
  const count = visited.value.length
  const positions: Record<string, number> = {
    ArrowUp: (index + count - 1) % count,
    ArrowDown: (index + 1) % count,
    Home: 0,
    End: count - 1,
  }
  const target = positions[event.key]
  if (target === undefined) return
  event.preventDefault()
  historyList.value?.querySelectorAll('a')[target].focus()
}
</script>

<template>
  <div v-if="current" class="trail">
    <div role="navigation" aria-label="面包屑" class="crumbs">
      <span :title="current.group">{{ current.group }}</span>
      <ChevronRight :size="14" aria-hidden="true" />
      <span
        ref="crumb"
        tabindex="-1"
        aria-current="page"
        :title="current.title"
        >{{ current.title }}</span
      >
    </div>
    <el-popover
      v-if="visited.length > 1"
      v-model:visible="historyOpen"
      trigger="click"
      placement="bottom-end"
      :width="260"
      :show-arrow="false"
    >
      <template #reference>
        <button
          class="recent"
          aria-label="已访问页面"
          :aria-expanded="historyOpen"
        >
          <History :size="16" /> <span>最近访问</span>
        </button>
      </template>
      <div
        ref="historyList"
        role="navigation"
        aria-label="已访问页面"
        class="history"
      >
        <div class="caption">
          已访问页面<button class="others" @click="close()">关闭其他</button>
        </div>
        <div
          v-for="({ path, icon, title }, index) in entries"
          :key="path"
          class="entry"
          :class="{ current: path === route.path }"
        >
          <router-link
            :to="path"
            @click="historyOpen = false"
            @keydown="move($event, index)"
            @keydown.delete.prevent="close(path)"
          >
            <component :is="icon" :size="16" />
            <span :title="title">{{ title }}</span>
          </router-link>
          <button :aria-label="`关闭${title}`" @click="close(path)">
            <X :size="14" />
          </button>
        </div>
      </div>
    </el-popover>
  </div>
</template>
<style scoped>
.trail,
.crumbs,
.entry,
.caption,
a,
button {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}
.trail,
.caption {
  justify-content: space-between;
  color: var(--muted);
  font-size: 13px;
}
.trail {
  min-height: 32px;
  margin-bottom: 12px;
}
.crumbs span,
a span {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.crumbs [aria-current] {
  color: var(--ink);
  font-weight: 500;
}
svg,
button {
  flex: none;
}
button,
a {
  border: 0;
  background: transparent;
  border-radius: 6px;
  color: inherit;
  cursor: pointer;
  padding: 8px;
  text-decoration: none;
}
button {
  font-size: 13px;
  min-height: 32px;
}
.recent {
  padding-block: 4px;
}
.caption {
  padding-left: 8px;
  border-bottom: 1px solid var(--line);
  margin-bottom: 6px;
}
.others,
.current {
  color: var(--el-color-primary);
}
.entry {
  border-radius: 8px;
}
a {
  flex: 1;
  gap: 10px;
}
.history {
  max-height: 50vh;
  overflow-y: auto;
  color: var(--ink);
}
.current,
button:hover,
a:hover {
  background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
}
:is(button, a):focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}
@media (max-width: 480px) {
  .recent span {
    display: none;
  }
}
</style>
