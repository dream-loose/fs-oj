<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, learningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import AppIcon from '@/components/layout/AppIcon.vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import { fmtDate } from '@/utils/format'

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
  <div class="px-4 lg:px-6 py-4">
    <div class="max-w-4xl mx-auto space-y-3">
      <button class="text-[12px] text-ink-500 hover:text-brand-700" @click="router.push('/learning')">← 学习中心</button>

      <div v-if="loading" class="card p-10 text-center text-[13px] text-ink-400">加载中…</div>

      <div v-else-if="missing || !item" class="card p-10 text-center text-[13px] text-ink-400">
        这份资料不存在，或已被管理员下架
        <div class="mt-3">
          <router-link to="/learning" class="btn btn-ghost">回学习中心</router-link>
        </div>
      </div>

      <article v-else class="card">
        <div class="panel-head">
          <div class="flex items-center gap-1.5 flex-wrap">
            <span class="chip bg-brand-50 text-brand-700">{{ catName }}</span>
            <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="LEARNING_LEVELS[item.level]?.cls || 'border-ink-200 text-ink-500'">
              {{ LEARNING_LEVELS[item.level]?.label || item.level }}
            </span>
          </div>
          <a v-if="item.linkUrl" :href="item.linkUrl" target="_blank" rel="noreferrer" class="text-[12px] text-brand-700 hover:underline flex items-center gap-1">
            打开原文 <AppIcon name="external" size="w-3 h-3" />
          </a>
        </div>
        <div class="p-5 lg:p-6">
          <h1 class="text-[20px] font-semibold text-ink-900 leading-7">{{ item.title }}</h1>
          <div class="mt-2 flex items-center gap-3 text-[12px] text-ink-400 flex-wrap">
            <span>{{ item.authorName || '管理员' }}</span>
            <span>更新于 {{ fmtDate(item.updatedAt || item.createdAt) }}</span>
            <span>{{ item.viewCount }} 次阅读</span>
          </div>

          <p v-if="item.summary" class="mt-3 text-[13px] leading-6 text-ink-500 bg-ink-50/70 rounded px-3 py-2">{{ item.summary }}</p>

          <div class="mt-4 pt-4 border-t border-ink-100">
            <MarkdownView :content="item.content" />
          </div>

          <div v-if="problems.length" class="mt-5 pt-4 border-t border-ink-100">
            <p class="text-[12px] text-ink-500 mb-2">配套练习</p>
            <div class="flex flex-wrap gap-2">
              <router-link
                v-for="p in problems"
                :key="p"
                :to="`/problems/${p}`"
                class="chip !text-[12px] !px-2.5 !py-1 bg-brand-50 text-brand-700 hover:bg-brand-100"
              >
                {{ p }}
              </router-link>
            </div>
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
