<script setup lang="ts">
import FormDialog from './common/dialog/FormDialog.vue'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useSession } from './store/session'
import { feedback } from './api/http'
import { validPassword, type User } from './api/models'
const props = defineProps<{ user?: Pick<User, 'id' | 'username'> }>()
const emit = defineEmits<{ changed: []; closed: [] }>()
const auth = useSession()
const demo = import.meta.env.MODE === 'demo'
const open = defineModel<boolean>({ default: false })
const busy = ref(false),
  oldPassword = ref(''),
  password = ref(''),
  confirm = ref(''),
  error = ref('')
function clear() {
  oldPassword.value = password.value = confirm.value = error.value = ''
  emit('closed')
}
async function submit() {
  if (!props.user && !oldPassword.value) {
    error.value = '请输入当前密码'
    return
  }
  if (!validPassword(password.value)) {
    error.value = '新密码至少 8 个字符且不超过 72 字节'
    return
  }
  if (password.value !== confirm.value) {
    error.value = '两次输入的新密码不一致'
    return
  }
  busy.value = true
  error.value = ''
  try {
    const user = props.user
    await auth.request({
      url: user ? `/users/${user.id}/password` : '/auth/password',
      method: 'PUT',
      data: {
        ...(!user ? { oldPassword: oldPassword.value } : {}),
        newPassword: password.value,
      },
    })
    open.value = false
    ElMessage.success(
      user ? '密码已重置，该用户需重新登录' : '密码已修改，请重新登录',
    )
    if (!user) emit('changed')
  } catch (e) {
    error.value = feedback(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <el-button v-if="user" link type="primary" @click="open = true"
    >重置密码</el-button
  >
  <FormDialog
    v-model="open"
    :title="user ? `重置 ${user.username} 的密码` : '修改密码'"
    :busy="busy"
    :disabled="demo"
    :error="error"
    :submit-text="user ? '确认重置' : '保存并重新登录'"
    @closed="clear"
    @submit="submit"
  >
    <el-alert
      v-if="demo"
      type="info"
      title="演示环境使用固定账号，连接真实后端后可管理密码。"
      :closable="false"
    />
    <template v-else>
      <p class="hint">
        保存后，{{ user ? '该用户' : '你' }}在所有设备上的登录都会失效。
      </p>
      <el-form-item v-if="!user" label="当前密码"
        ><el-input
          v-model="oldPassword"
          type="password"
          autocomplete="current-password"
          show-password
      /></el-form-item>
      <el-form-item label="新密码"
        ><el-input
          v-model="password"
          type="password"
          autocomplete="new-password"
          placeholder="至少 8 个字符，最多 72 字节"
          show-password
      /></el-form-item>
      <el-form-item label="确认新密码"
        ><el-input
          v-model="confirm"
          type="password"
          autocomplete="new-password"
          show-password
      /></el-form-item>
    </template>
  </FormDialog>
</template>
