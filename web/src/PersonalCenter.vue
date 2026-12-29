<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDown, KeyRound, LogOut, UserRound } from '@lucide/vue'
import { ElMessage } from 'element-plus'
import { useSession } from './store/session'
import { feedback } from './api/http'
import FormDialog from './common/dialog/FormDialog.vue'
import PasswordAction from './PasswordAction.vue'
import type { Profile } from './api/models'

const props = defineProps<{ profile: Profile }>()
const emit = defineEmits<{ changed: []; logout: [] }>()
const displayName = computed(
  () => props.profile.nickname || props.profile.username,
)
const initial = computed(() => Array.from(displayName.value)[0].toUpperCase())
const trigger = ref<HTMLButtonElement>()
const passwordOpen = ref(false)
const auth = useSession()
const open = ref(false),
  busy = ref(false),
  nickname = ref(''),
  error = ref('')
function select(command: 'profile' | 'password' | 'logout') {
  if (command === 'logout') return emit('logout')
  if (command === 'password') {
    passwordOpen.value = true
    return
  }
  nickname.value = props.profile.nickname
  error.value = ''
  open.value = true
}
async function save() {
  const name = nickname.value.trim()
  if (!name || [...name].length > 64) {
    error.value = '请输入 1 至 64 个字符的昵称'
    return
  }
  busy.value = true
  error.value = ''
  try {
    await auth.updateNickname(name)
    open.value = false
    ElMessage.success('昵称已更新')
  } catch (e) {
    error.value = feedback(e)
  } finally {
    busy.value = false
  }
}
</script>
<template>
  <el-dropdown trigger="click" placement="bottom-end" @command="select">
    <button
      ref="trigger"
      class="profile-trigger"
      aria-label="个人中心"
      title="个人中心"
    >
      <span class="avatar">{{ initial }}</span>
      <ChevronDown :size="14" />
    </button>
    <template #dropdown>
      <el-dropdown-menu class="profile-menu">
        <li class="identity" role="presentation">
          <strong>{{ displayName }}</strong><span>{{ profile.username }}</span>
        </li>
        <el-dropdown-item command="profile" :icon="UserRound" divided
          >个人资料</el-dropdown-item
        >
        <el-dropdown-item command="password" :icon="KeyRound"
          >修改密码</el-dropdown-item
        >
        <el-dropdown-item command="logout" :icon="LogOut" divided
          >退出登录</el-dropdown-item
        >
      </el-dropdown-menu>
    </template>
  </el-dropdown>
  <FormDialog
    v-model="open"
    title="个人资料"
    :busy="busy"
    :error="error"
    :disabled="nickname.trim() === profile.nickname"
    submit-text="保存修改"
    @submit="save"
    @closed="trigger?.focus()"
  >
    <div class="summary">
      <span class="avatar">{{ initial }}</span>
      <div class="identity">
        <span>登录账号</span><strong>{{ profile.username }}</strong>
      </div>
    </div>
    <el-form-item label="昵称">
      <el-input
        v-model="nickname"
        autocomplete="nickname"
        placeholder="请输入昵称"
        :disabled="busy"
        @input="error = ''"
      />
    </el-form-item>
  </FormDialog>
  <PasswordAction
    v-model="passwordOpen"
    @closed="trigger?.focus()"
    @changed="emit('changed')"
  />
</template>
<style scoped>
.profile-trigger,
.summary {
  display: flex;
  align-items: center;
  gap: 6px;
}
.profile-trigger {
  border: 0;
  background: transparent;
  cursor: pointer;
  color: var(--muted);
  padding: 4px;
  border-radius: 8px;
}
.profile-trigger:hover,
.profile-trigger[aria-expanded='true'] {
  background: var(--canvas);
}
.avatar {
  display: grid;
  place-items: center;
  flex: none;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  font-size: 14px;
  font-weight: 600;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 12%, var(--surface));
}
.profile-menu {
  width: 220px;
}
.identity {
  display: grid;
  min-width: 0;
  gap: 2px;
  overflow-wrap: anywhere;
  color: var(--muted);
  font-size: 13px;
}
.identity strong {
  color: var(--ink);
  font-size: 15px;
  font-weight: 600;
}
.profile-menu .identity {
  padding: 10px 16px 6px;
}
.summary {
  background: var(--canvas);
  border-radius: 10px;
  gap: 12px;
  padding: 16px;
  margin: 4px 0 20px;
}
.summary .avatar {
  width: 44px;
  height: 44px;
  font-size: 18px;
}
@media (max-width: 720px) {
  .profile-trigger svg {
    display: none;
  }
}
</style>
