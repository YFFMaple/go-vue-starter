<script setup lang="ts">
import { watch, ref } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import zhCn from 'element-plus/es/locale/lang/zh-cn'
import {
  Settings,
  Moon,
  Sun,
  SlidersHorizontal,
  PanelLeftClose,
  PanelLeftOpen,
} from '@lucide/vue'
import { ElMessage } from 'element-plus'
import { destination } from './router'
import ModuleSearch from './ModuleSearch.vue'
import Navigation from './Navigation.vue'
import ModuleTrail from './common/navigation/ModuleTrail.vue'
import PersonalCenter from './PersonalCenter.vue'
import { useSession } from './store/session'
import { feedback } from './api/http'
import { useAppearance } from './store/appearance'
const { layout, theme, dark, drawer, expanded } = useAppearance()
const settings = ref(false)
const auth = useSession(),
  router = useRouter(),
  route = useRoute(),
  closing = ref(false)
watch(
  () => auth.profile,
  (me) => {
    if (!me && !closing.value) {
      ElMessage.warning('登录已失效，请重新登录')
      void router.replace({ path: '/login', query: { next: route.path } })
    } else if (me && route.path !== '/login') {
      const target = destination(me, route.path)
      if (target !== route.path) void router.replace(target)
    }
  },
)
async function passwordChanged() {
  closing.value = true
  auth.clear()
  await router.replace('/login')
  closing.value = false
}
async function logout() {
  closing.value = true
  try {
    await auth.logout()
  } catch (e) {
    ElMessage.error('服务端注销未确认，' + feedback(e))
  } finally {
    await router.replace('/login')
    closing.value = false
  }
}
</script>
<template>
  <el-config-provider :locale="zhCn">
    <div v-if="route.path === '/login'"><router-view /></div>
    <div
      v-else-if="auth.profile"
      class="layout"
      :class="[layout, { pinned: layout === 'side' && !drawer && expanded }]"
    >
      <header>
        <div class="bar">
          <button
            v-if="layout === 'side'"
            class="icon-action sidebar-toggle"
            :aria-expanded="expanded"
            :aria-label="expanded ? '收起左侧栏' : '展开左侧栏'"
            :title="expanded ? '收起左侧栏' : '展开左侧栏'"
            @click="expanded = !expanded"
          >
            <el-icon
              ><component :is="expanded ? PanelLeftClose : PanelLeftOpen"
            /></el-icon>
          </button>
          <div class="brand">
            <el-icon><SlidersHorizontal /></el-icon>权限控制台
          </div>
          <el-drawer
            v-if="drawer"
            v-model="expanded"
            direction="ltr"
            title="主导航"
            size="min(280px, 86vw)"
            append-to-body
            destroy-on-close
          >
            <Navigation layout="side" @select="expanded = false" />
          </el-drawer>
          <Navigation
            v-else-if="layout === 'top' || expanded"
            :layout="layout"
          />
          <ModuleSearch />
          <div class="account">
            <button
              class="icon-action"
              :title="dark ? '切换到浅色' : '切换到夜间模式'"
              :aria-label="dark ? '切换到浅色' : '切换到夜间模式'"
              @click="theme = dark ? 'light' : 'dark'"
            >
              <el-icon><component :is="dark ? Sun : Moon" /></el-icon>
            </button>
            <button
              class="icon-action"
              title="页面设置"
              aria-label="页面设置"
              @click="settings = true"
            >
              <el-icon><Settings /></el-icon>
            </button>
            <PersonalCenter
              :key="auth.profile.id"
              :profile="auth.profile"
              @changed="passwordChanged"
              @logout="logout"
            />
          </div>
        </div>
      </header>
      <main><ModuleTrail /><router-view /></main>
      <el-dialog
        v-model="settings"
        title="页面设置"
        width="400px"
        append-to-body
      >
        <div class="pref-label">导航位置</div>
        <el-radio-group v-model="layout" aria-label="导航位置">
          <el-radio-button value="side">左侧栏</el-radio-button>
          <el-radio-button value="top">顶部栏</el-radio-button>
        </el-radio-group>
        <p class="hint">窄屏下可从左上角展开左侧栏。</p>
        <div class="pref-label">外观</div>
        <el-radio-group v-model="theme" aria-label="外观">
          <el-radio-button value="light">浅色</el-radio-button>
          <el-radio-button value="dark">夜间</el-radio-button>
          <el-radio-button value="system">跟随系统</el-radio-button>
        </el-radio-group>
        <template #footer
          ><el-button type="primary" @click="settings = false"
            >完成</el-button
          ></template
        >
      </el-dialog>
    </div>
    <div v-else class="center">正在退出…</div>
  </el-config-provider>
</template>
