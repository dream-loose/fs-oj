<script setup lang="ts">
import { reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { discussionApi } from '@/api/discussion'
import Pagination from '@/components/common/Pagination.vue'
import { fromNow } from '@/utils/format'
import { plainText } from '@/utils/markdown'
import type { Discussion } from '@/types'
import UserTag from '@/components/common/UserTag.vue'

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
  <div class="px-4 lg:px-6 py-4">
    <div class="flex items-end justify-between mb-4">
      <div>
        <h1 class="text-lg font-semibold text-slate-900">讨论区</h1>
        <p class="text-xs text-slate-400 mt-1">题解、思路与提问都放在这里，支持 Markdown 与 LaTeX</p>
      </div>
      <router-link to="/discuss/new" class="btn btn-primary btn-sm">发布帖子</router-link>
    </div>

    <div class="card card-pad mb-4 flex flex-wrap items-center gap-2">
      <div class="flex items-center rounded bg-slate-100 p-0.5">
        <button
          v-for="t in [
            { value: '', label: '全部' },
            { value: 'solution', label: '题解' },
            { value: 'discussion', label: '讨论' }
          ]"
          :key="t.value"
          class="px-3 h-8 rounded-md text-xs transition"
          :class="filters.type === t.value ? 'bg-white text-brand-700 shadow-sm font-medium' : 'text-slate-500'"
          @click="pushQuery({ type: t.value, page: 1 })"
        >
          {{ t.label }}
        </button>
      </div>
      <select v-model="filters.sort" class="select" @change="pushQuery({ sort: filters.sort, page: 1 })">
        <option value="latest">最新发布</option>
        <option value="hot">最多点赞</option>
      </select>
      <div class="flex-1"></div>
      <input
        v-model="filters.keyword"
        class="input w-56"
        placeholder="搜索标题或内容"
        @keyup.enter="pushQuery({ keyword: filters.keyword, page: 1 })"
      />
    </div>

    <div class="card divide-y divide-slate-100">
      <article v-for="d in list" :key="d.id" class="p-5 hover:bg-slate-50/60">
        <div class="flex items-start gap-3">
          <span
            class="mt-0.5 shrink-0 inline-flex items-center h-6 px-2 rounded-md text-[11px] font-medium"
            :class="d.type === 'solution' ? 'bg-emerald-50 text-emerald-600' : 'bg-sky-50 text-sky-600'"
          >
            {{ d.type === 'solution' ? '题解' : '讨论' }}
          </span>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 flex-wrap">
              <router-link :to="`/discuss/${d.id}`" class="text-sm font-medium text-slate-800 hover:text-brand-700">
                {{ d.title }}
              </router-link>
              <span v-if="d.isPinned" class="chip !bg-amber-50 !text-amber-600">置顶</span>
              <span
                v-if="d.status && d.status !== 'approved'"
                class="chip !text-[10.5px]"
                :class="d.status === 'pending' ? '!bg-amber-50 !text-amber-700' : '!bg-rose-50 !text-rose-600'"
              >{{ d.status === 'pending' ? '审核中' : '未通过' }}</span>
              <router-link
                v-if="d.problemDisplayId"
                :to="`/problems/${d.problemDisplayId}`"
                class="font-mono text-[11px] text-slate-400 hover:text-brand-600"
              >
                {{ d.problemDisplayId }}
              </router-link>
            </div>
            <p class="mt-1 text-xs text-slate-400 line-clamp-2">{{ plainText(d.content || '', 120) }}</p>
            <div class="mt-2 flex items-center gap-4 text-xs text-slate-400">
              <span class="inline-flex items-center" :class="(d as any).authorCheat ? 'text-amber-800 font-medium' : ''">
                {{ d.authorName }}<UserTag :role="(d as any).authorRole" :cheat="(d as any).authorCheat" />
              </span>
              <span>{{ fromNow(d.createdAt) }}</span>
              <span>👍 {{ d.likeCount }}</span>
              <span>💬 {{ d.commentCount }}</span>
              <span>👁 {{ d.viewCount }}</span>
            </div>
          </div>
        </div>
      </article>
      <div v-if="!loading && !list.length" class="p-10 text-center text-sm text-slate-400">还没有帖子</div>
      <div v-if="loading" class="p-10 text-center text-sm text-slate-400">加载中…</div>
    </div>

    <div class="mt-4">
      <Pagination :page="filters.page" :page-size="filters.pageSize" :total="total" @update:page="(p) => pushQuery({ page: p })" />
    </div>
  </div>
</template>
