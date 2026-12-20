<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { LEARNING_CATEGORIES, LEARNING_LEVELS, learningApi } from '@/api/learning'
import type { LearningItem } from '@/api/learning'
import { useUiStore } from '@/stores/ui'
import { useAuthStore } from '@/stores/auth'
import { fmtDate } from '@/utils/format'
import AppIcon from '@/components/layout/AppIcon.vue'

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
  <div class="px-4 lg:px-6 py-4">
    <div class="grid grid-cols-1 lg:grid-cols-[190px_minmax(0,1fr)] gap-4 items-start">
      <!-- 分类 -->
      <aside class="card p-2 lg:sticky lg:top-[68px]">
        <p class="side-group !mt-1">学习分类</p>
        <button
          v-for="c in LEARNING_CATEGORIES"
          :key="c.key"
          class="w-full flex items-center gap-2 px-2.5 h-8 rounded text-[13px] transition"
          :class="category === c.key ? 'bg-brand-50 text-brand-700 font-medium' : 'text-ink-600 hover:bg-ink-50'"
          @click="category = c.key"
        >
          <AppIcon :name="c.icon" size="w-3.5 h-3.5" class="shrink-0" />
          <span class="truncate">{{ c.label }}</span>
          <span class="ml-auto text-[11px] text-ink-400 tabular-nums">{{ countOf(c.key) }}</span>
        </button>
      </aside>

      <!-- 列表 -->
      <div class="space-y-3 min-w-0">
        <div class="card">
          <div class="panel-head">
            <span class="panel-title">{{ current.label }}</span>
            <div class="flex items-center gap-2">
              <div class="relative">
                <AppIcon name="search" size="w-3.5 h-3.5" class="absolute left-2 top-1/2 -translate-y-1/2 text-ink-400" />
                <input v-model="keyword" class="input !h-8 !pl-7 w-48 text-xs" placeholder="搜标题 / 摘要" />
              </div>
              <router-link v-if="auth.isAdmin" to="/admin/learning" class="text-[12px] text-brand-700 hover:underline">去后台维护 →</router-link>
            </div>
          </div>
          <div class="px-4 py-2.5 text-[12px] text-ink-500 border-b border-ink-100">
            由管理员整理的学习资料，从语言基础到算法专题；点开就能看全文，也可以按题号顺带练题。
          </div>

          <div v-if="loading" class="p-10 text-center text-[13px] text-ink-400">加载中…</div>
          <div v-else-if="!shown.length" class="p-10 text-center text-[13px] text-ink-400">
            这个分类还没有资料
            <span class="text-ink-300">（管理员在 后台 → 学习中心 里添加）</span>
          </div>
          <ul v-else class="divide-y divide-ink-100">
            <li
              v-for="x in shown"
              :key="x.id"
              class="px-4 py-3 cursor-pointer hover:bg-brand-50/30 transition"
              @click="open(x.id)"
            >
              <div class="flex items-center gap-2 flex-wrap">
                <span class="chip bg-brand-50 text-brand-700">{{ catName(x.category) }}</span>
                <span class="text-[11px] px-1.5 h-5 inline-flex items-center rounded border" :class="LEARNING_LEVELS[x.level]?.cls || 'border-ink-200 text-ink-500'">
                  {{ LEARNING_LEVELS[x.level]?.label || x.level }}
                </span>
                <span class="text-[14px] font-medium text-ink-900 truncate">{{ x.title }}</span>
                <span v-if="!x.isVisible" class="chip !bg-ink-50 !text-ink-400">已下架</span>
              </div>
              <p class="mt-1 text-[12.5px] leading-5 text-ink-500 line-clamp-2">{{ x.summary }}</p>
              <div class="mt-1 flex items-center gap-3 text-[11px] text-ink-400">
                <span>{{ x.authorName || '管理员' }}</span>
                <span>{{ fmtDate(x.createdAt) }}</span>
                <span class="ml-auto">{{ x.viewCount }} 次阅读</span>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </div>
  </div>
</template>
