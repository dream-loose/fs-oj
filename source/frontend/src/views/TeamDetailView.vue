<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { teamApi } from '@/api/team'
import { trainingApi } from '@/api/training'
import { problemApi } from '@/api/problem'
import { contestRequestApi } from '@/api/contestRequest'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import type { Contest, Problem, TeamAssignmentDetail, TeamDetail, TrainingList } from '@/types'
import { DIFFICULTIES } from '@/utils/difficulty'
import { fmtDate, fmtShortDate } from '@/utils/format'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()
const auth = useAuthStore()

const id = computed(() => String(route.params.id || ''))
const data = ref<TeamDetail | null>(null)
const loading = ref(true)
const error = ref('')
type TabKey = 'assign' | 'members' | 'problems' | 'training' | 'contests'
const TAB_KEYS: TabKey[] = ['assign', 'members', 'problems', 'training', 'contests']
const tab = ref<TabKey>(TAB_KEYS.includes(route.query.tab as TabKey) ? (route.query.tab as TabKey) : 'assign')
watch(
  () => route.query.tab,
  (q) => {
    if (TAB_KEYS.includes(q as TabKey)) tab.value = q as TabKey
  }
)

// 团队私有的题目 / 题单 / 比赛，切到对应页签时懒加载
const teamProblems = ref<Problem[]>([])
const teamTrainings = ref<TrainingList[]>([])
const teamContests = ref<Contest[]>([])
const tabLoading = ref(false)

const canManage = computed(() => ['owner', 'admin'].includes(data.value?.team.myRole || ''))
const isOwner = computed(() => data.value?.team.myRole === 'owner')

// 布置作业：可以选一套题单，也可以自己挑几道题
const showAssign = ref(false)
const trainings = ref<TrainingList[]>([])
const assignForm = ref({ trainingListId: 0, title: '', dueAt: '' })
const assignMode = ref<'list' | 'custom'>('list')
const pickedProblems = ref<Problem[]>([])
const pickKeyword = ref('')
const pickPool = ref<Problem[]>([])
const pickSearching = ref(false)

// 复制公共题进团队
const showCopy = ref(false)
const copyPool = ref<Problem[]>([])
const copyKeyword = ref('')

// 新建团队题单 / 比赛
const newTrainingTitle = ref('')
const newTrainingPublic = ref(false)
const showContest = ref(false)
const contestSaving = ref(false)
const contestForm = ref({
  title: '',
  rule: 'ACM',
  startTime: '',
  endTime: '',
  freezeMinutes: 30,
  problemIds: [] as number[],
  div: 3,
  description: ''
})

