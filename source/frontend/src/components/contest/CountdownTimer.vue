<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { countdownText } from '@/utils/format'

const props = defineProps<{ target: string; prefix?: string }>()
const emit = defineEmits<{ (e: 'finish'): void }>()

const text = ref(countdownText(props.target))
let timer: number | undefined

onMounted(() => {
  timer = window.setInterval(() => {
    text.value = countdownText(props.target)
    if (new Date(props.target).getTime() <= Date.now()) {
      window.clearInterval(timer)
      emit('finish')
    }
  }, 1000)
})

onBeforeUnmount(() => timer && window.clearInterval(timer))
</script>

<template>
  <span class="font-mono tabular-nums">
    <span v-if="prefix" class="text-slate-400 font-sans mr-1">{{ prefix }}</span>{{ text }}
  </span>
</template>
