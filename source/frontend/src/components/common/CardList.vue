<script setup lang="ts">
/**
 * 通用卡片列表：统一容器、分隔线、hover 高亮与空状态。
 * 每一行可用 #lead / #title / #meta / #trail 插槽覆写。
 */
import EmptyState from '@/components/common/EmptyState.vue'

withDefaults(
  defineProps<{
    items: any[]
    titleKey?: string
    metaKey?: string
    to?: (item: any) => string
    emptyIcon?: string
    emptyTitle?: string
  }>(),
  { titleKey: 'title', metaKey: '', emptyIcon: 'inbox', emptyTitle: '暂无内容' }
)
</script>

<template>
  <div>
    <ul v-if="items.length" class="divide-y divide-ink-100">
      <li v-for="(item, i) in items" :key="item?.id ?? i" class="transition-colors duration-150 hover:bg-brand-50/40">
        <component
          :is="to ? 'router-link' : 'div'"
          :to="to ? to(item) : undefined"
          class="flex items-center gap-3 px-4 py-3"
        >
          <slot name="lead" :item="item" :index="i" />
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2 min-w-0">
              <slot name="title" :item="item" :index="i">
                <span class="item-title truncate">{{ item?.[titleKey] }}</span>
              </slot>
            </div>
            <div v-if="metaKey || $slots.meta" class="mt-0.5 flex items-center gap-2 text-[12px] text-ink-400 min-w-0">
              <slot name="meta" :item="item" :index="i">
                <span class="truncate">{{ item?.[metaKey] }}</span>
              </slot>
            </div>
          </div>
          <slot name="trail" :item="item" :index="i" />
        </component>
      </li>
    </ul>
    <slot v-else name="empty">
      <EmptyState :icon="emptyIcon" :title="emptyTitle" compact />
    </slot>
  </div>
</template>
