<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import { useUiStore } from '@/stores/ui'
import type { NotificationItem } from '@/types'

const ui = useUiStore()
const router = useRouter()

const list = ref<NotificationItem[]>([])
const unread = ref(0)
const total = ref(0)
const page = ref(1)
const pageSize = 20
const loading = ref(true)

const pages = computed(() => Math.max(1, Math.ceil(total.value / pageSize)))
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

async function load() {
  loading.value = true
  try {
    const res = await socialApi.notifications({ page: page.value, pageSize })
    list.value = res.list
    unread.value = res.unread
    total.value = res.total
  } finally {
    loading.value = false
  }
}

// 点一条消息：进详情页看全文，详情页里再决定要不要跳到关联页面
async function open(n: NotificationItem) {
  if (!n.isRead) {
    n.isRead = true
    unread.value = Math.max(0, unread.value - 1)
    socialApi.markRead({ ids: [n.id] }).catch(() => {})
  }
  router.push(`/notifications/${n.id}`)
}

async function readAll() {
  await socialApi.markRead({ all: true })
  ui.toast('已全部标为已读', 'success')
  await load()
}

function go(p: number) {
  if (p < 1 || p > pages.value) return
  page.value = p
  load()
}

onMounted(load)
</script>

<template>
  <div class="px-4 lg:px-6 py-4 max-w-[860px] space-y-4">
    <div class="flex items-center justify-between">
      <div>
        <h1 class="text-lg font-semibold text-ink-900">通知</h1>
        <p class="mt-1 text-xs text-ink-400">评论 / 回复 / 点赞、题解审核结果、工单处理结果、咕值与等级分变动，都会出现在这里</p>
      </div>
      <button class="btn btn-ghost btn-sm" :disabled="!unread" @click="readAll">全部已读（{{ unread }}）</button>
    </div>

    <div v-if="loading" class="card card-pad text-center py-12 text-sm text-ink-400">加载中…</div>
    <div v-else-if="!list.length" class="card card-pad text-center py-16 text-sm text-ink-400">还没有通知</div>

    <div v-else class="card overflow-hidden">
      <ul class="divide-y divide-ink-100">
        <li
          v-for="n in list"
          :key="n.id"
          class="px-5 py-3 hover:bg-ink-50 cursor-pointer flex gap-3"
          :class="n.isRead ? '' : 'bg-brand-50/70'"
          @click="open(n)"
        >
          <span class="w-8 h-8 rounded-full bg-brand-600 text-white grid place-items-center text-xs overflow-hidden shrink-0">
            <img v-if="n.actorAvatar" :src="n.actorAvatar" alt="" class="w-full h-full object-cover" />
            <template v-else>{{ (n.actorName || '系').slice(0, 1) }}</template>
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="chip !py-0 !px-1.5 !text-[10px]" :class="typeCls[n.type] || '!bg-brand-50 !text-brand-700'">
                {{ typeLabel[n.type] || n.type }}
              </span>
              <span class="text-[13px] text-ink-800">{{ n.title }}</span>
              <span v-if="!n.isRead" class="w-1.5 h-1.5 rounded-full bg-rose-500"></span>
              <span class="ml-auto text-[11px] text-ink-400 shrink-0">{{ n.createdAt.slice(0, 16).replace('T', ' ') }}</span>
            </div>
            <p class="mt-1 text-[12.5px] text-ink-500 line-clamp-2">{{ n.content }}</p>
            <p class="mt-1 text-[11px] text-brand-700">点开查看 →</p>
          </div>
        </li>
      </ul>
    </div>

    <div v-if="pages > 1" class="flex items-center justify-center gap-2 text-sm">
      <button class="btn btn-ghost btn-sm" :disabled="page <= 1" @click="go(page - 1)">上一页</button>
      <span class="text-xs text-ink-400">{{ page }} / {{ pages }}</span>
      <button class="btn btn-ghost btn-sm" :disabled="page >= pages" @click="go(page + 1)">下一页</button>
    </div>
  </div>
</template>
