<script setup lang="ts">
/**
 * 全站统一的页面标题区：只有标题 + 右侧操作，不再放装饰性副标题。
 */
defineProps<{
  title: string
  /** 标题左侧的编号 / 标签 */
  tag?: string
}>()
</script>

<template>
  <header class="page-head">
    <div class="flex items-center gap-2.5 min-w-0">
      <span v-if="tag" class="chip chip-outline num">{{ tag }}</span>
      <h1 class="page-title truncate">{{ title }}</h1>
      <slot name="title-extra" />
    </div>
    <div class="flex items-center gap-2 shrink-0">
      <slot name="actions" />
    </div>
  </header>
</template>
