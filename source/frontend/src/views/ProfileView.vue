<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { userApi } from '@/api/user'
import { creditApi } from '@/api/credit'
import { ratingApi } from '@/api/rating'
import RatingChart from '@/components/profile/RatingChart.vue'
import type { RatingDetail } from '@/types'
import { problemApi } from '@/api/problem'
import { useAuthStore } from '@/stores/auth'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import SubmitCalendar from '@/components/common/SubmitCalendar.vue'
import type { SubmitCalendar as SubmitCalendarData } from '@/types'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
import { difficultyMeta } from '@/utils/difficulty'
import { fmtDate, fmtMemory, fmtTime, formatUid, percent } from '@/utils/format'
import type { Problem, User } from '@/types'
import UserTag from '@/components/common/UserTag.vue'

const route = useRoute()
const auth = useAuthStore()
const favorites = ref<Problem[]>([])
const user = ref<User | null>(null)
const stats = ref<any>(null)
const cal = ref<SubmitCalendarData | null>(null)
const creditTotal = ref<number | null>(null)
const rating = ref<RatingDetail | null>(null)
const loading = ref(true)

async function load(username: string) {
  loading.value = true
  try {
    const [u, s, c] = await Promise.all([
      userApi.profile(username),
      userApi.stats(username),
      userApi.calendar(username).catch(() => null)
    ])
    user.value = u
    stats.value = s
    cal.value = c
    // 咕值单独拉：拉不到不影响主页其他内容
    creditApi
      .of(username)
      .then((r) => (creditTotal.value = r.summary.total))
      .catch(() => (creditTotal.value = null))
    // 等级分同理，单独拉
    ratingApi
      .of(username)
      .then((r) => (rating.value = r))
      .catch(() => (rating.value = null))
  } finally {
    loading.value = false
  }
}

const isMe = computed(() => !!auth.user && auth.user.username === String(route.params.username))

async function loadFavorites() {
  if (!isMe.value) {
    favorites.value = []
    return
  }
  try {
    const res = await problemApi.myFavorites({ pageSize: 100 })
    favorites.value = res.list
  } catch {
    favorites.value = []
  }
}

watch(isMe, () => loadFavorites(), { immediate: true })

