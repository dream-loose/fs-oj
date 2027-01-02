<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { announcementApi } from '@/api/announcement'
import { contestApi } from '@/api/contest'
import { discussionApi } from '@/api/discussion'
import { problemApi } from '@/api/problem'
import { siteApi } from '@/api/site'
import { statsApi } from '@/api/stats'
import type { PublicAdmin } from '@/api/site'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import { fmtShortDate, fromNow } from '@/utils/format'
import type { Announcement, Contest, Discussion, Problem } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'
import { plainText } from '@/utils/markdown'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()

const contests = ref<Contest[]>([])
const discussions = ref<Discussion[]>([])
const admins = ref<PublicAdmin[]>([])
const allProblems = ref<Problem[]>([])
const rank = ref<any[]>([])
const announcements = ref<Announcement[]>([])
const pinnedBusy = ref<number | null>(null)
const jumpId = ref('')

/** 近期比赛优先：进行中 → 未开始（按开赛时间）→ 已结束（最近的在前） */
const nearContests = computed(() =>
  contests.value
    .slice()
    .sort((a, b) => {
      const rank = (c: Contest) => (c.status === 'running' ? 0 : c.status === 'upcoming' ? 1 : 2)
      if (rank(a) !== rank(b)) return rank(a) - rank(b)
      if (a.status === 'ended') return +new Date(b.startTime) - +new Date(a.startTime)
      return +new Date(a.startTime) - +new Date(b.startTime)
    })
    .slice(0, 6)
)

const statusMeta: Record<string, { label: string; cls: string }> = {
  running: { label: '进行中', cls: 'badge-blue' },
  upcoming: { label: '未开始', cls: 'badge-gray' },
  ended: { label: '已结束', cls: 'badge-gray' }
}

onMounted(async () => {
  const [c, d, p, r] = await Promise.all([
    contestApi.list(),
    discussionApi.list({ pageSize: 8, sort: 'new' }),
    problemApi.list({ pageSize: 200 }),
    statsApi.rank()
  ])
  contests.value = c
  discussions.value = d.list
  allProblems.value = p.list
  rank.value = r
})

const levelDot: Record<string, string> = {
  info: 'bg-brand-500',
  tip: 'bg-sky-500',
  warn: 'bg-accent-500'
}

onMounted(async () => {
  // 公告与管理名单是锦上添花，拿不到就不显示，别影响首页其它数据
  try {
    announcements.value = await announcementApi.list(5)
  } catch {
    announcements.value = []
  }
  try {
    admins.value = await siteApi.admins()
  } catch {
    admins.value = []
  }
})

async function reloadDiscussions() {
  const r = await discussionApi.list({ pageSize: 8, sort: 'new' })
  discussions.value = r.list
}

/** 管理员把帖子置顶 / 取消置顶（当公告用） */
async function togglePin(d: Discussion) {
  if (pinnedBusy.value) return
  pinnedBusy.value = d.id
  try {
    await discussionApi.pin(d.id, !d.isPinned)
    ui.toast(d.isPinned ? '已取消置顶' : '已置顶，首页会排在最前')
    await reloadDiscussions()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  } finally {
    pinnedBusy.value = null
  }
}

function goJump() {
  const raw = jumpId.value.trim().toUpperCase()
  if (!raw) return
  const normalized = /^\d+$/.test(raw) ? `P${raw}` : raw
  const hit = allProblems.value.find((p) => p.displayId.toUpperCase() === normalized)
  if (hit) router.push(`/problems/${hit.displayId}`)
  else ui.toast(`题库里没有 ${raw}`, 'error')
}

function randomProblem() {
  if (!allProblems.value.length) return
  const pick = allProblems.value[Math.floor(Math.random() * allProblems.value.length)]
  router.push(`/problems/${pick.displayId}`)
}

const rankTone = (i: number) =>
  i === 0 ? 'bg-accent-100 text-accent-700' : i === 1 ? 'bg-ink-100 text-ink-600' : i === 2 ? 'bg-orange-50 text-orange-700' : 'text-ink-400'
</script>

