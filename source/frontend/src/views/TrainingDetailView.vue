<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { trainingApi } from '@/api/training'
import type { TrainingDetail, TrainingItem } from '@/types'
import DifficultyBadge from '@/components/common/DifficultyBadge.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'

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

// 题单表格列（仅展示用）
const itemColumns = [
  { key: 'index', label: '#', width: '56px', align: 'center', mono: true },
  { key: 'title', label: '题目' },
  { key: 'difficulty', label: '难度', width: '112px' },
  { key: 'rate', label: '通过率', width: '112px', align: 'right', mono: true },
  { key: 'status', label: '状态', width: '112px', align: 'center' }
] as const
</script>

<template>
  <div class="page-wrap">
    <div class="flex items-center gap-1.5 text-[12px] text-ink-400 mb-3">
      <router-link to="/training" class="hover:text-brand-700">训练题单</router-link>
      <span>/</span>
      <span class="text-ink-600">{{ list?.title || slug }}</span>
    </div>

    <div v-if="loading" class="card">
      <EmptyState icon="inbox" title="加载中…" />
    </div>

    <div v-else-if="error || !list" class="card">
      <EmptyState icon="alert" :title="error || '这个题单不存在'">
        <router-link to="/training" class="btn btn-ghost btn-sm">回题单广场</router-link>
      </EmptyState>
    </div>

    <template v-else>
      <PageHeader :title="list.title">
        <template #title-extra>
          <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="{ backgroundColor: list.accent }"></span>
          <span
            v-if="list.ownerTeamId"
            class="chip"
            :class="list.isPublic ? 'chip-brand' : ''"
          >{{ list.isPublic ? '团队公开题单' : '仅团队可见' }}</span>
          <span class="chip chip-outline num">{{ items.length }} 题</span>
          <span class="chip chip-brand num">已过 {{ solvedCount }}</span>
        </template>
        <template #actions>
          <router-link
            v-if="nextIndex >= 0"
            :to="'/problems/' + items[nextIndex].displayId"
            class="btn btn-primary btn-sm"
          >继续做第 {{ nextIndex + 1 }} 题</router-link>
          <router-link to="/problems" class="btn btn-ghost btn-sm">在题库中查看</router-link>
        </template>
      </PageHeader>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_300px] gap-4 items-start">
        <!-- 题目列表 -->
        <div class="card overflow-hidden min-w-0">
          <div v-if="list.intro" class="px-4 py-3 border-b border-ink-100 text-[13px] leading-6 text-ink-600">
            {{ list.intro }}
            <span v-if="list.ownerTeamId && !list.isPublic" class="text-ink-400">
              · 这个题单只在「{{ list.teamName || '本团队' }}」内部可见
            </span>
          </div>
          <DataTable :columns="itemColumns" :rows="items" row-key="id" :row-to="(r: any) => '/problems/' + r.displayId">
            <template #cell-index="{ index }">
              <span class="text-ink-400">{{ index + 1 }}</span>
            </template>
            <template #cell-title="{ row }">
              <router-link :to="'/problems/' + row.displayId" class="text-[13px] text-ink-800 hover:text-brand-700">
                <span class="text-brand-700 mr-1.5 num">{{ row.displayId }}</span>{{ row.title }}
              </router-link>
              <p v-if="row.note" class="mt-0.5 text-[12px] text-ink-400 leading-5">{{ row.note }}</p>
            </template>
            <template #cell-difficulty="{ row }">
              <DifficultyBadge :value="row.difficulty" />
            </template>
            <template #cell-rate="{ row }">
              <span class="text-ink-500">{{ rate(row) }}</span>
            </template>
            <template #cell-status="{ row }">
              <span
                class="chip"
                :class="row.myStatus === 'solved' ? 'chip-brand' : row.myStatus === 'attempted' ? '!bg-accent-50 !text-accent-700' : ''"
              >
                {{ statusText[row.myStatus] || '未做' }}
              </span>
            </template>
            <template #empty>
              <EmptyState icon="book" title="这个题单还没有题目" compact />
            </template>
          </DataTable>
        </div>

        <!-- 右：题单信息 -->
        <aside class="space-y-3 lg:sticky lg:top-[76px]">
          <SectionCard title="题单信息">
            <dl class="text-[12px] space-y-2">
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">题单标识</dt>
                <dd class="num text-ink-700">{{ list.slug }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">题目数</dt>
                <dd class="num text-ink-700">{{ items.length }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">已通过</dt>
                <dd class="num text-ink-700">{{ solvedCount }}</dd>
              </div>
              <div class="flex justify-between gap-2">
                <dt class="text-ink-400">可见性</dt>
                <dd>
                  <span class="chip" :class="list.isPublic ? 'chip-brand' : '!bg-accent-50 !text-accent-700'">
                    {{ list.isPublic ? '公开' : '未公开' }}
                  </span>
                </dd>
              </div>
              <div v-if="list.ownerTeamId" class="flex justify-between gap-2">
                <dt class="text-ink-400">所属团队</dt>
                <dd class="text-ink-700 truncate">{{ list.teamName || '本团队' }}</dd>
              </div>
            </dl>
          </SectionCard>

          <router-link
            v-if="nextIndex >= 0"
            :to="'/problems/' + items[nextIndex].displayId"
            class="btn btn-primary btn-block justify-center"
          >
            继续做第 {{ nextIndex + 1 }} 题
          </router-link>
          <router-link to="/problems" class="btn btn-ghost btn-block justify-center">在题库中查看</router-link>
        </aside>
      </div>
    </template>
  </div>
</template>
