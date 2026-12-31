<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { contestApi } from '@/api/contest'
import CountdownTimer from '@/components/contest/CountdownTimer.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { fmtDate } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import type { Contest } from '@/types'

const route = useRoute()
const auth = useAuthStore()
const ui = useUiStore()

const contest = ref<Contest | null>(null)
const loading = ref(true)
const registering = ref(false)
const tab = ref<'desc' | 'problems' | 'board'>('desc')

const statusText = computed(() => {
  if (!contest.value) return ''
  return contest.value.status === 'running' ? '进行中' : contest.value.status === 'upcoming' ? '未开始' : '已结束'
})

/** 未开赛（非管理员）看不到题目列表，也就没有排行榜 */
const problemsOpen = computed(() => !!contest.value && (contest.value.status !== 'upcoming' || auth.isAdmin))

const tabs = computed(() => {
  const list: { key: 'desc' | 'problems' | 'board'; label: string }[] = [{ key: 'desc', label: '比赛说明' }]
  if (problemsOpen.value) {
    list.push({ key: 'problems', label: '题目列表' })
    list.push({ key: 'board', label: '排行榜' })
  }
  return list
})

const durationText = computed(() => {
  if (!contest.value) return ''
  const h = (+new Date(contest.value.endTime) - +new Date(contest.value.startTime)) / 3600000
  return `${h.toFixed(2)}h`
})

async function load(id: string) {
  loading.value = true
  try {
    contest.value = await contestApi.detail(id)
    tab.value = 'desc'
  } finally {
    loading.value = false
  }
}

async function register() {
  if (!auth.isLoggedIn) {
    ui.toast('请先登录后再报名', 'error')
    return
  }
  if (!contest.value) return
  registering.value = true
  try {
    await contestApi.register(contest.value.id)
    contest.value.registered = true
    contest.value.participantCount++
    ui.toast('报名成功', 'success')
  } finally {
    registering.value = false
  }
}

onMounted(() => load(String(route.params.id)))
watch(
  () => route.params.id,
  (id) => id && load(String(id))
)

// 赛题表格列（仅展示用）
const problemColumns = [
  { key: 'alias', label: '题号', width: '72px' },
  { key: 'title', label: '题目' },
  { key: 'score', label: '满分', width: '96px', align: 'right', mono: true },
  { key: 'acceptedCount', label: '通过人数', width: '112px', align: 'right', mono: true }
] as const
</script>

