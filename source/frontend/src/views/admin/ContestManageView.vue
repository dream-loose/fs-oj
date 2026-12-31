<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { fmtDate } from '@/utils/format'
import { useUiStore } from '@/stores/ui'
import type { Contest, Problem } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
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
    <PageHeader title="比赛管理">
      <template #title-extra>
        <span class="chip chip-outline num">{{ list.length }} 场</span>
      </template>
      <template #actions>
        <button class="btn btn-primary btn-sm" @click="openForm">新建比赛</button>
      </template>
    </PageHeader>

    <SectionCard v-if="showForm" title="新建比赛" icon="trophy">
      <div class="space-y-3">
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

        <div>
          <label class="label">比赛难度</label>
          <div class="seg">
            <button
              v-for="d in [
                { v: 1, t: 'Div.1' },
                { v: 2, t: 'Div.2' },
                { v: 3, t: 'Div.3' },
                { v: 4, t: 'Div.4' }
              ]"
              :key="d.v"
              type="button"
              class="seg-item"
              :class="form.div === d.v ? 'seg-item-active' : ''"
              @click="form.div = d.v"
            >
              {{ d.t }}
            </button>
          </div>
        </div>

        <label class="flex items-start gap-2 rounded-xl border border-ink-200 px-3 py-2.5 cursor-pointer hover:bg-ink-50">
          <input v-model="form.rated" type="checkbox" class="accent-brand-600 mt-0.5" />
          <span>
            <span class="text-[13px] font-medium text-ink-800">计入 rating</span>
            <span class="block text-[12px] text-ink-500 mt-0.5">
              只有公开比赛（后台建的全站赛）能计 rating；比赛结束后按难度、名次、参赛人数结算，每场每人只结一次。
              团队想办公开 Rated 赛，先在团队页的比赛里点「转为公开赛」提出申请，由管理员审核通过后转成公开赛。
            </span>
          </span>
        </label>

        <div>
          <label class="label">赛题（只能从个人题库 / 团队题库挑）</label>
          <div v-if="poolLoading" class="text-[12px] text-ink-400">加载我的题库…</div>
          <div v-else-if="myProblems.length" class="max-h-52 overflow-y-auto border border-ink-200 rounded-xl divide-y divide-ink-100">
            <label
              v-for="p in myProblems"
              :key="p.id"
              class="flex items-center gap-2 px-3 py-2 text-[12.5px] hover:bg-brand-50/50 cursor-pointer"
            >
              <input v-model="form.problemIds" type="checkbox" :value="p.id" class="accent-brand-600" />
              <span class="font-mono text-ink-400">{{ p.displayId }}</span>
              <span class="text-ink-800 truncate">{{ p.title }}</span>
              <span
                class="chip ml-auto"
                :class="p.visibility === 'contest' ? '!bg-amber-50 !text-amber-700' : p.visibility === 'private' ? '!bg-ink-100 !text-ink-600' : '!bg-brand-50 !text-brand-700'"
              >{{ p.visibility === 'contest' ? '赛时' : p.visibility === 'private' ? '私有' : '公开' }}</span>
              <span class="text-[12px] text-ink-400 num">{{ p.caseCount }} 点</span>
            </label>
          </div>
          <p v-else class="text-[12px] text-ink-500">
            我的题库还是空的。先去
            <router-link to="/my" class="link">我的题库</router-link>
            建一道，或者从公共题复制一道进来——公共题不能直接拿来出比赛。
          </p>
        </div>

        <div>
          <label class="label">比赛说明（Markdown）</label>
          <textarea v-model="form.description" class="textarea h-20"></textarea>
        </div>

        <div class="flex justify-end gap-2 pt-1">
          <button class="btn btn-ghost btn-sm" @click="showForm = false">取消</button>
          <button class="btn btn-primary btn-sm" :disabled="saving" @click="create">{{ saving ? '创建中…' : '创建' }}</button>
        </div>
      </div>
    </SectionCard>

    <div class="card overflow-hidden">
      <DataTable
        :columns="[
          { key: 'id', label: 'ID', width: '80px', mono: true },
          { key: 'title', label: '标题' },
          { key: 'rule', label: '赛制', width: '88px' },
          { key: 'div', label: '难度', width: '88px' },
          { key: 'status', label: '状态', width: '104px' },
          { key: 'startTime', label: '开始', width: '176px' },
          { key: 'endTime', label: '结束', width: '176px' },
          { key: 'freezeMinutes', label: '封榜', width: '88px', align: 'right', mono: true },
          { key: 'rated', label: 'Rated', width: '104px', align: 'center' },
          { key: 'actions', label: '操作', width: '136px', align: 'right' }
        ]"
        :rows="list"
      >
        <template #cell-id="{ row }">
          <span class="font-mono text-[12px] text-ink-400">{{ row.id }}</span>
        </template>
        <template #cell-title="{ row }">
          <router-link :to="`/contests/${row.id}`" class="item-title hover:text-brand-700">{{ row.title }}</router-link>
        </template>
        <template #cell-rule="{ row }">
          <span class="chip">{{ row.rule }}</span>
        </template>
        <template #cell-div="{ row }">
          <span class="text-[12px] text-ink-600">Div.{{ row.div || 3 }}</span>
        </template>
        <template #cell-status="{ row }">
          <span class="badge" :class="row.status === 'running' ? 'badge-green' : row.status === 'upcoming' ? 'badge-blue' : 'badge-gray'">
            {{ statusLabel[row.status] }}
          </span>
        </template>
        <template #cell-startTime="{ row }">
          <span class="table-time">{{ fmtDate(row.startTime) }}</span>
        </template>
        <template #cell-endTime="{ row }">
          <span class="table-time">{{ fmtDate(row.endTime) }}</span>
        </template>
        <template #cell-freezeMinutes="{ row }">
          <span class="text-[12px] text-ink-500">{{ row.freezeMinutes }}′</span>
        </template>
        <template #cell-rated="{ row }">
          <span v-if="row.rated" class="chip" :class="row.ratedAt ? '!bg-ink-100 !text-ink-500' : '!bg-brand-50 !text-brand-700'">
            {{ row.ratedAt ? '已结算' : 'Rated' }}
          </span>
          <span v-else class="text-[12px] text-ink-400">—</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <router-link :to="`/contests/${row.id}/scoreboard`" class="action-btn">榜单</router-link>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="trophy" title="还没有比赛" compact />
        </template>
      </DataTable>
    </div>
  </div>
</template>

