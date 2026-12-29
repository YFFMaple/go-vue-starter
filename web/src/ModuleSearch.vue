<script setup lang="ts">
import { computed, ref, onMounted, onUnmounted, nextTick } from 'vue'
import { Search, CornerDownLeft } from '@lucide/vue'
import { useRouter } from 'vue-router'
import { useSession } from './store/session'
import { findModules } from './router'

const auth = useSession(),
  router = useRouter()
const focused = ref(false),
  query = ref(''),
  selected = ref(0),
  input = ref<HTMLInputElement>()
const visible = computed(() => focused.value && query.value.trim().length > 0)
const results = computed(() => findModules(auth.profile, query.value))
function close() {
  focused.value = false
  query.value = ''
  selected.value = 0
}
function keydown(e: KeyboardEvent) {
  if (e.isComposing) return
  if (e.key === 'Escape') {
    input.value?.blur()
    return
  }
  if (e.key === 'Enter') {
    go(selected.value)
    return
  }
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    move(e.key === 'ArrowDown' ? 1 : -1)
  }
}
function shortcut(e: KeyboardEvent) {
  if (
    (e.ctrlKey || e.metaKey) &&
    e.key.toLowerCase() === 'k' &&
    !e.isComposing
  ) {
    e.preventDefault()
    if (!document.activeElement?.closest('[aria-modal=true]'))
      input.value?.focus()
  }
}
onMounted(() => window.addEventListener('keydown', shortcut))
onUnmounted(() => window.removeEventListener('keydown', shortcut))
function move(step: number) {
  const count = results.value.length
  if (!count) return
  selected.value = (selected.value + step + count) % count
  nextTick(() =>
    document
      .getElementById(`module-${selected.value}`)
      ?.scrollIntoView({ block: 'nearest' }),
  )
}
function go(index: number) {
  const item = results.value[index]
  if (!item) return
  input.value?.blur()
  void router.push(item.path)
}
</script>
<template>
  <div class="module-search">
    <label class="module-field"
      ><Search :size="17" />
      <input
        ref="input"
        v-model="query"
        aria-label="搜索模块"
        placeholder="搜索模块"
        role="combobox"
        autocomplete="off"
        aria-keyshortcuts="Control+k Meta+k"
        aria-autocomplete="list"
        :aria-expanded="visible"
        aria-controls="module-list"
        :aria-activedescendant="
          visible && results.length ? `module-${selected}` : undefined
        "
        @focus="focused = true"
        @blur="close"
        @keydown="keydown"
        @input="selected = 0"
      />
      <kbd v-if="!focused">Ctrl K</kbd></label
    >
    <div v-show="visible" class="module-results" @mousedown.prevent>
      <div id="module-list" role="listbox" aria-label="匹配的页面">
        <div
          v-for="(item, i) in results"
          :id="`module-${i}`"
          :key="item.path"
          role="option"
          :aria-selected="i === selected"
          @click="go(i)"
          @mousemove="selected = i"
        >
          <component :is="item.icon" :size="17" /><span>{{ item.title }}</span
          ><small>{{ item.group }}</small
          ><CornerDownLeft v-if="i === selected" :size="14" />
        </div>
      </div>
      <p v-if="!results.length" role="status" class="hint">没有匹配的页面</p>
    </div>
  </div>
</template>
<style>
.bar {
  position: relative;
}
.module-search {
  position: relative;
  flex: none;
  width: clamp(184px, 22vw, 280px);
  margin-left: auto;
}
.module-field,
#module-list [role='option'] {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 12px;
  color: var(--muted);
  border-radius: 8px;
}
.module-field {
  height: 38px;
  cursor: text;
  border: 1px solid var(--line);
  background: var(--canvas);
}
.module-field:focus-within {
  border-color: var(--el-color-primary);
  background: var(--surface);
}
.module-field input {
  flex: 1;
  min-width: 0;
  font: inherit;
  color: var(--ink);
  border: 0;
  background: transparent;
  outline: none;
  padding: 0;
}
.module-field kbd {
  font: 12px system-ui;
  border: 1px solid var(--line);
  border-radius: 5px;
  background: var(--surface);
  padding: 1px 5px;
}
.module-results {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 100;
  width: max(100%, 300px);
  background: var(--surface);
  border-radius: 10px;
  box-shadow: var(--shadow);
  padding: 6px;
  border: 1px solid var(--line);
}
.module-results p {
  text-align: center;
}
#module-list {
  max-height: 40vh;
  overflow: auto;
  overscroll-behavior: contain;
}
#module-list [role='option'] {
  cursor: pointer;
  min-height: 44px;
  color: var(--ink);
}
#module-list [role='option'][aria-selected='true'] {
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
}
#module-list small {
  margin-left: auto;
  color: var(--muted);
}
#module-list span,
#module-list small {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 45%;
}
@media (max-width: 1100px) {
  .module-search + .account {
    margin-left: 0;
    flex: none;
  }
}
@media (min-width: 721px) and (max-width: 1100px), (max-width: 560px) {
  :is(.top, .side:not(.pinned)) .module-search {
    width: 34px;
    position: static;
  }
  :is(.top, .side:not(.pinned)) .module-field:not(:focus-within) {
    position: relative;
    justify-content: center;
    padding: 0;
    background: transparent;
    border: none;
  }
  :is(.top, .side:not(.pinned)) .module-field:not(:focus-within) input {
    position: absolute;
    inset: 0;
    width: 100%;
    opacity: 0;
    cursor: pointer;
  }
  :is(.top, .side:not(.pinned)) .module-field kbd {
    display: none;
  }
  :is(.top, .side:not(.pinned)) .module-field:focus-within {
    position: absolute;
    top: 16px;
    left: 16px;
    right: 16px;
    z-index: 101;
  }
  :is(.top, .side:not(.pinned)) .module-results {
    top: 60px;
    left: 16px;
    right: 16px;
    width: auto;
  }
}
@media (max-width: 380px) {
  .top .brand .el-icon {
    display: none;
  }
}
</style>
