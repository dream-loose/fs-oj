<script setup lang="ts">
/**
 * 标签选择弹窗：居中面板，按「算法 / 来源 / 时间」分类浏览，右上可搜全部标签，
 * 上方显示已选，底部确认后一次性回传，替代题库页那一长排标签云。
 * 来源不细分年份：NOIP普及组 / NOIP提高组 / NOIP / CSP-S / CSP-J 各算一项。
 */
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import TagChip from './TagChip.vue'
import { SOURCE_ORDER, aggregateSelected, buildUnits, type TagGroup, type TagUnit } from '@/utils/tagGroup'
import type { Tag } from '@/types'

const props = defineProps<{ open: boolean; tags: Tag[]; selected: number[] }>()
const emit = defineEmits<{
  (e: 'update:open', v: boolean): void
  (e: 'confirm', ids: number[]): void
}>()

const TABS: { key: TagGroup; label: string }[] = [
  { key: 'algorithm', label: '算法' },
  { key: 'source', label: '来源' },
  { key: 'time', label: '时间' }
]

const activeTab = ref<TagGroup>('algorithm')
const keyword = ref('')
const draft = ref<number[]>([])

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) close()
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      draft.value = [...props.selected]
      keyword.value = ''
      activeTab.value = 'algorithm'
      document.addEventListener('keydown', onKey)
      document.body.style.overflow = 'hidden'
    } else {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = ''
    }
  }
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})

function sourceIndex(label: string) {
  const i = SOURCE_ORDER.indexOf(label)
  return i < 0 ? 99 : i
}

const units = computed(() => buildUnits(props.tags))

const byTab = computed(() => ({
  algorithm: units.value.filter((u) => u.group === 'algorithm'),
  source: units.value.filter((u) => u.group === 'source').sort((a, b) => sourceIndex(a.label) - sourceIndex(b.label)),
  time: units.value.filter((u) => u.group === 'time').sort((a, b) => Number(a.label) - Number(b.label))
}))

const tabCount = computed(() => ({
  algorithm: byTab.value.algorithm.length,
  source: byTab.value.source.length,
  time: byTab.value.time.length
}))

const sections = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  if (k) {
    const hit = units.value.filter(
      (u) =>
        u.label.toLowerCase().includes(k) ||
        props.tags.some((t) => u.tagIds.includes(t.id) && t.name.toLowerCase().includes(k))
    )
    return hit.length ? [{ title: `搜索结果（${hit.length}）`, units: hit }] : []
  }
  const list = byTab.value[activeTab.value]
  if (activeTab.value === 'algorithm') {
    const hot = list.slice(0, 40)
    const rest = list.slice(40)
    const out: { title: string; units: TagUnit[] }[] = []
    if (hot.length) out.push({ title: `常用算法（${hot.length}）`, units: hot })
    if (rest.length) out.push({ title: `更多算法（${rest.length}）`, units: rest })
    return out
  }
  if (activeTab.value === 'source') {
    return list.length ? [{ title: `比赛与来源（${list.length}）`, units: list }] : []
  }
  return list.length ? [{ title: `年份（${list.length}）`, units: list }] : []
})

const pickedUnits = computed(() => aggregateSelected(props.tags, draft.value))

function isActive(u: TagUnit) {
  return u.tagIds.every((id) => draft.value.includes(id))
}

function toggleUnit(u: TagUnit) {
  draft.value = isActive(u)
    ? draft.value.filter((id) => !u.tagIds.includes(id))
    : [...new Set([...draft.value, ...u.tagIds])]
}

function close() {
  emit('update:open', false)
}

function confirm() {
  emit('confirm', [...draft.value])
  close()
}
</script>

<template>
  <Teleport to="body">
    <Transition name="pop">
      <div v-if="open" class="modal-mask" @click.self="close">
        <div class="modal-panel" style="max-width: 880px">
          <header class="modal-head">
            <h3 class="text-[15px] font-semibold text-ink-900">选择标签</h3>
            <button
              class="w-8 h-8 grid place-items-center rounded-lg text-ink-400 hover:bg-ink-100 hover:text-ink-700 transition-colors"
              @click="close"
            >
              <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
                <path d="M6 6l12 12" /><path d="M18 6L6 18" />
              </svg>
            </button>
          </header>

          <div class="flex items-end justify-between gap-4 px-5 border-b border-ink-100">
            <div class="flex gap-1">
              <button
                v-for="t in TABS"
                :key="t.key"
                class="px-3 py-2.5 text-[13px] border-b-2 -mb-px transition-colors"
                :class="
                  activeTab === t.key
                    ? 'border-brand-600 text-brand-700 font-medium'
                    : 'border-transparent text-ink-500 hover:text-ink-800'
                "
                @click="activeTab = t.key"
              >
                {{ t.label }}
                <span class="text-[11px] text-ink-400 num">{{ tabCount[t.key] }}</span>
              </button>
            </div>
            <div class="pb-2.5">
              <input v-model="keyword" class="filter-field !h-8 w-56 text-[13px]" placeholder="搜索全部标签" />
            </div>
          </div>

          <div class="px-5 py-3 border-b border-ink-100">
            <div class="text-[13px] text-ink-600">
              已选（<span class="num">{{ pickedUnits.length }}</span> 项）
            </div>
            <div class="flex flex-wrap items-center gap-1.5 mt-2 min-h-[26px]">
              <button
                v-for="u in pickedUnits"
                :key="u.key"
                class="inline-flex items-center gap-1 h-6 pl-2.5 pr-1.5 rounded-full text-[12px] bg-brand-50 text-brand-700 border border-brand-200"
                @click="toggleUnit(u)"
              >
                {{ u.label }}
                <svg class="w-3 h-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round">
                  <path d="M6 6l12 12" /><path d="M18 6L6 18" />
                </svg>
              </button>
              <span v-if="!pickedUnits.length" class="text-[12px] text-ink-400">还没选，点下面的标签即可</span>
            </div>
          </div>

          <div class="px-5 py-1 overflow-y-auto" style="max-height: 300px; min-height: 220px">
            <section v-for="s in sections" :key="s.title" class="py-2">
              <h4 class="text-[12px] text-ink-500 mb-1.5">{{ s.title }}</h4>
              <div class="flex flex-wrap gap-1.5">
                <TagChip
                  v-for="u in s.units"
                  :key="u.key"
                  :name="u.label"
                  :active="isActive(u)"
                  clickable
                  @click="toggleUnit(u)"
                />
              </div>
            </section>
            <p v-if="!sections.length" class="py-16 text-center text-[13px] text-ink-400">没有匹配的标签</p>
          </div>

          <footer class="modal-foot">
            <button class="btn btn-ghost btn-sm mr-auto" @click="draft = []">清空</button>
            <button class="btn btn-ghost btn-sm" @click="close">取消</button>
            <button class="btn btn-primary btn-sm" @click="confirm">确认</button>
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
