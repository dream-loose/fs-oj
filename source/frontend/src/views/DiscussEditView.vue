<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import { problemApi } from '@/api/problem'
import MarkdownView from '@/components/common/MarkdownView.vue'
import MdToolbar from '@/components/common/MdToolbar.vue'
import { useUiStore } from '@/stores/ui'
import type { Problem } from '@/types'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()

const problems = ref<Problem[]>([])
const form = ref({
  type: (route.query.type as string) || 'discussion',
  problemId: route.query.problemId ? Number(route.query.problemId) : ('' as number | ''),
  title: '',
  content: ''
})
const preview = ref(false)
// 工具栏要在光标处插入，需要拿到 textarea 元素
const contentEl = ref<HTMLTextAreaElement | null>(null)
const submitting = ref(false)
const error = ref('')

onMounted(async () => {
  const res = await problemApi.list({ pageSize: 100 })
  problems.value = res.list
})

async function submit() {
  error.value = ''
  if (form.value.title.trim().length < 4) return (error.value = '标题至少 4 个字')
  if (form.value.content.trim().length < 10) return (error.value = '正文至少 10 个字')
  submitting.value = true
  try {
    const post = await discussionApi.create({
      type: form.value.type,
      problemId: form.value.problemId ? Number(form.value.problemId) : null,
      title: form.value.title.trim(),
      content: form.value.content
    })
    ui.toast(form.value.type === 'solution' ? '题解已提交，管理员审核通过后其他人才能看到' : '发布成功', 'success')
    router.replace(`/discuss/${post.id}`)
  } catch (e: any) {
    error.value = e.message || '发布失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4 max-w-[980px]">
    <div class="flex items-center justify-between mb-4">
      <h1 class="text-lg font-semibold text-slate-900">发布帖子</h1>
      <button class="btn btn-ghost btn-sm" @click="router.back()">取消</button>
    </div>

    <div
      v-if="form.type === 'solution'"
      class="mb-3 rounded-md bg-amber-50 border border-amber-100 px-3 py-2 text-[12px] text-amber-700"
    >
      题解提交后进入审核队列，管理员通过后才会出现在题目页。审核结果会发站内通知给你，被驳回时能看到理由。
    </div>

    <div class="card card-pad space-y-4">
      <div class="grid sm:grid-cols-2 gap-3">
        <div>
          <label class="label">类型</label>
          <select v-model="form.type" class="select w-full">
            <option value="discussion">讨论 / 提问（发完即公开）</option>
            <option value="solution">题解（需管理员审核）</option>
          </select>
        </div>
        <div>
          <label class="label">关联题目（可选）</label>
          <select v-model="form.problemId" class="select w-full">
            <option value="">不关联题目</option>
            <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} · {{ p.title }}</option>
          </select>
        </div>
      </div>

      <div>
        <label class="label">标题</label>
        <input v-model="form.title" class="input w-full" placeholder="一句话说清楚你要写什么" />
      </div>

      <div>
        <div class="flex items-center justify-between mb-1.5">
          <label class="label !mb-0">正文（支持 Markdown、$LaTeX$、代码块）</label>
          <div class="flex items-center gap-3">
            <MdToolbar v-model="form.content" :textarea="contentEl" />
            <button class="text-xs text-brand-600" @click="preview = !preview">{{ preview ? '继续编辑' : '预览' }}</button>
          </div>
        </div>
        <textarea
          v-if="!preview"
          ref="contentEl"
          v-model="form.content"
          class="textarea h-72 font-mono text-[13px]"
          placeholder="## 思路&#10;&#10;先用 $O(n \log n)$ 的做法…&#10;&#10;```cpp&#10;// code&#10;```"
        ></textarea>
        <div v-else class="min-h-[18rem] rounded border border-slate-200 p-4">
          <MarkdownView :content="form.content || '*还没有内容*'" />
        </div>
      </div>

      <p v-if="error" class="text-xs text-rose-600 bg-rose-50 border border-rose-100 rounded px-3 py-2">{{ error }}</p>

      <div class="flex items-center justify-between">
        <p class="text-xs text-slate-400">题解需先通过对应题目（管理员除外）</p>
        <button class="btn btn-primary" :disabled="submitting" @click="submit">
          {{ submitting ? '发布中…' : '发布' }}
        </button>
      </div>
    </div>
  </div>
</template>
