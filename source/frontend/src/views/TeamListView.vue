<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { teamApi } from '@/api/team'
import { useUiStore } from '@/stores/ui'
import type { MyTeamAssignment, Team } from '@/types'
import { fmtShortDate } from '@/utils/format'
import EmptyState from '@/components/common/EmptyState.vue'
import CardList from '@/components/common/CardList.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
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
    <PageHeader title="团队">
      <template #title-extra>
        <span class="chip chip-outline num">{{ teams.length }} 个</span>
      </template>
      <template #actions>
        <div class="flex items-center gap-2">
          <input
            v-model="joinCode"
            class="filter-field w-32 num tracking-[0.08em] uppercase"
            placeholder="邀请码"
            @keyup.enter="join"
          />
          <button class="btn btn-ghost btn-sm" :disabled="busy" @click="join">加入团队</button>
          <button class="btn btn-primary btn-sm" @click="showCreate = !showCreate">
            <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
            {{ showCreate ? '收起' : '创建团队' }}
          </button>
        </div>
      </template>
    </PageHeader>

    <SectionCard v-if="showCreate" title="新建团队" icon="plus" class="mb-4">
      <div class="space-y-2.5">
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
    </SectionCard>

    <div class="grid lg:grid-cols-[minmax(0,1fr)_340px] gap-4 items-start">
      <SectionCard title="我的团队" icon="team" flush>
        <template #extra>
          <span class="text-[12px] text-ink-500 num">{{ teams.length }} 个</span>
        </template>

        <p v-if="loading" class="py-12 text-center text-[13px] text-ink-400">加载中…</p>

        <EmptyState v-else-if="!teams.length" icon="team" title="还没有团队" compact>
          <button class="btn btn-primary btn-sm" @click="showCreate = true">创建团队</button>
        </EmptyState>

        <CardList v-else :items="teams" :to="(t) => `/teams/${t.id}`">
          <template #lead="{ item }">
            <span class="w-10 h-10 shrink-0 rounded-xl bg-brand-50 text-brand-700 grid place-items-center text-[14px] font-semibold ring-1 ring-brand-100">
              {{ item.name.slice(0, 1) }}
            </span>
          </template>
          <template #title="{ item }">
            <div class="flex items-center gap-2 flex-wrap min-w-0">
              <span class="item-title truncate">{{ item.name }}</span>
              <span class="badge badge-blue">{{ roleText[item.myRole] || '成员' }}</span>
              <span v-if="!item.isPublic" class="badge badge-amber">未公开</span>
            </div>
          </template>
          <template #meta="{ item }">
            <span class="truncate">{{ item.intro || '暂无介绍' }}</span>
            <span class="inline-flex items-center gap-1"><AppIcon name="team" size="w-3.5 h-3.5" />{{ item.memberCount }} 人</span>
            <span class="inline-flex items-center gap-1"><AppIcon name="check" size="w-3.5 h-3.5" />{{ item.assignmentCount }} 份作业</span>
            <span class="truncate">团长 {{ item.ownerName }}</span>
          </template>
          <template #trail>
            <AppIcon name="chevron" size="w-4 h-4" class="shrink-0 text-ink-300" />
          </template>
        </CardList>
      </SectionCard>

      <SectionCard title="待完成作业" icon="check" flush>
        <template #extra>
          <span class="text-[12px] text-ink-500 num">{{ todos.length }} 份</span>
        </template>

        <ul v-if="todos.length" class="p-3 space-y-2">
          <li v-for="a in todos" :key="a.id">
            <router-link :to="`/teams/${a.teamId}`" class="block inner-panel px-3 py-2.5 border border-transparent hover:border-brand-200 transition-colors">
              <p class="text-[13px] font-medium text-ink-800 truncate">{{ a.title }}</p>
              <div class="mt-1 flex items-center justify-between gap-2 text-[12px] text-ink-400">
                <span class="truncate">{{ a.teamName }} · {{ a.solved }}/{{ a.total }} 题</span>
                <span v-if="a.dueAt" class="num shrink-0">截止 {{ fmtShortDate(a.dueAt) }}</span>
              </div>
              <div class="mt-1.5 h-1 rounded-full bg-ink-200/70 overflow-hidden">
                <div class="h-full bg-brand-500 rounded-full" :style="{ width: (a.solved / Math.max(1, a.total)) * 100 + '%' }"></div>
              </div>
            </router-link>
          </li>
        </ul>

        <EmptyState v-else icon="check" title="没有待完成的作业" compact />
      </SectionCard>
    </div>
  </div>
</template>