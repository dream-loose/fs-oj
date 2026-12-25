<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { submissionApi } from '@/api/submission'
import { downloadFile } from '@/api/http'
import { useUiStore } from '@/stores/ui'
import type { CaseDetail } from '@/types'
import { fmtMemory } from '@/utils/format'

const props = defineProps<{ submissionId: number | string; idx: number }>()
const ui = useUiStore()

const data = ref<CaseDetail | null>(null)
const loading = ref(false)
const error = ref('')
const downloading = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  data.value = null
  try {
    data.value = await submissionApi.caseDetail(props.submissionId, props.idx)
  } catch (e: any) {
    error.value = e?.message || '读取失败'
  } finally {
    loading.value = false
  }
}
load()
watch(() => [props.submissionId, props.idx], load)

// 逐行找第一处不同，用于高亮（后端也给了一句 diffHint 文案）
const firstDiffLine = computed(() => {
  const d = data.value
  if (!d || !d.hasUserOutput) return -1
  const a = (d.userOutput || '').replace(/\r\n/g, '\n').split('\n')
  const b = (d.expected || '').replace(/\r\n/g, '\n').split('\n')
  for (let i = 0; i < Math.max(a.length, b.length); i++) {
    if ((a[i] ?? '').replace(/[ \t]+$/, '') !== (b[i] ?? '').replace(/[ \t]+$/, '')) return i
  }
  return -1
})

function lines(text: string) {
  return (text || '').replace(/\r\n/g, '\n').replace(/\n$/, '').split('\n')
}

async function download() {
  downloading.value = true
  try {
    await downloadFile(
      `/submissions/${props.submissionId}/cases/${props.idx}/download`,
      `${data.value?.problemDisplayId || 'case'}-case${props.idx}.zip`
    )
  } catch (e: any) {
    ui.toast(e?.message || '下载失败', 'error')
  } finally {
    downloading.value = false
  }
}
</script>

<template>
  <div class="border-t border-ink-100 bg-ink-50/50 p-3">
    <div v-if="loading" class="py-6 text-center text-[12px] text-ink-400">读取测试点数据…</div>
    <div v-else-if="error" class="py-6 text-center text-[12px] text-rose-500">{{ error }}</div>
    <template v-else-if="data">
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 mb-2.5">
        <p class="text-[12.5px] text-ink-700">
          测试点 <b class="font-mono">#{{ data.index }}</b>
          <span class="ml-2 text-[11.5px] text-ink-400">
            {{ data.verdict }} · {{ data.timeMs }}ms / {{ fmtMemory(data.memoryKb) }} · {{ data.score }} 分
          </span>
        </p>
        <button class="btn btn-ghost btn-sm !h-7 !px-2 ml-auto" :disabled="downloading" @click="download">
          {{ downloading ? '打包中…' : '下载这一点' }}
        </button>
      </div>

      <p
        v-if="data.diffHint"
        class="mb-2 rounded-sm border border-rose-100 bg-rose-50 px-2.5 py-1.5 text-[12px] leading-5 text-rose-700"
      >
        {{ data.diffHint }}
      </p>
      <p v-else-if="data.verdict === 'AC'" class="mb-2 text-[12px] text-emerald-600">这个测试点通过，没有差异。</p>

      <div class="grid lg:grid-cols-3 gap-2">
        <div class="rounded-sm border border-ink-200 bg-white overflow-hidden">
          <p class="px-2.5 py-1 text-[11px] text-ink-500 border-b border-ink-100 bg-ink-50">输入</p>
          <pre class="p-2.5 text-[11.5px] leading-5 font-mono text-ink-700 max-h-56 overflow-auto whitespace-pre">{{ data.input || '（空）' }}</pre>
        </div>

        <div class="rounded-sm border border-ink-200 bg-white overflow-hidden">
          <p class="px-2.5 py-1 text-[11px] text-ink-500 border-b border-ink-100 bg-ink-50">
            你的输出
            <span v-if="!data.hasUserOutput" class="text-ink-300">（这一点没有输出）</span>
          </p>
          <div class="max-h-56 overflow-auto">
            <div
              v-for="(ln, i) in lines(data.userOutput)"
              :key="'o' + i"
              class="flex text-[11.5px] leading-5 font-mono"
              :class="i === firstDiffLine ? 'bg-rose-50' : ''"
            >
              <span class="w-7 shrink-0 text-right pr-1.5 text-ink-300 select-none">{{ i + 1 }}</span>
              <span class="whitespace-pre pr-2" :class="i === firstDiffLine ? 'text-rose-700' : 'text-ink-700'">{{ ln || ' ' }}</span>
            </div>
            <p v-if="!data.hasUserOutput" class="p-2.5 text-[11.5px] text-ink-300">（空）</p>
          </div>
        </div>

        <div class="rounded-sm border border-ink-200 bg-white overflow-hidden">
          <p class="px-2.5 py-1 text-[11px] text-ink-500 border-b border-ink-100 bg-ink-50">标准答案</p>
          <div v-if="data.answerHidden" class="p-2.5 text-[11.5px] leading-5 text-ink-500">
            该测试点未通过，标准答案不展示。自己再想想，或去讨论区看看别人的思路。
          </div>
          <div v-else class="max-h-56 overflow-auto">
            <div
              v-for="(ln, i) in lines(data.expected)"
              :key="'e' + i"
              class="flex text-[11.5px] leading-5 font-mono"
              :class="i === firstDiffLine ? 'bg-emerald-50' : ''"
            >
              <span class="w-7 shrink-0 text-right pr-1.5 text-ink-300 select-none">{{ i + 1 }}</span>
              <span class="whitespace-pre pr-2" :class="i === firstDiffLine ? 'text-emerald-700' : 'text-ink-700'">{{ ln || ' ' }}</span>
            </div>
          </div>
        </div>
      </div>

      <p v-if="data.truncated" class="mt-1.5 text-[11px] text-ink-400">内容超过 64KB，页面只显示开头，完整数据请下载。</p>
    </template>
  </div>
</template>
