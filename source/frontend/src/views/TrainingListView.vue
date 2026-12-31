<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { trainingApi } from '@/api/training'
import type { TrainingList } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import CardGrid from '@/components/common/CardGrid.vue'
import EmptyState from '@/components/common/EmptyState.vue'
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
  <div class="page-wrap">
    <PageHeader title="训练题单">
      <template #title-extra>
        <span class="chip chip-outline num">{{ lists.length }} 个</span>
      </template>
      <template #actions>
        <router-link to="/problems" class="btn btn-ghost btn-sm">去题库自由刷</router-link>
      </template>
    </PageHeader>

    <div v-if="loading" class="card card-pad text-center py-16 text-[13px] text-ink-400">加载中…</div>
    <div v-else-if="error" class="card card-pad text-center py-16 text-[13px] text-err-600">{{ error }}</div>
    <div v-else-if="!lists.length" class="card">
      <EmptyState icon="book" title="还没有题单" />
    </div>

    <CardGrid v-else :min="300" gap="16px" class="mt-1">
      <router-link
        v-for="t in lists"
        :key="t.id"
        :to="`/training/${t.slug}`"
        class="card card-hover p-4 group"
      >
        <div class="flex items-start gap-2.5">
          <span class="w-1.5 h-1.5 rounded-full mt-2 shrink-0" :style="{ backgroundColor: t.accent }"></span>
          <div class="min-w-0">
            <p class="text-[15px] font-semibold text-ink-900 group-hover:text-brand-700 flex items-center gap-2 flex-wrap">
              {{ t.title }}
              <span v-if="t.ownerTeamId" class="chip chip-brand">
                团队题单{{ t.teamName ? ' · ' + t.teamName : '' }}
              </span>
            </p>
            <p class="mt-1 text-[12px] leading-5 text-ink-500 line-clamp-2">{{ t.intro || '暂无简介' }}</p>
          </div>
        </div>
        <div class="mt-3.5 flex items-center gap-2">
          <span class="chip">{{ t.total }} 题</span>
          <span v-if="t.solved" class="chip chip-brand">已过 {{ t.solved }}</span>
          <span class="ml-auto text-[13px] font-semibold text-ink-700 num">{{ pct(t) }}%</span>
        </div>
        <div class="mt-2 h-1.5 rounded-full bg-ink-100 overflow-hidden">
          <div class="h-full bg-brand-500 rounded-full transition-[width] duration-300" :style="{ width: pct(t) + '%' }"></div>
        </div>
        <p class="mt-3 text-[12px] text-ink-400 inline-flex items-center gap-1 group-hover:text-brand-700">
          查看题单
          <AppIcon name="chevron" size="w-3 h-3" />
        </p>
      </router-link>
    </CardGrid>
  </div>
</template>