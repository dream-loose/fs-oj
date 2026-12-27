<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { fmtDate } from '@/utils/format'
import { useUiStore } from '@/stores/ui'
import type { Contest, Problem } from '@/types'
import { meApi } from '@/api/me'

const ui = useUiStore()
const list = ref<Contest[]>([])
const loading = ref(true)
const showForm = ref(false)
const saving = ref(false)

const form = reactive({
  title: '',
  rule: 'ACM',
  startTime: '',
  endTime: '',
  freezeMinutes: 30,
  description: '',
  problemIds: [] as number[],
  rated: false,
  div: 3
})

// 赛题只能从个人题库 / 团队题库里挑；这里给的是「我的题库」
const myProblems = ref<Problem[]>([])
const poolLoading = ref(false)

async function loadPool() {
  poolLoading.value = true
  try {
    myProblems.value = await meApi.problems()
  } catch {
    myProblems.value = []
  } finally {
    poolLoading.value = false
  }
}

const statusLabel: Record<string, string> = { running: '进行中', upcoming: '未开始', ended: '已结束' }

async function load() {
  loading.value = true
  try {
    list.value = await adminApi.contests()
  } finally {
    loading.value = false
  }
}

function openForm() {
  const now = new Date()
  const start = new Date(now.getTime() + 3600000)
  const end = new Date(now.getTime() + 3600000 * 3)
  form.title = ''
  form.rule = 'ACM'
  form.startTime = start.toISOString().slice(0, 16)
  form.endTime = end.toISOString().slice(0, 16)
  form.freezeMinutes = 30
  form.description = ''
  form.problemIds = []
  form.rated = false
  form.div = 3
  showForm.value = true
  loadPool()
}

async function create() {
  if (!form.title.trim()) return ui.toast('请填写比赛名称', 'error')
  saving.value = true
  try {
    await adminApi.createContest({
      title: form.title.trim(),
      rule: form.rule,
      startTime: new Date(form.startTime).toISOString(),
      endTime: new Date(form.endTime).toISOString(),
      freezeMinutes: Number(form.freezeMinutes),
      description: form.description,
      problemIds: form.problemIds,
      rated: form.rated,
      div: form.div
    })
    ui.toast('比赛已创建', 'success')
    showForm.value = false
    await load()
  } finally {
    saving.value = false
  }
}

