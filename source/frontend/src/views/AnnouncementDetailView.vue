<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { announcementApi } from '@/api/announcement'
import { fmtDate } from '@/utils/format'
import MarkdownView from '@/components/common/MarkdownView.vue'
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
  <div class="px-4 lg:px-6 py-4">
    <div class="max-w-3xl mx-auto space-y-3">
      <button class="text-[12px] text-ink-500 hover:text-brand-700" @click="router.back()">← 返回</button>

      <div v-if="loading" class="card p-8 text-center text-[13px] text-ink-400">加载中…</div>

      <div v-else-if="missing || !item" class="card p-8 text-center text-[13px] text-ink-400">
        公告不存在，或已被管理员撤下
        <div class="mt-3">
          <router-link to="/" class="btn btn-ghost">回首页</router-link>
        </div>
      </div>

      <article v-else class="card">
        <div class="panel-head">
          <span class="panel-title">本站公告</span>
          <span class="text-[11px] text-ink-400">{{ levelText[item.level] || '通知' }}</span>
        </div>
        <div class="p-5">
          <h1 class="text-[19px] font-semibold text-ink-900 leading-7">
            <span v-if="item.isPinned" class="chip !py-0 !px-1.5 !text-[10px] !bg-amber-50 !text-amber-600 mr-2 align-middle">置顶</span>
            {{ item.title }}
          </h1>
          <div class="mt-2 flex items-center gap-3 text-[12px] text-ink-400">
            <span v-if="item.author">{{ item.author }}</span>
            <span>{{ fmtDate(item.createdAt) }}</span>
          </div>
          <div class="mt-4 pt-4 border-t border-ink-100">
            <MarkdownView :content="item.content" />
          </div>
        </div>
      </article>
    </div>
  </div>
</template>
