<script setup lang="ts">
import { computed } from 'vue'
import { difficultyMeta } from '@/utils/difficulty'

const props = withDefaults(defineProps<{ value: number; compact?: boolean }>(), { compact: false })
const meta = computed(() => difficultyMeta(props.value))
</script>

<template>
  <span
    class="inline-flex items-center h-6 px-2 rounded-md text-xs font-medium border whitespace-nowrap"
    :style="{ color: meta.color, backgroundColor: meta.bg, borderColor: meta.color + '33' }"
  >
    {{ meta.name }}
  </span>
</template>
