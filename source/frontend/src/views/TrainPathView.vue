<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { chapterApi } from '@/api/chapter'
import type { Chapter } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'
import { useAuthStore } from '@/stores/auth'
import EmptyState from '@/components/common/EmptyState.vue'

const auth = useAuthStore()
const list = ref<Chapter[]>([])
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    list.value = await chapterApi.list()
  } catch (e: any) {
    error.value = e?.message || '加载失败'
  } finally {
    loading.value = false
  }
}
onMounted(load)

const groups = computed(() => {
  const out: { name: string; items: Chapter[] }[] = []
  for (const ch of list.value) {
    const last = out[out.length - 1]
    if (last && last.name === ch.group) last.items.push(ch)
    else out.push({ name: ch.group, items: [ch] })
  }
  return out
})

const unlockedCount = computed(() => list.value.filter((c) => c.unlocked).length)
const doneCount = computed(
  () => list.value.filter((c) => c.unlocked && c.total > 0 && c.percent >= c.passPercent).length
)
const overall = computed(() => (list.value.length ? Math.round((doneCount.value * 100) / list.value.length) : 0))

const currentID = computed(() => {
  const c = list.value.find((x) => x.unlocked && x.total > 0 && x.percent < x.passPercent)
  return c?.id || 0
})

function stateOf(c: Chapter) {
  if (!c.unlocked) return 'locked'
  if (!c.total) return 'empty'
  if (c.percent >= c.passPercent) return 'done'
  if (c.id === currentID.value) return 'current'
  return 'open'
}
</script>

<template>
  <div class="page-wrap max-w-[1080px]">
    <div class="page-head">
      <div>
        <h1 class="page-title">训练</h1>
        <p class="page-subtitle">按 CSP / NOIP 考纲分章，练习过线才解锁下一章</p>
      </div>
    </div>

    <div v-if="!loading && list.length" class="card mt-3 grid grid-cols-3 divide-x divide-ink-100">
      <div class="px-3.5 py-3">
        <p class="stat-label">已解锁</p>
        <p class="stat-value !text-[18px]">
          {{ unlockedCount }}<span class="text-[12px] font-normal text-ink-400"> / {{ list.length }} 章</span>
        </p>
      </div>
      <div class="px-3.5 py-3">
        <p class="stat-label">已过关</p>
        <p class="stat-value !text-[18px] text-brand-700">
          {{ doneCount }}<span class="text-[12px] font-normal text-ink-400"> 章</span>
        </p>
      </div>
      <div class="px-3.5 py-3">
        <p class="stat-label">总进度</p>
        <div class="flex items-center gap-2 mt-1">
          <div class="h-1.5 flex-1 rounded-full bg-ink-200/70 overflow-hidden">
            <div class="h-full bg-brand-500 transition-all" :style="{ width: overall + '%' }"></div>
          </div>
          <span class="stat-value !text-[15px] !leading-none w-10 text-right">{{ overall }}%</span>
        </div>
      </div>
    </div>

    <div v-if="loading" class="card py-14 mt-3 text-center text-[13px] text-ink-400">加载中…</div>

    <div v-else-if="error" class="card py-14 mt-3 text-center text-[13px] text-ink-400">{{ error }}</div>

    <div v-else-if="!list.length" class="card mt-3">
      <EmptyState icon="check" title="还没有训练章节" desc="管理员在 后台 → 训练 里建好章节后会出现在这里" />
    </div>

    <template v-else>
      <div v-if="!auth.isLoggedIn" class="mt-3 rounded-[4px] border border-amber-200 bg-amber-50 px-3 py-2 text-[12.5px] text-amber-700">
        登录后做题才会记录章节完成度。
      </div>

      <section v-for="(g, gi) in groups" :key="g.name + gi" class="mt-4">
        <div class="flex items-center gap-2 mb-2">
          <span class="w-0.5 h-3.5 rounded-full bg-brand-500"></span>
          <h2 class="text-[13px] font-semibold text-ink-800">{{ g.name }}</h2>
          <span class="text-[12px] text-ink-400 tabular-nums">{{ g.items.length }} 章</span>
        </div>

        <div class="card overflow-hidden divide-y divide-ink-100">
          <div
            v-for="c in g.items"
            :key="c.id"
            class="group relative flex items-center gap-3 px-3.5 py-2 transition-colors"
            :class="[
              stateOf(c) === 'current' ? 'bg-brand-50/40' : 'hover:bg-ink-50/60',
              c.unlocked ? '' : 'opacity-80'
            ]"
          >
            <router-link v-if="c.unlocked" :to="`/train/${c.id}`" class="absolute inset-0" :aria-label="c.title"></router-link>

            <span
              class="w-7 h-7 shrink-0 grid place-items-center rounded-[4px] text-[12px] font-semibold tabular-nums ring-1"
              :class="
                stateOf(c) === 'locked'
                  ? 'bg-ink-50 text-ink-400 ring-ink-200'
                  : stateOf(c) === 'done'
                    ? 'bg-brand-600 text-white ring-brand-600'
                    : 'bg-white text-brand-700 ring-brand-200'
              "
            >
              <AppIcon v-if="stateOf(c) === 'locked'" name="lock" size="w-3.5 h-3.5" />
              <AppIcon v-else-if="stateOf(c) === 'done'" name="check" size="w-3.5 h-3.5" />
              <template v-else>{{ c.ordinal }}</template>
            </span>

            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2">
                <p
                  class="text-[13px] font-medium truncate"
                  :class="c.unlocked ? 'text-ink-900 group-hover:text-brand-700' : 'text-ink-500'"
                >
                  {{ c.title }}
                </p>
                <span v-if="stateOf(c) === 'current'" class="badge badge-blue shrink-0">正在学</span>
                <span v-else-if="stateOf(c) === 'done'" class="badge badge-green shrink-0">已过关</span>
              </div>
              <p class="mt-0.5 text-[12px] text-ink-400 truncate">
                <template v-if="c.unlocked">
                  {{ c.total ? `${c.total} 道练习 · 已过 ${c.solved}` : '暂无练习，等管理员补充' }}
                </template>
                <template v-else>完成《{{ c.lockedBy }}》{{ c.needPct }}% 后解锁</template>
              </p>
            </div>

            <div v-if="c.unlocked && c.total" class="shrink-0 flex items-center gap-2">
              <div class="w-20 h-1.5 rounded-full bg-ink-200/70 overflow-hidden">
                <div
                  class="h-full transition-all"
                  :class="stateOf(c) === 'done' ? 'bg-brand-500' : c.percent > 0 ? 'bg-sky-500' : 'bg-ink-300'"
                  :style="{ width: (c.total ? c.percent : 0) + '%' }"
                ></div>
              </div>
              <span
                class="w-9 text-right text-[12px] tabular-nums"
                :class="stateOf(c) === 'done' ? 'text-brand-700' : c.percent > 0 ? 'text-sky-700' : 'text-ink-400'"
              >
                {{ c.total ? c.percent + '%' : '—' }}
              </span>
            </div>
            <div v-else-if="!c.unlocked" class="shrink-0 flex items-center gap-1.5 text-[12px] text-ink-400">
              <AppIcon name="lock" size="w-3.5 h-3.5" />
              <span class="tabular-nums">需 {{ c.needPct }}%</span>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
