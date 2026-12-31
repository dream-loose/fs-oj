<script setup lang="ts">
/**
 * 通用抽屉：右侧滑出，ESC / 点击遮罩关闭。
 */
import { watch, onBeforeUnmount } from 'vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title?: string
    side?: 'right' | 'left'
    width?: string
  }>(),
  { title: '', side: 'right', width: '420px' }
)

const emit = defineEmits<{ (e: 'update:open', v: boolean): void }>()

function close() {
  emit('update:open', false)
}

function onKey(e: KeyboardEvent) {
  if (e.key === 'Escape' && props.open) close()
}

watch(
  () => props.open,
  (v) => {
    if (v) {
      document.addEventListener('keydown', onKey)
      document.body.style.overflow = 'hidden'
    } else {
      document.removeEventListener('keydown', onKey)
      document.body.style.overflow = ''
    }
  }
)

onBeforeUnmount(() => {
  document.removeEventListener('keydown', onKey)
  document.body.style.overflow = ''
})
</script>

<template>
  <Teleport to="body">
    <Transition name="pop">
      <div v-if="open" class="fixed inset-0 z-50" @click.self="close">
        <div class="absolute inset-0 bg-ink-900/40 backdrop-blur-[2px]" @click="close"></div>
        <div
          class="absolute top-0 bottom-0 bg-white flex flex-col"
          :class="side === 'right' ? 'right-0 border-l' : 'left-0 border-r'"
          :style="{ width: width }"
        >
          <header v-if="title || $slots.header" class="flex items-center justify-between gap-3 px-5 py-3.5 border-b border-ink-100">
            <slot name="header">
              <h3 class="text-[15px] font-semibold text-ink-900">{{ title }}</h3>
            </slot>
            <button class="w-8 h-8 grid place-items-center rounded-lg text-ink-400 hover:bg-ink-100 hover:text-ink-700 transition-colors" @click="close">
              <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
                <path d="M6 6l12 12" /><path d="M18 6L6 18" />
              </svg>
            </button>
          </header>
          <div class="flex-1 overflow-y-auto">
            <slot />
          </div>
          <footer v-if="$slots.footer" class="px-5 py-3.5 border-t border-ink-100 bg-ink-50/60">
            <slot name="footer" />
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
