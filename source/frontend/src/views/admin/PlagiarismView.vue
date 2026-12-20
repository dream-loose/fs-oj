<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/api/admin'
import CodeEditor from '@/components/editor/CodeEditor.vue'
import { useUiStore } from '@/stores/ui'
import { fmtDate } from '@/utils/format'
import type { PlagiarismDetail, PlagiarismPair, Problem } from '@/types'

const ui = useUiStore()

const problems = ref<Problem[]>([])
const list = ref<PlagiarismPair[]>([])
const loading = ref(true)
const scanning = ref(false)

const scanForm = reactive({ problemId: '' as string | number, days: 30, threshold: 0.75 })
const filter = reactive({ problemId: '' as string | number, minScore: 0 })

const lastScan = ref<{ displayId: string; scanned: number; pairs: number; comparedPairs: number } | null>(null)

const detail = ref<PlagiarismDetail | null>(null)
const detailLoading = ref(false)
const detailId = ref<number | null>(null)

const KIND_LABEL: Record<string, { text: string; cls: string }> = {
  identical: { text: '几乎相同', cls: 'bg-rose-50 text-rose-600 border-rose-100' },
  renamed: { text: '改了名字', cls: 'bg-amber-50 text-amber-700 border-amber-100' },
  similar: { text: '大段相同', cls: 'bg-sky-50 text-sky-600 border-sky-100' }
}

function kindOf(k: string) {
  return KIND_LABEL[k] || KIND_LABEL.similar
}

function scoreTone(s: number) {
  if (s >= 0.95) return 'bg-rose-500'
  if (s >= 0.85) return 'bg-amber-500'
  return 'bg-brand-500'
}

async function loadProblems() {
  try {
    const res = await adminApi.problems({ pageSize: 300 })
    problems.value = res.list
  } catch {
    problems.value = []
  }
}

async function loadList() {
  loading.value = true
  try {
    const res = await adminApi.plagiarismList({
      problemId: filter.problemId || undefined,
      minScore: filter.minScore || undefined,
      limit: 200
    })
    list.value = res.list
  } catch (e: any) {
    ui.toast(e?.message || '读取查重结果失败', 'error')
  } finally {
    loading.value = false
  }
}

async function scan() {
  if (!scanForm.problemId) {
    ui.toast('先选一道题', 'error')
    return
  }
  scanning.value = true
  try {
    const r = await adminApi.plagiarismScan(scanForm.problemId, {
      days: Number(scanForm.days) || 30,
      threshold: Number(scanForm.threshold) || 0.75,
      limit: 150
    })
    lastScan.value = { displayId: r.displayId, scanned: r.scanned, pairs: r.pairs, comparedPairs: r.comparedPairs }
    ui.toast(`比完 ${r.scanned} 条提交，命中 ${r.pairs} 对`, 'success')
    filter.problemId = r.problemId
    await loadList()
  } catch (e: any) {
    ui.toast(e?.message || '查重失败', 'error')
  } finally {
    scanning.value = false
  }
}

async function openDetail(p: PlagiarismPair) {
  detailId.value = p.id
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await adminApi.plagiarismDetail(p.id)
  } catch (e: any) {
    ui.toast(e?.message || '读取详情失败', 'error')
    detailId.value = null
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  detailId.value = null
  detail.value = null
}

