<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { contestApi } from '@/api/contest'
import CountdownTimer from '@/components/contest/CountdownTimer.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import { fmtDate } from '@/utils/format'
import type { Contest } from '@/types'

const contests = ref<Contest[]>([])
const loading = ref(true)

const statusMeta: Record<string, { label: string; cls: string }> = {
  running: { label: '进行中', cls: 'bg-emerald-50 text-emerald-700 border-emerald-200' },
  upcoming: { label: '未开始', cls: 'bg-sky-50 text-sky-700 border-sky-200' },
  ended: { label: '已结束', cls: 'bg-ink-100 text-ink-500 border-ink-200' }
}

/** 近期比赛：进行中优先，然后按开赛时间升序 */
const near = computed(() =>
  contests.value
    .filter((c) => c.status !== 'ended')
    .sort((a, b) => {
      if (a.status !== b.status) return a.status === 'running' ? -1 : 1
      return +new Date(a.startTime) - +new Date(b.startTime)
    })
)
const ended = computed(() =>
  contests.value.filter((c) => c.status === 'ended').sort((a, b) => +new Date(b.startTime) - +new Date(a.startTime))
)

onMounted(async () => {
  try {
    contests.value = await contestApi.list()
  } finally {
    loading.value = false
  }
})

/** 描述是 markdown，卡片上只取纯文本摘要 */
const descText = (c: Contest) =>
  (c.description || '')
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/^#{1,6}\s*(比赛介绍|比赛说明|赛事介绍|题目背景)\s*$/gm, '')
    .replace(/^#{1,6}\s*/gm, '')
    .replace(/[*_`>~]/g, '')
    .replace(/^\s*[-+*]\s+/gm, '')
    .replace(/\s+/g, ' ')
    .trim()

const durationText = (c: Contest) => {
  const h = (+new Date(c.endTime) - +new Date(c.startTime)) / 3600000
  return `${h.toFixed(2)}h`
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="mb-4">
      <h1 class="text-lg font-semibold text-slate-900">比赛</h1>
      <p class="text-xs text-slate-400 mt-1">ACM / OI 两种赛制，支持实时榜单与封榜</p>
    </div>

    <div v-if="loading" class="card card-pad text-center py-16 text-sm text-ink-400">加载中…</div>

    <template v-else>
      <!-- 近期比赛 -->
      <div class="flex items-center gap-2 mb-2.5">
        <h2 class="text-sm font-semibold text-ink-800">近期比赛</h2>
        <span class="text-[11px] text-ink-400">报名中 / 即将开始</span>
        <span class="ml-auto text-[11px] text-ink-400">共 {{ near.length }} 场</span>
      </div>
      <div v-if="!near.length" class="card card-pad text-center py-10 text-sm text-ink-400 mb-5">
        近期没有比赛，等管理员/团队放出新赛。
      </div>
      <div v-else class="grid md:grid-cols-2 gap-4 mb-6">
        <router-link
          v-for="c in near"
          :key="c.id"
          :to="`/contests/${c.id}`"
          class="group card overflow-hidden hover:border-brand-300 hover:shadow-pop transition block"
        >
          <!-- 顶部装饰条：Rated 赛用金色 -->
          <div class="h-1.5" :class="c.rated ? 'bg-gradient-to-r from-amber-400 via-amber-300 to-brand-400' : 'bg-gradient-to-r from-brand-600 to-brand-400'"></div>
          <div class="p-4">
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="statusMeta[c.status]?.cls">
                {{ statusMeta[c.status]?.label }}
              </span>
              <!-- 左上角：rating + 难度 -->
              <span
                v-if="c.rated"
                class="text-[11px] px-1.5 h-5 inline-flex items-center gap-1 rounded border border-amber-300 bg-amber-50 text-amber-700 font-medium"
                title="计入等级分（rating）"
              >
                <AppIcon name="trophy" size="w-3 h-3" />Rated
              </span>
              <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border border-brand-200 bg-brand-50 text-brand-700 font-medium">
                Div.{{ c.div || 3 }}
              </span>
              <span v-if="c.ownerTeamId" class="chip" title="团队比赛，不计 rating">团队赛</span>
              <span class="ml-auto text-[11px] text-ink-400">{{ c.participantCount }} 人报名</span>
            </div>

            <h2 class="mt-2 text-[15px] font-semibold text-ink-900 group-hover:text-brand-700 truncate">
              {{ c.title }}
            </h2>
            <p class="mt-1 text-xs text-ink-500 line-clamp-2 h-8">{{ descText(c) }}</p>

            <div class="mt-3 flex items-center gap-2 text-[11px] text-ink-500">
              <span class="chip">{{ c.rule }} 赛制</span>
              <span class="chip">{{ c.problemCount || c.problems?.length || 0 }} 题</span>
              <span class="truncate">{{ fmtDate(c.startTime) }}</span>
              <span v-if="c.hostTeam" class="chip !bg-sky-50 !text-sky-700 truncate max-w-[9rem]">主办 {{ c.hostTeam }}</span>
              <span class="ml-auto shrink-0 font-mono" :class="c.status === 'running' ? 'text-emerald-600' : 'text-sky-600'">
                <CountdownTimer
                  v-if="c.status === 'running'"
                  :target="c.endTime"
                  prefix="剩余"
                />
                <CountdownTimer v-else :target="c.startTime" prefix="距开始" />
              </span>
            </div>
            <div class="mt-1.5 text-[11px] text-ink-400">
              时长 {{ durationText(c) }} · 封榜 {{ c.freezeMinutes }} 分钟 · 结束 {{ fmtDate(c.endTime) }}
            </div>
          </div>
        </router-link>
      </div>

      <!-- 已结束 -->
      <template v-if="ended.length">
        <div class="flex items-center gap-2 mb-2.5">
          <h2 class="text-sm font-semibold text-ink-800">已结束</h2>
          <span class="ml-auto text-[11px] text-ink-400">共 {{ ended.length }} 场</span>
        </div>
        <div class="card divide-y divide-ink-100">
          <router-link
            v-for="c in ended"
            :key="c.id"
            :to="`/contests/${c.id}`"
            class="px-4 py-3 flex items-center gap-2.5 hover:bg-ink-50/60"
          >
            <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border shrink-0" :class="statusMeta.ended.cls">已结束</span>
            <span
              v-if="c.rated"
              class="text-[11px] px-1.5 h-5 inline-flex items-center gap-1 rounded border border-amber-300 bg-amber-50 text-amber-700 shrink-0"
            >
              <AppIcon name="trophy" size="w-3 h-3" />Rated
            </span>
            <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border border-brand-200 bg-brand-50 text-brand-700 shrink-0">
              Div.{{ c.div || 3 }}
            </span>
            <span class="text-[13px] text-ink-800 truncate flex-1 group-hover:text-brand-700">{{ c.title }}</span>
            <span class="text-[11px] text-ink-400 shrink-0 hidden sm:block">{{ c.participantCount }} 人</span>
            <span class="text-[11px] text-ink-400 shrink-0">{{ fmtDate(c.startTime) }}</span>
          </router-link>
        </div>
      </template>
    </template>
  </div>
</template>
