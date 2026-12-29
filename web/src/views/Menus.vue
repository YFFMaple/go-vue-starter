<script setup lang="ts">
import { onMounted, ref, reactive } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Folder, FileText } from '@lucide/vue'
import { P, type Role, type Menu } from '../api/models'
import { feedback, status } from '../api/http'
import { useSession } from '../store/session'

const auth = useSession()
const roles = ref<Role[]>([])
const groups = ref<Menu[]>([]),
  loading = ref(false),
  saving = ref(false),
  error = ref(''),
  formError = ref('')
const visible = ref(false),
  editing = ref<Menu>()
const form = reactive({
  title: '',
  parentId: null as string | null,
  sortOrder: 10,
})
async function load() {
  loading.value = true
  error.value = ''
  try {
    const current = await auth.request<Menu[]>({ url: '/menus' })
    if (auth.can(P.roles))
      roles.value = await auth.request<Role[]>({ url: '/roles' })
    groups.value = current
    if (auth.profile)
      auth.profile.menus = current.filter((g) => g.children?.length)
  } catch (e) {
    error.value = feedback(e)
  } finally {
    loading.value = false
  }
}
onMounted(load)
function open(item?: Menu) {
  editing.value = item
  form.title = item?.title ?? ''
  form.parentId = item?.parentId ?? null
  form.sortOrder = item?.sortOrder ?? 10
  formError.value = ''
  visible.value = true
}
async function save() {
  if (saving.value) return
  if (!form.title.trim() || !Number.isInteger(form.sortOrder)) {
    formError.value = '请填写名称和排序值'
    return
  }
  saving.value = true
  formError.value = ''
  const item = editing.value
  try {
    await auth.request({
      url: item ? `/menus/${item.id}` : '/menus',
      method: item ? 'PUT' : 'POST',
      data: { ...form, title: form.title.trim(), version: item?.version },
    })
    visible.value = false
    ElMessage.success('菜单已保存')
    await load()
  } catch (e) {
    if (status(e) === 409) {
      visible.value = false
      ElMessage.warning('菜单已变更，请重新编辑')
      await load()
    } else formError.value = feedback(e)
  } finally {
    saving.value = false
  }
}
async function remove(item: Menu) {
  try {
    await ElMessageBox.confirm(`删除空目录“${item.title}”？`, '删除目录', {
      confirmButtonText: '删除',
      cancelButtonText: '取消',
      type: 'warning',
    })
  } catch {
    return
  }
  saving.value = true
  try {
    await auth.request({
      url: `/menus/${item.id}`,
      method: 'DELETE',
      params: { version: item.version },
    })
    ElMessage.success('目录已删除')
  } catch (e) {
    ElMessage.error(feedback(e))
  } finally {
    saving.value = false
    await load()
  }
}
</script>
<template>
  <div class="title">
    <h1>菜单管理</h1>
    <el-button
      v-if="auth.can(P.manageMenus)"
      type="primary"
      :icon="Plus"
      :disabled="saving || loading || !!error"
      @click="open()"
      >新建目录</el-button
    >
  </div>
  <section>
    <el-alert v-if="error" :title="error" type="error" :closable="false"
      ><el-button link @click="load">重新加载</el-button></el-alert
    >
    <div v-else v-loading="loading" class="catalog">
      <p class="hint menu-help">
        在这里调整菜单名称和位置。<router-link
          v-if="auth.can(P.edit)"
          to="/roles"
          >前往角色管理分配权限</router-link
        >
      </p>
      <p v-if="!loading && !groups.length">暂无菜单</p>
      <div v-for="group in groups" :key="group.id" class="branch">
        <div class="group-head">
          <Folder :size="18" /><strong>{{ group.title }}</strong
          ><small>{{ group.children?.length ?? 0 }} 项</small>
          <div v-if="auth.can(P.manageMenus)" class="actions">
            <el-button link :disabled="saving || loading" @click="open(group)"
              >编辑</el-button
            ><el-button
              v-if="!group.children?.length"
              link
              type="danger"
              :disabled="saving || loading"
              @click="remove(group)"
              >删除</el-button
            >
          </div>
        </div>
        <p v-if="!group.children?.length" class="hint empty">
          空目录，暂不显示在导航中
        </p>
        <div v-for="page in group.children" :key="page.id" class="page-row">
          <FileText :size="16" />
          <div class="page-name">
            {{ page.title }}
            <div v-if="auth.can(P.roles)" class="audience">
              可访问 ·
              {{
                roles
                  .filter((r) =>
                    r.grants.some((g) => g.permission === page.permission),
                  )
                  .map((r) => r.name)
                  .join('、') || '暂无角色'
              }}
            </div>
          </div>
          <el-button
            v-if="auth.can(P.manageMenus)"
            link
            :disabled="saving || loading"
            @click="open(page)"
            >移动或改名</el-button
          >
        </div>
      </div>
    </div>
  </section>
  <el-dialog
    v-model="visible"
    :title="!editing ? '新建目录' : editing.path ? '编辑菜单' : '编辑目录'"
    width="420px"
    :close-on-click-modal="false"
    :show-close="!saving"
    :close-on-press-escape="!saving"
  >
    <el-form label-position="top" @submit.prevent="save">
      <el-form-item v-if="editing?.path" label="所属目录" required
        ><el-select v-model="form.parentId"
          ><el-option
            v-for="g in groups"
            :key="g.id"
            :label="g.title"
            :value="g.id" /></el-select
      ></el-form-item>
      <el-form-item label="名称" required
        ><el-input v-model="form.title" maxlength="32" show-word-limit
      /></el-form-item>
      <el-form-item label="显示顺序（数字越小越靠前）" required
        ><el-input-number
          v-model="form.sortOrder"
          :min="0"
          :max="9999"
          :precision="0"
      /></el-form-item>
      <el-alert
        v-if="formError"
        type="error"
        :title="formError"
        :closable="false"
      />
    </el-form>
    <template #footer
      ><el-button :disabled="saving" @click="visible = false">取消</el-button
      ><el-button type="primary" :loading="saving" @click="save"
        >保存</el-button
      ></template
    >
  </el-dialog>
