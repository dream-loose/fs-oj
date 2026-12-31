<script setup lang="ts">
/**
 * 大数字统计块：层级靠留白 + 字重 + 数字建立，不加解释性小字。
 */
import AppIcon from '@/components/layout/AppIcon.vue'

withDefaults(
  defineProps<{
    label: string
    value: string | number
    unit?: string
    icon?: string
    tone?: 'ink' | 'brand' | 'ok' | 'accent'
    to?: string
  }>(),
  { unit: '', icon: '', tone: 'ink', to: '' }
)

const toneClass: Record<string, string> = {
  ink: 'text-ink-900',
  brand: 'text-brand-700',
  ok: 'text-ok-700',
  accent: 'text-accent-700'
}
</script>

<template>
  <component
    :is="to ? 'router-link' : 'div'"
    :to="to || undefined"
    class="stat-tile block transition-all duration-200 hover:-translate-y-0.5 hover:shadow-card-hover"
  >
    <div class="flex items-center gap-2">
      <span v-if="icon" class="w-7 h-7 rounded-lg bg-brand-50 text-brand-600 grid place-items-center shrink-0">
        <AppIcon :name="icon" size="w-4 h-4" />
      </span>
      <p class="stat-label truncate">{{ label }}</p>
    </div>
    <p class="stat-value" :class="toneClass[tone]">
      {{ value }}<span v-if="unit" class="ml-1 text-[12px] font-normal text-ink-400">{{ unit }}</span>
    </p>
  </component>
</template>
