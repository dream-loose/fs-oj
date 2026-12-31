<script setup lang="ts">
import { computed } from 'vue'
import { difficultyMeta } from '@/utils/difficulty'

const props = withDefaults(defineProps<{ value: number; compact?: boolean }>(), { compact: false })
const meta = computed(() => difficultyMeta(props.value))
</script>

<template>
  <span
    class="inline-flex items-center gap-1.5 h-6 px-2.5 rounded-full text-[12px] font-medium border whitespace-nowrap"
    :style="{ color: meta.color, backgroundColor: meta.bg, borderColor: meta.border }"
  >
    <span class="w-1.5 h-1.5 rounded-full shrink-0" :style="{ backgroundColor: meta.color }"></span>
    {{ meta.name }}
  </span>
</template>
