<script setup lang="ts">
import { computed } from 'vue'
import { verdictMeta } from '@/utils/verdict'
import type { Verdict } from '@/types'

const props = withDefaults(defineProps<{ verdict: Verdict | string; showDot?: boolean; size?: 'sm' | 'md' }>(), {
  showDot: true,
  size: 'md'
})

const meta = computed(() => verdictMeta(props.verdict))
const label = computed(() => (props.verdict === 'AC' ? 'AC' : props.verdict))
</script>

<template>
  <span
    class="inline-flex items-center gap-1.5 rounded-full border font-semibold whitespace-nowrap"
    :class="[meta.text, meta.bg, meta.border, size === 'sm' ? 'h-6 px-2 text-[12px]' : 'h-6 px-2.5 text-[12px]']"
    :title="meta.label"
  >
    <span v-if="showDot" class="w-1.5 h-1.5 rounded-full" :class="meta.dot"></span>
    {{ label }}
  </span>
</template>
