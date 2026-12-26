<script setup lang="ts">
import { computed } from 'vue'

// 极简线性图标集（stroke 风格，尺寸跟随父级 font-size / class）
const ICONS: Record<string, string[]> = {
  home: ['M3 11l9-7 9 7', 'M5.5 9.5V21h13V9.5'],
  book: ['M4 5.5A2.5 2.5 0 0 1 6.5 3H19v18H6.5A2.5 2.5 0 0 1 4 18.5z', 'M8 7.5h7'],
  code: ['M9 18l-6-6 6-6', 'M15 6l6 6-6 6'],
  chat: ['M20.5 12a8 8 0 0 1-8 8H7l-3.5 2.5V17A8 8 0 1 1 20.5 12z'],
  trophy: ['M8 21h8', 'M12 17.5V21', 'M7.5 4h9v3.5a4.5 4.5 0 0 1-9 0z', 'M7.5 6H4.5v1.5a3 3 0 0 0 3 3', 'M16.5 6h3v1.5a3 3 0 0 1-3 3'],
  user: ['M12 12.5a4 4 0 1 0 0-8 4 4 0 0 0 0 8z', 'M4.5 21a7.5 7.5 0 0 1 15 0'],
  settings: ['M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z', 'M12 2.5v3', 'M12 18.5v3', 'M2.5 12h3', 'M18.5 12h3', 'M5.2 5.2l2 2', 'M16.8 16.8l2 2', 'M18.8 5.2l-2 2', 'M7.2 16.8l-2 2'],
  shield: ['M12 3l7 2.8v5.7c0 4.4-3 7.4-7 8.5-4-1.1-7-4.1-7-8.5V5.8z'],
  cpu: ['M6.5 6.5h11v11h-11z', 'M9.5 2.5v4', 'M14.5 2.5v4', 'M9.5 17.5v4', 'M14.5 17.5v4', 'M2.5 9.5h4', 'M2.5 14.5h4', 'M17.5 9.5h4', 'M17.5 14.5h4'],
  link: ['M10.5 13.5a4.5 4.5 0 0 0 6.4 0l2-2a4.5 4.5 0 0 0-6.4-6.4l-1.2 1.2', 'M13.5 10.5a4.5 4.5 0 0 0-6.4 0l-2 2a4.5 4.5 0 0 0 6.4 6.4l1.2-1.2'],
  menu: ['M4 7h16', 'M4 12h16', 'M4 17h16'],
  search: ['M11 4.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13z', 'M20 20l-4-4'],
  bell: ['M18 16.5H6l1.4-2.2V10a4.6 4.6 0 0 1 9.2 0v4.3z', 'M10 19.5a2 2 0 0 0 4 0'],
  mail: ['M3.5 6h17v12h-17z', 'M3.5 7l8.5 5.8L20.5 7'],
  external: ['M14 4h6v6', 'M20 4l-9 9', 'M18.5 14v5.5h-14v-14H10'],
  refresh: ['M20 12a8 8 0 1 1-2.4-5.7', 'M20.5 4.5v4h-4'],
  chevron: ['M9.5 6l6 6-6 6'],
  video: ['M3.5 6.5h12.5v11H3.5z', 'M16 10.5l4.5-2.6v8.2L16 13.5z'],
  send: ['M4 12l16-8-6.5 16-2.8-5.8z'],
  image: ['M4 5.5h16v13H4z', 'M4 15l4.5-4.5 3.5 3.5 3-3 5 4.5', 'M9 9.5a1 1 0 1 1-2 0 1 1 0 0 1 2 0z'],
  key: ['M15 8.5a3.5 3.5 0 1 1-3.4 4.3L4 20.4V17h3v-2h2l2.2-2.2A3.5 3.5 0 0 1 15 8.5z'],
  trending: ['M3.5 16.5l5-5 3.5 3.5 6-6.5', 'M13.5 8.5h5v5'],
  lock: ['M6.5 10.5h11v9h-11z', 'M8.8 10.5V7.8a3.2 3.2 0 0 1 6.4 0v2.7'],
  check: ['M4.5 12.5l5 5 10-11'],
  team: ['M9 11.5a3.2 3.2 0 1 0 0-6.4 3.2 3.2 0 0 0 0 6.4z', 'M2.8 20a6.2 6.2 0 0 1 12.4 0', 'M16.5 5.6a3.2 3.2 0 0 1 0 6', 'M18 14.2A5 5 0 0 1 21.5 19']
}

const props = withDefaults(defineProps<{ name: string; size?: string }>(), { size: 'w-4 h-4' })
const paths = computed(() => ICONS[props.name] || ICONS.link)
</script>

<template>
  <svg :class="props.size" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
    <path v-for="(d, i) in paths" :key="i" :d="d" />
  </svg>
</template>
