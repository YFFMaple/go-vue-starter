<script setup lang="ts">
import { ref } from 'vue'
import { User, Lock, SlidersHorizontal } from '@lucide/vue'
import { useRouter, useRoute } from 'vue-router'
import { useSession } from '../store/session'
import { feedback } from '../api/http'
import { restoreError, destination } from '../router'
const username = ref(''),
  password = ref(''),
  busy = ref(false),
  error = ref(restoreError.value)
restoreError.value = ''
const auth = useSession(),
  router = useRouter(),
  route = useRoute()
async function submit() {
  if (busy.value) return
  if (!username.value.trim() || !password.value) {
    error.value = '请输入用户名和密码'
    return
  }
  busy.value = true
  error.value = ''
  try {
    await auth.login(username.value.trim(), password.value)
    await router.replace(
      auth.profile ? destination(auth.profile, route.query.next) : '/empty',
    )
  } catch (e) {
    error.value = feedback(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <div class="center">
    <form class="login" @submit.prevent="submit">
      <div class="brand">
        <el-icon><SlidersHorizontal /></el-icon>权限控制台
      </div>
      <h1>登录</h1>
      <label
        >用户名<el-input
          v-model="username"
          autocomplete="username"
          size="large"
          :prefix-icon="User"
          placeholder="请输入用户名"
      /></label>
      <label
        >密码<el-input
          v-model="password"
          type="password"
          autocomplete="current-password"
          show-password
          size="large"
          :prefix-icon="Lock"
          placeholder="请输入密码"
      /></label>
      <el-alert
        v-if="error"
        type="error"
        :title="error"
        :closable="false"
      /><el-button
        type="primary"
        size="large"
        native-type="submit"
        :loading="busy"
        >登录</el-button
      >
    </form>
  </div>
</template>
