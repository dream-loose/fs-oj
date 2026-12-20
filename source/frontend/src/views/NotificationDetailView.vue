<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import type { NotificationItem } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'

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
  <div class="px-4 lg:px-6 py-4 max-w-[820px] space-y-4">
    <div class="flex items-center gap-2 text-sm">
      <router-link to="/notifications" class="text-ink-400 hover:text-brand-700">通知</router-link>
      <span class="text-ink-300">/</span>
      <span class="text-ink-600">消息详情</span>
    </div>

    <div v-if="loading" class="card card-pad text-center py-12 text-sm text-ink-400">加载中…</div>

    <div v-else-if="failed" class="card card-pad text-center py-16">
      <p class="text-sm text-ink-500">{{ failed }}</p>
      <router-link to="/notifications" class="btn btn-ghost btn-sm mt-4">返回通知列表</router-link>
    </div>

    <template v-else-if="item">
      <div class="card card-pad space-y-4">
        <div class="flex items-start gap-3">
          <span class="w-9 h-9 rounded-full bg-brand-600 text-white grid place-items-center text-xs overflow-hidden shrink-0">
            <img v-if="item.actorAvatar" :src="item.actorAvatar" alt="" class="w-full h-full object-cover" />
            <template v-else>{{ (item.actorName || '系').slice(0, 1) }}</template>
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="chip !py-0 !px-1.5 !text-[10px]" :class="typeCls[item.type] || '!bg-brand-50 !text-brand-700'">{{ label }}</span>
              <h1 class="text-[15px] font-semibold text-ink-900">{{ item.title }}</h1>
            </div>
            <p class="mt-1 text-[11.5px] text-ink-400">
              {{ item.createdAt.slice(0, 16).replace('T', ' ') }}
              <span v-if="item.actorName"> · 来自 {{ item.actorName }}</span>
            </p>
          </div>
        </div>

        <div class="rounded-md bg-ink-50/60 border border-ink-100 px-4 py-3 text-[13.5px] leading-7 text-ink-700 whitespace-pre-wrap break-words">
          {{ item.content || '（这条消息没有正文）' }}
        </div>

        <div class="flex items-center gap-2">
          <button v-if="item.link" class="btn btn-primary btn-sm" @click="goLink">
            前往查看
            <AppIcon name="chevron" size="w-3.5 h-3.5" class="ml-0.5" />
          </button>
          <router-link to="/notifications" class="btn btn-ghost btn-sm">返回列表</router-link>
          <span v-if="!item.link" class="text-[11.5px] text-ink-400">这条消息没有关联页面，正文都在上面了。</span>
        </div>
      </div>
    </template>
  </div>
</template>
