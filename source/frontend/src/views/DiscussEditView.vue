<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import { problemApi } from '@/api/problem'
import MarkdownView from '@/components/common/MarkdownView.vue'
import MdToolbar from '@/components/common/MdToolbar.vue'
import { useUiStore } from '@/stores/ui'
import PageHeader from '@/components/common/PageHeader.vue'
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
  if (form.value.type === 'solution' && !form.value.problemId) return (error.value = '题解必须关联一道题目')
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
  <div class="page-wrap max-w-[1080px]">
    <PageHeader title="发布帖子">
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="router.back()">取消</button>
      </template>
    </PageHeader>

    <div
      v-if="form.type === 'solution'"
      class="mb-3 rounded-xl bg-accent-50 border border-accent-200 px-4 py-2.5 text-[12px] leading-6 text-accent-700"
    >
      题解提交后进入审核队列，管理员通过后才会出现在题目页。审核结果会发站内通知给你，被驳回时能看到理由。
    </div>

    <div class="card overflow-hidden">
      <div class="p-5 space-y-4">
        <div class="grid sm:grid-cols-2 gap-3">
          <div>
            <label class="label">类型</label>
            <select v-model="form.type" class="select w-full">
              <option value="discussion">讨论 / 提问</option>
              <option value="solution">题解</option>
            </select>
          </div>
          <div>
            <label class="label">关联题目</label>
            <select v-model="form.problemId" class="select w-full">
              <option value="">{{ form.type === 'solution' ? '请选择题目' : '不关联题目' }}</option>
              <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} · {{ p.title }}</option>
            </select>
          </div>
        </div>

        <div>
          <label class="label">标题</label>
          <input v-model="form.title" class="input w-full" placeholder="一句话说清楚你要写什么" />
        </div>

        <div>
          <div class="flex items-center justify-between gap-2 mb-1.5">
            <label class="label !mb-0">正文（支持 Markdown、$LaTeX$、代码块）</label>
            <MdToolbar v-model="form.content" :textarea="contentEl" />
          </div>
          <div class="grid grid-cols-1 lg:grid-cols-2 rounded-xl border border-ink-200 overflow-hidden">
            <textarea
              ref="contentEl"
              v-model="form.content"
              class="w-full h-80 p-3 font-mono text-[13px] leading-6 bg-white outline-none resize-none focus:border-brand-500"
            ></textarea>
            <div class="h-80 overflow-auto border-t lg:border-t-0 lg:border-l border-ink-200 bg-ink-50/40 p-4">
              <MarkdownView v-if="form.content.trim()" :content="form.content" />
              <p v-else class="text-[13px] text-ink-400">预览</p>
            </div>
          </div>
        </div>

        <p v-if="error" class="text-[12px] text-err-700 bg-err-50 border border-err-100 rounded-xl px-3 py-2">{{ error }}</p>
      </div>

      <div class="px-5 py-3.5 border-t border-ink-100 bg-ink-50/60 flex items-center justify-end gap-2">
        <button class="btn btn-primary" :disabled="submitting" @click="submit">
          {{ submitting ? '发布中…' : '发布' }}
        </button>
      </div>
    </div>
  </div>
</template>
