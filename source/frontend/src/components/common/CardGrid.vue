<script setup lang="ts">
/**
 * 自适应卡片网格：min 控制最小列宽，自动按可用宽度换列，
 * 用来做 Bento 双栏 / 三栏 / 四栏，不用到处写断点类名。
 */
withDefaults(
  defineProps<{
    /** 最小列宽（px） */
    min?: number
    gap?: string
  }>(),
  { min: 280, gap: '16px' }
)
</script>

<template>
  <div
    class="grid"
    :style="{
      gridTemplateColumns: `repeat(auto-fit, minmax(${min}px, 1fr))`,
      gap
    }"
  >
    <slot />
  </div>
</template>
