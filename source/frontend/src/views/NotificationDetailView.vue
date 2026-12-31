<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import type { NotificationItem } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()

const item = ref<NotificationItem | null>(null)
const loading = ref(true)
const failed = ref('')

const typeLabel: Record<string, string> = {
  comment: '评论',
  reply: '回复',
  like: '点赞',
  solution: '题解',
  credit: '咕值',
  rating: '等级分',
  system: '系统'
}
const typeCls: Record<string, string> = {
  like: '!bg-rose-50 !text-rose-600',
  solution: '!bg-brand-50 !text-brand-700',
  credit: '!bg-amber-50 !text-amber-700',
  rating: '!bg-sky-50 !text-sky-700',
  system: '!bg-ink-100 !text-ink-600'
}

const label = computed(() => (item.value ? typeLabel[item.value.type] || item.value.type : ''))

async function load() {
  loading.value = true
  failed.value = ''
  try {
    item.value = await socialApi.notification(Number(route.params.id))
  } catch (e: any) {
    failed.value = e?.message || '消息不存在'
  } finally {
    loading.value = false
  }
}

function goLink() {
  if (item.value?.link) router.push(item.value.link)
}

onMounted(load)

</script>

<template>
  <div class="page-wrap">
    <div class="flex items-center gap-1.5 text-[12px] text-ink-400 mb-3">
      <router-link to="/notifications" class="hover:text-brand-700">通知</router-link>
      <span>/</span>
      <span class="text-ink-600">消息详情</span>
    </div>

    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <div v-else-if="failed" class="card">
      <EmptyState icon="alert" :title="failed">
        <router-link to="/notifications" class="btn btn-ghost btn-sm">返回通知列表</router-link>
      </EmptyState>
    </div>

    <template v-else-if="item">
      <PageHeader :title="item.title">
        <template #title-extra>
          <span class="chip" :class="typeCls[item.type] || '!bg-brand-50 !text-brand-700'">{{ label }}</span>
          <span class="chip chip-outline">{{ item.isRead ? '已读' : '未读' }}</span>
        </template>
        <template #actions>
          <button v-if="item.link" class="btn btn-primary btn-sm" @click="goLink">
            前往查看
            <AppIcon name="chevron" size="w-3.5 h-3.5" class="ml-0.5" />
          </button>
          <router-link to="/notifications" class="btn btn-ghost btn-sm">返回列表</router-link>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 消息内容 -->
        <section class="card overflow-hidden min-w-0">
          <div class="flex items-start gap-3 px-5 py-4 border-b border-ink-100">
            <span class="w-10 h-10 rounded-full bg-brand-600 text-white grid place-items-center text-[13px] overflow-hidden shrink-0">
              <img v-if="item.actorAvatar" :src="item.actorAvatar" alt="" class="w-full h-full object-cover" />
              <template v-else>{{ (item.actorName || '系').slice(0, 1) }}</template>
            </span>
            <div class="min-w-0 flex-1">
              <p class="text-[13px] font-medium text-ink-800">{{ item.actorName || '系统' }}</p>
              <p class="num text-[12px] text-ink-400">{{ item.createdAt.slice(0, 16).replace('T', ' ') }}</p>
            </div>
          </div>
          <div class="px-5 py-4">
            <div class="rounded-xl bg-ink-50/60 border border-ink-100 px-4 py-3 text-[13px] leading-7 text-ink-700 whitespace-pre-wrap break-words">
              {{ item.content || '（这条消息没有正文）' }}
            </div>
          </div>
        </section>

        <!-- 右：通知信息 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="通知信息">
            <dl class="text-[12px] space-y-2">
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">类型</dt>
                <dd class="text-ink-700">{{ label }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">来自</dt>
                <dd class="text-ink-700 truncate">{{ item.actorName || '系统' }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">时间</dt>
                <dd class="num text-ink-700">{{ item.createdAt.slice(0, 16).replace('T', ' ') }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">状态</dt>
                <dd>
                  <span class="chip" :class="item.isRead ? '' : '!bg-accent-50 !text-accent-700'">
                    {{ item.isRead ? '已读' : '未读' }}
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
