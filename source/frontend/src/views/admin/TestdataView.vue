<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { adminApi } from '@/api/admin'
import { meApi } from '@/api/me'
import { teamApi } from '@/api/team'
import { fmtDate } from '@/utils/format'
import { useUiStore } from '@/stores/ui'
import type { Problem, TestdataVersion } from '@/types'

const route = useRoute()
const ui = useUiStore()

const problem = ref<Problem | null>(null)
const versions = ref<TestdataVersion[]>([])
const loading = ref(true)

const currentVersion = ref<number | null>(null)
const loadedVersion = ref<number | null>(null)
const drafts = ref<Draft[]>([])
const openIdx = ref<number[]>([])
const loadingCases = ref(false)
const saving = ref(false)
const dirty = ref(false)

const uploading = ref(false)
const fileName = ref('')
const checkerSource = ref('')
const savingChecker = ref(false)

interface Draft {
  name: string
  input: string
  output: string
  truncated: boolean
}

const problemId = computed(() => Number(route.params.id))

// 团队私有题的测试点：同一套界面，接口换到 /teams/:id/problems/:pid/testdata
const teamId = route.params.teamId ? String(route.params.teamId) : ''
const inTeam = !!teamId
// 个人题库：/my/problem/:id/testdata，接口走 /me/problems
const inMine = route.path.startsWith('/my')
const mineSrc = {
  list: () => meApi.problems()
}
const dsApi = {
  problems: async (): Promise<Problem[]> =>
    inTeam
      ? await teamApi.problems(teamId)
      : inMine
        ? await mineSrc.list()
        : (await adminApi.problems({ pageSize: 200 })).list,
  versions: () =>
    inTeam
      ? teamApi.testdata(teamId, problemId.value)
      : inMine
        ? meApi.testdata(problemId.value)
        : adminApi.testdata(problemId.value),
  version: (v: number) =>
    inTeam
      ? teamApi.testdataDetail(teamId, problemId.value, v)
      : inMine
        ? meApi.testdataVersion(problemId.value, v)
        : adminApi.testdataVersion(problemId.value, v),
  upload: (payload: Record<string, any>) =>
    inTeam
      ? teamApi.uploadTestdata(teamId, problemId.value, payload)
      : inMine
        ? meApi.uploadTestdata(problemId.value, payload)
        : adminApi.uploadTestdata(problemId.value, payload),
  checker: (payload: { source: string; lang?: string }) =>
    inTeam
      ? teamApi.uploadChecker(teamId, problemId.value, payload)
      : inMine
        ? meApi.uploadChecker(problemId.value, payload)
        : adminApi.uploadChecker(problemId.value, payload),
  rejudge: () =>
    inTeam
      ? teamApi.rejudgeProblem(teamId, problemId.value)
      : inMine
        ? meApi.rejudgeProblem(problemId.value)
        : adminApi.rejudgeProblem(problemId.value)
}
const totalBytes = computed(() => drafts.value.reduce((s, c) => s + c.input.length + c.output.length, 0))
const perCaseScore = computed(() => (drafts.value.length ? Math.round((100 / drafts.value.length) * 10) / 10 : 0))
const latestVersion = computed(() => (versions.value.length ? versions.value[0].version : 0))

async function load() {
  loading.value = true
  try {
    const all = await dsApi.problems()
    problem.value = all.find((p) => p.id === problemId.value) || null
    versions.value = await dsApi.versions()
    if (versions.value.length) await selectVersion(versions.value[0].version)
  } finally {
    loading.value = false
  }
}

async function selectVersion(v: number, force = false) {
  if (!force && dirty.value && !confirm('当前修改还没保存，切换版本会丢弃，继续吗？')) {
    currentVersion.value = loadedVersion.value
    return
  }
  currentVersion.value = v
  loadedVersion.value = v
  loadingCases.value = true
  try {
    const d = await dsApi.version(v)
    drafts.value = d.cases.map((c) => ({
      name: c.name,
      input: c.input,
      output: c.output,
      truncated: c.truncated
    }))
    openIdx.value = drafts.value.length ? [0] : []
    dirty.value = false
  } finally {
    loadingCases.value = false
  }
}

function touch() {
  dirty.value = true
}

function isOpen(i: number) {
  return openIdx.value.includes(i)
}

function toggle(i: number) {
  openIdx.value = isOpen(i) ? openIdx.value.filter((x) => x !== i) : [...openIdx.value, i]
}

function addCase() {
  drafts.value.push({
    name: `${drafts.value.length + 1}.in / ${drafts.value.length + 1}.out`,
    input: '',
    output: '',
    truncated: false
  })
  openIdx.value = [drafts.value.length - 1]
  touch()
}

function duplicateCase(i: number) {
  drafts.value.splice(i + 1, 0, { ...drafts.value[i] })
  touch()
}

function removeCase(i: number) {
  drafts.value.splice(i, 1)
  openIdx.value = openIdx.value.filter((x) => x !== i).map((x) => (x > i ? x - 1 : x))
  touch()
}

