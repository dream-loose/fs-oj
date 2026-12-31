<script setup lang="ts">
defineProps<{ name: string; active?: boolean; clickable?: boolean }>()
</script>

<template>
  <span
    class="inline-flex items-center h-6 px-2.5 rounded-full text-[12px] whitespace-nowrap border transition-all duration-200"
    :class="
      active
        ? 'bg-brand-50 text-brand-700 border-brand-200 font-medium'
        : 'bg-ink-50 text-ink-600 border-ink-200'
    "
    :style="clickable ? 'cursor:pointer' : ''"
  >
    {{ name }}
  </span>
</template>
