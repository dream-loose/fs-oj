<script setup lang="ts">
defineProps<{ name: string; active?: boolean; clickable?: boolean }>()
</script>

<template>
  <span
    class="inline-flex items-center h-5 px-1.5 rounded-[3px] text-[11px] whitespace-nowrap border transition-colors"
    :class="
      active
        ? 'bg-brand-50 text-brand-700 border-brand-200'
        : 'bg-ink-50 text-ink-600 border-ink-200'
    "
    :style="clickable ? 'cursor:pointer' : ''"
  >
    {{ name }}
  </span>
</template>
