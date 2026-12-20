<script setup lang="ts">
defineProps<{ name: string; active?: boolean; clickable?: boolean }>()
</script>

<template>
  <span
    class="inline-flex items-center h-6 px-2 rounded-md text-xs whitespace-nowrap border transition"
    :class="
      active
        ? 'bg-brand-50 text-brand-700 border-brand-300'
        : 'bg-slate-50 text-slate-600 border-slate-200'
    "
    :style="clickable ? 'cursor:pointer' : ''"
  >
    {{ name }}
  </span>
</template>
