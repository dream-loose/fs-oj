<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { chapterApi } from '@/api/chapter'
import type { ChapterDetail } from '@/types'
import MarkdownView from '@/components/common/MarkdownView.vue'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import AppIcon from '@/components/layout/AppIcon.vue'

const route = useRoute()
const id = computed(() => String(route.params.id || ''))
const data = ref<ChapterDetail | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  data.value = null
  try {
    data.value = await chapterApi.detail(id.value)
  } catch (e: any) {
    error.value = e?.message || '章节不存在'
  } finally {
    loading.value = false
  }
}
watch(id, load, { immediate: true })

const ch = computed(() => data.value?.chapter || null)
const problems = computed(() => data.value?.problems || [])
const locked = computed(() => !!ch.value && !ch.value.unlocked)

const statusText: Record<string, string> = { ac: '已通过', tried: '尝试过', none: '未做' }
const passPct = computed(() => ch.value?.percent ?? 0)
const reachPass = computed(() => !!ch.value && ch.value.total > 0 && passPct.value >= ch.value.passPercent)
</script>

<template>
  <div class="px-4 lg:px-6 py-4">
    <div class="text-[12px] text-ink-400 flex items-center gap-1.5">
      <router-link to="/train" class="hover:text-brand-700">训练</router-link>
      <span>/</span>
      <span v-if="ch" class="text-ink-400">{{ ch.group }}</span>
      <span v-if="ch">/</span>
      <span class="text-ink-600 truncate">{{ ch?.title || '章节' }}</span>
    </div>

    <div v-if="loading" class="card p-10 mt-3 text-center text-[13px] text-ink-400">加载中…</div>

    <div v-else-if="error || !ch" class="card p-10 mt-3 text-center text-[13px] text-ink-400">
      {{ error || '章节不存在' }}，回<router-link to="/train" class="text-brand-700 hover:underline">训练路线</router-link>看看。
    </div>

    <!-- 还没轮到这一章 -->
    <div v-else-if="locked" class="card p-8 mt-3 text-center">
      <div class="mx-auto w-11 h-11 rounded-full bg-ink-100 grid place-items-center text-ink-400">
        <AppIcon name="lock" size="w-5 h-5" />
      </div>
      <p class="mt-3 text-[14px] font-medium text-ink-800">这一章还没解锁</p>
      <p class="mt-1 text-[12.5px] text-ink-500">
        先把《{{ ch.lockedBy }}》的练习做到 {{ ch.needPct }}%，就可以继续往下学。
      </p>
      <router-link to="/train" class="btn btn-sm mt-4">回到训练路线</router-link>
    </div>

    <template v-else>
      <div class="mt-2 flex flex-wrap items-end justify-between gap-3">
        <div class="min-w-0">
          <h1 class="text-lg font-semibold text-ink-900 flex items-center gap-2 flex-wrap">
            <span class="text-[13px] font-normal text-ink-400 tabular-nums">第 {{ ch.ordinal }} 章</span>
            {{ ch.title }}
          </h1>
          <p v-if="ch.summary" class="mt-1 text-xs text-ink-500 leading-5">{{ ch.summary }}</p>
        </div>
        <div class="flex items-center gap-2 text-[12px]">
          <span class="chip">{{ ch.total }} 道练习</span>
          <span
            class="chip"
            :class="ch.total === 0 ? '!bg-ink-100 !text-ink-600' : reachPass ? '!bg-brand-50 !text-brand-700' : '!bg-amber-50 !text-amber-700'"
          >
            {{ ch.total ? `已过 ${ch.solved} · ${passPct}%` : '暂无练习' }}
          </span>
          <span class="chip !bg-ink-100 !text-ink-600">解锁线 {{ ch.passPercent }}%</span>
        </div>
      </div>

      <div class="mt-3 grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 讲解 -->
        <article class="card px-5 py-4 lg:px-8 lg:py-6 min-w-0">
          <MarkdownView :content="ch.content || ''" />
          <p v-if="!ch.content" class="text-[13px] text-ink-400 py-8 text-center">这一章还没有讲解内容</p>

          <div class="mt-6 pt-4 border-t border-ink-100 flex items-center justify-between gap-2">
            <router-link
              v-if="data?.prev"
              :to="`/train/${data.prev.id}`"
              class="text-[12.5px] text-ink-500 hover:text-brand-700 truncate max-w-[45%]"
            >
              ← {{ data.prev.title }}
            </router-link>
            <span v-else></span>
            <router-link
              v-if="data?.next"
              :to="`/train/${data.next.id}`"
              class="text-[12.5px] text-ink-500 hover:text-brand-700 truncate max-w-[45%] text-right"
            >
              {{ data.next.title }} →
            </router-link>
          </div>
        </article>

        <!-- 本章练习 -->
        <aside class="space-y-3 lg:sticky lg:top-[72px]">
          <div class="card overflow-hidden">
            <div class="panel-head">
              <span class="panel-title">本章练习</span>
              <span class="text-[11px] text-ink-400 tabular-nums">{{ ch.solved }}/{{ ch.total }}</span>
            </div>

            <ul v-if="problems.length" class="divide-y divide-ink-100">
              <li v-for="(p, i) in problems" :key="p.id">
                <router-link :to="`/problems/${p.displayId}`" class="block px-3 py-2.5 hover:bg-brand-50/40 transition">
                  <div class="flex items-start gap-2">
                    <span class="text-[11.5px] text-ink-300 tabular-nums mt-0.5 w-4 shrink-0">{{ i + 1 }}</span>
                    <div class="min-w-0 flex-1">
                      <p class="text-[12.5px] text-ink-800 leading-5 truncate">
                        <span class="text-brand-700 mr-1">{{ p.displayId }}</span>{{ p.title }}
                      </p>
                      <div class="mt-1 flex items-center gap-2">
                        <DifficultyBadge :value="p.difficulty" />
                        <span
                          class="text-[11px]"
                          :class="p.status === 'ac' ? 'text-brand-700' : p.status === 'tried' ? 'text-amber-600' : 'text-ink-400'"
                        >{{ statusText[p.status] || '未做' }}</span>
                      </div>
                    </div>
                    <AppIcon
                      v-if="p.status === 'ac'"
                      name="check"
                      size="w-3.5 h-3.5"
                      class="text-brand-600 mt-1 shrink-0"
                    />
                  </div>
                </router-link>
              </li>
            </ul>
            <p v-else class="px-3 py-8 text-center text-[12px] text-ink-400">本章还没有练习</p>
          </div>

          <div v-if="problems.length" class="card px-3 py-3">
            <div class="flex items-center justify-between text-[11.5px] text-ink-500 mb-1.5">
              <span>完成度</span>
              <span class="tabular-nums">{{ passPct }}% / 需 {{ ch.passPercent }}%</span>
            </div>
            <div class="h-1.5 rounded-full bg-ink-100 overflow-hidden">
              <div
                class="h-full transition-all"
                :class="reachPass ? 'bg-brand-500' : 'bg-amber-400'"
                :style="{ width: passPct + '%' }"
              ></div>
            </div>
            <p class="mt-2 text-[11.5px] leading-5" :class="reachPass ? 'text-brand-700' : 'text-ink-400'">
              {{ reachPass ? '已达标，下一章已解锁' : `再做对 ${Math.max(0, Math.ceil((ch.passPercent * ch.total) / 100) - ch.solved)} 道就解锁下一章` }}
            </p>
          </div>

          <router-link
            v-if="data?.next"
            :to="`/train/${data.next.id}`"
            class="btn btn-sm w-full justify-center"
          >
            下一章：{{ data.next.title }}
          </router-link>
        </aside>
      </div>
    </template>
  </div>
</template>
