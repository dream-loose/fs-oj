<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { trainingApi } from '@/api/training'
import type { TrainingDetail, TrainingItem } from '@/types'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'

const route = useRoute()
const slug = computed(() => String(route.params.slug || ''))
const data = ref<TrainingDetail | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  data.value = null
  try {
    data.value = await trainingApi.detail(slug.value)
  } catch (e: any) {
    error.value = e?.message || '题单不存在'
  } finally {
    loading.value = false
  }
}
load()
watch(slug, load)

const list = computed(() => data.value?.list || null)
const items = computed<TrainingItem[]>(() => data.value?.items || [])
const solvedCount = computed(() => items.value.filter((p) => p.myStatus === 'solved').length)
const nextIndex = computed(() => items.value.findIndex((p) => p.myStatus !== 'solved'))

function rate(p: TrainingItem) {
  if (!p.submitCount) return '—'
  return ((p.acceptCount / p.submitCount) * 100).toFixed(1) + '%'
}

const statusText: Record<string, string> = { solved: '已通过', attempted: '尝试过', none: '未做' }
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="text-[12px] text-ink-400 flex items-center gap-1.5">
      <router-link to="/training" class="hover:text-brand-700">训练题单</router-link>
      <span>/</span>
      <span class="text-ink-600">{{ list?.title || slug }}</span>
    </div>

    <div v-if="loading" class="card p-10 mt-3 text-center text-[13px] text-ink-400">加载中…</div>

    <div v-else-if="error || !list" class="card p-10 mt-3 text-center text-[13px] text-ink-400">
      {{ error || '这个题单不存在' }}，回<router-link to="/training" class="text-brand-700 hover:underline">题单广场</router-link>看看。
    </div>

    <template v-else>
      <div class="mt-2 flex flex-wrap items-end justify-between gap-2">
        <div class="min-w-0">
          <h1 class="text-lg font-semibold text-ink-900 flex items-center gap-2">
            <span class="w-1.5 h-4 rounded-sm" :style="{ backgroundColor: list.accent }"></span>
            {{ list.title }}
            <span
              v-if="list.ownerTeamId"
              class="chip !text-[10.5px]"
              :class="list.isPublic ? '!bg-sky-50 !text-sky-700' : '!bg-slate-100 !text-slate-600'"
            >{{ list.isPublic ? '团队公开题单' : '仅团队可见' }}</span>
          </h1>
          <p class="mt-1 text-xs text-ink-500">
            {{ list.intro }}
            <span v-if="list.ownerTeamId && !list.isPublic" class="text-slate-400">
              · 这个题单只在「{{ list.teamName || '本团队' }}」内部可见
            </span>
          </p>
        </div>
        <div class="flex items-center gap-2 text-[12px] text-ink-500">
          <span class="chip">{{ items.length }} 题</span>
          <span class="chip !bg-brand-50 !text-brand-700">已过 {{ solvedCount }}</span>
          <router-link
            v-if="nextIndex >= 0"
            :to="`/problems/${items[nextIndex].displayId}`"
            class="btn btn-sm"
          >继续做第 {{ nextIndex + 1 }} 题</router-link>
          <router-link to="/problems" class="btn btn-ghost btn-sm">在题库中查看</router-link>
        </div>
      </div>

      <div class="card mt-3 overflow-hidden">
        <table class="table-base">
          <thead>
            <tr>
              <th class="w-12 text-center">#</th>
              <th>题目</th>
              <th class="w-28">难度</th>
              <th class="w-24 text-center">通过率</th>
              <th class="w-24 text-center">状态</th>
            </tr>
          </thead>
          <tbody>
            <tr v-if="!items.length">
              <td colspan="5" class="text-center text-ink-400 py-8">
                这个题单还没有题目，管理员可以在后台「题单管理」里添加
              </td>
            </tr>
            <template v-else>
              <tr v-for="(p, i) in items" :key="p.id" :class="i === nextIndex ? 'bg-brand-50/40' : ''">
                <td class="text-center text-ink-400 tabular-nums">{{ i + 1 }}</td>
                <td>
                  <router-link :to="`/problems/${p.displayId}`" class="text-ink-800 hover:text-brand-700">
                    <span class="text-brand-700 mr-1.5">{{ p.displayId }}</span>{{ p.title }}
                  </router-link>
                  <p v-if="p.note" class="mt-0.5 text-[11.5px] text-ink-400 leading-5">{{ p.note }}</p>
                </td>
                <td><DifficultyBadge :value="p.difficulty" /></td>
                <td class="text-center tabular-nums text-ink-500">{{ rate(p) }}</td>
                <td class="text-center">
                  <span
                    class="text-[12px]"
                    :class="p.myStatus === 'solved' ? 'text-brand-700' : p.myStatus === 'attempted' ? 'text-amber-600' : 'text-ink-400'"
                  >
                    {{ statusText[p.myStatus] || '未做' }}
                  </span>
                </td>
              </tr>
            </template>
          </tbody>
        </table>
      </div>

      <div class="mt-3 flex items-center gap-2 text-[11px] text-ink-400">
        <span>题单标识 <code class="bg-ink-100 px-1 rounded-sm">{{ list.slug }}</code></span>
        <span v-if="!list.isPublic" class="chip !bg-amber-50 !text-amber-700">未公开</span>
        <span v-if="nextIndex >= 0">· 高亮的是你下一道该做的题</span>
      </div>
    </template>
  </div>
</template>
