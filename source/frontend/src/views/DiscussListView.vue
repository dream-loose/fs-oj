<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import Pagination from '@/components/common/Pagination.vue'
import { fromNow } from '@/utils/format'
import { plainText } from '@/utils/markdown'
import type { Discussion } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import { assetUrl } from '@/api/social'

// 摘要只取正文文字：代码块和整段公式丢掉，行内公式保留字母数字（\max 这类命令去掉反斜杠）
function summaryOf(md: string, n = 140) {
  const text = String(md || '')
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/\$\$[\s\S]*?\$\$/g, ' ')
    .replace(/\$([^$\n]*)\$/g, (_, f: string) =>
      f.replace(/\\[a-zA-Z]+/g, (c: string) => c.slice(1)).replace(/[{}]/g, '')
    )
  return plainText(text, n)
}

const route = useRoute()
const router = useRouter()

const list = ref<Discussion[]>([])
const total = ref(0)
const loading = ref(true)
const filters = reactive({ type: '', sort: 'latest', keyword: '', page: 1, pageSize: 10 })

function readQuery() {
  filters.type = (route.query.type as string) || ''
  filters.sort = (route.query.sort as string) || 'latest'
  filters.keyword = (route.query.keyword as string) || ''
  filters.page = Number(route.query.page) || 1
}

function pushQuery(patch: Record<string, any> = {}) {
  const merged = { ...filters, ...patch }
  const query: Record<string, any> = {}
  if (merged.type) query.type = merged.type
  if (merged.sort && merged.sort !== 'latest') query.sort = merged.sort
  if (merged.keyword) query.keyword = merged.keyword
  if (merged.page > 1) query.page = merged.page
  router.replace({ path: '/discuss', query })
}

async function fetchList() {
  loading.value = true
  try {
    const res = await discussionApi.list({
      type: filters.type || undefined,
      sort: filters.sort,
      keyword: filters.keyword || undefined,
      page: filters.page,
      pageSize: filters.pageSize
    })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

watch(
  () => route.query,
  () => {
    readQuery()
    fetchList()
  },
  { immediate: true }
)
</script>

<template>
  <div class="page-wrap">
    <div class="page-head">
      <div>
        <h1 class="page-title">讨论区</h1>
        <p class="page-subtitle">题解、思路与提问都在这里，正文支持 Markdown 与 LaTeX</p>
      </div>
      <router-link to="/discuss/new" class="btn btn-primary">
        <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
        发布帖子
      </router-link>
    </div>

    <div class="card mt-4 overflow-hidden">
      <div class="flex flex-wrap items-center gap-2 px-2 border-b border-ink-100">
        <div class="flex items-center">
          <button
            v-for="t in [
              { value: '', label: '全部' },
              { value: 'solution', label: '题解' },
              { value: 'discussion', label: '讨论' }
            ]"
            :key="t.value"
            class="tab"
            :class="{ 'tab-active': filters.type === t.value }"
            @click="pushQuery({ type: t.value, page: 1 })"
          >
            {{ t.label }}
            <span v-if="!t.value && total" class="ml-1 text-[11px] text-ink-400 tabular-nums">{{ total }}</span>
          </button>
        </div>
        <div class="flex-1"></div>
        <div class="flex items-center gap-2 py-2">
          <div class="relative">
            <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
            <input
              v-model="filters.keyword"
              class="input !h-8 !pl-8 w-52"
              placeholder="搜索标题或内容"
              @keyup.enter="pushQuery({ keyword: filters.keyword, page: 1 })"
            />
          </div>
          <select
            v-model="filters.sort"
            class="select !h-8 w-28"
            @change="pushQuery({ sort: filters.sort, page: 1 })"
          >
            <option value="latest">最新发布</option>
            <option value="hot">最多点赞</option>
          </select>
        </div>
      </div>

      <div v-if="loading" class="px-4 py-12 text-center text-[13px] text-ink-400">加载中…</div>

      <EmptyState
        v-else-if="!list.length"
        icon="chat"
        title="还没有帖子"
        desc="提个问题，或者把一道题的思路写下来"
      >
        <router-link to="/discuss/new" class="btn btn-ghost btn-sm">去写第一篇</router-link>
      </EmptyState>

      <ul v-else class="divide-y divide-ink-100">
        <li v-for="d in list" :key="d.id" class="px-4 py-3.5 hover:bg-ink-50/60 transition-colors">
          <div class="flex items-start gap-3">
            <span class="w-8 h-8 shrink-0 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[12px] font-semibold overflow-hidden ring-1 ring-ink-100">
              <img v-if="d.authorAvatar" :src="assetUrl(d.authorAvatar)" alt="" class="w-full h-full object-cover" />
              <template v-else>{{ (d.authorName || 'U').slice(0, 1) }}</template>
            </span>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 flex-wrap">
                <span class="badge" :class="d.type === 'solution' ? 'badge-blue' : 'badge-gray'">
                  {{ d.type === 'solution' ? '题解' : '讨论' }}
                </span>
                <router-link :to="`/discuss/${d.id}`" class="item-title hover:text-brand-700">
                  {{ d.title }}
                </router-link>
                <span v-if="d.isPinned" class="badge badge-amber">置顶</span>
                <span v-if="d.status === 'pending'" class="badge badge-amber">审核中</span>
                <span v-else-if="d.status === 'rejected'" class="badge badge-red">未通过</span>
                <router-link
                  v-if="d.problemDisplayId"
                  :to="`/problems/${d.problemDisplayId}`"
                  class="chip chip-outline font-mono hover:text-brand-700"
                >
                  {{ d.problemDisplayId }}
                </router-link>
              </div>

              <p class="mt-1 text-[13px] leading-5 text-ink-500 line-clamp-2">{{ summaryOf(d.content || '', 140) }}</p>

              <div class="mt-1.5 flex flex-wrap items-center gap-x-3 gap-y-1 text-[12px] text-ink-400">
                <span
                  class="inline-flex items-center"
                  :class="d.authorCheat ? 'text-amber-800 font-medium' : 'text-ink-600'"
                >
                  {{ d.authorName }}<UserTag :role="d.authorRole" :cheat="d.authorCheat" />
                </span>
                <span>{{ fromNow(d.createdAt) }}</span>
                <span class="inline-flex items-center gap-1"><AppIcon name="like" size="w-3.5 h-3.5" />{{ d.likeCount }}</span>
                <span class="inline-flex items-center gap-1"><AppIcon name="chat" size="w-3.5 h-3.5" />{{ d.commentCount }}</span>
                <span class="inline-flex items-center gap-1"><AppIcon name="eye" size="w-3.5 h-3.5" />{{ d.viewCount }}</span>
              </div>
            </div>
          </div>
        </li>
      </ul>
    </div>

    <div class="mt-3">
      <Pagination
        :page="filters.page"
        :page-size="filters.pageSize"
        :total="total"
        @update:page="(p) => pushQuery({ page: p })"
      />
    </div>
  </div>
</template>