async function saveAsNewVersion() {
  if (!drafts.value.length) return ui.toast('至少保留一个测试点', 'error')
  saving.value = true
  try {
    const payload = {
      cases: drafts.value.map((c, i) => ({
        name: c.name?.trim() || `${i + 1}.in / ${i + 1}.out`,
        input: c.input,
        output: c.output
      }))
    }
    const res: any = await dsApi.upload(payload)
    ui.toast(`已保存为 v${res.version}，共 ${res.caseCount} 个测试点`, 'success')
    dirty.value = false
    versions.value = await dsApi.versions()
    await selectVersion(res.version, true)
  } finally {
    saving.value = false
  }
}

function pickFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  fileName.value = file ? file.name : ''
}

async function uploadZip() {
  const input = document.querySelector<HTMLInputElement>('#testdata-zip')
  const file = input?.files?.[0]
  if (!file) return ui.toast('请先选择 zip 数据包', 'error')
  uploading.value = true
  try {
    const form = new FormData()
    form.append('file', file)
    const res: any = await dsApi.upload(form)
    ui.toast(`已导入 v${res.version}（${res.caseCount} 个测试点）`, 'success')
    fileName.value = ''
    if (input) input.value = ''
    dirty.value = false
    versions.value = await dsApi.versions()
    await selectVersion(res.version, true)
  } finally {
    uploading.value = false
  }
}

async function saveChecker() {
  if (!checkerSource.value.trim()) return ui.toast('请粘贴 SPJ 源码', 'error')
  savingChecker.value = true
  try {
    await dsApi.checker({ source: checkerSource.value, lang: 'cpp17' })
    ui.toast('checker 已编译并保存，重新提交即可生效', 'success')
  } finally {
    savingChecker.value = false
  }
}

