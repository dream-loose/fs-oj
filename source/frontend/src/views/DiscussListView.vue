<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import Pagination from '@/components/common/Pagination.vue'
import { fromNow } from '@/utils/format'
import { plainText } from '@/utils/plainText'
import type { Discussion } from '@/types'
import UserTag from '@/components/common/UserTag.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import CardList from '@/components/common/CardList.vue'
import PageHeader from '@/components/common/PageHeader.vue'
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
    <PageHeader title="讨论区">
      <template #title-extra>
        <span class="chip chip-outline num">共 {{ total }} 帖</span>
      </template>
      <template #actions>
        <router-link to="/discuss/new" class="btn btn-primary">
          <AppIcon name="plus" size="w-[15px] h-[15px]" class="shrink-0" />
          发布帖子
        </router-link>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <div class="flex flex-wrap items-center gap-2 px-3.5 py-2.5 border-b border-ink-100">
        <div class="seg">
          <button
            v-for="t in [
              { value: '', label: '全部' },
              { value: 'solution', label: '题解' },
              { value: 'discussion', label: '讨论' }
            ]"
            :key="t.value"
            class="seg-item"
            :class="filters.type === t.value ? 'seg-item-active' : ''"
            @click="pushQuery({ type: t.value, page: 1 })"
          >
            {{ t.label }}
            <span v-if="!t.value && total" class="num text-[12px] text-ink-400">{{ total }}</span>
          </button>
        </div>
        <div class="flex-1"></div>
        <div class="flex items-center gap-2">
          <div class="relative">
            <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-400" />
            <input
              v-model="filters.keyword"
              class="filter-field !pl-9 w-52"
              placeholder="搜索标题或内容"
              @keyup.enter="pushQuery({ keyword: filters.keyword, page: 1 })"
            />
          </div>
          <select v-model="filters.sort" class="filter-field w-28" @change="pushQuery({ sort: filters.sort, page: 1 })">
            <option value="latest">最新发布</option>
            <option value="hot">最多点赞</option>
          </select>
        </div>
      </div>

      <p v-if="loading" class="px-4 py-12 text-center text-[13px] text-ink-400">加载中…</p>

      <EmptyState v-else-if="!list.length" icon="chat" title="还没有帖子">
        <router-link to="/discuss/new" class="btn btn-primary btn-sm">去写第一篇</router-link>
      </EmptyState>

      <CardList v-else :items="list" :to="(d) => `/discuss/${d.id}`">
        <template #lead="{ item }">
          <span class="w-9 h-9 shrink-0 rounded-full bg-brand-50 text-brand-700 grid place-items-center text-[13px] font-semibold overflow-hidden ring-1 ring-ink-100">
            <img v-if="item.authorAvatar" :src="assetUrl(item.authorAvatar)" alt="" class="w-full h-full object-cover" />
            <template v-else>{{ (item.authorName || 'U').slice(0, 1) }}</template>
          </span>
        </template>
        <template #title="{ item }">
          <div class="flex items-center gap-2 flex-wrap min-w-0">
            <span class="badge" :class="item.type === 'solution' ? 'badge-blue' : 'badge-gray'">
              {{ item.type === 'solution' ? '题解' : '讨论' }}
            </span>
            <span class="item-title truncate">{{ item.title }}</span>
            <span v-if="item.isPinned" class="badge badge-amber">置顶</span>
            <span v-if="item.status === 'pending'" class="badge badge-amber">审核中</span>
            <span v-else-if="item.status === 'rejected'" class="badge badge-red">未通过</span>
            <span v-if="item.problemDisplayId" class="chip chip-outline num">{{ item.problemDisplayId }}</span>
          </div>
        </template>
        <template #meta="{ item }">
          <p class="w-full text-[13px] leading-5 text-ink-500 line-clamp-2 mb-1">{{ summaryOf(item.content || '', 140) }}</p>
          <span class="inline-flex items-center" :class="item.authorCheat ? 'text-accent-700 font-medium' : 'text-ink-600'">
            {{ item.authorName }}<UserTag :role="item.authorRole" :cheat="item.authorCheat" />
          </span>
          <span>{{ fromNow(item.createdAt) }}</span>
          <span class="inline-flex items-center gap-1"><AppIcon name="like" size="w-3.5 h-3.5" />{{ item.likeCount }}</span>
          <span class="inline-flex items-center gap-1"><AppIcon name="chat" size="w-3.5 h-3.5" />{{ item.commentCount }}</span>
          <span class="inline-flex items-center gap-1"><AppIcon name="eye" size="w-3.5 h-3.5" />{{ item.viewCount }}</span>
        </template>
      </CardList>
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