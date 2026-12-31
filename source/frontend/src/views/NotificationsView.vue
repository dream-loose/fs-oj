<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import { useUiStore } from '@/stores/ui'
import type { NotificationItem } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import Pagination from '@/components/common/Pagination.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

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
  <div class="page-wrap">
    <PageHeader title="通知">
      <template #actions>
        <button class="btn btn-ghost btn-sm" :disabled="!unread" @click="readAll">全部已读（{{ unread }}）</button>
      </template>
    </PageHeader>

    <div v-if="loading" class="card py-12 text-center text-[13px] text-ink-400">加载中…</div>

    <SectionCard v-else-if="list.length" flush>
      <ul class="divide-y divide-ink-100">
        <li
          v-for="n in list"
          :key="n.id"
          class="flex cursor-pointer items-start gap-3 px-4 py-3 transition-colors duration-150"
          :class="n.isRead ? 'hover:bg-ink-50' : 'bg-brand-50/60 hover:bg-brand-50'"
          @click="open(n)"
        >
          <span class="h-8 w-8 shrink-0 overflow-hidden rounded-full bg-brand-600 text-white grid place-items-center text-[12px]">
            <img v-if="n.actorAvatar" :src="n.actorAvatar" alt="" class="h-full w-full object-cover" />
            <template v-else>{{ (n.actorName || '系').slice(0, 1) }}</template>
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <span class="chip shrink-0" :class="typeCls[n.type] || '!bg-brand-50 !text-brand-700'">
                {{ typeLabel[n.type] || n.type }}
              </span>
              <span class="truncate text-[13px] text-ink-800">{{ n.title }}</span>
              <span v-if="!n.isRead" class="h-1.5 w-1.5 shrink-0 rounded-full bg-brand-500"></span>
              <span class="num ml-auto shrink-0 text-[12px] text-ink-400">{{ n.createdAt.slice(0, 16).replace('T', ' ') }}</span>
            </div>
            <p class="mt-1 line-clamp-2 text-[12.5px] text-ink-500">{{ n.content }}</p>
          </div>
          <AppIcon name="chevron" size="w-4 h-4" class="mt-1 shrink-0 text-ink-300" />
        </li>
      </ul>
    </SectionCard>

    <div v-else class="card">
      <EmptyState icon="bell" title="还没有通知" />
    </div>

    <Pagination v-if="pages > 1" :page="page" :page-size="pageSize" :total="total" @update:page="go" />
  </div>
</template>
