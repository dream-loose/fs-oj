<script setup lang="ts">
import { ref } from 'vue'

const showStack = ref(false)
</script>

<template>
  <footer class="border-t border-ink-200/80 bg-white/60 backdrop-blur-[12px] mt-8">
    <div class="px-4 lg:px-6 py-3 flex flex-col sm:flex-row items-center justify-between gap-1.5 text-[12px] text-ink-400">
      <span class="inline-flex items-center gap-1.5">
        <span class="w-1.5 h-1.5 rounded-full bg-brand-500"></span>
        FS OJ
      </span>
      <button
        class="inline-flex items-center gap-1 text-ink-400 hover:text-ink-600 transition-colors duration-150"
        title="展开技术栈"
        @click="showStack = !showStack"
      >
        <span v-if="showStack">Vue3 · Gin · SQLite · go-judge</span>
        <span v-else class="inline-flex items-center gap-1">
          技术栈
          <svg class="w-3 h-3" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
            <path d="M6 9.5l6 6 6-6" />
          </svg>
        </span>
      </button>
    </div>
  </footer>
</template>
