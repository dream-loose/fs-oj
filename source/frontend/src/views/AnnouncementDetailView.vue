<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { announcementApi } from '@/api/announcement'
import { fmtDate } from '@/utils/format'
import MarkdownView from '@/components/common/MarkdownView.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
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
    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <div v-else-if="missing || !item" class="card">
      <EmptyState icon="alert" title="公告不存在，或已被管理员撤下">
        <router-link to="/" class="btn btn-ghost btn-sm">回首页</router-link>
      </EmptyState>
    </div>

    <template v-else>
      <PageHeader :title="item.title">
        <template #title-extra>
          <span v-if="item.isPinned" class="badge badge-amber">置顶</span>
          <span class="badge badge-gray">{{ levelText[item.level] || '通知' }}</span>
        </template>
        <template #actions>
          <button class="btn btn-ghost btn-sm" @click="router.back()">
            <AppIcon name="arrow-left" size="w-3.5 h-3.5" />
            返回
          </button>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 正文 -->
        <article class="card overflow-hidden min-w-0">
          <div class="px-5 py-5 lg:px-6">
            <MarkdownView :content="item.content" />
          </div>
        </article>

        <!-- 右：公告信息 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="公告信息">
            <dl class="text-[12px] space-y-2">
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">发布者</dt>
                <dd class="text-ink-700 truncate">{{ item.author || 'FS OJ' }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">级别</dt>
                <dd>
                  <span class="badge badge-gray">{{ levelText[item.level] || '通知' }}</span>
                </dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">发布时间</dt>
                <dd class="num text-ink-700">{{ fmtDate(item.createdAt) }}</dd>
              </div>
              <div v-if="item.updatedAt" class="flex justify-between gap-2">
                <dt class="text-ink-400">更新时间</dt>
                <dd class="num text-ink-700">{{ fmtDate(item.updatedAt) }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">置顶</dt>
                <dd>
                  <span class="chip" :class="item.isPinned ? '!bg-accent-50 !text-accent-700' : ''">
                    {{ item.isPinned ? '已置顶' : '未置顶' }}
                  </span>
                </dd>
              </div>
            </dl>
          </SectionCard>
        </aside>
      </div>
    </template>
  </div>
</template>