<template>
  <div class="page-wrap">
    <!-- 左右两栏：左边是比赛 / 讨论主内容，右边是公告 / 跳题 / 榜单窄栏 -->
    <div class="grid grid-cols-12 gap-4 items-stretch">
      <!-- ============ 左主列 ============ -->
      <div class="col-span-12 lg:col-span-8 flex flex-col gap-4 min-w-0">
        <!-- 近期比赛 -->
        <SectionCard title="近期比赛" icon="trophy" flush>
          <template #extra>
            <router-link to="/contests" class="link text-[12px]">全部 →</router-link>
          </template>
          <div v-if="!nearContests.length" class="flex-1 px-4 min-h-[236px] grid place-items-center">
            <EmptyState icon="trophy" title="还没有比赛" compact>
              <router-link to="/contests" class="btn btn-primary btn-sm">去看看比赛</router-link>
            </EmptyState>
          </div>
          <div v-else class="p-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <router-link
                v-for="c in nearContests"
                :key="c.id"
                :to="`/contests/${c.id}`"
                class="group rounded-xl border border-ink-200 hover:border-brand-300 hover:-translate-y-0.5 hover:shadow-card-hover transition-all duration-200 p-3.5 min-h-[104px] flex flex-col"
              >
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span class="badge" :class="statusMeta[c.status]?.cls">{{ statusMeta[c.status]?.label }}</span>
                  <span v-if="c.rated" class="badge badge-amber">Rated</span>
                  <span class="chip chip-outline num">Div.{{ c.div || 3 }}</span>
                  <span class="ml-auto text-[12px] text-ink-400 num shrink-0">{{ c.participantCount }} 人</span>
                </div>
                <p class="mt-2.5 text-[14px] font-semibold text-ink-900 truncate group-hover:text-brand-700">{{ c.title }}</p>
                <div class="mt-auto pt-2 flex items-center gap-2 text-[12px] text-ink-400">
                  <span class="shrink-0">{{ c.rule }}</span>
                  <span class="truncate num">{{ fmtShortDate(c.startTime) }} → {{ fmtShortDate(c.endTime) }}</span>
                </div>
              </router-link>
            </div>
          </div>
        </SectionCard>

        <!-- 最近讨论：两列卡片，整卡可点 -->
        <SectionCard title="最近讨论" icon="chat" flush class="flex-1">
          <template #extra>
            <router-link to="/discuss" class="link text-[12px]">进入讨论区 →</router-link>
          </template>
          <div v-if="!discussions.length" class="flex-1 px-4 min-h-[336px] grid place-items-center">
            <EmptyState icon="chat" title="还没有帖子" compact>
              <router-link to="/discuss" class="btn btn-primary btn-sm">去讨论区</router-link>
            </EmptyState>
          </div>
          <div v-else class="p-4">
            <div class="grid grid-cols-1 xl:grid-cols-2 gap-3">
              <router-link
                v-for="d in discussions"
                :key="d.id"
                :to="`/discuss/${d.id}`"
                class="group block rounded-xl border border-ink-200 hover:border-brand-300 hover:-translate-y-0.5 hover:shadow-card-hover transition-all duration-200 p-3.5"
              >
                <div class="flex items-start gap-2.5">
                  <span class="w-8 h-8 shrink-0 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[12px] font-semibold overflow-hidden">
                    <img v-if="d.authorAvatar" :src="d.authorAvatar" alt="" class="w-full h-full object-cover" />
                    <span v-else>{{ (d.authorName || 'U').slice(0, 1) }}</span>
                  </span>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-1.5">
                      <span v-if="d.isPinned" class="chip chip-accent !px-1.5 shrink-0">置顶</span>
                      <span class="text-[13px] font-semibold leading-5 text-ink-900 truncate group-hover:text-brand-700">{{ d.title }}</span>
                      <button
                        v-if="auth.isAdmin"
                        class="ml-auto shrink-0 text-[12px] px-1.5 py-0.5 rounded-lg transition-colors"
                        :class="d.isPinned ? 'text-ink-500 hover:text-rose-600' : 'text-ink-400 hover:text-accent-700'"
                        :title="d.isPinned ? '取消置顶' : '置顶（当公告用）'"
                        @click.stop.prevent="togglePin(d)"
                      >
                        {{ d.isPinned ? '取消置顶' : '置顶' }}
                      </button>
                    </div>
                    <p class="mt-1.5 text-[12px] leading-5 text-ink-500 line-clamp-2">{{ plainText(d.content, 72) }}</p>
                    <div class="mt-2 flex items-center gap-2 text-[12px] text-ink-400">
                      <span class="chip shrink-0" :class="d.type === 'solution' ? 'chip-brand' : ''">{{ d.type === 'solution' ? '题解' : '讨论' }}</span>
                      <span v-if="d.problemDisplayId" class="num text-brand-700 shrink-0">{{ d.problemDisplayId }}</span>
                      <span class="truncate">{{ d.authorName }} · {{ fromNow(d.createdAt) }}</span>
                      <span class="ml-auto shrink-0 num">{{ d.commentCount }} 回复</span>
                    </div>
                  </div>
                </div>
              </router-link>
            </div>
          </div>
        </SectionCard>
      </div>

      <!-- ============ 右侧窄栏 ============ -->
      <div class="col-span-12 lg:col-span-4 flex flex-col gap-4 min-w-0">
        <!-- 跳题（原来占满宽度的 Hero，收成窄栏一块；有自定义背景时半透明，让底图透出来） -->
        <section class="hero-jump rounded-2xl overflow-hidden relative">
          <div
            class="absolute inset-0 opacity-[0.16]"
            style="background-image: radial-gradient(#ffffff 1px, transparent 1px); background-size: 18px 18px"
          ></div>
          <div class="relative p-4">
            <div class="flex items-center gap-2.5">
              <img src="/logo.png" alt="FS OJ" class="w-9 h-9 object-contain rounded-xl bg-white/95 p-1" />
              <div class="min-w-0">
                <h1 class="text-[17px] font-bold text-white leading-6 tracking-[-0.02em]">FS OJ</h1>
                <p class="text-[11px] text-white/70 mt-0.5">题库 / 训练 / 比赛 / 讨论</p>
              </div>
            </div>

            <div class="mt-3.5 space-y-2">
              <input
                v-model="jumpId"
                class="filter-field w-full !bg-white/95 !border-transparent hover:!border-white focus:!bg-white"
                placeholder="题号或标题，回车跳转"
                @keyup.enter="goJump"
              />
              <div class="grid grid-cols-2 gap-2">
                <button class="btn btn-primary !bg-white !text-brand-700 !border-white hover:!bg-brand-50" @click="goJump">跳转</button>
                <button class="btn !bg-white/15 !text-white !border-white/25 hover:!bg-white/25" @click="randomProblem">随机跳题</button>
              </div>
            </div>

            <div class="mt-3 flex flex-wrap items-center gap-1.5">
              <router-link to="/problems" class="chip !bg-white/15 !text-white !border-white/20 hover:!bg-white/25">题库</router-link>
              <router-link to="/train" class="chip !bg-white/15 !text-white !border-white/20 hover:!bg-white/25">训练</router-link>
              <router-link to="/contests" class="chip !bg-white/15 !text-white !border-white/20 hover:!bg-white/25">比赛</router-link>
              <router-link to="/discuss" class="chip !bg-white/15 !text-white !border-white/20 hover:!bg-white/25">讨论</router-link>
              <router-link :to="auth.isLoggedIn ? `/u/${auth.user?.username}` : '/login'" class="chip !bg-white/15 !text-white !border-white/20 hover:!bg-white/25">
                我的主页
              </router-link>
            </div>
          </div>
        </section>

        <!-- 本站公告 -->
        <SectionCard title="本站公告" icon="bell" flush>
          <ul v-if="announcements.length" class="divide-y divide-ink-100">
            <li v-for="a in announcements" :key="a.id" class="transition-colors duration-150 hover:bg-brand-50/40">
              <router-link :to="`/announcements/${a.id}`" class="px-4 py-3 flex gap-2.5">
                <span class="mt-[7px] w-1.5 h-1.5 rounded-full shrink-0" :class="levelDot[a.level] || 'bg-ink-300'"></span>
                <div class="min-w-0">
                  <span class="item-title block truncate">
                    <span v-if="a.isPinned" class="chip chip-accent !px-1.5 mr-1 align-middle">置顶</span>{{ a.title }}
                  </span>
                  <span class="block text-[12px] leading-5 text-ink-500 line-clamp-2 mt-0.5">{{ plainText(a.content, 90) }}</span>
                </div>
              </router-link>
            </li>
          </ul>
          <EmptyState v-else icon="bell" title="暂无公告" compact />

          <div v-if="admins.length" class="px-4 py-3 border-t border-ink-100">
            <p class="section-title mb-2">管理团队</p>
            <div class="flex flex-wrap gap-1.5">
              <router-link
                v-for="u in admins"
                :key="u.id"
                :to="`/u/${u.username}`"
                class="inline-flex items-center gap-1 rounded-full border border-ink-200 pl-0.5 pr-2 py-0.5 text-[12px] text-ink-600 hover:border-brand-300 hover:text-brand-700 transition-colors"
              >
                <img v-if="u.avatarUrl" :src="u.avatarUrl" alt="" class="w-4 h-4 rounded-full object-cover" />
                <span v-else class="w-4 h-4 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[12px] font-semibold">
                  {{ (u.nickname || u.username).slice(0, 1) }}
                </span>
                {{ u.nickname || u.username }}
              </router-link>
            </div>
          </div>
        </SectionCard>

        <!-- 通过榜 -->
        <SectionCard title="通过榜" icon="trending" flush>
          <template #extra>
            <router-link to="/problems" class="link text-[12px]">去刷题 →</router-link>
          </template>
          <div v-if="!rank.length" class="p-4">
            <EmptyState icon="trending" title="暂无数据" compact />
          </div>
          <ul v-else class="divide-y divide-ink-100">
            <li v-for="(u, i) in rank.slice(0, 8)" :key="u.username" class="transition-colors duration-150 hover:bg-brand-50/40">
              <router-link :to="`/u/${u.username}`" class="flex items-center gap-2.5 px-4 py-2.5">
                <span class="w-6 h-6 shrink-0 grid place-items-center rounded-lg text-[12px] font-bold num" :class="rankTone(i)">{{ i + 1 }}</span>
                <span class="truncate text-[13px] font-medium text-ink-700">{{ u.nickname || u.username }}</span>
                <span class="ml-auto text-[12px] text-ink-400 num shrink-0">{{ u.solvedCount ?? u.acceptCount ?? 0 }} 题</span>
              </router-link>
            </li>
          </ul>
        </SectionCard>

        <!-- 快捷入口 + 运行信息，合成一张，避免右栏太碎 -->
        <SectionCard title="快捷入口" icon="arrow-right">
          <div class="grid grid-cols-2 gap-2">
            <router-link to="/problems" class="btn btn-ghost">题库</router-link>
            <router-link to="/contests" class="btn btn-ghost">比赛</router-link>
            <router-link to="/discuss" class="btn btn-ghost">讨论</router-link>
            <router-link :to="auth.isLoggedIn ? `/u/${auth.user?.username}` : '/login'" class="btn btn-ghost">我的主页</router-link>
          </div>
          <ul class="mt-3 pt-3 border-t border-ink-100 space-y-1.5 text-[12px] text-ink-400">
            <li class="flex items-center gap-2">
              <AppIcon name="cpu" size="w-3.5 h-3.5" class="text-ink-300" />判题：go-judge 沙箱
            </li>
            <li class="flex items-center gap-2">
              <AppIcon name="shield" size="w-3.5 h-3.5" class="text-ink-300" />数据：SQLite
            </li>
            <li class="flex items-center gap-2">
              <AppIcon name="link" size="w-3.5 h-3.5" class="text-ink-300" />
              <a href="/api/v1/health" target="_blank" class="link">后端健康检查</a>
            </li>
          </ul>
        </SectionCard>
      </div>
    </div>
  </div>
</template>
