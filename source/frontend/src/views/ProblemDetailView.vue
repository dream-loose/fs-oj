<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { problemApi } from '@/api/problem'
import { teamApi } from '@/api/team'
import { submissionApi } from '@/api/submission'
import { discussionApi } from '@/api/discussion'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import TagChip from '@/components/common/TagChip.vue'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import CodeEditor from '@/components/editor/CodeEditor.vue'
import { LANGUAGES } from '@/utils/verdict'
import { fmtDate, fmtMemory, fmtTime, fromNow, percent } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import type { Discussion, Problem, Submission } from '@/types'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ui = useUiStore()

const problem = ref<Problem | null>(null)
const stats = ref<any>(null)
const solutions = ref<Discussion[]>([])
const mySubmissions = ref<Submission[]>([])
const loading = ref(true)
const notFound = ref(false)
const lockMsg = ref('')

const tab = ref<'statement' | 'submit' | 'solutions' | 'records'>('statement')
const language = ref('cpp17')
const code = ref('')
const submitting = ref(false)
const favLoading = ref(false)

const TEMPLATE = `#include <bits/stdc++.h>
using namespace std;

int main() {
    ios::sync_with_stdio(false);
    cin.tie(nullptr);

    // TODO: 在这里写你的代码

    return 0;
}
`

// 谁能改这道题：管理员 / 题目创建者 / 团队题的团长
const myTeamRole = ref('')
const canEdit = computed(() => {
  const p = problem.value
  const u = auth.user
  if (!p || !u) return false
  if (auth.isAdmin) return true
  if (p.ownerTeamId) return myTeamRole.value === 'leader' || myTeamRole.value === 'admin'
  return !!p.ownerUserId && p.ownerUserId === u.id
})
const editLink = computed(() => {
  const p = problem.value
  if (!p) return ''
  if (p.ownerTeamId) return `/teams/${p.ownerTeamId}/problem/${p.id}/edit`
  if (p.ownerUserId && !auth.isAdmin) return `/my/problem/${p.id}/edit`
  return auth.isAdmin ? `/admin/problems/${p.id}/edit` : `/my/problem/${p.id}/edit`
})

const acceptRate = computed(() => (stats.value ? percent(stats.value.acceptCount, stats.value.submitCount) : '-'))

async function load(pid: string) {
  loading.value = true
  notFound.value = false
  lockMsg.value = ''
  try {
    problem.value = await problemApi.detail(pid)
    stats.value = await problemApi.stats(pid)
    // /problems/1 这种用内部 id 进来的地址，统一换成题号（/problems/P1001）
    if (/^\d+$/.test(pid) && problem.value.displayId && problem.value.displayId !== pid) {
      router.replace(`/problems/${problem.value.displayId}`)
    }
    if (problem.value.ownerTeamId && auth.isLoggedIn) {
      try {
        const d: any = await teamApi.detail(problem.value.ownerTeamId)
        myTeamRole.value = d?.myRole || ''
      } catch {
        myTeamRole.value = ''
      }
    }
    loadSubmissions()
  } catch (e: any) {
    notFound.value = true
    // 比赛进行中的题会被后端拦住，这时候要把原因说清楚，而不是笼统说"不存在"
    if (e?.code === 403 && String(e.message || '').includes('比赛')) lockMsg.value = e.message
  } finally {
    loading.value = false
  }
}

async function loadSubmissions() {
  if (!problem.value) return
  const res = await submissionApi.list({ problemId: problem.value.id, pageSize: 10 })
  mySubmissions.value = res.list
}

async function loadSolutions() {
  if (!problem.value) return
  const res = await discussionApi.list({ problemId: problem.value.id, type: 'solution', pageSize: 20 })
  solutions.value = res.list
}

watch(
  () => route.params.pid,
  (pid) => {
    if (pid) {
      tab.value = 'statement'
      code.value = TEMPLATE
      load(String(pid))
    }
  }
)

watch(tab, (t) => {
  if (t === 'solutions' && !solutions.value.length) loadSolutions()
  if (t === 'records') loadSubmissions()
})

onMounted(() => {
  code.value = TEMPLATE
  load(String(route.params.pid))
})

async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text)
    ui.toast('已复制到剪贴板', 'success')
  } catch {
    ui.toast('复制失败，请手动选择', 'error')
  }
}

