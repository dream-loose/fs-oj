<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    page: number
    pageSize: number
    total: number
    siblings?: number
  }>(),
  { siblings: 1 }
)

const emit = defineEmits<{ (e: 'update:page', v: number): void }>()

const totalPages = computed(() => Math.max(1, Math.ceil(props.total / props.pageSize)))

const pages = computed<(number | string)[]>(() => {
  const total = totalPages.value
  const cur = props.page
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1)
  const result: (number | string)[] = [1]
  const start = Math.max(2, cur - props.siblings)
  const end = Math.min(total - 1, cur + props.siblings)
  if (start > 2) result.push('...')
  for (let i = start; i <= end; i++) result.push(i)
  if (end < total - 1) result.push('...')
  result.push(total)
  return result
})

function go(p: number | string) {
  if (typeof p !== 'number' || p === props.page) return
  emit('update:page', Math.min(Math.max(1, p), totalPages.value))
}
</script>

<template>
  <div class="flex items-center justify-between gap-3 flex-wrap">
    <span class="text-[12px] text-ink-500 tabular-nums">共 {{ total }} 条 · 第 {{ page }} / {{ totalPages }} 页</span>
    <div class="flex items-center gap-1">
      <button class="btn btn-ghost btn-sm !px-2" :disabled="page <= 1" @click="go(page - 1)">上一页</button>
      <button
        v-for="(p, i) in pages"
        :key="i"
        class="min-w-8 h-8 px-2 rounded-[4px] text-[12px] border tabular-nums transition-colors"
        :class="
          p === page
            ? 'bg-brand-600 text-white border-brand-600 font-semibold'
            : p === '...'
              ? 'bg-transparent border-transparent text-ink-400'
              : 'bg-white border-ink-200 text-ink-600 hover:border-brand-300 hover:text-brand-700'
        "
        :disabled="p === '...'"
        @click="go(p)"
      >
        {{ p }}
      </button>
      <button class="btn btn-ghost btn-sm !px-2" :disabled="page >= totalPages" @click="go(page + 1)">下一页</button>
    </div>
  </div>
</template>