/** datetime-local 要本地时间，不能直接用 toISOString */
function localInput(d: Date) {
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function resetContestForm() {
  const now = Date.now()
  contestForm.value = {
    title: '',
    rule: 'ACM',
    startTime: localInput(new Date(now + 3600 * 1000)),
    endTime: localInput(new Date(now + 3 * 3600 * 1000)),
    freezeMinutes: 30,
    problemIds: [],
    div: 3,
    description: ''
  }
}
const contestPool = ref<Problem[]>([])

// 完成矩阵
const boardOpenId = ref<number | null>(null)
const board = ref<TeamAssignmentDetail | null>(null)
const boardLoading = ref(false)

const roleText: Record<string, string> = { owner: '团长', admin: '管理员', member: '成员' }

async function load() {
  loading.value = true
  error.value = ''
  try {
    data.value = await teamApi.detail(id.value)
    if (canManage.value) {
      // 布置作业时两种题单都能选：公共题单 + 本团队题单
      const [pub, mine] = await Promise.all([trainingApi.list(), teamApi.training(id.value)])
      // 团队题单可能已经公开、同时出现在广场里，按 id 去重
      const seen = new Set<number>()
      trainings.value = [...mine, ...pub].filter((t) => (seen.has(t.id) ? false : (seen.add(t.id), true)))
    }
    if (tab.value === 'problems') await loadTab('problems')
    if (tab.value === 'training') await loadTab('training')
    if (tab.value === 'contests') await loadTab('contests')
  } catch (e: any) {
    error.value = e?.message || '团队不存在'
  } finally {
    loading.value = false
  }
}
async function loadTab(t: string) {
  if (!data.value) return
  tabLoading.value = true
  try {
    if (t === 'problems') teamProblems.value = await teamApi.problems(id.value)
    if (t === 'training') teamTrainings.value = await teamApi.training(id.value)
    if (t === 'contests') teamContests.value = await teamApi.contests(id.value)
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    tabLoading.value = false
  }
}
watch(tab, (t) => loadTab(t))

async function searchPick() {
  pickSearching.value = true
  try {
    const res = await problemApi.list({ keyword: pickKeyword.value.trim(), pageSize: 30 })
    pickPool.value = res.list.filter((p) => !pickedProblems.value.some((x) => x.id === p.id))
  } finally {
    pickSearching.value = false
  }
}

function togglePick(p: Problem) {
  if (pickedProblems.value.some((x) => x.id === p.id)) {
    pickedProblems.value = pickedProblems.value.filter((x) => x.id !== p.id)
  } else {
    pickedProblems.value.push(p)
  }
  pickPool.value = pickPool.value.filter((x) => x.id !== p.id)
}

async function searchCopy() {
  const res = await problemApi.list({ keyword: copyKeyword.value.trim(), pageSize: 20 })
  copyPool.value = res.list
}

async function doCopy(pid: number) {
  try {
    const p = await teamApi.copyProblem(id.value, pid)
    ui.toast(`已复制成 ${p.displayId}`, 'success')
    showCopy.value = false
    await loadTab('problems')
  } catch (e: any) {
    ui.toast(e?.message || '复制失败', 'error')
  }
}

async function removeProblem(p: Problem) {
  if (!window.confirm(`删除 ${p.displayId}「${p.title}」？测试点一起删掉。`)) return
  try {
    await teamApi.deleteProblem(id.value, p.id)
    ui.toast('已删除', 'success')
    await loadTab('problems')
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}

async function createTraining() {
  const title = newTrainingTitle.value.trim()
  if (!title) return ui.toast('给题单起个名字', 'error')
  try {
    await teamApi.createTraining(id.value, { title, isPublic: newTrainingPublic.value })
    newTrainingTitle.value = ''
    ui.toast(
      newTrainingPublic.value ? '题单已建并公开，题单广场里的人都能看到' : '题单已建（仅团队可见），点「编辑题目」往里加题',
      'success'
    )
    await loadTab('training')
  } catch (e: any) {
    ui.toast(e?.message || '创建失败', 'error')
  }
}

async function toggleTrainingPublic(t: TrainingList) {
  const next = !t.isPublic
  try {
    await teamApi.updateTraining(id.value, t.id, {
      title: t.title,
      intro: t.intro,
      accent: t.accent,
      sort: t.sort,
      isPublic: next
    })
    ui.toast(next ? '已公开，题单广场可见' : '已改为仅团队可见', 'success')
    await loadTab('training')
  } catch (e: any) {
    ui.toast(e?.message || '修改失败', 'error')
  }
}

async function removeTraining(t: TrainingList) {
  if (!window.confirm(`删除题单「${t.title}」？`)) return
  await teamApi.deleteTraining(id.value, t.id)
  ui.toast('已删除', 'success')
  await loadTab('training')
}

async function openContestPanel() {
  showContest.value = !showContest.value
  if (!showContest.value) return
  resetContestForm()
  if (!teamProblems.value.length) await loadTab('problems')
}

async function createContest() {
  const f = contestForm.value
  if (!f.title.trim()) return ui.toast('填比赛名称', 'error')
  if (!f.startTime || !f.endTime) return ui.toast('选开始和结束时间', 'error')
  if (new Date(f.endTime) <= new Date(f.startTime)) return ui.toast('结束时间要晚于开始时间', 'error')
  if (!f.problemIds.length) return ui.toast('至少选一道题', 'error')
  contestSaving.value = true
  try {
    await teamApi.createContest(id.value, {
      title: f.title.trim(),
      rule: f.rule,
      startTime: new Date(f.startTime).toISOString(),
      endTime: new Date(f.endTime).toISOString(),
      freezeMinutes: Number(f.freezeMinutes) || 0,
      description: f.description,
      problemIds: f.problemIds,
      div: f.div
    })
    ui.toast('比赛已创建', 'success')
    showContest.value = false
    resetContestForm()
    await loadTab('contests')
  } catch (e: any) {
    ui.toast(e?.message || '创建失败', 'error')
  } finally {
    contestSaving.value = false
  }
}

/* ---- 申请公开 Rated 赛（团队赛 → 转为公开赛 → 管理员审核） ---- */
const reqTarget = ref<Contest | null>(null)
const reqNote = ref('')
const reqDiv = ref(3)
const reqSaving = ref(false)

function openRequest(ct: Contest) {
  reqTarget.value = ct
  reqNote.value = ''
  reqDiv.value = ct.div || 3
}
async function submitRequest() {
  const ct = reqTarget.value
  if (!ct) return
  if (reqNote.value.trim().length < 10) return ui.toast('写点说明：题数、难度定位、题目来源（至少 10 个字）', 'error')
  reqSaving.value = true
  try {
    await contestRequestApi.submit(ct.id, { note: reqNote.value.trim(), div: reqDiv.value })
    ui.toast('已提交审核，等管理员处理', 'success')
    reqTarget.value = null
    await loadTab('contests')
  } catch (e: any) {
    ui.toast(e?.message || '提交失败', 'error')
  } finally {
    reqSaving.value = false
  }
}

async function removeContest(ct: Contest) {
  if (!window.confirm(`删除比赛「${ct.title}」？`)) return
  await teamApi.deleteContest(id.value, ct.id)
  ui.toast('已删除', 'success')
  await loadTab('contests')
}

function diffName(d: number) {
  return DIFFICULTIES.find((x) => x.value === d)?.name || `难度 ${d}`
}

load()
watch(id, () => {
  boardOpenId.value = null
  board.value = null
  teamProblems.value = []
  teamTrainings.value = []
  teamContests.value = []
  load()
})

async function copyCode() {
  const code = data.value?.team.inviteCode
  if (!code) return
  try {
    await navigator.clipboard.writeText(code)
    ui.toast('邀请码已复制', 'success')
  } catch {
    ui.toast(`邀请码：${code}`, 'info')
  }
}

async function createAssign() {
  if (assignMode.value === 'list' && !assignForm.value.trainingListId) return ui.toast('选一个题单', 'error')
  if (assignMode.value === 'custom' && !pickedProblems.value.length) return ui.toast('至少挑一道题', 'error')
  try {
    await teamApi.assign(id.value, {
      trainingListId: assignMode.value === 'list' ? Number(assignForm.value.trainingListId) : 0,
      problemIds: assignMode.value === 'custom' ? pickedProblems.value.map((p) => p.id) : undefined,
      title: assignForm.value.title.trim(),
      dueAt: assignForm.value.dueAt || ''
    })
    ui.toast('已布置给团队', 'success')
    showAssign.value = false
    assignForm.value = { trainingListId: 0, title: '', dueAt: '' }
    pickedProblems.value = []
    pickPool.value = []
    load()
  } catch (e: any) {
    ui.toast(e?.message || '布置失败', 'error')
  }
}

async function removeAssign(aid: number) {
  if (!window.confirm('删除这份作业？成员进度不受影响。')) return
  await teamApi.removeAssignment(id.value, aid)
  ui.toast('已删除', 'success')
  if (boardOpenId.value === aid) board.value = null
  load()
}

async function openBoard(aid: number) {
  if (boardOpenId.value === aid) {
    boardOpenId.value = null
    board.value = null
    return
  }
  boardOpenId.value = aid
  boardLoading.value = true
  try {
    board.value = await teamApi.assignmentDetail(id.value, aid)
  } catch (e: any) {
    ui.toast(e?.message || '读取失败', 'error')
  } finally {
    boardLoading.value = false
  }
}

async function setRole(uid: number, role: 'admin' | 'member') {
  await teamApi.setMemberRole(id.value, uid, role)
  ui.toast('已调整', 'success')
  load()
}

async function removeMember(uid: number, name: string) {
  if (!window.confirm(`把 ${name} 移出团队？`)) return
  try {
    await teamApi.removeMember(id.value, uid)
    ui.toast('已移出', 'success')
    load()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

async function leave() {
  if (!window.confirm('退出这个团队？')) return
  try {
    await teamApi.leave(id.value)
    ui.toast('已退出', 'success')
    router.push('/teams')
  } catch (e: any) {
    ui.toast(e?.message || '退出失败', 'error')
  }
}

async function dissolve() {
  if (!window.confirm('解散团队会同时删除团队里的作业安排，确定？')) return
  try {
    await teamApi.remove(id.value)
    ui.toast('团队已解散', 'success')
    router.push('/teams')
  } catch (e: any) {
    ui.toast(e?.message || '解散失败', 'error')
  }
}

function cellClass(s: string) {
  if (s === 'solved') return 'bg-brand-500 text-white'
  if (s === 'attempted') return 'bg-amber-200 text-amber-800'
  return 'bg-ink-100 text-ink-300'
}

function dueTone(due: string) {
  if (!due) return 'text-ink-400'
  const t = new Date(due).getTime()
  if (Number.isNaN(t)) return 'text-ink-400'
  return t < Date.now() ? 'text-rose-500' : 'text-ink-400'
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="text-[12px] text-ink-400 flex items-center gap-1.5">
      <router-link to="/teams" class="hover:text-brand-700">团队</router-link>
      <span>/</span>
      <span class="text-ink-600">{{ data?.team.name || id }}</span>
    </div>

    <div v-if="loading" class="card p-10 mt-3 text-center text-[13px] text-ink-400">加载中…</div>
    <div v-else-if="error || !data" class="card p-10 mt-3 text-center text-[13px] text-ink-400">
      {{ error || '团队不存在' }}，回<router-link to="/teams" class="text-brand-700 hover:underline">团队列表</router-link>看看。
    </div>

    <template v-else>
      <div class="mt-2 flex flex-wrap items-start justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-lg font-semibold text-ink-900 flex items-center gap-2">
            {{ data.team.name }}
            <span class="chip !bg-brand-50 !text-brand-700">{{ roleText[data.team.myRole] || '访客' }}</span>
          </h1>
          <p class="mt-1 text-xs text-ink-500">{{ data.team.intro || '（暂无介绍）' }}</p>
          <p class="mt-1 text-[11.5px] text-ink-400">
            {{ data.members.length }} 人 · {{ data.assignments.length }} 份作业 · 创建于 {{ fmtShortDate(data.team.createdAt) }}
          </p>
        </div>
        <div class="flex items-center gap-2 flex-wrap">
          <button v-if="data.team.inviteCode" class="btn btn-ghost btn-sm font-mono tracking-[0.12em]" @click="copyCode">
            邀请码 {{ data.team.inviteCode }} · 复制
          </button>
          <button v-if="canManage" class="btn btn-primary btn-sm" @click="showAssign = !showAssign">布置作业</button>
          <button v-if="!isOwner" class="btn btn-ghost btn-sm" @click="leave">退出团队</button>
          <button v-else class="btn btn-danger btn-sm" @click="dissolve">解散团队</button>
        </div>
      </div>

      <div v-if="showAssign && canManage" class="card card-pad mt-3 space-y-2.5">
        <div class="flex items-center gap-1.5 flex-wrap">
          <button class="btn btn-sm" :class="assignMode === 'list' ? 'btn-primary' : 'btn-ghost'" @click="assignMode = 'list'">
            按题单布置
          </button>
          <button class="btn btn-sm" :class="assignMode === 'custom' ? 'btn-primary' : 'btn-ghost'" @click="assignMode = 'custom'">
            自己挑题目
          </button>
          <span class="text-[11px] text-ink-400 ml-1">
            {{ assignMode === 'list' ? '整套题一起布置，题单以后改了作业也跟着变' : '只挑其中几道，组成一份一次性作业' }}
          </span>
        </div>

        <div v-if="assignMode === 'list'" class="grid sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_190px] gap-2">
          <select v-model.number="assignForm.trainingListId" class="select">
            <option :value="0">选择题单…</option>
            <option v-for="t in trainings" :key="t.id" :value="t.id">{{ t.title }}（{{ t.total }} 题）</option>
          </select>
          <input v-model="assignForm.title" class="input" placeholder="作业标题（留空用题单名）" />
          <input v-model="assignForm.dueAt" type="datetime-local" class="input" />
        </div>

        <div v-else class="space-y-2">
          <div class="grid sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_190px] gap-2">
            <div class="flex gap-2">
              <input v-model="pickKeyword" class="input" placeholder="搜题号或标题，回车搜" @keyup.enter="searchPick" />
              <button class="btn btn-ghost btn-sm shrink-0" :disabled="pickSearching" @click="searchPick">搜索</button>
            </div>
            <input v-model="assignForm.title" class="input" placeholder="作业标题（留空叫「自选作业」）" />
            <input v-model="assignForm.dueAt" type="datetime-local" class="input" />
          </div>

          <div v-if="pickedProblems.length" class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] text-ink-400">已选 {{ pickedProblems.length }} 题：</span>
            <button
              v-for="p in pickedProblems"
              :key="p.id"
              class="chip !bg-brand-50 !text-brand-700 hover:!bg-rose-50 hover:!text-rose-600"
              :title="'点一下移除 ' + p.title"
              @click="togglePick(p)"
            >{{ p.displayId }} ✕</button>
          </div>

          <div v-if="pickPool.length" class="max-h-44 overflow-y-auto border border-ink-100 rounded-sm divide-y divide-ink-50 bg-white">
            <button
              v-for="p in pickPool"
              :key="p.id"
              class="w-full text-left px-2.5 py-1.5 text-[12px] hover:bg-brand-50/60 flex items-center gap-2"
              @click="togglePick(p)"
            >
              <span class="font-mono text-ink-400 shrink-0">{{ p.displayId }}</span>
              <span class="text-ink-800 truncate">{{ p.title }}</span>
              <span v-if="p.ownerTeamId" class="chip !text-[10px] !py-0 !px-1 !bg-brand-50 !text-brand-700 shrink-0">私有</span>
              <span class="ml-auto text-[10.5px] text-ink-400 shrink-0">{{ diffName(p.difficulty) }}</span>
            </button>
          </div>
          <p v-else class="text-[11.5px] text-ink-400">
            {{ pickSearching ? '搜索中…' : '搜一下题号或标题，把要布置的题一条条点进去' }}
          </p>
        </div>

        <div class="flex items-center justify-end gap-2">
          <span class="text-[11px] text-ink-400 mr-auto">成员在「团队」页能看到这份作业，点进去逐题刷</span>
          <button class="btn btn-primary btn-sm" @click="createAssign">布置</button>
        </div>
      </div>

      <div class="mt-4 flex items-center gap-1 border-b border-ink-200 overflow-x-auto">
        <button
          class="px-3 py-2 text-[13px] border-b-2 -mb-px whitespace-nowrap"
          :class="tab === 'assign' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500'"
          @click="tab = 'assign'"
        >作业（{{ data.assignments.length }}）</button>
        <button
          class="px-3 py-2 text-[13px] border-b-2 -mb-px whitespace-nowrap"
          :class="tab === 'members' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500'"
          @click="tab = 'members'"
        >成员（{{ data.members.length }}）</button>
        <button
          class="px-3 py-2 text-[13px] border-b-2 -mb-px whitespace-nowrap"
          :class="tab === 'problems' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500'"
          @click="tab = 'problems'"
        >团队题库</button>
        <button
          class="px-3 py-2 text-[13px] border-b-2 -mb-px whitespace-nowrap"
          :class="tab === 'training' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500'"
          @click="tab = 'training'"
        >团队题单</button>
        <button
          class="px-3 py-2 text-[13px] border-b-2 -mb-px whitespace-nowrap"
          :class="tab === 'contests' ? 'border-brand-600 text-brand-700 font-medium' : 'border-transparent text-ink-500'"
          @click="tab = 'contests'"
        >团队比赛</button>
      </div>

      <!-- 作业 -->
      <div v-if="tab === 'assign'" class="mt-3 space-y-3">
        <div v-if="!data.assignments.length" class="card p-10 text-center text-[13px] text-ink-400">
          还没有作业{{ canManage ? '，点右上角「布置作业」从题单里选一套' : '' }}
        </div>

        <div v-for="a in data.assignments" :key="a.id" class="card">
          <div class="p-3.5 flex flex-wrap items-start gap-3">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 flex-wrap">
                <p class="text-[14px] font-medium text-ink-800">{{ a.title }}</p>
                <router-link v-if="a.trainingSlug" :to="`/training/${a.trainingSlug}`" class="chip hover:!text-brand-700">
                  题单 {{ a.trainingSlug }}
                </router-link>
                <span class="chip">{{ a.problemCount }} 题</span>
                <span v-if="a.dueAt" class="text-[11.5px]" :class="dueTone(a.dueAt)">截止 {{ fmtDate(a.dueAt) }}</span>
              </div>
              <div class="mt-2 flex items-center gap-2">
                <div class="h-1.5 w-40 rounded-sm bg-ink-100 overflow-hidden">
                  <div class="h-full bg-brand-500" :style="{ width: (a.finished / Math.max(1, data.members.length)) * 100 + '%' }"></div>
                </div>
                <span class="text-[11.5px] text-ink-400 tabular-nums">{{ a.finished }}/{{ data.members.length }} 人全过</span>
              </div>
            </div>
            <div class="flex items-center gap-1.5">
              <button class="btn btn-ghost btn-sm" @click="openBoard(a.id)">
                {{ boardOpenId === a.id ? '收起完成情况' : '看完成情况' }}
              </button>
              <button v-if="canManage" class="btn btn-danger btn-sm" @click="removeAssign(a.id)">删除</button>
            </div>
          </div>

          <div v-if="boardOpenId === a.id" class="border-t border-ink-100 bg-ink-50/40 p-3 overflow-x-auto">
            <p v-if="boardLoading" class="text-[12px] text-ink-400">加载中…</p>
            <table v-else-if="board" class="table-base !bg-white min-w-[520px]">
              <thead>
                <tr>
                  <th class="w-44">成员</th>
                  <th
                    v-for="p in board.problems"
                    :key="p.problemId"
                    class="text-center w-20"
                    :title="`${p.displayId} ${p.title}`"
                  >
                    <router-link :to="`/problems/${p.displayId}`" class="font-mono text-[11px] hover:text-brand-700">{{ p.displayId }}</router-link>
                  </th>
                  <th class="w-16 text-center">进度</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in board.rows" :key="r.userId">
                  <td>
                    <router-link :to="`/u/${r.username}`" class="text-[12.5px] text-ink-800 hover:text-brand-700">
                      {{ r.nickname || r.username }}
                    </router-link>
                    <span v-if="r.userId === auth.user?.id" class="ml-1 chip !bg-brand-50 !text-brand-700">我</span>
                  </td>
                  <td v-for="(c, i) in r.cells" :key="i" class="text-center">
                    <span class="inline-grid place-items-center w-5 h-5 rounded-sm text-[11px]" :class="cellClass(c.status)">
                      {{ c.status === 'solved' ? '✓' : c.status === 'attempted' ? '·' : '' }}
                    </span>
                  </td>
                  <td class="text-center text-[12px] tabular-nums text-ink-500">{{ r.solved }}/{{ board.problems.length }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- 成员 -->
      <div v-else-if="tab === 'members'" class="card mt-3 overflow-hidden">
        <table class="table-base">
          <thead>
            <tr>
              <th>成员</th>
              <th class="w-24">角色</th>
              <th class="w-24 text-center">已过题数</th>
              <th class="w-32">加入时间</th>
              <th class="w-40 text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in data.members" :key="m.userId">
              <td>
                <router-link :to="`/u/${m.username}`" class="flex items-center gap-2 hover:text-brand-700">
                  <img
                    v-if="m.avatarUrl"
                    :src="m.avatarUrl"
                    class="w-6 h-6 rounded-sm object-cover"
                    alt=""
                  />
                  <span v-else class="w-6 h-6 rounded-sm bg-ink-100 grid place-items-center text-[11px] text-ink-500">
                    {{ (m.nickname || m.username).slice(0, 1) }}
                  </span>
                  <span class="text-[12.5px] text-ink-800">{{ m.nickname || m.username }}</span>
                  <span class="text-[11px] text-ink-400">@{{ m.username }}</span>
                </router-link>
              </td>
              <td>
                <span class="chip" :class="m.role === 'member' ? '' : '!bg-brand-50 !text-brand-700'">{{ roleText[m.role] }}</span>
              </td>
              <td class="text-center text-[12px] tabular-nums text-ink-600">{{ m.solvedCount }}</td>
              <td class="text-[11.5px] text-ink-400">{{ fmtShortDate(m.joinedAt) }}</td>
              <td class="text-right">
                <div v-if="isOwner && m.role !== 'owner'" class="inline-flex gap-1">
                  <button
                    v-if="m.role === 'member'"
                    class="btn btn-ghost btn-sm !h-7 !px-2"
                    @click="setRole(m.userId, 'admin')"
                  >设为管理员</button>
                  <button v-else class="btn btn-ghost btn-sm !h-7 !px-2" @click="setRole(m.userId, 'member')">降为成员</button>
                  <button class="btn btn-danger btn-sm !h-7 !px-2" @click="removeMember(m.userId, m.nickname || m.username)">移出</button>
                </div>
                <span v-else class="text-[11px] text-ink-300">—</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 团队题库 -->
      <div v-else-if="tab === 'problems'" class="mt-3 space-y-3">
        <div class="card card-pad flex flex-wrap items-center gap-2">
          <p class="text-[13px] font-medium text-ink-800">团队题库</p>
          <span class="chip">{{ teamProblems.length }} 题</span>
          <span class="text-[11.5px] text-ink-400">私有题只有本团队成员能看到、能提交，不会出现在公共题库里</span>
          <div v-if="canManage" class="ml-auto flex gap-2">
            <button class="btn btn-ghost btn-sm" @click="showCopy = !showCopy; if (showCopy) searchCopy()">
              {{ showCopy ? '收起' : '复制公共题' }}
            </button>
            <router-link :to="`/teams/${id}/problem/new`" class="btn btn-primary btn-sm">新建题目</router-link>
          </div>
        </div>

        <div v-if="showCopy" class="card card-pad space-y-2">
          <div class="flex gap-2">
            <input v-model="copyKeyword" class="input flex-1" placeholder="搜一道公共题，复制一道再改（题面、标签、测试点一起复制）" @keyup.enter="searchCopy" />
            <button class="btn btn-ghost btn-sm" @click="searchCopy">搜索</button>
          </div>
          <div v-if="copyPool.length" class="max-h-56 overflow-y-auto border border-ink-100 rounded-sm divide-y divide-ink-50 bg-white">
            <div v-for="p in copyPool" :key="p.id" class="px-2.5 py-1.5 flex items-center gap-2 text-[12px]">
              <span class="font-mono text-ink-400">{{ p.displayId }}</span>
              <span class="text-ink-800 truncate">{{ p.title }}</span>
              <span class="text-[10.5px] text-ink-400">{{ diffName(p.difficulty) }} · {{ p.caseCount }} 点</span>
              <button class="btn btn-ghost btn-sm !h-7 !px-2 ml-auto" @click="doCopy(p.id)">复制</button>
            </div>
          </div>
          <p v-else class="text-[11.5px] text-ink-400">回车搜一下，比如搜「A+B」</p>
        </div>

        <div class="card overflow-hidden">
          <table v-if="teamProblems.length" class="table-base">
            <thead>
              <tr>
                <th class="w-24">编号</th>
                <th>标题</th>
                <th class="w-20">难度</th>
                <th class="w-20 text-center">测试点</th>
                <th class="w-20 text-center">提交</th>
                <th class="w-56 text-right">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in teamProblems" :key="p.id">
                <td class="font-mono text-[12px]">
                  <router-link :to="`/problems/${p.displayId}`" class="text-ink-500 hover:text-brand-700">{{ p.displayId }}</router-link>
                </td>
                <td class="text-[12.5px] text-ink-800">{{ p.title }}</td>
                <td class="text-[11.5px] text-ink-500">{{ diffName(p.difficulty) }}</td>
                <td class="text-center text-[12px] tabular-nums" :class="p.caseCount ? 'text-ink-600' : 'text-rose-500'">
                  {{ p.caseCount || '未上传' }}
                </td>
                <td class="text-center text-[12px] tabular-nums text-ink-500">{{ p.submitCount }}</td>
                <td class="text-right">
                  <div v-if="canManage" class="inline-flex gap-1">
                    <router-link :to="`/teams/${id}/problem/${p.id}/edit`" class="btn btn-ghost btn-sm !h-7 !px-2">编辑</router-link>
                    <router-link :to="`/teams/${id}/problem/${p.id}/testdata`" class="btn btn-ghost btn-sm !h-7 !px-2">测试点</router-link>
                    <button class="btn btn-danger btn-sm !h-7 !px-2" @click="removeProblem(p)">删除</button>
                  </div>
                  <span v-else class="text-[11px] text-ink-300">—</span>
                </td>
              </tr>
            </tbody>
          </table>
          <p v-else class="p-10 text-center text-[13px] text-ink-400">
            还没有私有题目{{ canManage ? '，点右上角「新建题目」，或者从公共题库复制一道来改' : '' }}
          </p>
        </div>
      </div>

      <!-- 团队题单 -->
      <div v-else-if="tab === 'training'" class="mt-3 space-y-3">
        <div v-if="canManage" class="card card-pad flex flex-wrap items-center gap-2">
          <input v-model="newTrainingTitle" class="input flex-1 min-w-[220px]" placeholder="新题单名字，例如「寒假集训第一周」" @keyup.enter="createTraining" />
          <div class="flex items-center gap-1 rounded-md border border-ink-200 p-0.5">
            <button
              type="button"
              class="btn btn-sm"
              :class="!newTrainingPublic ? 'btn-primary' : 'btn-ghost'"
              @click="newTrainingPublic = false"
            >仅团队可见</button>
            <button
              type="button"
              class="btn btn-sm"
              :class="newTrainingPublic ? 'btn-primary' : 'btn-ghost'"
              @click="newTrainingPublic = true"
            >公开</button>
          </div>
          <button class="btn btn-primary btn-sm" @click="createTraining">建题单</button>
          <span class="text-[11.5px] text-ink-400">
            {{ newTrainingPublic ? '公开：题单广场里谁都能看到（题目按各自可见性过滤）' : '仅团队可见：只有队员能看到' }}
          </span>
        </div>

        <div v-for="t in teamTrainings" :key="t.id" class="card p-3.5 flex flex-wrap items-center gap-3">
          <div class="min-w-0 flex-1">
            <p class="text-[14px] font-medium text-ink-800 flex items-center gap-2">
              {{ t.title }}
              <span
                class="chip !text-[10.5px]"
                :class="t.isPublic ? '!bg-brand-50 !text-brand-700' : '!bg-slate-100 !text-slate-600'"
              >{{ t.isPublic ? '公开' : '仅团队可见' }}</span>
            </p>
            <p class="text-[11.5px] text-ink-400 mt-0.5">
              {{ t.total }} 题 · 我已过 {{ t.solved }} 题{{ t.intro ? ' · ' + t.intro : '' }}
            </p>
            <div class="mt-2 h-1.5 w-40 rounded-sm bg-ink-100 overflow-hidden">
              <div class="h-full bg-brand-500" :style="{ width: (t.solved / Math.max(1, t.total)) * 100 + '%' }"></div>
            </div>
          </div>
          <div v-if="canManage" class="flex gap-1.5">
            <button class="btn btn-ghost btn-sm" @click="toggleTrainingPublic(t)">
              {{ t.isPublic ? '改为仅团队可见' : '公开到题单广场' }}
            </button>
            <router-link :to="`/teams/${id}/training/${t.id}`" class="btn btn-ghost btn-sm">编辑题目</router-link>
            <button class="btn btn-danger btn-sm" @click="removeTraining(t)">删除</button>
          </div>
        </div>
        <div v-if="!teamTrainings.length" class="card p-10 text-center text-[13px] text-ink-400">
          还没有团队题单{{ canManage ? '，上面输入个名字就能建' : '' }}
        </div>
      </div>

      <!-- 团队比赛 -->
      <div v-else-if="tab === 'contests'" class="mt-3 space-y-3">
        <div v-if="canManage" class="flex justify-end">
          <button class="btn btn-primary btn-sm" @click="openContestPanel">
            {{ showContest ? '收起' : '新建比赛' }}
          </button>
        </div>

        <div v-if="showContest && canManage" class="card card-pad space-y-3">
          <div class="grid sm:grid-cols-2 gap-3">
            <div>
              <label class="label">比赛名称</label>
              <input v-model="contestForm.title" class="input w-full" placeholder="例如：队内热身赛 #1" />
            </div>
            <div>
              <label class="label">赛制</label>
              <select v-model="contestForm.rule" class="select w-full">
                <option value="ACM">ACM（通过数 + 罚时）</option>
                <option value="OI">OI（取每题最高分）</option>
              </select>
            </div>
            <div>
              <label class="label">开始时间</label>
              <input v-model="contestForm.startTime" type="datetime-local" class="input w-full" />
            </div>
            <div>
              <label class="label">结束时间</label>
              <input v-model="contestForm.endTime" type="datetime-local" class="input w-full" />
            </div>
            <div>
              <label class="label">封榜时长（分钟）</label>
              <input v-model.number="contestForm.freezeMinutes" type="number" class="input w-full" />
            </div>
          </div>

          <div>
            <label class="label">比赛难度</label>
            <div class="inline-flex rounded-md border border-ink-200 overflow-hidden text-[12.5px]">
              <button
                v-for="d in [
                  { v: 1, t: 'Div.1' },
                  { v: 2, t: 'Div.2' },
                  { v: 3, t: 'Div.3' },
                  { v: 4, t: 'Div.4' }
                ]"
                :key="d.v"
                type="button"
                class="px-3 py-1.5 border-r border-ink-200 last:border-r-0 hover:bg-ink-50"
                :class="contestForm.div === d.v ? 'bg-brand-50 text-brand-700 font-medium' : 'text-ink-600'"
                @click="contestForm.div = d.v"
              >
                {{ d.t }}
              </button>
            </div>
          </div>

          <div>
            <label class="label">赛题（来自团队题库）</label>
            <div
              v-if="teamProblems.length"
              class="max-h-52 overflow-y-auto border border-ink-200 rounded-md divide-y divide-ink-100"
            >
              <label
                v-for="p in teamProblems"
                :key="p.id"
                class="flex items-center gap-2 px-3 py-1.5 text-[12.5px] hover:bg-ink-50 cursor-pointer"
              >
                <input v-model="contestForm.problemIds" type="checkbox" :value="p.id" class="accent-brand-600" />
                <span class="font-mono text-ink-400">{{ p.displayId }}</span>
                <span class="text-ink-800 truncate">{{ p.title }}</span>
                <span class="text-[10.5px] text-ink-400 ml-auto shrink-0">{{ p.caseCount }} 点</span>
              </label>
            </div>
            <p v-else class="text-[12px] text-ink-400">
              团队题库还是空的，先去「团队题库」建题，或用上面的「复制公共题」搬一道进来。
            </p>
          </div>

          <div>
            <label class="label">比赛说明（Markdown）</label>
            <textarea v-model="contestForm.description" class="textarea h-20 w-full"></textarea>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-2">
            <p class="text-[11.5px] text-ink-400">
              团队比赛只在本团队内可见、不计 rating。建好后可以点「转为公开赛」申请公开。
            </p>
            <div class="flex gap-2 shrink-0">
              <button class="btn btn-ghost btn-sm" @click="showContest = false">取消</button>
              <button class="btn btn-primary btn-sm" :disabled="contestSaving" @click="createContest">
                {{ contestSaving ? '创建中…' : '创建' }}
              </button>
            </div>
          </div>
        </div>

        <div v-for="ct in teamContests" :key="ct.id" class="card p-3.5 flex flex-wrap items-center gap-3">
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <router-link :to="`/contests/${ct.id}`" class="text-[14px] font-medium text-ink-800 hover:text-brand-700">{{ ct.title }}</router-link>
              <span class="chip">{{ ct.rule }}</span>
              <span class="chip">Div.{{ ct.div || 3 }}</span>
              <span
                class="chip"
                :class="ct.status === 'running' ? '!bg-emerald-50 !text-emerald-700' : ct.status === 'ended' ? '' : '!bg-amber-50 !text-amber-700'"
              >{{ ct.status === 'running' ? '进行中' : ct.status === 'ended' ? '已结束' : '未开始' }}</span>
              <span v-if="ct.reqStatus === 'pending'" class="chip !bg-amber-50 !text-amber-700">审核中</span>
              <span v-else-if="ct.reqStatus === 'approved'" class="chip !bg-emerald-50 !text-emerald-700">已通过审核</span>
              <span v-else-if="ct.reqStatus === 'rejected'" class="chip !bg-rose-50 !text-rose-600">审核未通过</span>
            </div>
            <p class="mt-1 text-[11.5px] text-ink-400">
              {{ fmtDate(ct.startTime) }} → {{ fmtDate(ct.endTime) }} · {{ ct.problemCount || 0 }} 题 · {{ ct.participantCount }} 人报名
            </p>
          </div>
          <button
            v-if="canManage && !ct.reqStatus && ct.status !== 'ended'"
            class="btn btn-ghost btn-sm"
            title="提交申请，由管理员判断是否符合公开赛规范"
            @click="openRequest(ct)"
          >转为公开赛</button>
          <button
            v-else-if="canManage && ct.reqStatus === 'rejected'"
            class="btn btn-ghost btn-sm"
            @click="openRequest(ct)"
          >重新申请</button>
          <button v-if="canManage" class="btn btn-danger btn-sm" @click="removeContest(ct)">删除</button>
        </div>
        <div v-if="!teamContests.length" class="card p-10 text-center text-[13px] text-ink-400">
          还没有团队比赛{{ canManage ? '，点右上角「新建比赛」' : '' }}
        </div>
      </div>
    </template>
  </div>

    <!-- 申请公开 Rated 赛 -->
    <div v-if="reqTarget" class="fixed inset-0 z-40 bg-slate-900/40 flex items-center justify-center p-4" @click.self="reqTarget = null">
      <div class="card w-full max-w-lg p-5 space-y-3">
        <h3 class="text-[15px] font-semibold text-ink-900">转为公开赛</h3>
        <p class="text-[12px] text-ink-500">
          提交后由管理员审核，通过后这场会转成全站公开赛，赛题变成「赛时可见」（其他人在赛前看不到）。
          是否计入 rating 由管理员决定。
        </p>
        <div class="rounded-md bg-amber-50/70 border border-amber-100 px-3 py-2 text-[11.5px] text-amber-800 space-y-0.5">
          <p>参考规范：至少 3 道题 · 题面/样例/数据齐全 · 难度标注与实际匹配 · 时长 ≥ 2 小时 · 原创或已获授权</p>
        </div>
        <div class="grid grid-cols-2 gap-2 text-[12px]">
          <div class="rounded bg-ink-50 px-3 py-2">
            <p class="text-ink-400 text-[11px]">比赛</p>
            <p class="text-ink-800 truncate">{{ reqTarget.title }}</p>
          </div>
          <div class="rounded bg-ink-50 px-3 py-2">
            <p class="text-ink-400 text-[11px]">题数 / 时长</p>
            <p class="text-ink-800">{{ reqTarget.problemCount || 0 }} 题</p>
          </div>
        </div>
        <div>
          <label class="label">申请的难度</label>
          <select v-model.number="reqDiv" class="select w-full">
            <option :value="1">Div.1</option>
            <option :value="2">Div.2</option>
            <option :value="3">Div.3</option>
            <option :value="4">Div.4</option>
          </select>
        </div>
        <div>
          <label class="label">申请说明（审核主要看这个）</label>
          <textarea
            v-model="reqNote"
            class="textarea h-28 w-full"
            placeholder="例：4 道题，难度普及+/提高，全部原创，测试点齐全；预计 20~30 人参赛。"
          ></textarea>
        </div>
        <div class="flex justify-end gap-2">
          <button class="btn btn-ghost btn-sm" @click="reqTarget = null">取消</button>
          <button class="btn btn-primary btn-sm" :disabled="reqSaving" @click="submitRequest">提交申请</button>
        </div>
      </div>
    </div>

  </template>
