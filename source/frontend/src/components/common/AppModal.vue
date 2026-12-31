<script setup lang="ts">
/**
 * 通用弹窗：毛玻璃遮罩 + 圆角面板 + 统一头部/底部操作区，ESC 与点击遮罩可关闭。
 */
import { watch, onBeforeUnmount } from 'vue'

const props = withDefaults(
  defineProps<{
    open: boolean
    title?: string
    width?: string
  }>(),
  { title: '', width: '520px' }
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
      <div v-if="open" class="modal-mask" @click.self="close">
        <div class="modal-panel" :style="{ maxWidth: width }">
          <header v-if="title || $slots.header" class="modal-head">
            <slot name="header">
              <h3 class="text-[15px] font-semibold text-ink-900">{{ title }}</h3>
            </slot>
            <button class="w-8 h-8 grid place-items-center rounded-lg text-ink-400 hover:bg-ink-100 hover:text-ink-700 transition-colors" @click="close">
              <svg class="w-4 h-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round">
                <path d="M6 6l12 12" /><path d="M18 6L6 18" />
              </svg>
            </button>
          </header>
          <div class="modal-body">
            <slot />
          </div>
          <footer v-if="$slots.footer" class="modal-foot">
            <slot name="footer" />
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
