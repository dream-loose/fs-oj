<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, learningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import AppIcon from '@/components/layout/AppIcon.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import { fmtDate } from '@/utils/format'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const item = ref<LearningItem | null>(null)
const loading = ref(true)
const missing = ref(false)

const catName = computed(
  () => LEARNING_CATEGORIES.find((c) => c.key === item.value?.category)?.label || '其他'
)
const problems = computed(() =>
  (item.value?.problemRefs || '')
    .split(/[,，\s]+/)
    .map((x) => x.trim().toUpperCase())
    .filter(Boolean)
)

onMounted(async () => {
  try {
    item.value = await learningApi.detail(route.params.id as string)
  } catch {
    missing.value = true
  } finally {
    loading.value = false
  }
})

</script>

<template>
  <div class="page-wrap">
    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <div v-else-if="missing || !item" class="card">
      <EmptyState icon="alert" title="这份资料不存在，或已被管理员下架">
        <router-link to="/learning" class="btn btn-ghost btn-sm">回学习中心</router-link>
      </EmptyState>
    </div>

    <template v-else>
      <PageHeader :title="item.title">
        <template #title-extra>
          <span class="chip chip-brand">{{ catName }}</span>
          <span
            class="inline-flex items-center h-6 px-2.5 rounded-full border text-[12px] font-medium"
            :class="LEARNING_LEVELS[item.level]?.cls || 'border-ink-200 text-ink-500'"
          >
            {{ LEARNING_LEVELS[item.level]?.label || item.level }}
          </span>
        </template>
        <template #actions>
          <a
            v-if="item.linkUrl"
            :href="item.linkUrl"
            target="_blank"
            rel="noreferrer"
            class="btn btn-ghost btn-sm"
          >
            打开原文 <AppIcon name="external" size="w-3.5 h-3.5" />
          </a>
          <router-link to="/learning" class="btn btn-ghost btn-sm">← 学习中心</router-link>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 正文 -->
        <article class="card overflow-hidden min-w-0">
          <div class="px-5 py-4 lg:px-6">
            <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-ink-400">
              <span class="text-ink-700">{{ item.authorName || '管理员' }}</span>
              <span class="num">更新于 {{ fmtDate(item.updatedAt || item.createdAt) }}</span>
              <span class="num">{{ item.viewCount }} 次阅读</span>
            </div>

            <p v-if="item.summary" class="mt-3 text-[13px] leading-6 text-ink-600 bg-ink-50/70 rounded-xl px-3 py-2">
              {{ item.summary }}
            </p>

            <div class="mt-4">
              <MarkdownView :content="item.content" />
            </div>
          </div>
        </article>

        <!-- 右：资料信息 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="资料信息">
            <dl class="text-[12px] space-y-2">
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">分类</dt>
                <dd class="text-ink-700">{{ catName }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">难度</dt>
                <dd class="text-ink-700">{{ LEARNING_LEVELS[item.level]?.label || item.level }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">作者</dt>
                <dd class="text-ink-700 truncate">{{ item.authorName || '管理员' }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">更新时间</dt>
                <dd class="num text-ink-700">{{ fmtDate(item.updatedAt || item.createdAt) }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">阅读量</dt>
                <dd class="num text-ink-700">{{ item.viewCount }}</dd>
              </div>
            </dl>
          </SectionCard>

          <SectionCard v-if="problems.length" title="配套练习">
            <div class="flex flex-wrap gap-2">
              <router-link
                v-for="p in problems"
                :key="p"
                :to="'/problems/' + p"
                class="chip chip-brand num"
              >
                {{ p }}
              </router-link>
            </div>
          </SectionCard>
        </aside>
      </div>
    </template>
  </div>
</template>