async function toggleFavorite() {
  if (!problem.value || favLoading.value) return
  if (!auth.isLoggedIn) {
    ui.toast('登录后才能收藏题目', 'info')
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  favLoading.value = true
  try {
    const res = await problemApi.toggleFavorite(problem.value.displayId)
    problem.value.myFavorite = res.favorited
    ui.toast(res.favorited ? '已加入收藏' : '已取消收藏', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  } finally {
    favLoading.value = false
  }
}

async function submit() {
  if (!auth.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  if (!problem.value) return
  if (code.value.trim().length < 10) {
    tab.value = 'submit'
    ui.toast('代码还没填（编辑器里至少 10 个字符）', 'error')
    focusEditor()
    return
  }
  submitting.value = true
  try {
    const res = await submissionApi.create({
      problemId: problem.value.id,
      language: language.value,
      code: code.value
    })
    ui.toast('已提交，正在评测', 'success')
    router.push(`/submissions/${res.id}`)
  } catch (e: any) {
    ui.toast(e.message || '提交失败', 'error')
  } finally {
    submitting.value = false
  }
}

function goSubmit() {
  if (!auth.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: route.fullPath } })
    return
  }
  tab.value = 'submit'
  if (!code.value.trim()) code.value = TEMPLATE
  // 从页面底部点「提交代码」时，把编辑器滚进视野，别让人以为按钮没反应
  requestAnimationFrame(() => {
    document.getElementById('submit-panel')?.scrollIntoView({ block: 'start', behavior: 'smooth' })
  })
}

// 编辑器（Monaco）拿到焦点的兜底：找不到就把整块滚进视野
function focusEditor() {
  requestAnimationFrame(() => {
    const ta = document.querySelector<HTMLTextAreaElement>('.monaco-editor textarea, .code-editor textarea')
    if (ta) {
      ta.focus()
      return
    }
    document.querySelector('.monaco-editor, .code-editor')?.scrollIntoView({ block: 'center', behavior: 'smooth' })
  })
}
</script>

