<script setup lang="ts">
/**
 * 通用筛选表单：左侧筛选控件 + 右侧结果计数 / 重置，控件间距与圆角统一。
 */
defineProps<{
  /** 右侧显示的结果计数文案 */
  count?: string
  resetLabel?: string
}>()

const emit = defineEmits<{ (e: 'reset'): void }>()
</script>

<template>
  <div class="filter-bar">
    <slot />
    <div class="flex items-center gap-2 ml-auto">
      <span v-if="count" class="text-[12px] text-ink-500 num shrink-0">{{ count }}</span>
      <slot name="extra" />
      <button v-if="resetLabel" class="btn btn-ghost btn-sm" @click="emit('reset')">{{ resetLabel }}</button>
    </div>
  </div>
</template>