async function remove(c: Contest) {
  await adminApi.deleteContest(c.id)
  ui.toast('已删除', 'success')
  load()
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-base font-medium text-ink-900">比赛管理</h2>
        <p class="text-xs text-ink-400 mt-1">新建比赛后可继续绑定赛题与封榜设置</p>
      </div>
      <button class="btn btn-primary btn-sm" @click="openForm">新建比赛</button>
    </div>

    <div v-if="showForm" class="card card-pad space-y-3">
      <div class="grid sm:grid-cols-2 gap-3">
        <div>
          <label class="label">比赛名称</label>
          <input v-model="form.title" class="input w-full" placeholder="例如：周末周赛 #43" />
        </div>
        <div>
          <label class="label">赛制</label>
          <select v-model="form.rule" class="select w-full">
            <option value="ACM">ACM（通过数 + 罚时）</option>
            <option value="OI">OI（取每题最高分）</option>
          </select>
        </div>
        <div>
          <label class="label">开始时间</label>
          <input v-model="form.startTime" type="datetime-local" class="input w-full" />
        </div>
        <div>
          <label class="label">结束时间</label>
          <input v-model="form.endTime" type="datetime-local" class="input w-full" />
        </div>
        <div>
          <label class="label">封榜时长（分钟）</label>
          <input v-model.number="form.freezeMinutes" type="number" class="input w-full" />
        </div>
      </div>

      <div class="mt-3">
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
            :class="form.div === d.v ? 'bg-brand-50 text-brand-700 font-medium' : 'text-ink-600'"
            @click="form.div = d.v"
          >
            {{ d.t }}
          </button>
        </div>
      </div>

      <label class="mt-3 flex items-start gap-2 rounded-md border border-ink-200 px-3 py-2 cursor-pointer hover:bg-ink-50">
        <input v-model="form.rated" type="checkbox" class="accent-brand-600 mt-0.5" />
        <span>
          <span class="text-[13px] text-ink-800">计入 rating</span>
          <span class="block text-[11px] text-ink-400 mt-0.5">
            只有公开比赛（后台建的全站赛）能计 rating；比赛结束后按难度、名次、参赛人数结算，每场每人只结一次。
            团队想办公开 Rated 赛，先在团队页的比赛里点「转为公开赛」提出申请，由管理员审核通过后转成公开赛。
          </span>
        </span>
      </label>

      <div>
        <label class="label">赛题（只能从个人题库 / 团队题库挑）</label>
        <div v-if="poolLoading" class="text-[12px] text-ink-400">加载我的题库…</div>
        <div v-else-if="myProblems.length" class="max-h-52 overflow-y-auto border border-ink-200 rounded-md divide-y divide-ink-50">
          <label
            v-for="p in myProblems"
            :key="p.id"
            class="flex items-center gap-2 px-3 py-1.5 text-[12.5px] hover:bg-ink-50 cursor-pointer"
          >
            <input v-model="form.problemIds" type="checkbox" :value="p.id" class="accent-brand-600" />
            <span class="font-mono text-ink-400">{{ p.displayId }}</span>
            <span class="text-ink-800 truncate">{{ p.title }}</span>
            <span
              class="chip !text-[10px] ml-auto"
              :class="p.visibility === 'contest' ? '!bg-amber-50 !text-amber-700' : p.visibility === 'private' ? '!bg-ink-100 !text-ink-600' : '!bg-brand-50 !text-brand-700'"
            >{{ p.visibility === 'contest' ? '赛时' : p.visibility === 'private' ? '私有' : '公开' }}</span>
            <span class="text-[10.5px] text-ink-400">{{ p.caseCount }} 点</span>
          </label>
        </div>
        <p v-else class="text-[12px] text-ink-400">
          我的题库还是空的。先去
          <router-link to="/my" class="text-brand-700 hover:underline">我的题库</router-link>
          建一道，或者从公共题复制一道进来——公共题不能直接拿来出比赛。
        </p>
      </div>
      <div>
        <label class="label">比赛说明（Markdown）</label>
        <textarea v-model="form.description" class="textarea h-20"></textarea>
      </div>
      <div class="flex justify-end gap-2">
        <button class="btn btn-ghost btn-sm" @click="showForm = false">取消</button>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="create">{{ saving ? '创建中…' : '创建' }}</button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="!w-14">ID</th>
            <th>标题</th>
            <th class="!w-[76px]">赛制</th>
            <th class="!w-[76px]">难度</th>
            <th class="!w-[92px]">状态</th>
            <th class="!w-[136px]">开始</th>
            <th class="!w-[136px]">结束</th>
            <th class="!w-[76px] text-right">封榜</th>
            <th class="!w-[84px] text-center">Rated</th>
            <th class="!w-[128px] text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in list" :key="c.id">
            <td class="table-num text-[12px] text-ink-400">{{ c.id }}</td>
            <td class="min-w-[240px]">
              <router-link :to="`/contests/${c.id}`" class="item-title hover:text-brand-700">{{ c.title }}</router-link>
            </td>
            <td><span class="chip">{{ c.rule }}</span></td>
            <td class="text-[12px] text-ink-600">Div.{{ c.div || 3 }}</td>
            <td>
              <span class="badge" :class="c.status === 'running' ? 'badge-green' : c.status === 'upcoming' ? 'badge-blue' : 'badge-gray'">
                {{ statusLabel[c.status] }}
              </span>
            </td>
            <td class="text-[12px] text-ink-400">{{ fmtDate(c.startTime) }}</td>
            <td class="text-[12px] text-ink-400">{{ fmtDate(c.endTime) }}</td>
            <td class="table-num text-[12px] text-ink-500">{{ c.freezeMinutes }}′</td>
            <td class="text-center">
              <span v-if="c.rated" class="chip !text-[10px]" :class="c.ratedAt ? '!bg-ink-100 !text-ink-500' : '!bg-brand-50 !text-brand-700'">
                {{ c.ratedAt ? '已结算' : 'Rated' }}
              </span>
              <span v-else class="text-[11px] text-ink-300">—</span>
            </td>
            <td class="text-right">
              <div class="inline-flex gap-1">
                <router-link :to="`/contests/${c.id}/scoreboard`" class="btn btn-ghost btn-sm !h-7 !px-2">榜单</router-link>
                <button class="btn btn-danger btn-sm !h-7 !px-2" @click="remove(c)">删除</button>
              </div>
            </td>
          </tr>
          <tr v-if="!loading && !list.length"><td colspan="10" class="text-center text-sm text-ink-400 py-10">还没有比赛</td></tr>
          <tr v-if="loading"><td colspan="10" class="text-center text-sm text-ink-400 py-10">加载中…</td></tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
