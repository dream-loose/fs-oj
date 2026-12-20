<script setup lang="ts">
import { ref } from 'vue'
import { socialApi } from '@/api/social'
import { useUiStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import AppIcon from '@/components/layout/AppIcon.vue'

// 插入图片到 Markdown 文本：上传后把 ![图片](url) 追加到光标末尾
const props = defineProps<{ modelValue: string }>()
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const ui = useUiStore()
const auth = useAuthStore()
const busy = ref(false)

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (!auth.isLoggedIn) {
    ui.toast('登录后才能上传图片', 'error')
    input.value = ''
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    ui.toast('图片最多 5 MB', 'error')
    input.value = ''
    return
  }
  busy.value = true
  try {
    const res: any = await socialApi.uploadImage(file)
    const url = res.url || res.avatarUrl
    if (url) {
      const sep = props.modelValue && !props.modelValue.endsWith('\n') ? '\n\n' : ''
      emit('update:modelValue', `${props.modelValue}${sep}![图片](${url})\n`)
      ui.toast('图片已插入', 'success')
    }
  } catch (err: any) {
    ui.toast(err.message || '上传失败', 'error')
  } finally {
    busy.value = false
    input.value = ''
  }
}
</script>

<template>
  <label
    class="inline-flex items-center gap-1 text-[12px] cursor-pointer"
    :class="busy ? 'text-ink-300' : 'text-ink-500 hover:text-brand-700'"
    title="上传图片并插入 Markdown"
  >
    <AppIcon name="image" size="w-3.5 h-3.5" />
    {{ busy ? '上传中…' : '插入图片' }}
    <input type="file" accept="image/png,image/jpeg,image/webp,image/gif" class="hidden" :disabled="busy" @change="onFile" />
  </label>
</template>
