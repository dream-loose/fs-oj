<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { socialApi } from '@/api/social'
import { difficultyMeta } from '@/utils/difficulty'
import type { SearchResult } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()
const router = useRouter()

const keyword = ref(String(route.query.q || ''))
const loading = ref(false)
const result = ref<SearchResult | null>(null)
const error = ref('')

const typeLabel: Record<string, string> = { discussion: '讨论', solution: '题解', announcement: '公告' }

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
  <div class="px-4 lg:px-6 py-4 max-w-[900px] space-y-4">
    <div>
      <h1 class="text-lg font-semibold text-ink-900">全站搜索</h1>
      <p class="mt-1 text-xs text-ink-400">题目编号或标题、讨论标题与正文、用户名与昵称</p>
    </div>

    <div class="flex gap-2">
      <div class="relative flex-1">
        <AppIcon name="search" size="w-4 h-4" class="absolute left-2.5 top-1/2 -translate-y-1/2 text-ink-400" />
        <input v-model="keyword" class="input w-full !pl-8" placeholder="输入关键词，回车搜索" @keyup.enter="submit" />
      </div>
      <button class="btn btn-primary" @click="submit">搜索</button>
    </div>

    <div v-if="loading" class="card card-pad text-center py-12 text-sm text-ink-400">搜索中…</div>
    <div v-else-if="error" class="card card-pad text-center py-12 text-sm text-rose-600">{{ error }}</div>
    <div v-else-if="!result" class="card card-pad text-center py-12 text-sm text-ink-400">输入关键词开始搜索</div>
    <div v-else-if="total() === 0" class="card card-pad text-center py-12 text-sm text-ink-400">
      没有找到与「{{ result.q }}」相关的内容
    </div>

    <template v-else>
      <section v-if="result.problems.length" class="card overflow-hidden">
        <div class="panel-head">
          <h2 class="text-sm font-medium text-ink-700">题目</h2>
          <span class="text-xs text-ink-400">{{ result.problems.length }} 条</span>
        </div>
        <ul class="divide-y divide-ink-100">
          <li v-for="p in result.problems" :key="p.id">
            <router-link :to="`/problems/${p.displayId}`" class="flex items-center gap-3 px-5 py-2.5 hover:bg-ink-50">
              <span class="font-mono text-xs text-ink-400 w-16">{{ p.displayId }}</span>
              <span class="text-sm text-ink-800 truncate">{{ p.title }}</span>
              <span
                class="ml-auto chip"
                :style="{ color: difficultyMeta(p.difficulty).color, backgroundColor: difficultyMeta(p.difficulty).bg }"
              >
                {{ difficultyMeta(p.difficulty).name }}
              </span>
            </router-link>
          </li>
        </ul>
      </section>

      <section v-if="result.discussions.length" class="card overflow-hidden">
        <div class="panel-head">
          <h2 class="text-sm font-medium text-ink-700">讨论</h2>
          <span class="text-xs text-ink-400">{{ result.discussions.length }} 条</span>
        </div>
        <ul class="divide-y divide-ink-100">
          <li v-for="d in result.discussions" :key="d.id">
            <router-link :to="`/discuss/${d.id}`" class="block px-5 py-2.5 hover:bg-ink-50">
              <p class="text-sm text-ink-800 truncate">
                <span class="chip mr-2 !py-0 !px-1.5 !text-[10px]">{{ typeLabel[d.type] || d.type }}</span>
                {{ d.title }}
              </p>
              <p class="mt-1 text-[11.5px] text-ink-400">{{ d.authorName }}</p>
            </router-link>
          </li>
        </ul>
      </section>

      <section v-if="result.users.length" class="card overflow-hidden">
        <div class="panel-head">
          <h2 class="text-sm font-medium text-ink-700">用户</h2>
          <span class="text-xs text-ink-400">{{ result.users.length }} 条</span>
        </div>
        <ul class="divide-y divide-ink-100">
          <li v-for="u in result.users" :key="u.id">
            <router-link :to="`/u/${u.username}`" class="flex items-center gap-3 px-5 py-2.5 hover:bg-ink-50">
              <span class="w-7 h-7 rounded-full bg-brand-600 text-white grid place-items-center text-xs overflow-hidden">
                <img v-if="u.avatarUrl" :src="u.avatarUrl" alt="" class="w-full h-full object-cover" />
                <template v-else>{{ (u.nickname || u.username).slice(0, 1) }}</template>
              </span>
              <div class="min-w-0">
                <p class="text-sm text-ink-800 truncate">{{ u.nickname }}</p>
                <p class="text-[11.5px] text-ink-400 font-mono">@{{ u.username }}</p>
              </div>
              <span class="ml-auto text-xs text-ink-400">通过 {{ u.solvedCount }} 题</span>
            </router-link>
          </li>
        </ul>
      </section>
    </template>
  </div>
</template>