</template>
<style scoped>
.menu-help {
  margin: 0 0 20px;
}
.menu-help a {
  color: var(--el-color-primary);
  text-decoration: none;
}
.branch {
  border: 1px solid var(--line);
  border-radius: 10px;
  overflow: hidden;
}
.branch + .branch {
  margin-top: 16px;
}
.group-head,
.page-row {
  display: flex;
  align-items: center;
  gap: 10px;
  overflow-wrap: anywhere;
}
.group-head {
  background: var(--canvas);
  padding: 12px 16px;
}
.group-head small,
.audience,
.page-row svg {
  color: var(--muted);
}
.group-head small,
.actions,
svg {
  flex: none;
}
.actions {
  margin-left: auto;
}
.page-row {
  position: relative;
  margin-left: 24px;
  padding: 12px 16px 12px 22px;
}
.page-row:before {
  content: '';
  position: absolute;
  left: 0;
  top: 0;
  height: 50%;
  width: 14px;
  border: solid var(--line);
  border-width: 0 0 1px 1px;
  border-bottom-left-radius: 6px;
}
.page-row:not(:last-child):after {
  content: '';
  position: absolute;
  left: 0;
  top: 50%;
  bottom: 0;
  border-left: 1px solid var(--line);
}
.page-name {
  flex: 1;
  min-width: 0;
  font-weight: 500;
}
.audience {
  font-size: 12px;
  font-weight: 400;
  margin-top: 2px;
}
.empty {
  padding-left: 24px;
}
@media (max-width: 480px) {
  .group-head,
  .page-row {
    gap: 6px;
    padding-right: 8px;
  }
  .page-row {
    margin-left: 12px;
    padding-left: 16px;
  }
  .page-row svg {
    display: none;
  }
  .group-head {
    padding-left: 8px;
  }
}
</style>
