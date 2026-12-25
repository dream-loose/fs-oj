<script setup lang="ts">
/**
 * Markdown 编辑器工具栏：插入超链接 / 图片 / 视频。
 * 传了 textarea 就在光标处插入（有选中文字就用它当链接文字），没传就追加到末尾。
 * 视频语法是 @[video](地址)：B 站、YouTube、腾讯、优酷自动转播放器，其它当直链视频。
 */
import { ref } from 'vue'
import { socialApi } from '@/api/social'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import AppIcon from '@/components/layout/AppIcon.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    /** 目标 textarea，用它的 selectionStart/End 决定插入位置 */
    textarea?: HTMLTextAreaElement | null
    /** 是否允许插视频（默认允许） */
    video?: boolean
    /** 是否允许传图（评论等窄地方可以关掉） */
    image?: boolean
  }>(),
  { textarea: null, video: true, image: true }
)
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const ui = useUiStore()
const auth = useAuthStore()

const panel = ref<'' | 'link' | 'video'>('')
const linkText = ref('')
const linkUrl = ref('')
const videoUrl = ref('')
const uploading = ref(false)
const uploadingImage = ref(false)

function selection(): { start: number; end: number; picked: string } {
  const ta = props.textarea
  if (!ta) {
    const len = (props.modelValue || '').length
    return { start: len, end: len, picked: '' }
  }
  const start = ta.selectionStart ?? 0
  const end = ta.selectionEnd ?? 0
  return { start, end, picked: (props.modelValue || '').slice(start, end) }
}

function insert(snippet: string, opts: { wrapBlank?: boolean } = {}) {
  const base = props.modelValue || ''
  const { start, end } = selection()
  const before = base.slice(0, start)
  const after = base.slice(end)
  // 前后各补一个空行，避免粘在上一个字或下一个段落里
  const needPre = before && !before.endsWith('\n')
  const needPost = after && !after.startsWith('\n')
  const text = `${needPre ? '\n\n' : ''}${snippet}${needPost ? '\n' : ''}`
  emit('update:modelValue', before + text + after)

  requestAnimationFrame(() => {
    const ta = props.textarea
    if (!ta) return
    const pos = before.length + text.length
    ta.focus()
    ta.setSelectionRange(pos, pos)
  })
  if (opts.wrapBlank) panel.value = ''
}

function openLink() {
  const { picked } = selection()
  linkText.value = picked || ''
  linkUrl.value = ''
  panel.value = panel.value === 'link' ? '' : 'link'
}

function applyLink() {
  const url = linkUrl.value.trim()
  if (!url) return ui.toast('请填写链接地址', 'error')
  const label = (linkText.value.trim() || url).replace(/[[\]]/g, '')
  insert(`[${label}](${url})`)
  panel.value = ''
  linkUrl.value = ''
  linkText.value = ''
  ui.toast('链接已插入', 'success')
}

function openVideo() {
  videoUrl.value = ''
  panel.value = panel.value === 'video' ? '' : 'video'
}

function applyVideo() {
  const url = videoUrl.value.trim()
  if (!url) return ui.toast('请粘贴视频地址', 'error')
  insert(`@[video](${url})`)
  panel.value = ''
  videoUrl.value = ''
  ui.toast('视频已插入', 'success')
}

async function onVideoFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return
  if (!auth.isLoggedIn) {
    ui.toast('登录后才能上传视频', 'error')
    input.value = ''
    return
  }
  if (file.size > 100 * 1024 * 1024) {
    ui.toast('视频最多 100 MB', 'error')
    input.value = ''
    return
  }
  uploading.value = true
  try {
    const res: any = await socialApi.uploadVideo(file)
    const url = res.url || res.avatarUrl
    if (url) {
      insert(`@[video](${url})`)
      panel.value = ''
      ui.toast('视频已上传并插入', 'success')
    }
  } catch (err: any) {
    ui.toast(err.message || '视频上传失败', 'error')
  } finally {
    uploading.value = false
    input.value = ''
  }
}

