<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { userApi } from '@/api/user'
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
import { assetUrl } from '@/api/social'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()
const auth = useAuthStore()
const favorites = ref<Problem[]>([])
const user = ref<User | null>(null)
const stats = ref<any>(null)
const cal = ref<SubmitCalendarData | null>(null)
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
    // 等级分单独拉，拉不到不影响主页其他内容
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
  <div class="page-wrap">
    <div v-if="loading" class="card py-16 text-center text-[13px] text-ink-400">加载中…</div>

    <template v-else-if="user">
      <!-- 资料头 -->
      <section class="card">
        <div class="p-5 flex flex-wrap items-start gap-5">
          <span class="w-16 h-16 shrink-0 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[22px] font-semibold overflow-hidden ring-1 ring-ink-200">
            <img v-if="user.avatarUrl" :src="assetUrl(user.avatarUrl)" alt="" class="w-full h-full object-cover" />
            <template v-else>{{ user.nickname.slice(0, 1) }}</template>
          </span>

          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <h1 class="text-[18px] font-bold leading-6" :class="(user as any).cheatMark ? 'text-amber-800' : 'text-ink-900'">
                {{ user.nickname }}
              </h1>
              <UserTag :role="user.role" :cheat="(user as any).cheatMark" />
              <span v-if="user.isBanned" class="badge badge-red">已封禁</span>
              <span class="chip chip-outline font-mono">UID {{ formatUid(user.id) }}</span>
            </div>
            <p class="mt-1.5 text-[13px] leading-6 text-ink-600">{{ user.bio || '这个人很懒，什么都没有写。' }}</p>
            <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-ink-400">
              <span class="inline-flex items-center gap-1"><AppIcon name="clock" size="w-3.5 h-3.5" />加入于 {{ fmtDate(user.createdAt) }}</span>
              <span class="inline-flex items-center gap-1 font-mono">@{{ user.username }}</span>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <router-link v-if="isMe" to="/settings" class="btn btn-ghost">
              <AppIcon name="edit" size="w-[15px] h-[15px]" class="shrink-0" />
              编辑资料
            </router-link>
          </div>
        </div>

        <div class="grid grid-cols-2 md:grid-cols-4 gap-px bg-ink-100 border-t border-ink-100">
          <div class="bg-white px-4 py-3">
            <p class="stat-label">通过题目</p>
            <p class="mt-0.5 text-[20px] leading-7 font-semibold tabular-nums text-ink-900">{{ stats?.solvedCount ?? '—' }}</p>
          </div>
          <div class="bg-white px-4 py-3">
            <p class="stat-label">总提交</p>
            <p class="mt-0.5 text-[20px] leading-7 font-semibold tabular-nums text-ink-900">{{ stats?.submitCount ?? '—' }}</p>
          </div>
          <div class="bg-white px-4 py-3">
            <p class="stat-label">通过率</p>
            <p class="mt-0.5 text-[20px] leading-7 font-semibold tabular-nums text-ink-900">{{ percent(stats?.acceptCount || 0, stats?.submitCount || 1) }}</p>
          </div>
          <router-link to="/rating" class="bg-white px-4 py-3 hover:bg-brand-50/50 transition-colors group">
            <p class="stat-label group-hover:text-brand-700">等级分</p>
            <p class="mt-0.5 text-[20px] leading-7 font-semibold tabular-nums text-ink-900">
              {{ rating?.rating ?? '—' }}
              <span v-if="rating && rating.rating > 0" class="text-[11px] font-normal text-ink-400">#{{ rating.rank }}</span>
              <span v-else-if="rating" class="text-[11px] font-normal text-ink-400">未上榜</span>
            </p>
          </router-link>
        </div>
      </section>

      <!-- 等级分 -->
      <section v-if="rating" class="card mt-3 overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">等级分</span>
          <div class="flex items-center gap-3 text-[12px] text-ink-500">
            <span>当前 <b class="text-ink-900 tabular-nums font-semibold">{{ rating.rating }}</b></span>
            <span class="text-ink-200">|</span>
            <span>最高 <b class="text-ink-700 tabular-nums font-medium">{{ rating.maxRating }}</b></span>
            <span class="text-ink-200">|</span>
            <span class="tabular-nums">{{ rating.contests }} 场</span>
          </div>
        </div>
        <div class="p-4">
          <RatingChart :points="rating.history" :init-rating="rating.initRating" :current="rating.rating" />
        </div>
      </section>

      <!-- 提交日历 -->
      <section class="card mt-3 overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">提交日历</span>
          <span class="panel-extra">近半年，颜色越深提交越多</span>
        </div>
        <div class="p-4">
          <SubmitCalendar v-if="cal" :days="cal.days" :weeks="26" />
          <p v-else class="py-8 text-center text-[12px] text-ink-400">还没有提交记录</p>
        </div>
      </section>

      <div class="mt-3 grid lg:grid-cols-[300px_minmax(0,1fr)] gap-3 items-start">
        <!-- 左侧：分布 -->
        <div class="space-y-3">
          <section class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">难度分布</span>
            </div>
            <div class="p-4 space-y-3">
              <div v-for="d in stats?.byDifficulty || []" :key="d.difficulty">
                <div class="flex items-center justify-between text-[12px] mb-1">
                  <span class="font-medium" :style="{ color: difficultyMeta(d.difficulty).color }">{{ difficultyMeta(d.difficulty).name }}</span>
                  <span class="text-ink-500 tabular-nums font-mono text-[12px]">{{ d.solved }} / {{ d.total }}</span>
                </div>
                <div class="h-1.5 rounded-full bg-ink-100 overflow-hidden">
                  <div
                    class="h-full rounded-full"
                    :style="{ width: (d.total ? (d.solved / d.total) * 100 : 0) + '%', backgroundColor: difficultyMeta(d.difficulty).color }"
                  ></div>
                </div>
              </div>
              <p v-if="!stats?.byDifficulty?.length" class="py-4 text-center text-[12px] text-ink-400">还没有做题记录</p>
            </div>
          </section>

          <section class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">评测分布</span>
            </div>
            <div class="p-4">
              <div v-if="stats?.verdictCount && Object.keys(stats.verdictCount).length" class="flex flex-wrap gap-x-3 gap-y-2">
                <span v-for="(count, v) in stats?.verdictCount || {}" :key="v" class="inline-flex items-center gap-1">
                  <VerdictBadge :verdict="String(v)" size="sm" />
                  <span class="text-[12px] text-ink-500 tabular-nums">{{ count }}</span>
                </span>
              </div>
              <p v-else class="py-4 text-center text-[12px] text-ink-400">还没有提交</p>
            </div>
          </section>
        </div>

        <!-- 右侧：最近提交 -->
        <section class="card overflow-hidden">
          <div class="panel-head">
            <span class="panel-title">最近提交</span>
            <router-link :to="`/submissions?userId=${user.id}`" class="panel-extra hover:text-brand-700 inline-flex items-center gap-0.5">
              全部
              <AppIcon name="chevron" size="w-3 h-3" />
            </router-link>
          </div>

          <table class="table-base">
            <thead>
              <tr>
                <th class="w-20">状态</th>
                <th>题目</th>
                <th class="w-24 text-right">用时</th>
                <th class="w-24 text-right">内存</th>
                <th class="w-36 text-right">时间</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="s2 in stats?.recent || []" :key="s2.id">
                <td>
                  <router-link :to="`/submissions/${s2.id}`"><VerdictBadge :verdict="s2.verdict" size="sm" /></router-link>
                </td>
                <td class="max-w-0">
                  <router-link :to="`/problems/${s2.problemDisplayId}`" class="flex items-center gap-1.5 min-w-0 hover:text-brand-700">
                    <span class="font-mono text-[12px] text-ink-400 shrink-0">{{ s2.problemDisplayId }}</span>
                    <span class="text-[13px] text-ink-800 truncate">{{ s2.problemTitle }}</span>
                  </router-link>
                </td>
                <td class="table-num text-[12px] text-ink-500">{{ fmtTime(s2.timeUsedMs) }}</td>
                <td class="table-num text-[12px] text-ink-500">{{ fmtMemory(s2.memoryUsedKb) }}</td>
                <td class="table-num text-[12px] text-ink-400">{{ fmtDate(s2.createdAt) }}</td>
              </tr>
            </tbody>
          </table>

          <EmptyState v-if="!stats?.recent?.length" icon="code" title="还没有提交记录" compact />
        </section>
      </div>

      <section v-if="isMe" class="card mt-3 overflow-hidden">
        <div class="panel-head">
          <span class="panel-title">我收藏的题目</span>
          <span class="panel-extra tabular-nums">{{ favorites.length }} 道</span>
        </div>
        <table v-if="favorites.length" class="table-base">
          <thead>
            <tr>
              <th class="w-24">编号</th>
              <th>题目</th>
              <th class="w-40">难度</th>
              <th class="w-24 text-right">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in favorites" :key="p.id">
              <td class="font-mono text-[12px] text-ink-400">{{ p.displayId }}</td>
              <td>
                <router-link :to="`/problems/${p.displayId}`" class="text-[13px] text-ink-800 hover:text-brand-700">{{ p.title }}</router-link>
              </td>
              <td><DifficultyBadge :value="p.difficulty" compact /></td>
              <td class="text-right">
                <span v-if="p.myStatus === 'solved'" class="badge badge-green">已通过</span>
                <span v-else-if="p.myStatus === 'attempted'" class="badge badge-amber">尝试过</span>
                <span v-else class="badge badge-gray">未做</span>
              </td>
            </tr>
          </tbody>
        </table>
        <EmptyState v-else icon="bookmark" title="还没有收藏的题目" desc="在题库列表点 ☆ 就能收藏" compact />
      </section>
    </template>
  </div>
</template>