<template>
  <div class="page-wrap">
    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <template v-else-if="contest">
      <PageHeader :title="contest.title">
        <template #title-extra>
          <span class="chip" :class="contest.status === 'running' ? '!bg-ok-50 !text-ok-700' : contest.status === 'upcoming' ? '!bg-accent-50 !text-accent-700' : ''">
            {{ statusText }}
          </span>
          <span
            v-if="contest.rated"
            class="badge badge-amber"
            :title="contest.ratedAt ? '这场比赛的等级分已结算' : '结束后按名次结算等级分'"
          >
            <AppIcon name="trophy" size="w-3 h-3" />Rated{{ contest.ratedAt ? ' · 已结算' : '' }}
          </span>
          <span class="chip chip-outline num">Div.{{ contest.div || 3 }}</span>
        </template>
        <template #actions>
          <router-link :to="'/contests/' + contest.id + '/scoreboard'" class="btn btn-ghost btn-sm">
            {{ contest.status === 'ended' ? '查看最终榜单' : '实时榜单' }}
          </router-link>
          <button
            v-if="!contest.registered && contest.status !== 'ended'"
            class="btn btn-primary btn-sm"
            :disabled="registering"
            @click="register"
          >
            {{ registering ? '报名中…' : contest.status === 'running' ? '报名参赛' : '报名' }}
          </button>
          <span v-else-if="contest.registered" class="chip chip-brand">已报名</span>
        </template>
      </PageHeader>

      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3 mb-4">
        <StatTile label="题数" :value="contest.problems?.length || contest.problemCount || 0" unit="题" icon="book" />
        <StatTile label="参赛人数" :value="contest.participantCount" unit="人" icon="user" />
        <StatTile label="赛制" :value="contest.rule" icon="shield" />
        <StatTile label="封榜" :value="contest.freezeMinutes" unit="分钟" icon="clock" />
      </div>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_310px] gap-4 items-start">
        <!-- 左：说明 / 题目 / 榜单入口 -->
        <main class="card overflow-hidden min-w-0">
          <div class="flex items-center gap-1 px-3 border-b border-ink-100 overflow-x-auto">
            <button
              v-for="t in tabs"
              :key="t.key"
              class="tab whitespace-nowrap"
              :class="{ 'tab-active': tab === t.key }"
              @click="tab = t.key"
            >
              {{ t.label }}
            </button>
            <span v-if="!problemsOpen" class="ml-2 meta-muted whitespace-nowrap">比赛开始后公布题目、开放榜单</span>
          </div>

          <!-- 比赛说明 -->
          <div v-if="tab === 'desc'" class="p-5">
            <h2 class="section-title">比赛介绍</h2>
            <MarkdownView :content="contest.description" class="mt-2" />
            <div class="mt-5 pt-4 border-t border-ink-100 space-y-1.5 text-[12px] leading-6 text-ink-600">
              <p v-if="contest.rule === 'ACM'">ACM：按通过题数排名，罚时 = 首次通过用时 + 20 分钟 × 通过前失败次数。</p>
              <p v-else>OI：每题取最高分求和，同分按最后一次有效提交时间排名。</p>
              <p>封榜期间他人提交结果对公众隐藏，本人可见，比赛结束后解封。</p>
              <p v-if="contest.rated">本场计入等级分，结束后按参加人数与名次结算 rating；Div.{{ contest.div || 3 }} 的涨降幅按难度系数缩放。</p>
            </div>
          </div>

          <!-- 题目列表 -->
          <div v-else-if="tab === 'problems'">
            <div class="px-4 py-3 border-b border-ink-100 flex items-center justify-between gap-2">
              <span class="panel-title">赛题</span>
              <router-link :to="'/submissions?contestId=' + contest.id" class="link text-[12px]">本场评测记录 →</router-link>
            </div>
            <DataTable :columns="problemColumns" :rows="contest.problems || []" row-key="problemId">
              <template #cell-title="{ row }">
                <router-link :to="'/problems/' + row.displayId" class="item-title hover:text-brand-700">
                  <span class="num text-[12px] text-ink-400 mr-1.5">{{ row.displayId }}</span>{{ row.title }}
                </router-link>
              </template>
              <template #empty>
                <EmptyState icon="inbox" title="暂无题目" compact />
              </template>
            </DataTable>
          </div>

          <!-- 排行榜入口 -->
          <div v-else-if="tab === 'board'" class="p-8 text-center">
            <p class="text-[13px] text-ink-700">实时榜单在独立页面打开，支持自动刷新</p>
            <p class="meta-muted mt-1.5">
              {{ contest.status === 'ended' ? '比赛已结束，最终榜单已解封。' : '比赛进行中，封榜期间他人结果隐藏。' }}
            </p>
            <router-link :to="'/contests/' + contest.id + '/scoreboard'" class="btn btn-primary mt-4">打开排行榜</router-link>
          </div>
        </main>

        <!-- 右：信息栏 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="比赛状态">
            <template v-if="contest.status === 'upcoming'">
              <div class="section-title">离开始还有</div>
              <div class="mt-1.5 text-[17px] text-ink-900 num">
                <CountdownTimer :target="contest.startTime" />
              </div>
              <p class="mt-2 text-[12px] text-ink-500">{{ contest.registered ? '您已报名，开赛后来这里看题。' : '您还没有报名本场比赛。' }}</p>
              <div v-if="contest.registered" class="mt-3 h-9 rounded-xl bg-brand-50 text-brand-700 text-[13px] grid place-items-center">已报名</div>
            </template>

            <template v-else-if="contest.status === 'running'">
              <div class="text-[13px] font-medium text-ok-700">比赛进行中</div>
              <div class="mt-1.5 text-[17px] text-ink-900 num">
                <CountdownTimer :target="contest.endTime" prefix="距结束" />
              </div>
              <p class="mt-2 text-[12px] text-ink-500">
                {{ contest.registered ? '您已参赛，加油。' : '您还没有报名，现在报名仍可参赛。' }}
              </p>
            </template>

            <template v-else>
              <div class="flex items-center gap-2">
                <span class="section-title">比赛已经结束了</span>
                <span class="badge badge-gray">已结束</span>
              </div>
              <p class="mt-1.5 text-[12px] text-ink-500 leading-5">
                排行榜非实时更新，提交出分到榜单更新最多约 1 分钟时间差。
              </p>
            </template>
          </SectionCard>

          <SectionCard title="比赛信息">
            <dl class="text-[12px] space-y-2">
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">比赛编号</dt><dd class="text-ink-700 num">{{ contest.id }}</dd></div>
              <div class="flex">
                <dt class="w-[68px] text-ink-400 shrink-0">举办者</dt>
                <dd class="text-brand-700 truncate">{{ contest.hostTeam || 'FS OJ 官方团队' }}</dd>
              </div>
              <div class="flex items-center">
                <dt class="w-[68px] text-ink-400 shrink-0">比赛类型</dt>
                <dd class="flex items-center gap-1 flex-wrap">
                  <span class="badge badge-blue">{{ contest.rule }}</span>
                  <span class="badge badge-red">官方比赛</span>
                  <span v-if="contest.rated" class="badge badge-amber">Rated</span>
                </dd>
              </div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">开始时间</dt><dd class="num text-ink-700">{{ fmtDate(contest.startTime) }}</dd></div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">结束时间</dt><dd class="num text-ink-700">{{ fmtDate(contest.endTime) }}</dd></div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">比赛时长</dt><dd class="num text-ink-700">{{ durationText }}</dd></div>
            </dl>
          </SectionCard>

          <SectionCard title="赛制与纪律">
            <div class="flex items-center gap-1.5">
              <AppIcon name="trophy" size="w-4 h-4" :class="contest.rated ? 'text-accent-500' : 'text-ink-300'" />
              <span class="text-[13px] font-semibold text-ink-900">本场{{ contest.rated ? '计入' : '不计入' }}等级分</span>
            </div>
            <p class="mt-1.5 text-[12px] text-ink-500 leading-5">
              <template v-if="contest.rated">
                比赛结束后等级分会根据排名进行更新。本场难度 Div.{{ contest.div || 3 }}，人数越多、名次越靠前，加分越多。
              </template>
              <template v-else>这一场不结算 rating，只影响题目通过记录。</template>
            </p>
            <p v-if="contest.rated && !contest.registered" class="mt-1.5 text-[12px] text-accent-700">
              您没有报名参加，不会参与等级分评定。
            </p>
            <div class="mt-3 pt-3 border-t border-ink-100 flex items-center gap-1.5">
              <AppIcon name="shield" size="w-4 h-4" class="text-brand-600" />
              <span class="text-[13px] font-semibold text-ink-900">本场比赛纪律</span>
            </div>
            <p class="mt-1.5 text-[12px] text-ink-500 leading-5">
              比赛期间抄袭、交流题解会被判违规：该场成绩清零，情节严重按校规处理。
            </p>
          </SectionCard>
        </aside>
      </div>
    </template>
  </div>
</template>
