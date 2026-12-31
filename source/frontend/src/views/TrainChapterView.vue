<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { chapterApi } from '@/api/chapter'
import type { ChapterDetail } from '@/types'
import MarkdownView from '@/components/common/MarkdownView.vue'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import CardList from '@/components/common/CardList.vue'
import EmptyState from '@/components/common/EmptyState.vue'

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
  <div class="page-wrap">
    <div class="flex items-center gap-1.5 text-[12px] text-ink-400 mb-3">
      <router-link to="/train" class="hover:text-brand-700">训练</router-link>
      <span>/</span>
      <span v-if="ch">{{ ch.group }}</span>
      <span v-if="ch">/</span>
      <span class="text-ink-600 truncate">{{ ch?.title || '章节' }}</span>
    </div>

    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <div v-else-if="error || !ch" class="card">
      <EmptyState icon="alert" :title="error || '章节不存在'">
        <router-link to="/train" class="btn btn-ghost btn-sm">回训练路线</router-link>
      </EmptyState>
    </div>

    <!-- 还没轮到这一章 -->
    <div v-else-if="locked" class="card">
      <EmptyState icon="lock" :title="'这一章还没解锁'">
        <p class="text-[12px] text-ink-500">
          先把《{{ ch.lockedBy }}》的练习做到 {{ ch.needPct }}%，就可以继续往下学。
        </p>
        <router-link to="/train" class="btn btn-primary btn-sm">回到训练路线</router-link>
      </EmptyState>
    </div>

    <template v-else>
      <PageHeader :title="ch.title">
        <template #title-extra>
          <span class="chip chip-outline num">第 {{ ch.ordinal }} 章</span>
        </template>
        <template #actions>
          <span
            class="chip"
            :class="ch.total === 0 ? '!bg-ink-100 !text-ink-600' : reachPass ? 'chip-brand' : '!bg-accent-50 !text-accent-700'"
          >
            {{ ch.total ? '已过 ' + ch.solved + ' · ' + passPct + '%' : '暂无练习' }}
          </span>
          <span class="chip chip-outline num">解锁线 {{ ch.passPercent }}%</span>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 讲解 -->
        <article class="card px-5 py-5 lg:px-8 lg:py-6 min-w-0">
          <MarkdownView :content="ch.content || ''" />
          <p v-if="!ch.content" class="text-[13px] text-ink-400 py-8 text-center">这一章还没有讲解内容</p>

          <div class="mt-6 pt-4 border-t border-ink-100 flex items-center justify-between gap-2">
            <router-link
              v-if="data?.prev"
              :to="'/train/' + data.prev.id"
              class="text-[13px] text-ink-500 hover:text-brand-700 truncate max-w-[45%]"
            >
              ← {{ data.prev.title }}
            </router-link>
            <span v-else></span>
            <router-link
              v-if="data?.next"
              :to="'/train/' + data.next.id"
              class="text-[13px] text-ink-500 hover:text-brand-700 truncate max-w-[45%] text-right"
            >
              {{ data.next.title }} →
            </router-link>
          </div>
        </article>

        <!-- 本章练习 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="本章练习">
            <template #extra>
              <span class="num text-[12px] text-ink-400">{{ ch.solved }}/{{ ch.total }}</span>
            </template>
            <CardList
              :items="problems"
              :to="(p) => '/problems/' + p.displayId"
              empty-icon="inbox"
              empty-title="本章还没有练习"
            >
              <template #lead="{ index }">
                <span class="num text-[12px] text-ink-300 w-4 shrink-0">{{ index + 1 }}</span>
              </template>
              <template #title="{ item }">
                <span class="text-[13px] text-ink-800 truncate">
                  <span class="text-brand-700 mr-1 num">{{ item.displayId }}</span>{{ item.title }}
                </span>
              </template>
              <template #meta="{ item }">
                <DifficultyBadge :value="item.difficulty" />
                <span :class="item.status === 'ac' ? 'text-ok-700' : item.status === 'tried' ? 'text-accent-700' : 'text-ink-400'">
                  {{ statusText[item.status] || '未做' }}
                </span>
              </template>
              <template #trail="{ item }">
                <AppIcon
                  v-if="item.status === 'ac'"
                  name="check"
                  size="w-3.5 h-3.5"
                  class="text-ok-600 shrink-0"
                />
              </template>
            </CardList>
          </SectionCard>

          <SectionCard title="完成度">
            <div class="flex items-center justify-between text-[12px] text-ink-500 mb-1.5">
              <span>本章完成度</span>
              <span class="num">{{ passPct }}% / 需 {{ ch.passPercent }}%</span>
            </div>
            <div class="h-1.5 rounded-full bg-ink-100 overflow-hidden">
              <div
                class="h-full rounded-full transition-all duration-200"
                :class="reachPass ? 'bg-brand-500' : 'bg-accent-500'"
                :style="{ width: passPct + '%' }"
              ></div>
            </div>
            <p class="mt-2 text-[12px] leading-5" :class="reachPass ? 'text-ok-700' : 'text-ink-400'">
              {{ reachPass ? '已达标，下一章已解锁' : '再做对 ' + Math.max(0, Math.ceil((ch.passPercent * ch.total) / 100) - ch.solved) + ' 道就解锁下一章' }}
            </p>
          </SectionCard>

          <router-link
            v-if="data?.next"
            :to="'/train/' + data.next.id"
            class="btn btn-primary btn-block justify-center"
          >
            下一章：{{ data.next.title }}
          </router-link>
        </aside>
      </div>
    </template>
  </div>
</template>
