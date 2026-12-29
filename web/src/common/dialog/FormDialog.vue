<script setup lang="ts">
const open = defineModel<boolean>({ required: true })
defineProps<{
  title: string
  busy: boolean
  error?: string
  submitText?: string
  disabled?: boolean
}>()
defineEmits<{ submit: []; closed: [] }>()
</script>
<template>
  <el-dialog
    v-model="open"
    :title="title"
    append-to-body
    destroy-on-close
    width="min(420px, calc(100vw - 32px))"
    :close-on-click-modal="false"
    :close-on-press-escape="!busy"
    :show-close="!busy"
    @closed="$emit('closed')"
  >
    <el-form
      label-position="top"
      @submit.prevent="!busy && !disabled && $emit('submit')"
    >
      <slot />
      <el-alert v-if="error" :title="error" type="error" :closable="false" />
      <div class="dialog-actions">
        <el-button :disabled="busy" @click="open = false">取消</el-button>
        <el-button
          native-type="submit"
          type="primary"
          :loading="busy"
          :disabled="disabled"
          >{{ submitText || '保存' }}</el-button
        >
      </div>
    </el-form>
  </el-dialog>
</template>
<style scoped>
.dialog-actions {
  margin-top: 24px;
  text-align: right;
}
</style>
