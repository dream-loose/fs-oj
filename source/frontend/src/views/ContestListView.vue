<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { contestApi } from '@/api/contest'
import CountdownTimer from '@/components/contest/CountdownTimer.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import CardGrid from '@/components/common/CardGrid.vue'
import { fmtDate } from '@/utils/format'
import type { Contest } from '@/types'

const contests = ref<Contest[]>([])
const loading = ref(true)

const statusMeta: Record<string, { label: string; cls: string }> = {
  running: { label: '进行中', cls: 'badge-blue' },
  upcoming: { label: '未开始', cls: 'badge-gray' },
  ended: { label: '已结束', cls: 'badge-gray' }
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
  <div class="page-wrap">
    <PageHeader title="比赛" />

    <div v-if="loading" class="card card-pad text-center py-16 text-sm text-ink-400">加载中…</div>

    <template v-else>
      <!-- 近期比赛 -->
      <SectionCard title="近期比赛" icon="trophy" flush>
        <template #extra>
          <span class="text-[12px] text-ink-500 num">{{ near.length }} 场</span>
        </template>
        <div v-if="!near.length" class="p-4">
          <EmptyState icon="trophy" title="近期没有比赛" compact />
        </div>
        <div v-else class="p-3.5">
          <CardGrid :min="280" gap="14px">
            <router-link
              v-for="c in near"
              :key="c.id"
              :to="`/contests/${c.id}`"
              class="group card card-hover overflow-hidden block"
            >
              <div class="h-1" :class="c.rated ? 'bg-accent-500' : 'bg-brand-600'"></div>
              <div class="p-4">
                <div class="flex items-center gap-1.5 flex-wrap">
                  <span class="badge" :class="statusMeta[c.status]?.cls">{{ statusMeta[c.status]?.label }}</span>
                  <span v-if="c.rated" class="badge badge-amber">
                    <AppIcon name="trophy" size="w-3 h-3" />Rated
                  </span>
                  <span class="chip chip-outline num">Div.{{ c.div || 3 }}</span>
                  <span v-if="c.ownerTeamId" class="chip">团队赛</span>
                  <span class="ml-auto text-[12px] text-ink-400 num shrink-0">{{ c.participantCount }} 人报名</span>
                </div>

                <h2 class="mt-2.5 text-[15px] font-semibold text-ink-900 group-hover:text-brand-700 truncate">{{ c.title }}</h2>
                <p class="mt-1 text-[12px] leading-5 text-ink-500 line-clamp-2 h-8">{{ descText(c) }}</p>

                <div class="mt-3 flex items-center gap-2 text-[12px] text-ink-500 flex-wrap">
                  <span class="chip">{{ c.rule }} 赛制</span>
                  <span class="chip">{{ c.problemCount || c.problems?.length || 0 }} 题</span>
                  <span v-if="c.hostTeam" class="chip chip-outline truncate max-w-[9rem]">主办 {{ c.hostTeam }}</span>
                  <span class="ml-auto shrink-0 num text-brand-700">
                    <CountdownTimer v-if="c.status === 'running'" :target="c.endTime" prefix="剩余" />
                    <CountdownTimer v-else :target="c.startTime" prefix="距开始" />
                  </span>
                </div>
                <div class="mt-2 text-[12px] text-ink-400 num">
                  {{ fmtDate(c.startTime) }} → {{ fmtDate(c.endTime) }} · 时长 {{ durationText(c) }} · 封榜 {{ c.freezeMinutes }} 分钟
                </div>
              </div>
            </router-link>
          </CardGrid>
        </div>
      </SectionCard>

      <!-- 已结束 -->
      <SectionCard v-if="ended.length" title="已结束" icon="clock" class="mt-4" flush>
        <template #extra>
          <span class="text-[12px] text-ink-500 num">{{ ended.length }} 场</span>
        </template>
        <ul class="divide-y divide-ink-100">
          <li v-for="c in ended" :key="c.id">
            <router-link
              :to="`/contests/${c.id}`"
              class="flex items-center gap-2.5 px-4 py-3 hover:bg-brand-50/40 transition-colors duration-150"
            >
              <span class="badge badge-gray shrink-0">已结束</span>
              <span v-if="c.rated" class="badge badge-amber shrink-0">
                <AppIcon name="trophy" size="w-3 h-3" />Rated
              </span>
              <span class="chip chip-outline num shrink-0">Div.{{ c.div || 3 }}</span>
              <span class="text-[13px] font-medium text-ink-800 truncate flex-1">{{ c.title }}</span>
              <span class="text-[12px] text-ink-400 shrink-0 hidden sm:block num">{{ c.participantCount }} 人</span>
              <span class="text-[12px] text-ink-400 shrink-0 num">{{ fmtDate(c.startTime) }}</span>
            </router-link>
          </li>
        </ul>
      </SectionCard>
    </template>
  </div>
</template>