onMounted(() => load(String(route.params.username)))
watch(
  () => route.params.username,
  (name) => name && load(String(name))
)
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div v-if="loading" class="card card-pad text-center py-16 text-sm text-slate-400">加载中…</div>

    <template v-else-if="user">
      <div class="card card-pad mb-4">
        <div class="flex flex-wrap items-center gap-5">
          <span class="w-16 h-16 rounded-full bg-brand-100 text-brand-700 grid place-items-center text-2xl font-semibold">
            {{ user.nickname.slice(0, 1) }}
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <h1 class="text-xl font-semibold" :class="(user as any).cheatMark ? 'text-amber-800' : 'text-slate-900'">{{ user.nickname }}</h1>
              <span class="chip">@{{ user.username }}</span>
              <span class="chip !text-slate-500 font-mono">UID {{ formatUid(user.id) }}</span>
              <UserTag :role="user.role" :cheat="(user as any).cheatMark" />
              <span v-if="user.isBanned" class="chip !bg-rose-50 !text-rose-600">已封禁</span>
            </div>
            <p class="mt-1 text-sm text-slate-500">{{ user.bio || '这个人很懒，什么都没有写。' }}</p>
            <p class="mt-1 text-xs text-slate-400">加入于 {{ fmtDate(user.createdAt) }}</p>
          </div>
          <router-link v-if="user.username === $route.params.username" to="/settings" class="btn btn-ghost btn-sm">
            编辑资料
          </router-link>
        </div>

        <div class="grid grid-cols-2 md:grid-cols-5 gap-3 mt-5">
          <div class="rounded bg-slate-50 px-4 py-3">
            <p class="text-xs text-slate-400">通过题目</p>
            <p class="mt-1 text-xl font-semibold text-slate-900">{{ stats?.solvedCount }}</p>
          </div>
          <div class="rounded bg-slate-50 px-4 py-3">
            <p class="text-xs text-slate-400">总提交</p>
            <p class="mt-1 text-xl font-semibold text-slate-900">{{ stats?.submitCount }}</p>
          </div>
          <div class="rounded bg-slate-50 px-4 py-3">
            <p class="text-xs text-slate-400">通过率</p>
            <p class="mt-1 text-xl font-semibold text-slate-900">{{ percent(stats?.acceptCount || 0, stats?.submitCount || 1) }}</p>
          </div>
          <router-link
            :to="`/credit/${user.username}`"
            class="rounded bg-slate-50 px-4 py-3 hover:bg-brand-50 transition group"
          >
            <p class="text-xs text-slate-400 group-hover:text-brand-700">咕值</p>
            <p class="mt-1 text-xl font-semibold text-brand-700 tabular-nums">
              {{ creditTotal ?? '—' }}<span class="text-[11px] font-normal text-slate-400"> /400</span>
            </p>
          </router-link>
          <router-link to="/rating" class="rounded bg-slate-50 px-4 py-3 hover:bg-brand-50 transition group">
            <p class="text-xs text-slate-400 group-hover:text-brand-700">等级分</p>
            <p class="mt-1 text-xl font-semibold text-slate-900 tabular-nums">
              {{ rating?.rating ?? '—' }}
              <span v-if="rating && rating.rating > 0" class="text-[11px] font-normal text-slate-400">#{{ rating.rank }}</span>
              <span v-else-if="rating" class="text-[11px] font-normal text-slate-400">未上榜</span>
            </p>
          </router-link>
        </div>
      </div>

      <section v-if="rating" class="card p-4 mb-4">
        <div class="flex flex-wrap items-baseline justify-between gap-2 mb-2">
          <h2 class="text-sm font-medium text-ink-800">等级分</h2>
          <div class="text-[11px] text-ink-400">
            当前 <span class="font-semibold text-slate-800 tabular-nums">{{ rating.rating }}</span>
            <span class="mx-1 text-slate-300">·</span>最高 <span class="tabular-nums">{{ rating.maxRating }}</span>
            <span class="mx-1 text-slate-300">·</span>{{ rating.contests }} 场
          </div>
        </div>
        <RatingChart
          :points="rating.history"
          :init-rating="rating.initRating"
          :current="rating.rating"
        />
      </section>

      <section class="card p-4 mb-4 overflow-hidden">
        <div class="flex flex-wrap items-baseline justify-between gap-2 mb-3">
          <h2 class="text-sm font-medium text-ink-800">提交日历</h2>
          <span class="text-[11px] text-ink-400">半年内的提交与通过情况，颜色越深提交越多</span>
        </div>
        <SubmitCalendar v-if="cal" :days="cal.days" :weeks="26" />
        <p v-else class="text-[12px] text-ink-400 py-6 text-center">还没有提交记录</p>
      </section>

      <div class="grid lg:grid-cols-[300px_minmax(0,1fr)] gap-4 items-start">
        <div class="card card-pad">
          <h2 class="text-sm font-medium text-slate-800 mb-3">难度分布</h2>
          <div v-for="d in stats?.byDifficulty || []" :key="d.difficulty" class="mb-3">
            <div class="flex items-center justify-between text-xs mb-1">
              <span :style="{ color: difficultyMeta(d.difficulty).color }">{{ difficultyMeta(d.difficulty).name }}</span>
              <span class="text-slate-400 font-mono">{{ d.solved }} / {{ d.total }}</span>
            </div>
            <div class="h-1.5 rounded-full bg-slate-100 overflow-hidden">
              <div
                class="h-full rounded-full"
                :style="{ width: (d.total ? (d.solved / d.total) * 100 : 0) + '%', backgroundColor: difficultyMeta(d.difficulty).color }"
              ></div>
            </div>
          </div>

          <h2 class="text-sm font-medium text-slate-800 mt-5 mb-2">评测分布</h2>
          <div class="flex flex-wrap gap-1.5">
            <span v-for="(count, v) in stats?.verdictCount || {}" :key="v" class="flex items-center gap-1">
              <VerdictBadge :verdict="String(v)" size="sm" />
              <span class="text-xs text-slate-400 mr-1">{{ count }}</span>
            </span>
          </div>
        </div>

        <div class="card overflow-hidden">
          <div class="px-5 py-3.5 border-b border-slate-100 flex items-center justify-between">
            <h2 class="text-sm font-medium text-slate-800">最近提交</h2>
            <router-link :to="`/submissions?userId=${user.id}`" class="text-xs text-brand-600 hover:underline">全部 →</router-link>
          </div>
          <table class="table-base">
            <thead>
              <tr>
                <th class="w-24">状态</th>
                <th>题目</th>
                <th class="w-24 text-right">用时</th>
                <th class="w-24 text-right">内存</th>
                <th class="w-36 text-right">时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="s in stats?.recent || []" :key="s.id">
                <td>
                  <router-link :to="`/submissions/${s.id}`"><VerdictBadge :verdict="s.verdict" size="sm" /></router-link>
                </td>
                <td>
                  <router-link :to="`/problems/${s.problemDisplayId}`" class="text-sm text-slate-700 hover:text-brand-700">
                    <span class="font-mono text-xs text-slate-400 mr-1">{{ s.problemDisplayId }}</span>{{ s.problemTitle }}
                  </router-link>
                </td>
                <td class="text-right text-xs font-mono text-slate-500">{{ fmtTime(s.timeUsedMs) }}</td>
                <td class="text-right text-xs font-mono text-slate-500">{{ fmtMemory(s.memoryUsedKb) }}</td>
                <td class="text-right text-xs text-slate-400">{{ fmtDate(s.createdAt) }}</td>
              </tr>
              <tr v-if="!stats?.recent?.length">
                <td colspan="5" class="text-center text-sm text-slate-400 py-10">还没有提交记录</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <section v-if="isMe" class="card overflow-hidden mt-4">
        <div class="panel-head">
          <span class="panel-title">我收藏的题目</span>
          <span class="text-[11px] text-ink-400">{{ favorites.length }} 道 · 在题库列表点 ☆ 也能收藏</span>
        </div>
        <table class="table-base">
          <thead>
            <tr>
              <th class="w-20">编号</th>
              <th>题目</th>
              <th class="w-32">难度</th>
              <th class="w-20 text-right">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in favorites" :key="p.id">
              <td class="font-mono text-xs text-ink-400">{{ p.displayId }}</td>
              <td>
                <router-link :to="`/problems/${p.displayId}`" class="text-sm text-ink-800 hover:text-brand-700">{{ p.title }}</router-link>
              </td>
              <td><DifficultyBadge :value="p.difficulty" /></td>
              <td class="text-right text-[12px]">
                <span v-if="p.myStatus === 'solved'" class="text-brand-700">已通过</span>
                <span v-else-if="p.myStatus === 'attempted'" class="text-amber-600">尝试过</span>
                <span v-else class="text-ink-400">未做</span>
              </td>
            </tr>
            <tr v-if="!favorites.length">
              <td colspan="4" class="text-center text-sm text-ink-400 py-8">还没有收藏的题目</td>
            </tr>
          </tbody>
        </table>
      </section>
    </template>
  </div>
</template>
