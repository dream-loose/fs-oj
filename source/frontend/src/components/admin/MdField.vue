<script setup lang="ts">
/**
 * 题面字段编辑器：左边写 Markdown（支持 LaTeX），右边实时预览。
 * 洛谷「新建题目」那种一栏一块的写法：上面是字段名，下面是编辑器。
 */
import { computed, ref } from 'vue'
import MarkdownView from '@/components/common/MarkdownView.vue'
import MdToolbar from '@/components/common/MdToolbar.vue'

const props = withDefaults(
  defineProps<{
    modelValue: string
    label: string
    rows?: number
    placeholder?: string
    /** 字段名右边的灰色小字说明 */
    tip?: string
    required?: boolean
  }>(),
  { rows: 6, placeholder: '', tip: '', required: false }
)
const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const taEl = ref<HTMLTextAreaElement | null>(null)
const text = computed({
  get: () => props.modelValue,
  set: (v: string) => emit('update:modelValue', v)
})
const chars = computed(() => (props.modelValue || '').length)
</script>

<template>
  <div class="py-4 border-b border-ink-100 last:border-b-0">
    <div class="flex items-center gap-2 mb-2">
      <label class="text-[13px] font-medium text-ink-800">
        {{ label }}<span v-if="required" class="text-rose-500 ml-0.5">*</span>
      </label>
      <span v-if="tip" class="text-[12px] text-ink-400">{{ tip }}</span>
      <div class="ml-auto">
        <MdToolbar v-model="text" :textarea="taEl" />
      </div>
    </div>

    <div class="grid gap-0 rounded-xl border border-ink-200 overflow-hidden lg:grid-cols-2">
      <textarea
        ref="taEl"
        v-model="text"
        class="w-full font-mono text-[12.5px] leading-6 bg-white p-2.5 outline-none resize-none"
        :style="{ height: rows * 26 + 20 + 'px' }"
        :placeholder="placeholder"
        spellcheck="false"
      ></textarea>
      <div
        class="overflow-auto bg-ink-50/50 px-3 py-2.5 text-[13px] border-t lg:border-t-0 lg:border-l border-ink-200"
        :style="{ height: rows * 26 + 20 + 'px' }"
      >
        <MarkdownView v-if="modelValue && modelValue.trim()" :content="modelValue" />
        <p v-else class="text-[12.5px] text-ink-400">预览</p>
      </div>
    </div>
    <div class="mt-1.5 text-[12px] text-ink-400 text-right num">{{ chars }} 字符</div>
  </div>
</template>