async function onImageFile(e: Event) {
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
  uploadingImage.value = true
  try {
    const res: any = await socialApi.uploadImage(file)
    const url = res.url || res.avatarUrl
    if (url) {
      insert(`![图片](${url})`)
      ui.toast('图片已插入', 'success')
    }
  } catch (err: any) {
    ui.toast(err.message || '上传失败', 'error')
  } finally {
    uploadingImage.value = false
    input.value = ''
  }
}
</script>

<template>
  <div class="relative inline-flex items-center gap-3 text-[12px] text-ink-500">
    <button type="button" class="inline-flex items-center gap-1 hover:text-brand-700" title="插入超链接" @click="openLink">
      <AppIcon name="link" size="w-3.5 h-3.5" />链接
    </button>

    <label v-if="image" class="inline-flex items-center gap-1 cursor-pointer" :class="uploadingImage ? 'text-ink-300' : 'hover:text-brand-700'" title="上传图片并插入">
      <AppIcon name="image" size="w-3.5 h-3.5" />{{ uploadingImage ? '上传中…' : '图片' }}
      <input type="file" accept="image/png,image/jpeg,image/webp,image/gif" class="hidden" :disabled="uploadingImage" @change="onImageFile" />
    </label>

    <button v-if="video" type="button" class="inline-flex items-center gap-1 hover:text-brand-700" title="插入视频" @click="openVideo">
      <AppIcon name="video" size="w-3.5 h-3.5" />视频
    </button>

    <!-- 面板遮罩：点空白处收起，避免面板把小窗口撑出屏幕 -->
    <div v-if="panel" class="fixed inset-0 z-40" @click="panel = ''"></div>

    <!-- 链接面板 -->
    <div v-if="panel === 'link'" class="fixed left-1/2 -translate-x-1/2 top-[22vh] z-50 w-[min(360px,calc(100vw-2.5rem))] card card-pad shadow-pop space-y-2">
      <p class="text-[12px] font-medium text-ink-800">插入超链接</p>
      <input v-model="linkText" class="input w-full !text-[12px] !h-8" placeholder="显示文字（可留空）" />
      <input v-model="linkUrl" class="input w-full !text-[12px] !h-8" placeholder="https://…" @keyup.enter="applyLink" />
      <div class="flex justify-end gap-2">
        <button class="btn btn-ghost btn-sm" @click="panel = ''">取消</button>
        <button class="btn btn-primary btn-sm" @click="applyLink">插入</button>
      </div>
    </div>

    <!-- 视频面板 -->
    <div v-if="panel === 'video'" class="fixed left-1/2 -translate-x-1/2 top-[22vh] z-50 w-[min(380px,calc(100vw-2.5rem))] card card-pad shadow-pop space-y-2">
      <p class="text-[12px] font-medium text-ink-800">插入视频</p>
      <input v-model="videoUrl" class="input w-full !text-[12px] !h-8" placeholder="B 站 / YouTube / 腾讯 / 优酷链接，或 mp4 地址" @keyup.enter="applyVideo" />
      <p class="text-[11px] text-ink-400">B 站会直接用播放器嵌入，其它地址按视频文件播。</p>
      <div class="flex items-center gap-2 pt-1">
        <label class="btn btn-ghost btn-sm cursor-pointer" :class="uploading ? 'opacity-60' : ''">
          {{ uploading ? '上传中…' : '上传本地视频' }}
          <input type="file" accept="video/mp4,video/webm,video/quicktime" class="hidden" :disabled="uploading" @change="onVideoFile" />
        </label>
        <span class="text-[11px] text-ink-400">mp4 / webm，≤100 MB</span>
        <button class="btn btn-primary btn-sm ml-auto" @click="applyVideo">插入</button>
      </div>
    </div>
  </div>
</template>
