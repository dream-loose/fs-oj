<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { announcementApi } from '@/api/announcement'
import { fmtDate } from '@/utils/format'
import MarkdownView from '@/components/common/MarkdownView.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import type { Announcement } from '@/types'

const route = useRoute()
const router = useRouter()
const item = ref<Announcement | null>(null)
const loading = ref(true)
const missing = ref(false)

const levelText: Record<string, string> = { info: '通知', tip: '提示', warn: '重要' }

onMounted(async () => {
  try {
    item.value = await announcementApi.detail(route.params.id as string)
  } catch {
    missing.value = true
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="page-wrap">
    <div class="max-w-[820px] mx-auto">
      <button class="inline-flex items-center gap-1 text-[12px] text-ink-500 hover:text-brand-700" @click="router.back()">
        <AppIcon name="arrow-left" size="w-3.5 h-3.5" />
        返回
      </button>

      <div v-if="loading" class="card mt-3 py-16 text-center text-[13px] text-ink-400">加载中…</div>

      <div v-else-if="missing || !item" class="card mt-3">
        <p class="py-14 text-center text-[13px] text-ink-400">公告不存在，或已被管理员撤下</p>
        <div class="pb-8 text-center">
          <router-link to="/" class="btn btn-ghost btn-sm">回首页</router-link>
        </div>
      </div>

      <article v-else class="card mt-3 overflow-hidden">
        <div class="px-6 pt-6 pb-4 border-b border-ink-100">
          <div class="flex items-center gap-2 flex-wrap">
            <span v-if="item.isPinned" class="badge badge-amber">置顶</span>
            <span class="badge badge-gray">{{ levelText[item.level] || '通知' }}</span>
          </div>
          <h1 class="mt-2.5 text-[18px] font-bold leading-7 text-ink-900">{{ item.title }}</h1>
          <div class="mt-2 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-ink-400">
            <span class="text-ink-600">{{ item.author || 'FS OJ' }}</span>
            <span class="text-ink-300">·</span>
            <span class="tabular-nums">{{ fmtDate(item.createdAt) }}</span>
          </div>
        </div>

        <div class="px-6 py-5">
          <MarkdownView :content="item.content" />
        </div>
      </article>
    </div>
  </div>
</template>
