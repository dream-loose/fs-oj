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
  running: { label: '进行中', cls: 'text-brand-700 bg-brand-50 border-brand-200' },
  upcoming: { label: '未开始', cls: 'text-ink-600 bg-ink-50 border-ink-200' },
  ended: { label: '已结束', cls: 'text-rose-600 bg-rose-50 border-rose-200' }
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
  warn: 'bg-amber-500'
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
</script>

<template>
  <div class="page-wrap">
    <div class="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
      <!-- 主列 -->
      <div class="space-y-4 min-w-0">
        <!-- 问题跳转 -->
        <section class="card">
          <div class="panel-head">
            <span class="panel-title">问题跳转</span>
          </div>
          <div class="p-4 flex flex-col sm:flex-row gap-2">
            <input v-model="jumpId" class="input flex-1" placeholder="输入题号或标题" @keyup.enter="goJump" />
            <button class="btn btn-primary sm:w-24" @click="goJump">跳转</button>
            <button class="btn btn-ghost sm:w-28" @click="randomProblem">随机跳题</button>
          </div>
        </section>

        <!-- 近期比赛 -->
        <section class="card">
          <div class="panel-head">
            <span class="panel-title">近期比赛</span>
            <router-link to="/contests" class="text-[12px] text-brand-700 hover:underline">全部比赛 →</router-link>
          </div>
          <div class="p-3">
            <div v-if="!contests.length" class="py-6 text-center text-[13px] text-ink-400">还没有比赛</div>
            <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
              <router-link
                v-for="c in nearContests"
                :key="c.id"
                :to="`/contests/${c.id}`"
                class="group border border-ink-200 rounded px-3 py-2.5 hover:border-brand-300 hover:bg-brand-50/30 transition"
              >
                <div class="flex items-center gap-1.5">
                  <span class="text-[11px] h-5 px-1.5 inline-flex items-center rounded-[3px] border shrink-0" :class="statusMeta[c.status]?.cls">
                    {{ statusMeta[c.status]?.label }}
                  </span>
                  <span
                    v-if="c.rated"
                    class="text-[10px] h-5 px-1 inline-flex items-center rounded-[3px] border border-amber-300 bg-amber-50 text-amber-700 shrink-0 font-medium"
                    title="计入等级分"
                  >Rated</span>
                  <span class="text-[10px] h-5 px-1 inline-flex items-center rounded-[3px] border border-brand-200 bg-brand-50 text-brand-700 shrink-0">
                    Div.{{ c.div || 3 }}
                  </span>
                  <span class="ml-auto text-[11px] text-ink-400 shrink-0 tabular-nums">{{ c.participantCount }} 人</span>
                </div>
                <p class="mt-1.5 text-[13px] font-medium text-ink-800 truncate group-hover:text-brand-700">{{ c.title }}</p>
                <div class="mt-1 flex items-center gap-2 text-[11px] text-ink-400">
                  <span class="shrink-0">{{ c.rule }}</span>
                  <span class="truncate">{{ fmtShortDate(c.startTime) }} → {{ fmtShortDate(c.endTime) }}</span>
                </div>
              </router-link>
            </div>
          </div>
        </section>

        <!-- 最近讨论（管理员可置顶当公告） -->
        <section class="card">
          <div class="panel-head">
            <span class="panel-title">最近讨论</span>
            <router-link to="/discuss" class="text-[12px] text-brand-700 hover:underline">进入讨论区 →</router-link>
          </div>
          <div class="p-3">
            <div v-if="!discussions.length" class="py-6 text-center text-[13px] text-ink-400">还没有帖子</div>
            <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-2.5">
              <div
                v-for="d in discussions"
                :key="d.id"
                class="group flex gap-2.5 border rounded px-3 py-2.5 transition cursor-pointer"
                :class="d.isPinned ? 'border-amber-200 bg-amber-50/40' : 'border-ink-200 hover:border-brand-300 hover:bg-brand-50/30'"
                @click="router.push(`/discuss/${d.id}`)"
              >
                <div class="w-8 h-8 shrink-0 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[13px] font-semibold overflow-hidden">
                  <img v-if="d.authorAvatar" :src="d.authorAvatar" alt="" class="w-full h-full object-cover" />
                  <span v-else>{{ (d.authorName || 'U').slice(0, 1) }}</span>
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-1.5">
                    <span v-if="d.isPinned" class="chip !py-0 !px-1 !text-[10px] !bg-amber-100 !text-amber-700 shrink-0">置顶</span>
                    <span class="text-[13px] text-ink-800 truncate group-hover:text-brand-700">{{ d.title }}</span>
                    <button
                      v-if="auth.isAdmin"
                      class="ml-auto shrink-0 text-[11px] px-1.5 py-0.5 rounded border transition"
                      :class="d.isPinned ? 'border-ink-200 text-ink-500 hover:text-rose-600 hover:border-rose-200' : 'border-transparent text-ink-400 hover:text-amber-600 hover:border-amber-200'"
                      :title="d.isPinned ? '取消置顶' : '置顶（当公告用）'"
                      @click.stop="togglePin(d)"
                    >
                      {{ d.isPinned ? '取消置顶' : '置顶' }}
                    </button>
                  </div>
                  <div class="mt-1 flex items-center gap-2 text-[11px] text-ink-400">
                    <span class="chip" :class="d.type === 'solution' ? '!bg-brand-50 !text-brand-700' : ''">
                      {{ d.type === 'solution' ? '题解' : '讨论' }}
                    </span>
                    <span v-if="d.problemDisplayId" class="text-brand-700">{{ d.problemDisplayId }}</span>
                    <span class="truncate">{{ d.authorName }} · {{ fromNow(d.createdAt) }}</span>
                    <span class="ml-auto shrink-0">{{ d.commentCount }} 回复</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </section>

      </div>

      <!-- 右列 -->
      <div class="space-y-4 min-w-0">
        <section class="card">
          <div class="panel-head">
            <span class="panel-title">本站公告</span>
            <router-link v-if="auth.isAdmin" to="/admin/announcements" class="text-[12px] text-brand-700 hover:underline">管理 →</router-link>
          </div>
          <ul class="p-3 space-y-2.5 text-[12.5px] leading-6 text-ink-600">
            <li v-for="a in announcements" :key="a.id" class="flex gap-2">
              <span class="mt-[9px] w-1.5 h-1.5 rounded-full shrink-0" :class="levelDot[a.level] || 'bg-ink-300'"></span>
              <div class="min-w-0">
                <router-link :to="`/announcements/${a.id}`" class="item-title hover:text-brand-700">
                  <span v-if="a.isPinned" class="chip !py-0 !px-1 !text-[10px] !bg-amber-50 !text-amber-600 mr-1 align-middle">置顶</span>{{ a.title }}
                </router-link>
                <router-link :to="`/announcements/${a.id}`" class="block text-[12px] leading-5 text-ink-500 hover:text-ink-700 line-clamp-3">{{ plainText(a.content, 110) }}</router-link>
              </div>
            </li>
            <li v-if="!announcements.length" class="text-ink-400">暂无公告</li>
          </ul>

          <!-- 管理团队：管理员名单在这里公示（侧栏不再单独放一块） -->
          <div class="px-3 pb-3">
            <div class="pt-2.5 border-t border-ink-100">
              <p class="section-title mb-1.5">管理团队</p>
              <div v-if="admins.length" class="flex flex-wrap gap-1.5">
                <router-link
                  v-for="u in admins"
                  :key="u.id"
                  :to="`/u/${u.username}`"
                  class="inline-flex items-center gap-1 rounded-full border border-ink-200 pl-0.5 pr-2 py-0.5 text-[12px] text-ink-600 hover:border-brand-300 hover:text-brand-700"
                >
                  <img v-if="u.avatarUrl" :src="u.avatarUrl" alt="" class="w-4 h-4 rounded-full object-cover" />
                  <span v-else class="w-4 h-4 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[10px] font-semibold">
                    {{ (u.nickname || u.username).slice(0, 1) }}
                  </span>
                  {{ u.nickname || u.username }}
                </router-link>
              </div>
              <p v-else class="text-[12px] text-ink-400">暂无管理员</p>
            </div>
          </div>
        </section>

        <section class="card">
          <div class="panel-head">
            <span class="panel-title">通过榜</span>
            <router-link to="/problems" class="text-[12px] text-brand-700 hover:underline">去刷题 →</router-link>
          </div>
          <div class="p-3">
            <div v-if="!rank.length" class="py-4 text-center text-[12px] text-ink-400">暂无数据</div>
            <div v-for="(u, i) in rank.slice(0, 8)" :key="u.username" class="flex items-center gap-2 py-1.5 text-[13px]">
              <span
                class="w-5 h-5 shrink-0 grid place-items-center rounded-sm text-[11px] font-semibold"
                :class="i === 0 ? 'bg-amber-100 text-amber-700' : i === 1 ? 'bg-ink-100 text-ink-600' : i === 2 ? 'bg-orange-100 text-orange-700' : 'text-ink-400'"
              >
                {{ i + 1 }}
              </span>
              <router-link :to="`/u/${u.username}`" class="truncate text-ink-700 hover:text-brand-700">{{ u.nickname || u.username }}</router-link>
              <span class="ml-auto text-[11px] text-ink-400 tabular-nums shrink-0">{{ u.solvedCount ?? u.acceptCount ?? 0 }} 题</span>
            </div>
          </div>
        </section>

        <section class="card">
          <div class="panel-head">
            <span class="panel-title">快捷入口</span>
          </div>
          <div class="p-3 grid grid-cols-2 gap-2">
            <router-link to="/problems" class="btn btn-ghost">题库</router-link>
            <router-link to="/contests" class="btn btn-ghost">比赛</router-link>
            <router-link to="/discuss" class="btn btn-ghost">讨论</router-link>
            <router-link :to="auth.isLoggedIn ? `/u/${auth.user?.username}` : '/login'" class="btn btn-ghost">我的主页</router-link>
          </div>
        </section>

        <section class="card">
          <div class="panel-head">
            <span class="panel-title">运行信息</span>
          </div>
          <ul class="p-3 space-y-1.5 text-[12px] text-ink-500">
            <li class="flex items-center gap-1.5"><AppIcon name="cpu" size="w-3.5 h-3.5" class="text-ink-400" /> 判题：go-judge 沙箱</li>
            <li class="flex items-center gap-1.5"><AppIcon name="shield" size="w-3.5 h-3.5" class="text-ink-400" /> 数据：SQLite</li>
            <li class="flex items-center gap-1.5">
              <AppIcon name="link" size="w-3.5 h-3.5" class="text-ink-400" />
              <a href="/api/v1/health" target="_blank" class="hover:text-brand-700">后端健康检查</a>
            </li>
          </ul>
        </section>
      </div>
    </div>
  </div>
</template>
