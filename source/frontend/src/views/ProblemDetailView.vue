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
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import DataTable from '@/components/common/DataTable.vue'
import CardList from '@/components/common/CardList.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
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

// 提交记录表格列（仅展示用）
const recordColumns = [
  { key: 'verdict', label: '状态', width: '96px' },
  { key: 'language', label: '语言', width: '104px' },
  { key: 'timeUsedMs', label: '用时', width: '104px', align: 'right', mono: true },
  { key: 'memoryUsedKb', label: '内存', width: '112px', align: 'right', mono: true },
  { key: 'nickname', label: '提交者', width: '160px' },
  { key: 'createdAt', label: '提交时间', width: '168px', align: 'right', nowrap: true }
] as const
</script>

<template>
  <div class="page-wrap">
    <!-- 题目不存在 / 比赛未开放 -->
    <div v-if="notFound" class="card">
      <EmptyState v-if="lockMsg" icon="lock" :title="lockMsg">
        <router-link to="/contests" class="btn btn-primary btn-sm">去比赛页报名</router-link>
        <router-link to="/problems" class="btn btn-ghost btn-sm">返回题库</router-link>
      </EmptyState>
      <EmptyState v-else icon="search" title="题目不存在或暂不可见">
        <router-link to="/problems" class="btn btn-ghost btn-sm">返回题库</router-link>
      </EmptyState>
    </div>

    <template v-else-if="problem">
      <PageHeader :title="problem.title" :tag="problem.displayId">
        <template #title-extra>
          <DifficultyBadge :value="problem.difficulty" />
          <span v-if="problem.judgeMode === 'spj'" class="badge badge-violet">SPJ</span>
          <span v-if="problem.myStatus === 'solved'" class="badge badge-green">已通过</span>
        </template>
        <template #actions>
          <button
            class="btn btn-ghost btn-sm"
            :class="problem.myFavorite ? '!text-amber-600 !border-amber-300' : ''"
            :disabled="favLoading"
            @click="toggleFavorite"
          >
            {{ problem.myFavorite ? '★ 已收藏' : '☆ 收藏' }}
          </button>
          <router-link v-if="canEdit" :to="editLink" class="btn btn-ghost btn-sm">编辑题目</router-link>
          <button v-if="!problem.inContest" class="btn btn-ghost btn-sm" @click="tab = 'solutions'">查看题解</button>
          <button class="btn btn-primary btn-sm" @click="goSubmit">提交代码</button>
        </template>
      </PageHeader>

      <!-- 顶部指标：等宽数字 -->
      <div class="flex flex-wrap items-center gap-x-5 gap-y-1 mb-4 meta">
        <span>时间限制 <b class="num text-ink-800">{{ problem.timeLimitMs }}</b> ms</span>
        <span>内存限制 <b class="num text-ink-800">{{ problem.memoryLimitMb }}</b> MB</span>
        <span>通过率 <b class="num text-ink-800">{{ acceptRate }}</b></span>
        <span><b class="num text-ink-800">{{ problem.caseCount }}</b> 个测试点</span>
      </div>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 左：题面 / 提交 / 题解 / 记录 -->
        <div class="card overflow-hidden min-w-0">
          <div class="flex items-center gap-1 px-3 border-b border-ink-100 overflow-x-auto">
            <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'statement' }" @click="tab = 'statement'">题目描述</button>
            <button class="tab whitespace-nowrap" :class="{ 'tab-active': tab === 'submit' }" @click="goSubmit">提交代码</button>
            <button
              v-if="!problem.inContest"
              class="tab whitespace-nowrap"
              :class="{ 'tab-active': tab === 'solutions' }"
              @click="tab = 'solutions'"
            >
              题解 <span class="num text-ink-400">{{ solutions.length }}</span>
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
                <div class="rounded-xl border border-ink-200 overflow-hidden">
                  <div class="flex items-center justify-between px-3 py-1.5 bg-ink-50 text-[12px] text-ink-500">
                    <span class="num">输入 #{{ i + 1 }}</span>
                    <button class="hover:text-brand-600 transition-colors duration-150" @click="copy(s.input)">复制</button>
                  </div>
                  <pre class="p-3 text-[12px] font-mono text-ink-700 whitespace-pre-wrap leading-6">{{ s.input }}</pre>
                </div>
                <div class="rounded-xl border border-ink-200 overflow-hidden">
                  <div class="flex items-center justify-between px-3 py-1.5 bg-ink-50 text-[12px] text-ink-500">
                    <span class="num">输出 #{{ i + 1 }}</span>
                    <button class="hover:text-brand-600 transition-colors duration-150" @click="copy(s.output)">复制</button>
                  </div>
                  <pre class="p-3 text-[12px] font-mono text-ink-700 whitespace-pre-wrap leading-6">{{ s.output }}</pre>
                </div>
                <MarkdownView
                  v-if="s.explanation"
                  :content="s.explanation"
                  class="md:col-span-2 text-[13px] text-ink-500 leading-6"
                />
              </div>
            </div>

            <div v-if="problem.hint" class="mt-6 rounded-xl bg-accent-50 border border-accent-200 p-4">
              <h3 class="text-[13px] font-semibold text-accent-700 mb-1">提示</h3>
              <MarkdownView :content="problem.hint" />
            </div>
          </div>

          <!-- 提交 -->
          <div v-else-if="tab === 'submit'" id="submit-panel" class="p-5 scroll-mt-16">
            <div class="flex items-center justify-between gap-2 mb-3">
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
          <div v-else-if="tab === 'solutions' && !problem.inContest">
            <CardList
              :items="solutions"
              :to="(s) => '/discuss/' + s.id"
              empty-icon="chat"
              empty-title="还没有题解，来写第一篇"
            >
              <template #title="{ item }">
                <span class="item-title truncate hover:text-brand-700">{{ item.title }}</span>
              </template>
              <template #meta="{ item }">
                <span>{{ item.authorName }}</span>
                <span class="inline-flex items-center gap-1"><AppIcon name="like" size="w-3 h-3" />{{ item.likeCount }}</span>
                <span>{{ fromNow(item.createdAt) }}</span>
                <span v-if="item.status && item.status !== 'approved'" class="chip !bg-accent-50 !text-accent-700">
                  {{ item.status === 'pending' ? '审核中' : '未通过' }}
                </span>
              </template>
            </CardList>
            <div class="px-4 py-3 border-t border-ink-100">
              <router-link
                :to="{ path: '/discuss/new', query: { problemId: problem.id, type: 'solution' } }"
                class="btn btn-ghost btn-sm"
              >
                写题解
              </router-link>
            </div>
          </div>

          <!-- 提交记录 -->
          <div v-else>
            <DataTable :columns="recordColumns" :rows="mySubmissions">
              <template #cell-verdict="{ row }">
                <router-link :to="'/submissions/' + row.id"><VerdictBadge :verdict="row.verdict" size="sm" /></router-link>
              </template>
              <template #cell-timeUsedMs="{ row }">
                <span class="num text-ink-500">{{ fmtTime(row.timeUsedMs) }}</span>
              </template>
              <template #cell-memoryUsedKb="{ row }">
                <span class="num text-ink-500">{{ fmtMemory(row.memoryUsedKb) }}</span>
              </template>
              <template #cell-createdAt="{ row }">
                <span class="table-time">{{ fmtDate(row.createdAt) }}</span>
              </template>
              <template #empty>
                <EmptyState icon="inbox" title="暂无提交记录" compact />
              </template>
            </DataTable>
          </div>
        </div>

        <!-- 右：信息栏 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="提交">
            <button class="btn btn-primary btn-block" @click="goSubmit">提交代码</button>
            <div class="mt-3 space-y-1.5 meta">
              <div class="flex justify-between gap-2"><span>通过率</span><span class="num text-ink-700">{{ acceptRate }}</span></div>
              <div class="flex justify-between gap-2"><span>提交 / 通过</span><span class="num text-ink-700">{{ stats?.submitCount }} / {{ stats?.acceptCount }}</span></div>
              <div class="flex justify-between gap-2"><span>平均用时</span><span class="num text-ink-700">{{ stats?.avgTimeMs }} ms</span></div>
            </div>
          </SectionCard>

          <SectionCard title="标签">
            <div class="flex flex-wrap gap-1.5">
              <TagChip v-for="t in problem.tags" :key="t.id" :name="t.name" />
              <span v-if="!(problem.tags || []).length" class="text-[12px] text-ink-400">还没有标签</span>
            </div>
          </SectionCard>

          <SectionCard title="评测状态">
            <div class="space-y-1">
              <div
                v-for="(count, v) in stats?.verdictCount || {}"
                :key="v"
                class="flex items-center justify-between py-1"
              >
                <VerdictBadge :verdict="String(v)" size="sm" />
                <span class="num text-[12px] text-ink-500">{{ count }}</span>
              </div>
              <p v-if="!stats?.verdictCount || !Object.keys(stats.verdictCount).length" class="text-[12px] text-ink-400">暂无数据</p>
            </div>
          </SectionCard>
        </aside>
      </div>
    </template>

    <div v-else class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>
  </div>
</template>
