<script setup lang="ts">
/**
 * 全站统一空状态：极简线性图标 + 一行主文案 + 必要时一个主按钮。
 * 不再放第二行解释性小字。
 */
import AppIcon from '@/components/layout/AppIcon.vue'

withDefaults(
  defineProps<{
    icon?: string
    title?: string
    compact?: boolean
  }>(),
  { icon: 'inbox', title: '暂无内容', compact: false }
)
</script>

<template>
  <div class="empty" :class="compact ? 'py-8' : 'py-12'">
    <span class="empty-icon">
      <AppIcon :name="icon" size="w-5 h-5" />
    </span>
    <p class="empty-title">{{ title }}</p>
    <div v-if="$slots.default" class="mt-3 flex flex-wrap items-center justify-center gap-2">
      <slot />
    </div>
  </div>
</template>
