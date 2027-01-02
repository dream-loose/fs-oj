<script setup lang="ts">
/**
 * Bento 卡片容器：统一标题栏 / 描边 / 圆角 / 悬浮抬升。
 * span 用来在 12 列 Bento 栅格里占位，如 span="lg:col-span-8"。
 */
import AppIcon from '@/components/layout/AppIcon.vue'

withDefaults(
  defineProps<{
    title?: string
    icon?: string
    /** 12 列栅格占位 */
    span?: string
    /** 内容是否去掉内边距（表格等自带间距时用） */
    flush?: boolean
    /** 悬浮微抬升 */
    hover?: boolean
    /** 玻璃拟态 */
    glass?: boolean
  }>(),
  { title: '', icon: '', span: '', flush: false, hover: false, glass: false }
)
</script>

<template>
  <section
    class="rounded-2xl overflow-hidden flex flex-col"
    :class="[
      glass ? 'card-glass' : 'card',
      hover ? 'card-hover' : '',
      span
    ]"
  >
    <header v-if="title || $slots.extra || $slots.header" class="panel-head">
      <div class="flex items-center gap-2 min-w-0">
        <span v-if="icon" class="w-7 h-7 rounded-lg bg-brand-50 text-brand-600 grid place-items-center shrink-0">
          <AppIcon :name="icon" size="w-4 h-4" />
        </span>
        <span class="panel-title truncate">{{ title }}</span>
        <slot name="title-extra" />
      </div>
      <div class="flex items-center gap-2 shrink-0">
        <slot name="extra" />
      </div>
    </header>
    <slot name="header" />
    <div :class="flush ? 'flex-1 min-h-0 flex flex-col' : 'p-4 flex-1'">
      <slot />
    </div>
    <footer v-if="$slots.footer" class="px-4 py-3 border-t border-ink-100 bg-ink-50/50">
      <slot name="footer" />
    </footer>
  </section>
</template>