async function remove(p: PlagiarismPair) {
  if (!confirm(`把「${p.nickA} ↔ ${p.nickB}」这条记成误报并删除？`)) return
  try {
    await adminApi.plagiarismDelete(p.id)
    list.value = list.value.filter((x) => x.id !== p.id)
    ui.toast('已删除', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

const avgScore = computed(() => {
  if (!list.value.length) return 0
  return list.value.reduce((s, x) => s + x.similarity, 0) / list.value.length
})

onMounted(async () => {
  await loadProblems()
  await loadList()
})
</script>

<template>
  <div>
    <!-- 跑一次查重 -->
    <section class="card card-pad mb-4">
      <div class="flex flex-wrap items-end gap-3">
        <div class="min-w-[220px]">
          <p class="text-[11px] text-ink-400 mb-1">查哪道题</p>
          <select v-model="scanForm.problemId" class="select w-full">
            <option value="">选择题目…</option>
            <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }} {{ p.title }}</option>
          </select>
        </div>
        <div class="w-[120px]">
          <p class="text-[11px] text-ink-400 mb-1">考察最近</p>
          <select v-model.number="scanForm.days" class="select w-full">
            <option :value="7">7 天</option>
            <option :value="30">30 天</option>
            <option :value="90">90 天</option>
            <option :value="180">180 天</option>
            <option :value="365">一年</option>
          </select>
        </div>
        <div class="w-[140px]">
          <p class="text-[11px] text-ink-400 mb-1">相似度阈值</p>
          <select v-model.number="scanForm.threshold" class="select w-full">
            <option :value="0.6">60%（宽松）</option>
            <option :value="0.75">75%（默认）</option>
            <option :value="0.85">85%（严格）</option>
            <option :value="0.95">95%（只抓几乎一样）</option>
          </select>
        </div>
        <button class="btn btn-primary btn-sm" :disabled="scanning" @click="scan">
          {{ scanning ? '正在比对…' : '开始查重' }}
        </button>
        <p class="text-[11.5px] text-ink-400 leading-5 max-w-[420px]">
          取该题最近的提交，去掉注释、抹平字符串、按 token 6-gram 指纹比两两相似度；
          变量名不同也能认出来。同一个人的多次提交不互相比较。
        </p>
      </div>

      <div v-if="lastScan" class="mt-3 rounded-sm bg-brand-50/60 border border-brand-100 px-3 py-2 text-[12px] text-brand-800">
        {{ lastScan.displayId }}：比较 {{ lastScan.scanned }} 条提交、{{ lastScan.comparedPairs }} 对组合，命中
        <b>{{ lastScan.pairs }}</b> 对可疑
      </div>
    </section>

    <!-- 结果 -->
    <section class="card overflow-hidden">
      <div class="panel-head">
        <span class="panel-title">可疑提交</span>
        <div class="flex items-center gap-2">
          <select v-model="filter.problemId" class="select !h-7 !text-[12px]" @change="loadList">
            <option value="">全部题目</option>
            <option v-for="p in problems" :key="p.id" :value="p.id">{{ p.displayId }}</option>
          </select>
          <select v-model.number="filter.minScore" class="select !h-7 !text-[12px]" @change="loadList">
            <option :value="0">全部相似度</option>
            <option :value="0.8">≥ 80%</option>
            <option :value="0.9">≥ 90%</option>
            <option :value="0.95">≥ 95%</option>
          </select>
          <span class="text-[11px] text-ink-400">{{ list.length }} 对</span>
        </div>
      </div>

      <table class="table-base">
        <thead>
          <tr>
            <th class="w-20">题目</th>
            <th>A 方</th>
            <th>B 方</th>
            <th class="w-[150px]">相似度</th>
            <th class="w-[96px]">判定</th>
            <th class="w-[120px] text-right">发现时间</th>
            <th class="w-[110px] text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="p in list" :key="p.id">
            <td class="font-mono text-[12px] text-ink-500">{{ p.problemDisplayId }}</td>
            <td>
              <router-link :to="`/u/${p.userA}`" class="text-[12.5px] text-ink-800 hover:text-brand-700">{{ p.nickA }}</router-link>
              <router-link :to="`/submissions/${p.subA}`" class="ml-1.5 font-mono text-[11px] text-ink-400 hover:text-brand-600">#{{ p.subA }}</router-link>
            </td>
            <td>
              <router-link :to="`/u/${p.userB}`" class="text-[12.5px] text-ink-800 hover:text-brand-700">{{ p.nickB }}</router-link>
              <router-link :to="`/submissions/${p.subB}`" class="ml-1.5 font-mono text-[11px] text-ink-400 hover:text-brand-600">#{{ p.subB }}</router-link>
            </td>
            <td>
              <div class="flex items-center gap-2">
                <div class="h-1.5 w-[76px] rounded-full bg-ink-100 overflow-hidden">
                  <div class="h-full rounded-full" :class="scoreTone(p.similarity)" :style="{ width: Math.round(p.similarity * 100) + '%' }"></div>
                </div>
                <span class="text-[12px] tabular-nums text-ink-700 font-medium">{{ Math.round(p.similarity * 100) }}%</span>
              </div>
            </td>
            <td>
              <span class="text-[11px] px-1.5 py-0.5 rounded-sm border" :class="kindOf(p.kind).cls">{{ kindOf(p.kind).text }}</span>
            </td>
            <td class="text-right text-[11.5px] text-ink-400">{{ fmtDate(p.createdAt) }}</td>
            <td class="text-right whitespace-nowrap">
              <button class="text-[11.5px] text-brand-700 hover:underline" @click="openDetail(p)">对比</button>
              <button class="text-[11.5px] text-ink-400 hover:text-rose-600 ml-2" @click="remove(p)">误报</button>
            </td>
          </tr>
          <tr v-if="loading">
            <td colspan="7" class="text-center text-[12.5px] text-ink-400 py-10">读取中…</td>
          </tr>
          <tr v-else-if="!list.length">
            <td colspan="7" class="text-center py-12">
              <p class="text-[12.5px] text-ink-500">还没有查重结果</p>
              <p class="text-[11.5px] text-ink-400 mt-1">上面选一道题、点「开始查重」就行，几秒出结果</p>
            </td>
          </tr>
        </tbody>
      </table>
      <p v-if="list.length" class="px-3 py-2 text-[11px] text-ink-400 border-t border-ink-100">
        平均相似度 {{ Math.round(avgScore * 100) }}%。判定只是辅助：题库题、模板题（比如这站的 A+B）本来就容易撞，看到高分先点「对比」看代码。
      </p>
    </section>

    <!-- 对比弹层 -->
    <div v-if="detailId" class="fixed inset-0 z-50 bg-ink-900/40 flex items-start justify-center overflow-auto p-4 lg:p-8" @click.self="closeDetail">
      <div class="bg-white rounded shadow-xl w-full max-w-[1240px]">
        <div class="flex items-center gap-3 px-4 py-3 border-b border-ink-100">
          <h3 class="text-[14px] font-medium text-ink-900">代码对比</h3>
          <template v-if="detail">
            <span class="text-[12px] text-ink-500">{{ detail.a.problemDisplayId }} {{ detail.a.problemTitle }}</span>
            <span class="text-[11px] px-1.5 py-0.5 rounded-sm bg-ink-100 text-ink-600">
              相似度 {{ Math.round(detail.similarity * 100) }}%
            </span>
            <span class="text-[11px] px-1.5 py-0.5 rounded-sm border" :class="kindOf(detail.kind).cls">{{ kindOf(detail.kind).text }}</span>
          </template>
          <button class="ml-auto text-[12px] text-ink-400 hover:text-ink-700" @click="closeDetail">关闭</button>
        </div>

        <div v-if="detailLoading" class="py-16 text-center text-[12.5px] text-ink-400">读取中…</div>
        <div v-else-if="detail" class="p-4">
          <div class="grid lg:grid-cols-2 gap-3">
            <div>
              <div class="flex items-center justify-between mb-1.5">
                <p class="text-[12.5px] text-ink-800">
                  <b>{{ detail.a.nickname }}</b>
                  <span class="text-ink-400 ml-1">@{{ detail.a.username }}</span>
                  <router-link :to="`/submissions/${detail.a.id}`" class="ml-1.5 font-mono text-[11px] text-brand-700 hover:underline">#{{ detail.a.id }}</router-link>
                </p>
                <p class="text-[11px] text-ink-400">{{ fmtDate(detail.a.createdAt) }} · {{ detail.a.verdict }}</p>
              </div>
              <CodeEditor :model-value="detail.a.sourceCode" read-only height="380px" />
            </div>
            <div>
              <div class="flex items-center justify-between mb-1.5">
                <p class="text-[12.5px] text-ink-800">
                  <b>{{ detail.b.nickname }}</b>
                  <span class="text-ink-400 ml-1">@{{ detail.b.username }}</span>
                  <router-link :to="`/submissions/${detail.b.id}`" class="ml-1.5 font-mono text-[11px] text-brand-700 hover:underline">#{{ detail.b.id }}</router-link>
                </p>
                <p class="text-[11px] text-ink-400">{{ fmtDate(detail.b.createdAt) }} · {{ detail.b.verdict }}</p>
              </div>
              <CodeEditor :model-value="detail.b.sourceCode" read-only height="380px" />
            </div>
          </div>

          <div v-if="detail.sharedCodes.length" class="mt-4">
            <p class="text-[12px] text-ink-600 mb-1.5">最像的片段（{{ detail.shared }} 段指纹重合，下面是其中最长的 {{ detail.sharedCodes.length }} 段）</p>
            <div class="space-y-1.5">
              <pre
                v-for="(seg, i) in detail.sharedCodes"
                :key="i"
                class="rounded-sm bg-ink-50 border border-ink-100 px-2.5 py-1.5 text-[11.5px] leading-5 font-mono text-ink-700 whitespace-pre-wrap break-all"
              >{{ seg }}</pre>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
