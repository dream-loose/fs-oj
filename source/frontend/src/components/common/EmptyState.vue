<script setup lang="ts">
import AppIcon from '@/components/layout/AppIcon.vue'

withDefaults(
  defineProps<{
    icon?: string
    title?: string
    desc?: string
    compact?: boolean
  }>(),
  { icon: 'inbox', title: '暂无内容', desc: '', compact: false }
)
</script>

<template>
  <div class="flex flex-col items-center justify-center text-center px-6" :class="compact ? 'py-8' : 'py-12'">
    <span class="w-10 h-10 rounded-[6px] bg-ink-100 text-ink-400 grid place-items-center mb-3">
      <AppIcon :name="icon" size="w-[20px] h-[20px]" />
    </span>
    <p class="text-[13px] font-medium text-ink-600">{{ title }}</p>
    <p v-if="desc" class="mt-1 max-w-md text-[12px] leading-5 text-ink-400">{{ desc }}</p>
    <div v-if="$slots.default" class="mt-3 flex flex-wrap items-center justify-center gap-2">
      <slot />
    </div>
  </div>
</template>