async function rejudge() {
  const res: any = await dsApi.rejudge()
  ui.toast(`已提交重判：${res.queued ?? 0} 条`, 'success')
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h2 class="text-base font-medium text-slate-900">测试数据</h2>
        <p class="text-xs text-slate-400 mt-1">
          {{ problem ? `${problem.displayId} · ${problem.title}` : '加载中…' }} ·
          {{ problem?.judgeMode === 'spj' ? 'SPJ 特殊判题' : '普通比对' }}
        </p>
      </div>
      <div class="flex gap-2">
        <router-link
          :to="inTeam ? `/teams/${teamId}/problem/${problemId}/edit` : inMine ? `/my/problem/${problemId}/edit` : `/admin/problems/${problemId}/edit`"
          class="btn btn-ghost btn-sm"
        >编辑题目</router-link>
        <router-link v-if="inTeam" :to="`/teams/${teamId}?tab=problems`" class="btn btn-ghost btn-sm">返回团队</router-link>
        <router-link v-else-if="inMine" to="/my" class="btn btn-ghost btn-sm">返回我的题库</router-link>
        <button class="btn btn-ghost btn-sm" @click="rejudge">重判全部提交</button>
      </div>
    </div>

    <div v-if="loading" class="card card-pad text-center py-12 text-sm text-slate-400">加载中…</div>

    <template v-else>
      <div class="card overflow-hidden">
        <div class="panel-head">
          <div class="flex items-center gap-2">
            <h3 class="text-sm font-medium text-slate-700">测试点</h3>
            <select
              v-if="versions.length"
              v-model.number="currentVersion"
              class="select !h-7 !w-28 text-xs"
              @change="selectVersion(Number(currentVersion))"
            >
              <option v-for="v in versions" :key="v.version" :value="v.version">v{{ v.version }}</option>
            </select>
            <span v-if="dirty" class="chip !bg-amber-50 !text-amber-600">未保存</span>
          </div>
          <div class="flex items-center gap-1.5">
            <button class="btn btn-ghost btn-sm" @click="addCase">新增测试点</button>
            <button class="btn btn-primary btn-sm" :disabled="saving || !drafts.length" @click="saveAsNewVersion">
              {{ saving ? '保存中…' : `保存为新版本（v${latestVersion + 1}）` }}
            </button>
          </div>
        </div>

        <div class="px-5 py-2.5 border-b border-slate-100 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-slate-500 bg-slate-50/60">
          <span>{{ drafts.length }} 个测试点</span>
          <span>每个 {{ perCaseScore }} 分</span>
          <span>合计 {{ (totalBytes / 1024).toFixed(1) }} KB</span>
          <span class="text-slate-400">保存会生成新版本，历史提交仍按原版本判定</span>
        </div>

        <div v-if="loadingCases" class="py-12 text-center text-sm text-slate-400">读取测试点…</div>
        <div v-else-if="!drafts.length" class="py-12 text-center text-sm text-slate-400">
          这个版本还没有测试点，点右上「新增测试点」或下方导入 zip
        </div>

        <div v-else class="divide-y divide-slate-100">
          <div v-for="(c, i) in drafts" :key="i" class="px-5 py-3">
            <div class="flex items-center gap-2">
              <button class="w-5 text-slate-400 hover:text-slate-600" @click="toggle(i)">
                {{ isOpen(i) ? '▾' : '▸' }}
              </button>
              <span class="font-mono text-xs text-slate-400 w-7">#{{ i + 1 }}</span>
              <input v-model="c.name" class="input !h-7 !w-56 text-xs font-mono" @input="touch" />
              <span class="text-[11px] text-slate-400">in {{ c.input.length }}B · out {{ c.output.length }}B</span>
              <span v-if="c.truncated" class="chip !bg-rose-50 !text-rose-600">过大已截断</span>
              <div class="ml-auto flex items-center gap-1">
                <button class="btn btn-ghost btn-sm !h-7 !px-2" @click="duplicateCase(i)">复制</button>
                <button class="btn btn-ghost btn-sm !h-7 !px-2 !text-rose-600" @click="removeCase(i)">删除</button>
              </div>
            </div>

            <div v-if="isOpen(i)" class="mt-2 grid grid-cols-2 gap-3 pl-7">
              <div>
                <div class="text-[11px] text-slate-400 mb-1">输入 .in</div>
                <textarea
                  v-model="c.input"
                  class="textarea h-32 font-mono text-xs"
                  spellcheck="false"
                  placeholder="1 2"
                  @input="touch"
                ></textarea>
              </div>
              <div>
                <div class="text-[11px] text-slate-400 mb-1">
                  输出 .out
                  <span v-if="problem?.judgeMode === 'spj'" class="text-slate-300">（SPJ 题可留空占位）</span>
                </div>
                <textarea
                  v-model="c.output"
                  class="textarea h-32 font-mono text-xs"
                  spellcheck="false"
                  placeholder="3"
                  @input="touch"
                ></textarea>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="card card-pad">
        <h3 class="text-sm font-medium text-slate-700 mb-2">从 zip 导入</h3>
        <p class="text-xs text-slate-400 mb-3">
          zip 内文件名成对出现：<code class="font-mono bg-slate-100 px-1 rounded">1.in / 1.out</code>，最多 100MB。
          导入会生成新版本，之后的在线编辑可以接着改。
        </p>
        <div class="flex flex-wrap items-center gap-2">
          <label class="btn btn-ghost btn-sm cursor-pointer">
            选择 zip
            <input id="testdata-zip" type="file" accept=".zip" class="hidden" @change="pickFile" />
          </label>
          <span class="text-xs text-slate-500">{{ fileName || '未选择文件' }}</span>
          <button class="btn btn-primary btn-sm ml-auto" :disabled="uploading" @click="uploadZip">
            {{ uploading ? '导入中…' : '导入' }}
          </button>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="px-5 py-3.5 border-b border-slate-100">
          <h3 class="text-sm font-medium text-slate-700">数据版本</h3>
        </div>
        <table class="table-base">
          <thead>
            <tr>
              <th class="w-24">版本</th>
              <th class="w-24 text-center">测试点</th>
              <th class="w-32">Checker</th>
              <th class="w-48">校验和</th>
              <th class="w-40">创建时间</th>
              <th class="w-24"></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="v in versions" :key="v.version" :class="v.version === currentVersion ? 'bg-slate-50' : ''">
              <td class="font-mono text-xs text-slate-600">
                v{{ v.version }}
                <span v-if="v.version === currentVersion" class="chip ml-1 !bg-slate-200 !text-slate-600">查看中</span>
              </td>
              <td class="text-center text-xs font-mono">{{ v.caseCount }}</td>
              <td class="text-xs text-slate-500">{{ v.checkerLang || '普通比对' }}</td>
              <td class="font-mono text-[11px] text-slate-400">{{ v.checksum }}</td>
              <td class="text-xs text-slate-400">{{ fmtDate(v.createdAt) }}</td>
              <td>
                <button class="btn btn-ghost btn-sm !h-7 !px-2" @click="selectVersion(v.version)">载入编辑</button>
              </td>
            </tr>
            <tr v-if="!versions.length">
              <td colspan="6" class="text-center text-sm text-slate-400 py-10">还没有测试数据</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="card card-pad">
        <h3 class="text-sm font-medium text-slate-700 mb-2">SPJ Checker</h3>
        <p class="text-xs text-slate-400 mb-3">
          约定：<code class="font-mono bg-slate-100 px-1 rounded">checker input user_out answer</code>，
          退出码 0=AC、1=WA、2=PE，其它视为 SE；stdout 输出 0–100 的数字可给部分分。
          只有题目判题模式设为「SPJ」时才会调用。
        </p>
        <textarea
          v-model="checkerSource"
          class="textarea h-40 font-mono text-xs"
          spellcheck="false"
          placeholder="// checker.cpp&#10;int main(int argc, char** argv) { ... }"
        ></textarea>
        <div class="mt-2 flex items-center justify-between">
          <span class="text-[11px] text-slate-400">保存后会现场用 g++ 编译一遍，编译不过会直接报错</span>
          <button class="btn btn-primary btn-sm" :disabled="savingChecker" @click="saveChecker">
            {{ savingChecker ? '编译中…' : '编译并保存' }}
          </button>
        </div>
      </div>
    </template>
  </div>
</template>
