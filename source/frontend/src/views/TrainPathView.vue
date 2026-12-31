<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { chapterApi } from '@/api/chapter'
import type { Chapter } from '@/types'
import AppIcon from '@/components/layout/AppIcon.vue'
import { useAuthStore } from '@/stores/auth'
import EmptyState from '@/components/common/EmptyState.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'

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
  <div class="page-wrap">
    <PageHeader title="训练" />

    <template v-if="!loading && list.length">
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <StatTile label="已解锁" :value="unlockedCount" :unit="`/ ${list.length} 章`" icon="key" />
        <StatTile label="已过关" :value="doneCount" unit="章" tone="brand" icon="check" />
        <StatTile label="总进度" :value="overall + '%'" tone="accent" icon="trending" />
      </div>
      <div class="mt-4 h-2 overflow-hidden rounded-full bg-ink-200/70">
        <div
          class="h-full rounded-full bg-brand-600 transition-[width] duration-300 ease-swift"
          :style="{ width: overall + '%' }"
        ></div>
      </div>
    </template>

    <div v-if="loading" class="card py-14 mt-4 text-center text-[13px] text-ink-400">加载中…</div>

    <div v-else-if="error" class="card py-14 mt-4 text-center text-[13px] text-ink-400">{{ error }}</div>

    <div v-else-if="!list.length" class="card mt-4">
      <EmptyState icon="check" title="还没有训练章节" />
    </div>

    <template v-else>
      <div
        v-if="!auth.isLoggedIn"
        class="mt-4 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2.5 text-[12.5px] text-amber-700"
      >
        登录后做题才会记录章节完成度。
      </div>

      <div class="bento mt-4">
        <SectionCard
          v-for="(g, gi) in groups"
          :key="g.name + gi"
          :title="g.name"
          icon="book"
          span="col-span-12 lg:col-span-6"
          flush
        >
          <template #extra>
            <span class="num text-[12px] text-ink-400">{{ g.items.length }} 章</span>
          </template>

          <ul class="divide-y divide-ink-100">
            <li
              v-for="c in g.items"
              :key="c.id"
              class="group relative flex items-center gap-3 px-4 py-3 transition-colors duration-150"
              :class="[
                stateOf(c) === 'current' ? 'bg-brand-50/50' : 'hover:bg-brand-50/40',
                c.unlocked ? '' : 'opacity-80'
              ]"
            >
              <router-link v-if="c.unlocked" :to="`/train/${c.id}`" class="absolute inset-0" :aria-label="c.title"></router-link>

              <span
                class="num h-8 w-8 shrink-0 grid place-items-center rounded-xl text-[12px] font-semibold ring-1"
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
                    class="truncate text-[13px] font-medium"
                    :class="c.unlocked ? 'text-ink-900 group-hover:text-brand-700' : 'text-ink-500'"
                  >
                    {{ c.title }}
                  </p>
                  <span v-if="stateOf(c) === 'locked'" class="badge badge-gray shrink-0">未解锁</span>
                  <span v-else-if="stateOf(c) === 'current'" class="badge badge-blue shrink-0">正在学</span>
                  <span v-else-if="stateOf(c) === 'done'" class="badge badge-green shrink-0">已过关</span>
                </div>
                <p class="mt-0.5 truncate text-[12px] text-ink-400">
                  <template v-if="c.unlocked">
                    {{ c.total ? `${c.total} 道练习 · 已过 ${c.solved}` : '暂无练习，等管理员补充' }}
                  </template>
                  <template v-else>完成《{{ c.lockedBy }}》{{ c.needPct }}% 后解锁</template>
                </p>
              </div>

              <div v-if="c.unlocked && c.total" class="flex shrink-0 items-center gap-2">
                <div class="h-1.5 w-20 overflow-hidden rounded-full bg-ink-200/70">
                  <div
                    class="h-full rounded-full transition-[width] duration-300 ease-swift"
                    :class="stateOf(c) === 'done' ? 'bg-brand-600' : c.percent > 0 ? 'bg-sky-500' : 'bg-ink-300'"
                    :style="{ width: (c.total ? c.percent : 0) + '%' }"
                  ></div>
                </div>
                <span
                  class="num w-9 text-right text-[12px]"
                  :class="stateOf(c) === 'done' ? 'text-brand-700' : c.percent > 0 ? 'text-sky-700' : 'text-ink-400'"
                >
                  {{ c.total ? c.percent + '%' : '—' }}
                </span>
              </div>
              <div v-else-if="!c.unlocked" class="flex shrink-0 items-center gap-1.5 text-[12px] text-ink-400">
                <AppIcon name="lock" size="w-3.5 h-3.5" />
                <span class="num">需 {{ c.needPct }}%</span>
              </div>
            </li>
          </ul>
        </SectionCard>
      </div>
    </template>
  </div>
</template>
