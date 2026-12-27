<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { teamApi } from '@/api/team'
import { useUiStore } from '@/stores/ui'
import type { MyTeamAssignment, Team } from '@/types'
import { fmtShortDate } from '@/utils/format'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const ui = useUiStore()
const router = useRouter()

const teams = ref<Team[]>([])
const todos = ref<MyTeamAssignment[]>([])
const loading = ref(true)

const showCreate = ref(false)
const form = ref({ name: '', intro: '' })
const joinCode = ref('')
const busy = ref(false)

const roleText: Record<string, string> = { owner: '团长', admin: '管理员', member: '成员' }

async function load() {
  loading.value = true
  try {
    const [t, a] = await Promise.all([teamApi.list(), teamApi.myAssignments()])
    teams.value = t
    todos.value = a.filter((x) => !x.done).slice(0, 5)
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.value.name.trim()) return ui.toast('给团队起个名字', 'error')
  busy.value = true
  try {
    const t = await teamApi.create({ name: form.value.name.trim(), intro: form.value.intro.trim() })
    ui.toast('团队已创建，把邀请码发给同学', 'success')
    showCreate.value = false
    form.value = { name: '', intro: '' }
    router.push(`/teams/${t.id}`)
  } catch (e: any) {
    ui.toast(e?.message || '创建失败', 'error')
  } finally {
    busy.value = false
  }
}

async function join() {
  const code = joinCode.value.trim()
  if (!code) return ui.toast('输入邀请码', 'error')
  busy.value = true
  try {
    const t = await teamApi.join(code)
    ui.toast(`已加入「${t.name}」`, 'success')
    joinCode.value = ''
    router.push(`/teams/${t.id}`)
  } catch (e: any) {
    ui.toast(e?.message || '加入失败', 'error')
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page-wrap">
    <div class="page-head">
      <div>
        <h1 class="page-title">团队</h1>
        <p class="page-subtitle">几个人一起刷题、一起打比赛；团长发邀请码，同学输码就能进</p>
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <div class="flex items-center gap-1.5">
          <input
            v-model="joinCode"
            class="input w-36 font-mono tracking-[0.08em] uppercase"
            placeholder="邀请码"
            @keyup.enter="join"
          />
          <button class="btn btn-ghost" :disabled="busy" @click="join">加入团队</button>
        </div>
        <button class="btn btn-primary" @click="showCreate = !showCreate">
          <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
          {{ showCreate ? '收起' : '创建团队' }}
        </button>
      </div>
    </div>

    <div v-if="showCreate" class="card mt-4">
      <div class="panel-head">
        <span class="panel-title">新建团队</span>
      </div>
      <div class="p-4 space-y-2.5">
        <div class="grid sm:grid-cols-[240px_minmax(0,1fr)] gap-2.5">
          <div>
            <label class="label">团队名</label>
            <input v-model="form.name" class="input w-full" placeholder="例如「松山湖刷题小组」" />
          </div>
          <div>
            <label class="label">简介</label>
            <input v-model="form.intro" class="input w-full" placeholder="一句话介绍，可留空" @keyup.enter="create" />
          </div>
        </div>
        <div class="flex justify-end gap-2">
          <button class="btn btn-ghost" @click="showCreate = false">取消</button>
          <button class="btn btn-primary" :disabled="busy" @click="create">{{ busy ? '创建中…' : '创建' }}</button>
        </div>
      </div>
    </div>

    <div class="mt-4 grid lg:grid-cols-[minmax(0,1fr)_320px] gap-4 items-start">
      <section class="card overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">我的团队</span>
          <span class="panel-extra tabular-nums">{{ teams.length }} 个</span>
        </div>

        <p v-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>

        <EmptyState
          v-else-if="!teams.length"
          icon="team"
          title="还没有团队"
          desc="输入邀请码加入，或者自己建一个"
          compact
        >
          <button class="btn btn-primary btn-sm" @click="showCreate = true">创建团队</button>
        </EmptyState>

        <ul v-else class="divide-y divide-ink-100">
          <li v-for="t in teams" :key="t.id">
            <router-link :to="`/teams/${t.id}`" class="flex items-start gap-3 px-4 py-3.5 hover:bg-ink-50/60 transition-colors group">
              <span class="w-9 h-9 shrink-0 rounded-[4px] bg-brand-50 text-brand-700 grid place-items-center text-[13px] font-semibold ring-1 ring-brand-100">
                {{ t.name.slice(0, 1) }}
              </span>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <p class="item-title truncate group-hover:text-brand-700">{{ t.name }}</p>
                  <span class="badge badge-green">{{ roleText[t.myRole] || '成员' }}</span>
                  <span v-if="!t.isPublic" class="badge badge-amber">未公开</span>
                </div>
                <p class="mt-0.5 text-[12px] text-ink-500 truncate">{{ t.intro || '暂无介绍' }}</p>
                <div class="mt-1 flex items-center gap-3 text-[12px] text-ink-400">
                  <span class="inline-flex items-center gap-1"><AppIcon name="team" size="w-3.5 h-3.5" />{{ t.memberCount }} 人</span>
                  <span class="inline-flex items-center gap-1"><AppIcon name="check" size="w-3.5 h-3.5" />{{ t.assignmentCount }} 份作业</span>
                  <span class="truncate">团长 {{ t.ownerName }}</span>
                </div>
              </div>
              <AppIcon name="chevron" size="w-4 h-4" class="shrink-0 mt-1 text-ink-300 group-hover:text-brand-600" />
            </router-link>
          </li>
        </ul>
      </section>

      <section class="card overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">待完成作业</span>
          <span class="panel-extra tabular-nums">{{ todos.length }} 份</span>
        </div>

        <ul v-if="todos.length" class="p-3 space-y-2">
          <li v-for="a in todos" :key="a.id">
            <router-link :to="`/teams/${a.teamId}`" class="block inner-panel px-3 py-2.5 border border-transparent hover:border-brand-200 transition-colors">
              <p class="text-[13px] text-ink-800 truncate">{{ a.title }}</p>
              <div class="mt-1 flex items-center justify-between text-[12px] text-ink-400">
                <span class="truncate">{{ a.teamName }} · {{ a.solved }}/{{ a.total }} 题</span>
                <span v-if="a.dueAt" class="tabular-nums shrink-0">截止 {{ fmtShortDate(a.dueAt) }}</span>
              </div>
              <div class="mt-1.5 h-1 rounded-full bg-ink-200/70 overflow-hidden">
                <div class="h-full bg-brand-500" :style="{ width: (a.solved / Math.max(1, a.total)) * 100 + '%' }"></div>
              </div>
            </router-link>
          </li>
        </ul>

        <p v-else class="py-10 text-center text-[12px] text-ink-400">没有待完成的作业</p>
      </section>
    </div>
  </div>
</template>
