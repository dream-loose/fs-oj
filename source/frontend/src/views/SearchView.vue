<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import { difficultyMeta } from '@/utils/difficulty'
import type { SearchResult } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import CardList from '@/components/common/CardList.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()

const keyword = ref(String(route.query.q || ''))
const loading = ref(false)
const result = ref<SearchResult | null>(null)
const error = ref('')

const typeLabel: Record<string, string> = { discussion: '讨论', solution: '题解', announcement: '公告' }

const problemTo = (p: any) => `/problems/${p.displayId}`
const discussionTo = (d: any) => `/discuss/${d.id}`
const userTo = (u: any) => `/u/${u.username}`

async function run() {
  const q = String(route.query.q || '').trim()
  keyword.value = q
  if (!q) {
    result.value = null
    return
  }
  loading.value = true
  error.value = ''
  try {
    result.value = await socialApi.search(q)
  } catch (e: any) {
    error.value = e.message || '搜索失败'
  } finally {
    loading.value = false
  }
}

function submit() {
  const q = keyword.value.trim()
  router.push({ path: '/search', query: q ? { q } : {} })
}

const total = () =>
  result.value ? result.value.problems.length + result.value.discussions.length + result.value.users.length : 0

onMounted(run)
watch(() => route.query.q, run)
</script>

<template>
  <div class="page-wrap">
    <PageHeader title="全站搜索" />

    <div class="flex gap-2">
      <div class="relative flex-1">
        <AppIcon name="search" size="w-4 h-4" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
        <input v-model="keyword" class="input w-full !pl-9" placeholder="输入关键词，回车搜索" @keyup.enter="submit" />
      </div>
      <button class="btn btn-primary" @click="submit">搜索</button>
    </div>

    <div v-if="loading" class="card card-pad py-12 text-center text-[13px] text-ink-400">搜索中…</div>
    <div v-else-if="error" class="card card-pad py-12 text-center text-[13px] text-rose-600">{{ error }}</div>

    <div v-else-if="!result" class="card">
      <EmptyState icon="search" title="输入关键词开始搜索" />
    </div>

    <div v-else-if="total() === 0" class="card">
      <EmptyState icon="search" :title="`没有找到与「${result.q}」相关的内容`" />
    </div>

    <template v-else>
      <SectionCard v-if="result.problems.length" title="题目" icon="book" class="mt-4" flush>
        <template #extra>
          <span class="num text-[12px] text-ink-400">{{ result.problems.length }} 条</span>
        </template>
        <CardList :items="result.problems" :to="problemTo" title-key="title">
          <template #title="{ item }">
            <span class="num w-16 shrink-0 text-[12px] text-ink-400">{{ item.displayId }}</span>
            <span class="item-title truncate">{{ item.title }}</span>
          </template>
          <template #trail="{ item }">
            <span
              class="chip shrink-0"
              :style="{ color: difficultyMeta(item.difficulty).color, backgroundColor: difficultyMeta(item.difficulty).bg }"
            >
              {{ difficultyMeta(item.difficulty).name }}
            </span>
          </template>
        </CardList>
      </SectionCard>

      <SectionCard v-if="result.discussions.length" title="讨论" icon="chat" class="mt-4" flush>
        <template #extra>
          <span class="num text-[12px] text-ink-400">{{ result.discussions.length }} 条</span>
        </template>
        <CardList :items="result.discussions" :to="discussionTo" title-key="title">
          <template #title="{ item }">
            <span class="chip shrink-0">{{ typeLabel[item.type] || item.type }}</span>
            <span class="item-title truncate">{{ item.title }}</span>
          </template>
          <template #meta="{ item }">
            <span class="truncate">{{ item.authorName }}</span>
          </template>
        </CardList>
      </SectionCard>

      <SectionCard v-if="result.users.length" title="用户" icon="user" class="mt-4" flush>
        <template #extra>
          <span class="num text-[12px] text-ink-400">{{ result.users.length }} 条</span>
        </template>
        <CardList :items="result.users" :to="userTo">
          <template #lead="{ item }">
            <span class="h-7 w-7 shrink-0 overflow-hidden rounded-full bg-brand-600 text-white grid place-items-center text-[12px]">
              <img v-if="item.avatarUrl" :src="item.avatarUrl" alt="" class="h-full w-full object-cover" />
              <template v-else>{{ (item.nickname || item.username).slice(0, 1) }}</template>
            </span>
          </template>
          <template #title="{ item }">
            <span class="item-title truncate">{{ item.nickname }}</span>
          </template>
          <template #meta="{ item }">
            <span class="num truncate">@{{ item.username }}</span>
          </template>
          <template #trail="{ item }">
            <span class="num shrink-0 text-[12px] text-ink-400">通过 {{ item.solvedCount }} 题</span>
          </template>
        </CardList>
      </SectionCard>
    </template>
  </div>
</template>
