<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { trainingApi } from '@/api/training'
import type { TrainingList } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'

const lists = ref<TrainingList[]>([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  try {
    lists.value = await trainingApi.list()
  } catch (e: any) {
    error.value = e?.message || '题单加载失败'
  } finally {
    loading.value = false
  }
})

function pct(t: TrainingList) {
  if (!t.total) return 0
  return Math.round((t.solved / t.total) * 100)
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="flex items-end justify-between mb-3">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">训练题单</h1>
        <p class="text-xs text-ink-400 mt-1">按顺序刷的成套题目，进度记在你自己的账号里</p>
      </div>
      <router-link to="/problems" class="btn btn-ghost btn-sm">去题库自由刷</router-link>
    </div>

    <div v-if="loading" class="card p-10 text-center text-[13px] text-ink-400">加载中…</div>
    <div v-else-if="error" class="card p-10 text-center text-[13px] text-ink-400">{{ error }}</div>
    <div v-else-if="!lists.length" class="card p-10 text-center text-[13px] text-ink-400">
      还没有题单，管理员可以在后台「题单管理」里建一个。
    </div>

    <div v-else class="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-3">
      <router-link
        v-for="t in lists"
        :key="t.id"
        :to="`/training/${t.slug}`"
        class="card p-4 hover:border-brand-300 transition group"
      >
        <div class="flex items-start gap-2.5">
          <span class="w-1.5 h-1.5 rounded-full mt-1.5 shrink-0" :style="{ backgroundColor: t.accent }"></span>
          <div class="min-w-0">
            <p class="text-[14px] font-medium text-ink-800 group-hover:text-brand-700 flex items-center gap-2 flex-wrap">
              {{ t.title }}
              <span v-if="t.ownerTeamId" class="chip !text-[10px] !bg-sky-50 !text-sky-700">
                团队题单{{ t.teamName ? ' · ' + t.teamName : '' }}
              </span>
            </p>
            <p class="mt-1 text-[12px] leading-5 text-ink-500">{{ t.intro || '（暂无简介）' }}</p>
          </div>
        </div>
        <div class="mt-3 flex items-center gap-2">
          <span class="chip">{{ t.total }} 题</span>
          <span v-if="t.solved" class="chip !bg-brand-50 !text-brand-700">已过 {{ t.solved }}</span>
          <span class="ml-auto text-[12px] text-ink-400 tabular-nums">{{ pct(t) }}%</span>
        </div>
        <div class="mt-2 h-1 rounded-sm bg-ink-100 overflow-hidden">
          <div class="h-full bg-brand-500" :style="{ width: pct(t) + '%' }"></div>
        </div>
      </router-link>
    </div>

    <section class="card mt-4">
      <div class="panel-head">
        <span class="panel-title">怎么用题单</span>
      </div>
      <ul class="p-4 space-y-1.5 text-[12.5px] text-ink-600 leading-6">
        <li class="flex items-center gap-1.5">
          <AppIcon name="book" size="w-3.5 h-3.5" class="text-ink-400" />
          点进任意题单，按顺序做，状态列会标出「已通过 / 尝试过 / 未做」。
        </li>
        <li class="flex items-center gap-1.5">
          <AppIcon name="link" size="w-3.5 h-3.5" class="text-ink-400" />
          题单和题目顺序由管理员在「后台 → 题单管理」里维护，可以给每题加一句提示。
        </li>
      </ul>
    </section>
  </div>
</template>
