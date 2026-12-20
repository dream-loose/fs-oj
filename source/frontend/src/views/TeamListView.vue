<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { teamApi } from '@/api/team'
import { useUiStore } from '@/stores/ui'
import type { MyTeamAssignment, Team } from '@/types'
import { fmtShortDate } from '@/utils/format'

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
  <div class="px-4 lg:px-6 py-4">
    <div class="flex flex-wrap items-end justify-between gap-2">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">团队</h1>
        <p class="text-xs text-ink-400 mt-1">和同学组个队，按团队布置题单，看谁先做完</p>
      </div>
      <div class="flex items-center gap-2">
        <input v-model="joinCode" class="input h-8 w-40 text-sm font-mono tracking-wider" placeholder="邀请码" @keyup.enter="join" />
        <button class="btn btn-ghost btn-sm" :disabled="busy" @click="join">加入团队</button>
        <button class="btn btn-primary btn-sm" @click="showCreate = !showCreate">{{ showCreate ? '收起' : '创建团队' }}</button>
      </div>
    </div>

    <div v-if="showCreate" class="card card-pad mt-3 space-y-2">
      <div class="grid sm:grid-cols-[240px_minmax(0,1fr)] gap-2">
        <input v-model="form.name" class="input" placeholder="团队名，比如「松山湖刷题小组」" />
        <input v-model="form.intro" class="input" placeholder="一句介绍（可选）" @keyup.enter="create" />
      </div>
      <div class="flex justify-end">
        <button class="btn btn-primary btn-sm" :disabled="busy" @click="create">创建</button>
      </div>
    </div>

    <div class="mt-4 grid lg:grid-cols-[minmax(0,1fr)_320px] gap-4 items-start">
      <div class="space-y-3">
        <div v-if="loading" class="card p-10 text-center text-[13px] text-ink-400">加载中…</div>
        <div v-else-if="!teams.length" class="card p-10 text-center text-[13px] text-ink-400">
          还没加入团队。可以自己建一个，或者拿邀请码加入。
        </div>

        <router-link
          v-for="t in teams"
          :key="t.id"
          :to="`/teams/${t.id}`"
          class="card p-4 block hover:border-brand-300 transition group"
        >
          <div class="flex items-start gap-3">
            <span class="w-9 h-9 rounded-sm bg-brand-50 text-brand-700 grid place-items-center text-[13px] font-semibold shrink-0">
              {{ t.name.slice(0, 1) }}
            </span>
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <p class="text-[14px] font-medium text-ink-800 group-hover:text-brand-700 truncate">{{ t.name }}</p>
                <span class="chip !bg-brand-50 !text-brand-700">{{ roleText[t.myRole] || '成员' }}</span>
                <span v-if="!t.isPublic" class="chip !bg-amber-50 !text-amber-700">未公开</span>
              </div>
              <p class="mt-1 text-[12px] text-ink-500 truncate">{{ t.intro || '（暂无介绍）' }}</p>
              <p class="mt-1.5 text-[11.5px] text-ink-400">
                {{ t.memberCount }} 人 · {{ t.assignmentCount }} 份作业 · 团长 {{ t.ownerName }}
              </p>
            </div>
          </div>
        </router-link>
      </div>

      <section class="card">
        <div class="panel-head">
          <span class="panel-title">待完成的作业</span>
          <span class="text-[11px] text-ink-400">{{ todos.length }} 份</span>
        </div>
        <ul class="p-3 space-y-2">
          <li v-for="a in todos" :key="a.id">
            <router-link :to="`/teams/${a.teamId}`" class="block rounded-sm border border-ink-100 p-2 hover:border-brand-300">
              <p class="text-[12.5px] text-ink-800 truncate">{{ a.title }}</p>
              <p class="mt-0.5 text-[11px] text-ink-400">
                {{ a.teamName }} · {{ a.solved }}/{{ a.total }} 题
                <template v-if="a.dueAt"> · 截止 {{ fmtShortDate(a.dueAt) }}</template>
              </p>
              <div class="mt-1.5 h-1 rounded-sm bg-ink-100 overflow-hidden">
                <div class="h-full bg-brand-500" :style="{ width: (a.solved / Math.max(1, a.total)) * 100 + '%' }"></div>
              </div>
            </router-link>
          </li>
          <li v-if="!todos.length" class="py-6 text-center text-[12px] text-ink-400">都做完了，或者还没有作业</li>
        </ul>
      </section>
    </div>
  </div>
</template>
