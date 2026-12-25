<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { contestApi } from '@/api/contest'
import CountdownTimer from '@/components/contest/CountdownTimer.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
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
</script>

<template>
  <div>
    <div v-if="loading" class="px-4 lg:px-6 py-16 text-center text-sm text-ink-400">加载中…</div>

    <template v-else-if="contest">
      <!-- 顶部绿色横幅 -->
      <section class="bg-gradient-to-br from-brand-700 via-brand-600 to-brand-500 text-white">
        <div class="max-w-[1180px] mx-auto px-5 lg:px-8 pt-5">
          <div class="flex items-start justify-between gap-4 flex-wrap">
            <div class="min-w-0">
              <div class="flex items-center gap-1.5 flex-wrap">
                <span class="text-[11px] h-5 px-1.5 inline-flex items-center rounded border border-white/30 bg-white/15">
                  {{ statusText }}
                </span>
                <span
                  v-if="contest.rated"
                  class="text-[11px] h-5 px-1.5 inline-flex items-center gap-1 rounded border border-amber-200/70 bg-amber-300/20 text-amber-100 font-medium"
                  :title="contest.ratedAt ? '这场比赛的等级分已结算' : '结束后按名次结算等级分'"
                >
                  <AppIcon name="trophy" size="w-3 h-3" />Rated{{ contest.ratedAt ? ' · 已结算' : '' }}
                </span>
                <span class="text-[11px] h-5 px-1.5 inline-flex items-center rounded border border-white/30 bg-white/10">
                  难度 Div.{{ contest.div || 3 }}
                </span>
                <span v-if="contest.hostTeam" class="text-[11px] h-5 px-1.5 inline-flex items-center rounded border border-white/30 bg-white/10">
                  主办：{{ contest.hostTeam }}
                </span>
                <span v-else-if="contest.ownerTeamId" class="text-[11px] h-5 px-1.5 inline-flex items-center rounded border border-white/25 bg-white/10">
                  团队赛 · 不计 rating
                </span>
              </div>
              <h1 class="mt-2 text-[22px] leading-8 font-semibold flex items-center gap-2">
                <span class="truncate">{{ contest.title }}</span>
                <AppIcon v-if="contest.rated" name="trophy" size="w-5 h-5" class="text-amber-300 shrink-0" />
              </h1>
              <p class="mt-1.5 text-[12px] text-white/75">
                {{ fmtDate(contest.startTime) }} → {{ fmtDate(contest.endTime) }} · {{ contest.rule }} 赛制 ·
                封榜前 {{ contest.freezeMinutes }} 分钟
              </p>
            </div>
            <div class="flex items-start gap-8 shrink-0 text-center">
              <div>
                <div class="text-[11px] text-white/70">题数</div>
                <div class="text-[26px] leading-8 font-semibold">{{ contest.problems?.length || contest.problemCount || 0 }}</div>
              </div>
              <div>
                <div class="text-[11px] text-white/70">参赛人数</div>
                <div class="text-[26px] leading-8 font-semibold">{{ contest.participantCount }}</div>
              </div>
            </div>
          </div>

          <div class="mt-4 flex items-center gap-1">
            <button
              v-for="t in tabs"
              :key="t.key"
              class="px-3.5 h-9 text-[13px] border-b-2 transition-colors"
              :class="tab === t.key ? 'border-white text-white font-medium' : 'border-transparent text-white/70 hover:text-white'"
              @click="tab = t.key"
            >
              {{ t.label }}
            </button>
            <span v-if="!problemsOpen" class="ml-2 text-[11px] text-white/60">比赛开始后公布题目、开放榜单</span>
          </div>
        </div>
      </section>

      <div class="max-w-[1180px] mx-auto px-5 lg:px-8 py-5 grid lg:grid-cols-[minmax(0,1fr)_310px] gap-5 items-start">
        <!-- 主内容 -->
        <main class="card overflow-hidden">
          <!-- 比赛说明 -->
          <div v-if="tab === 'desc'" class="p-5">
            <h2 class="text-[15px] font-semibold text-ink-900">比赛介绍</h2>
            <MarkdownView :content="contest.description" class="mt-2" />
            <div class="mt-5 pt-4 border-t border-ink-100 text-xs text-ink-500 space-y-1.5">
              <p v-if="contest.rule === 'ACM'">ACM：按通过题数排名，罚时 = 首次通过用时 + 20 分钟 × 通过前失败次数。</p>
              <p v-else>OI：每题取最高分求和，同分按最后一次有效提交时间排名。</p>
              <p>封榜期间他人提交结果对公众隐藏，本人可见，比赛结束后解封。</p>
              <p v-if="contest.rated">本场计入等级分，结束后按参加人数与名次结算 rating；Div.{{ contest.div || 3 }} 的涨降幅按难度系数缩放。</p>
            </div>
          </div>

          <!-- 题目列表 -->
          <div v-else-if="tab === 'problems'">
            <div class="px-5 py-3.5 border-b border-ink-100 flex items-center justify-between">
              <h2 class="text-sm font-medium text-ink-800">赛题</h2>
              <router-link :to="`/submissions?contestId=${contest.id}`" class="text-xs text-brand-600 hover:underline">本场评测记录 →</router-link>
            </div>
            <table class="table-base">
              <thead>
                <tr>
                  <th class="w-16">题号</th>
                  <th>题目</th>
                  <th class="w-24 text-center">满分</th>
                  <th class="w-28 text-center">通过人数</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="p in contest.problems || []" :key="p.problemId">
                  <td class="font-semibold text-ink-600">{{ p.alias }}</td>
                  <td>
                    <router-link :to="`/problems/${p.displayId}`" class="text-sm text-ink-700 hover:text-brand-700">
                      <span class="font-mono text-xs text-ink-400 mr-1">{{ p.displayId }}</span>{{ p.title }}
                    </router-link>
                  </td>
                  <td class="text-center text-xs font-mono text-ink-500">{{ p.score }}</td>
                  <td class="text-center text-xs font-mono text-ink-500">{{ p.acceptedCount }}</td>
                </tr>
                <tr v-if="!contest.problems?.length">
                  <td colspan="4" class="text-center text-sm text-ink-400 py-10">暂无题目</td>
                </tr>
              </tbody>
            </table>
          </div>

          <!-- 排行榜入口 -->
          <div v-else-if="tab === 'board'" class="p-8 text-center">
            <div class="text-sm text-ink-700">实时榜单在独立页面打开，支持自动刷新</div>
            <p class="text-xs text-ink-400 mt-1.5">
              {{ contest.status === 'ended' ? '比赛已结束，最终榜单已解封。' : '比赛进行中，封榜期间他人结果隐藏。' }}
            </p>
            <router-link :to="`/contests/${contest.id}/scoreboard`" class="btn btn-primary mt-4">打开排行榜</router-link>
          </div>
        </main>

        <!-- 右栏 -->
        <aside class="space-y-3">
          <!-- 状态卡 -->
          <div class="card card-pad">
            <template v-if="contest.status === 'upcoming'">
              <div class="text-[13px] font-medium text-ink-800">离开始还有</div>
              <div class="mt-1.5 text-[17px] text-ink-900">
                <CountdownTimer :target="contest.startTime" />
              </div>
              <p class="mt-2 text-xs text-ink-500">{{ contest.registered ? '您已报名，开赛后来这里看题。' : '您还没有报名本场比赛。' }}</p>
              <button v-if="!contest.registered" class="btn btn-primary w-full mt-3" :disabled="registering" @click="register">
                {{ registering ? '报名中…' : '报名' }}
              </button>
              <div v-else class="mt-3 h-8 rounded bg-brand-50 text-brand-700 text-[13px] grid place-items-center">已报名</div>
            </template>

            <template v-else-if="contest.status === 'running'">
              <div class="text-[13px] font-medium text-emerald-700">比赛进行中</div>
              <div class="mt-1.5 text-[17px] text-ink-900">
                <CountdownTimer :target="contest.endTime" prefix="距结束" />
              </div>
              <p class="mt-2 text-xs text-ink-500">
                {{ contest.registered ? '您已参赛，加油。' : '您还没有报名，现在报名仍可参赛。' }}
              </p>
              <button v-if="!contest.registered" class="btn btn-primary w-full mt-3" :disabled="registering" @click="register">
                {{ registering ? '报名中…' : '报名参赛' }}
              </button>
              <router-link :to="`/contests/${contest.id}/scoreboard`" class="btn btn-ghost w-full mt-2">实时榜单</router-link>
            </template>

            <template v-else>
              <div class="text-[13px] font-medium text-rose-600">比赛已经结束了</div>
              <p class="mt-1.5 text-xs text-ink-500 leading-5">
                排行榜非实时更新，提交出分到榜单更新最多约 1 分钟时间差。
              </p>
              <router-link :to="`/contests/${contest.id}/scoreboard`" class="btn btn-ghost w-full mt-3">查看最终榜单</router-link>
            </template>
          </div>

          <!-- 比赛信息 -->
          <div class="card card-pad">
            <h2 class="text-[13px] font-medium text-ink-800 mb-2">比赛信息</h2>
            <dl class="text-xs space-y-2">
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">比赛编号</dt><dd class="text-ink-700 font-mono">{{ contest.id }}</dd></div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">举办者</dt>
                <dd class="text-brand-700">{{ contest.hostTeam || 'FS OJ 官方团队' }}</dd>
              </div>
              <div class="flex items-center"><dt class="w-[68px] text-ink-400 shrink-0">比赛类型</dt>
                <dd class="flex items-center gap-1 flex-wrap">
                  <span class="text-[10px] h-4 px-1 inline-flex items-center rounded-sm bg-sky-50 text-sky-700 border border-sky-200">{{ contest.rule }}</span>
                  <span class="text-[10px] h-4 px-1 inline-flex items-center rounded-sm bg-rose-50 text-rose-600 border border-rose-200">官方比赛</span>
                  <span v-if="contest.rated" class="text-[10px] h-4 px-1 inline-flex items-center rounded-sm bg-amber-50 text-amber-700 border border-amber-300">Rated</span>
                </dd>
              </div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">开始时间</dt><dd class="text-ink-700">{{ fmtDate(contest.startTime) }}</dd></div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">结束时间</dt><dd class="text-ink-700">{{ fmtDate(contest.endTime) }}</dd></div>
              <div class="flex"><dt class="w-[68px] text-ink-400 shrink-0">比赛时长</dt><dd class="text-ink-700">{{ durationText }}</dd></div>
            </dl>
          </div>

          <!-- 等级分 -->
          <div class="card card-pad">
            <h2 class="text-[13px] font-medium text-ink-800 flex items-center gap-1.5">
              <AppIcon name="trophy" size="w-4 h-4" :class="contest.rated ? 'text-amber-500' : 'text-ink-300'" />
              本场{{ contest.rated ? '计入' : '不计入' }}等级分
            </h2>
            <p class="mt-1.5 text-xs text-ink-500 leading-5">
              <template v-if="contest.rated">
                比赛结束后等级分会根据排名进行更新。本场难度 Div.{{ contest.div || 3 }}，人数越多、名次越靠前，加分越多。
              </template>
              <template v-else>这一场不结算 rating，只影响题目通过记录。</template>
            </p>
            <p v-if="contest.rated && !contest.registered" class="mt-1.5 text-xs text-amber-600">
              您没有报名参加，不会参与等级分评定。
            </p>
          </div>

          <!-- 比赛规则提醒 -->
          <div class="card card-pad">
            <h2 class="text-[13px] font-medium text-ink-800 flex items-center gap-1.5">
              <AppIcon name="shield" size="w-4 h-4" class="text-brand-600" />本场比赛纪律
            </h2>
            <p class="mt-1.5 text-xs text-ink-500 leading-5">
              比赛期间抄袭、交流题解会被判违规：该场成绩清零，情节严重按校规处理。
            </p>
          </div>
        </aside>
      </div>
    </template>
  </div>
</template>
