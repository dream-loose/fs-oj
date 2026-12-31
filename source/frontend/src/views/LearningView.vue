<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, learningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import { useUiStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import AppIcon from '@/components/layout/AppIcon.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import CardGrid from '@/components/common/CardGrid.vue'

const router = useRouter()
const ui = useUiStore()
const auth = useAuthStore()

const list = ref<LearningItem[]>([])
const loading = ref(true)
const category = ref('')
const keyword = ref('')

const current = computed(() => LEARNING_CATEGORIES.find((c) => c.key === category.value) || LEARNING_CATEGORIES[0])

function countOf(key: string) {
  if (!key) return list.value.length
  return list.value.filter((x) => x.category === key).length
}

async function load() {
  loading.value = true
  try {
    // 分类切换在前端过滤，一次拿全量，切分类不再打接口
    list.value = await learningApi.list({ keyword: keyword.value.trim() })
  } catch (e: any) {
    ui.toast(e?.message || '学习资料加载失败', 'error')
    list.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(
  () => keyword.value,
  () => {
    window.clearTimeout((window as any).__learnTimer)
    ;(window as any).__learnTimer = window.setTimeout(load, 320)
  }
)

const shown = computed(() => (category.value ? list.value.filter((x) => x.category === category.value) : list.value))

function open(id: number) {
  router.push(`/learning/${id}`)
}

const catName = (key: string) => LEARNING_CATEGORIES.find((c) => c.key === key)?.label || '其他'
</script>

<template>
  <div class="page-wrap">
    <div class="grid grid-cols-1 lg:grid-cols-[210px_minmax(0,1fr)] gap-4 items-start">
      <!-- 分类侧栏 -->
      <aside class="card p-2 lg:sticky lg:top-[76px]">
        <p class="side-group !pt-2 !pb-1">学习分类</p>
        <button
          v-for="c in LEARNING_CATEGORIES"
          :key="c.key"
          class="side-item w-full"
          :class="category === c.key ? 'side-item-active' : ''"
          @click="category = c.key"
        >
          <AppIcon :name="c.icon" size="w-[16px] h-[16px]" class="shrink-0" />
          <span class="truncate">{{ c.label }}</span>
          <span class="ml-auto text-[12px] num" :class="category === c.key ? 'text-brand-700' : 'text-ink-400'">
            {{ countOf(c.key) }}
          </span>
        </button>
      </aside>

      <div class="min-w-0">
        <!-- 工具条 -->
        <div class="card flex flex-wrap items-center gap-2 px-3.5 py-2.5">
          <span class="panel-title truncate">{{ current.label }}</span>
          <span class="chip num">{{ shown.length }} 篇</span>
          <div class="flex-1"></div>
          <div class="relative">
            <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-3 top-1/2 -translate-y-1/2 text-ink-400" />
            <input v-model="keyword" class="filter-field !pl-9 w-48" placeholder="搜标题或摘要" />
          </div>
          <router-link v-if="auth.isAdmin" to="/admin/learning" class="btn btn-ghost btn-sm shrink-0">
            后台维护
            <AppIcon name="arrow-right" size="w-3.5 h-3.5" class="shrink-0" />
          </router-link>
        </div>

        <div v-if="loading" class="card card-pad text-center py-16 text-[13px] text-ink-400">加载中…</div>

        <div v-else-if="!shown.length" class="card mt-3">
          <EmptyState icon="book" :title="keyword ? '没有搜到相关资料' : '这个分类还没有资料'" />
        </div>

        <CardGrid v-else :min="280" gap="14px" class="mt-3">
          <article
            v-for="x in shown"
            :key="x.id"
            class="card card-hover p-4 cursor-pointer flex flex-col"
            @click="open(x.id)"
          >
            <div class="flex items-center gap-1.5 flex-wrap">
              <span class="badge badge-blue">{{ catName(x.category) }}</span>
              <span class="badge" :class="LEARNING_LEVELS[x.level]?.cls || 'badge-gray'">
                {{ LEARNING_LEVELS[x.level]?.label || x.level }}
              </span>
              <span v-if="!x.isVisible" class="badge badge-gray">已下架</span>
              <span class="ml-auto text-[12px] text-ink-400 num inline-flex items-center gap-1">
                <AppIcon name="eye" size="w-3.5 h-3.5" />{{ x.viewCount }}
              </span>
            </div>
            <h3 class="mt-2.5 item-title line-clamp-1">{{ x.title }}</h3>
            <p class="mt-1 text-[12.5px] leading-5 text-ink-500 line-clamp-2 flex-1">{{ x.summary }}</p>
            <div class="mt-3 pt-2.5 border-t border-ink-100 flex items-center gap-2 text-[12px] text-ink-400">
              <span class="truncate">{{ x.authorName || '管理员' }}</span>
              <span class="num shrink-0">{{ fmtDate(x.createdAt) }}</span>
              <span class="ml-auto shrink-0 text-brand-700 inline-flex items-center gap-0.5">
                阅读
                <AppIcon name="chevron" size="w-3 h-3" />
              </span>
            </div>
          </article>
        </CardGrid>
      </div>
    </div>
  </div>
</template>