<template>
  <div class="page-wrap">
    <div v-if="notFound" class="card card-pad text-center py-16">
      <template v-if="lockMsg">
        <span class="chip !bg-amber-50 !text-amber-700 mb-3">赛事题目</span>
        <p class="text-ink-600 text-sm">{{ lockMsg }}</p>
        <p class="text-ink-400 text-xs mt-1.5">比赛结束后这道题会回到题库，谁都能做。</p>
        <div class="flex items-center justify-center gap-2 mt-4">
          <router-link to="/contests" class="btn btn-primary btn-sm">去比赛页报名</router-link>
          <router-link to="/problems" class="btn btn-ghost btn-sm">返回题库</router-link>
        </div>
      </template>
      <template v-else>
        <p class="text-ink-500 text-sm">题目不存在或暂不可见</p>
        <router-link to="/problems" class="btn btn-ghost btn-sm mt-4">返回题库</router-link>
      </template>
    </div>

    <template v-else-if="problem">
      <!-- 头部 -->
      <div class="flex flex-wrap items-start justify-between gap-3 mb-4">
        <div class="min-w-0">
          <div class="flex items-center gap-2 flex-wrap">
            <span class="chip-outline font-mono">{{ problem.displayId }}</span>
            <h1 class="page-title">{{ problem.title }}</h1>
            <DifficultyBadge :value="problem.difficulty" />
            <span v-if="problem.judgeMode === 'spj'" class="badge badge-violet">SPJ</span>
            <span v-if="problem.myStatus === 'solved'" class="badge badge-green">已通过</span>
          </div>
          <div class="mt-2 flex items-center gap-2.5 meta-muted flex-wrap">
            <span>时间限制 {{ problem.timeLimitMs }} ms</span>
            <span>内存限制 {{ problem.memoryLimitMb }} MB</span>
            <span>通过率 {{ acceptRate }}</span>
            <span>{{ problem.caseCount }} 个测试点</span>
          </div>
        </div>
        <div class="flex gap-2">
          <button
            class="btn btn-ghost btn-sm"
            :class="problem.myFavorite ? '!text-amber-600 !border-amber-300' : ''"
            :disabled="favLoading"
            @click="toggleFavorite"
          >
            {{ problem.myFavorite ? '★ 已收藏' : '☆ 收藏' }}
          </button>
          <router-link v-if="canEdit" :to="editLink" class="btn btn-ghost btn-sm">
            编辑题目
          </router-link>
          <button v-if="!problem.inContest" class="btn btn-ghost btn-sm" @click="tab = 'solutions'">查看题解</button>
          <button class="btn btn-primary btn-sm" @click="goSubmit">提交代码</button>
        </div>
      </div>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_280px] gap-5 items-start">
        <div class="card overflow-hidden">
          <!-- tabs -->
          <div class="flex items-center gap-1 px-3 border-b border-ink-100 overflow-x-auto">
            <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'statement' }" @click="tab = 'statement'">题目描述</button>
            <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'submit' }" @click="goSubmit">提交代码</button>
            <button v-if="!problem.inContest" class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'solutions' }" @click="tab = 'solutions'">
              题解 <span class="text-xs text-ink-400">{{ solutions.length }}</span>
            </button>
            <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'records' }" @click="tab = 'records'">提交记录</button>
          </div>

          <!-- 题面 -->
          <div v-if="tab === 'statement'" class="p-6">
            <template v-if="problem.background && problem.background.trim()">
              <h3 class="section-title mb-2">题目背景</h3>
              <MarkdownView :content="problem.background" />
              <h3 class="section-title mt-5 mb-2">题目描述</h3>
            </template>
            <MarkdownView :content="problem.description" />

            <div class="mt-6">
              <h3 class="section-title mb-2">输入格式</h3>
              <MarkdownView :content="problem.inputFormat" />
            </div>
            <div class="mt-5">
              <h3 class="section-title mb-2">输出格式</h3>
              <MarkdownView :content="problem.outputFormat" />
            </div>

            <div v-if="problem.samples.length" class="mt-6">
              <h3 class="section-title mb-2">样例</h3>
              <div v-for="(s, i) in problem.samples" :key="i" class="grid md:grid-cols-2 gap-3 mb-3">
                <div class="rounded-[4px] border border-ink-200 overflow-hidden">
                  <div class="flex items-center justify-between px-3 py-1.5 bg-ink-50 text-xs text-ink-500">
                    <span>输入 #{{ i + 1 }}</span>
                    <button class="hover:text-brand-600" @click="copy(s.input)">复制</button>
                  </div>
                  <pre class="p-3 text-xs font-mono text-ink-700 whitespace-pre-wrap leading-6">{{ s.input }}</pre>
                </div>
                <div class="rounded-[4px] border border-ink-200 overflow-hidden">
                  <div class="flex items-center justify-between px-3 py-1.5 bg-ink-50 text-xs text-ink-500">
                    <span>输出 #{{ i + 1 }}</span>
                    <button class="hover:text-brand-600" @click="copy(s.output)">复制</button>
                  </div>
                  <pre class="p-3 text-xs font-mono text-ink-700 whitespace-pre-wrap leading-6">{{ s.output }}</pre>
                </div>
                <MarkdownView
                  v-if="s.explanation"
                  :content="s.explanation"
                  class="md:col-span-2 text-[13px] text-ink-500 leading-6"
                />
              </div>
            </div>

            <div v-if="problem.hint" class="mt-6 rounded-[4px] bg-amber-50 border border-amber-200 p-4">
              <h3 class="text-sm font-semibold text-amber-800 mb-1">提示</h3>
              <MarkdownView :content="problem.hint" />
            </div>
          </div>

          <!-- 提交 -->
          <div v-else-if="tab === 'submit'" id="submit-panel" class="p-5 scroll-mt-16">
            <div class="flex items-center justify-between mb-3">
              <select v-model="language" class="select">
                <option v-for="l in LANGUAGES" :key="l.value" :value="l.value">{{ l.label }}</option>
              </select>
              <div class="flex items-center gap-2">
                <button class="btn btn-ghost btn-sm" @click="code = TEMPLATE">重置模板</button>
                <button class="btn btn-primary btn-sm" :disabled="submitting" @click="submit">
                  {{ submitting ? '提交中…' : '提交评测' }}
                </button>
              </div>
            </div>
            <CodeEditor v-model="code" height="440px" />
            <p class="mt-2 meta-muted">g++ -O2 -std=gnu++17 -static，禁用网络与额外进程</p>
          </div>

          <!-- 题解 -->
        <div v-else-if="tab === 'solutions' && !problem.inContest" class="p-2">
            <ul class="divide-y divide-ink-100">
              <li v-for="s in solutions" :key="s.id" class="p-4 hover:bg-ink-50/70">
                <router-link :to="`/discuss/${s.id}`" class="item-title hover:text-brand-700">
                  {{ s.title }}
                </router-link>
                <div class="mt-1 flex items-center gap-3 text-xs text-ink-400">
                  <span v-if="s.status && s.status !== 'approved'" class="chip !bg-amber-50 !text-amber-700 !text-[10px]">
                    {{ s.status === 'pending' ? '审核中' : '未通过' }}
                  </span>
                  <span>{{ s.authorName }}</span>
                  <span>👍 {{ s.likeCount }}</span>
                  <span>{{ fromNow(s.createdAt) }}</span>
                </div>
              </li>
              <li v-if="!solutions.length" class="py-8 text-center text-[13px] text-ink-400">还没有题解，来写第一篇</li>
            </ul>
            <div class="p-4">
              <router-link :to="{ path: '/discuss/new', query: { problemId: problem.id, type: 'solution' } }" class="btn btn-ghost btn-sm">
                写题解
              </router-link>
            </div>
          </div>

          <!-- 提交记录 -->
          <div v-else class="p-2">
            <table class="table-base">
              <thead>
                <tr>
                  <th class="!w-[88px]">状态</th>
                  <th class="!w-[104px]">语言</th>
                  <th class="!w-20 text-right">用时</th>
                  <th class="!w-20 text-right">内存</th>
                  <th class="!w-32">提交者</th>
                  <th class="!w-[132px] text-right">提交时间</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="s in mySubmissions" :key="s.id">
                  <td><router-link :to="`/submissions/${s.id}`"><VerdictBadge :verdict="s.verdict" size="sm" /></router-link></td>
                  <td class="text-[12px] text-ink-600">{{ s.language }}</td>
                  <td class="table-num text-[12px] text-ink-500">{{ fmtTime(s.timeUsedMs) }}</td>
                  <td class="table-num text-[12px] text-ink-500">{{ fmtMemory(s.memoryUsedKb) }}</td>
                  <td class="text-[12px] text-ink-600">{{ s.nickname }}</td>
                  <td class="table-num text-[12px] text-ink-400">{{ fmtDate(s.createdAt) }}</td>
                </tr>
                <tr v-if="!mySubmissions.length">
                  <td colspan="6" class="py-8 text-center text-[13px] text-ink-400">暂无提交记录</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- 侧栏 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <div class="card">
            <div class="panel-head"><span class="panel-title">提交</span></div>
            <div class="p-3">
              <button class="btn btn-primary w-full" @click="goSubmit">提交代码</button>
              <div class="mt-3 space-y-1.5 meta">
                <div class="flex justify-between"><span>通过率</span><span class="font-mono tabular-nums text-ink-700">{{ acceptRate }}</span></div>
                <div class="flex justify-between"><span>提交 / 通过</span><span class="font-mono tabular-nums text-ink-700">{{ stats?.submitCount }} / {{ stats?.acceptCount }}</span></div>
                <div class="flex justify-between"><span>平均用时</span><span class="font-mono tabular-nums text-ink-700">{{ stats?.avgTimeMs }} ms</span></div>
              </div>
            </div>
          </div>

          <div class="card">
            <div class="panel-head"><span class="panel-title">标签</span></div>
            <div class="p-3 flex flex-wrap gap-1.5">
              <TagChip v-for="t in problem.tags" :key="t.id" :name="t.name" />
              <span v-if="!(problem.tags || []).length" class="text-[12px] text-ink-400">还没有标签</span>
            </div>
          </div>

          <div class="card">
            <div class="panel-head"><span class="panel-title">评测状态</span></div>
            <div class="p-3">
              <div v-for="(count, v) in stats?.verdictCount || {}" :key="v" class="flex items-center justify-between py-1">
                <VerdictBadge :verdict="String(v)" size="sm" />
                <span class="font-mono tabular-nums text-[12px] text-ink-500">{{ count }}</span>
              </div>
              <p v-if="!stats?.verdictCount || !Object.keys(stats.verdictCount).length" class="text-[12px] text-ink-400">暂无数据</p>
            </div>
          </div>
        </aside>
      </div>
    </template>

    <div v-else class="card card-pad text-center py-16 text-sm text-ink-400">加载中…</div>
  </div>
</template>
