<script setup lang="ts">
import { useUiStore } from '@/stores/ui'

const ui = useUiStore()
const styles: Record<string, string> = {
  success: 'bg-ok-600',
  error: 'bg-err-600',
  info: 'bg-brand-600'
}
</script>

<template>
  <div class="fixed bottom-6 right-6 z-50 flex flex-col gap-2 pointer-events-none">
    <transition-group name="toast">
      <div
        v-for="t in ui.toasts"
        :key="t.id"
        class="relative overflow-hidden px-4 py-2.5 rounded-xl text-[13px] text-ink-800 shadow-pop bg-white/80 backdrop-blur-[12px] border border-ink-200 pointer-events-auto cursor-pointer"
        @click="ui.dismiss(t.id)"
      >
        <span class="absolute left-0 top-0 bottom-0 w-1" :class="styles[t.type]"></span>
        <span class="pl-2">{{ t.message }}</span>
      </div>
    </transition-group>
  </div>
</template>

<style scoped>
.toast-enter-active,
.toast-leave-active {
  transition: all 0.2s cubic-bezier(0.2, 0, 0, 1);
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(6px) scale(0.98);
}
</style>
