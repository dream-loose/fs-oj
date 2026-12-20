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

const showPreview = ref(true)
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
      <span v-if="tip" class="text-[11.5px] text-ink-400">{{ tip }}</span>
      <div class="ml-auto flex items-center gap-3">
        <MdToolbar v-model="text" :textarea="taEl" />
        <button type="button" class="text-[11.5px] text-brand-700 hover:underline" @click="showPreview = !showPreview">
          {{ showPreview ? '隐藏预览' : '显示预览' }}
        </button>
      </div>
    </div>

    <div class="grid gap-2" :class="showPreview ? 'lg:grid-cols-2' : ''">
      <textarea
        ref="taEl"
        v-model="text"
        class="textarea w-full font-mono text-[12.5px] leading-6"
        :style="{ height: rows * 26 + 20 + 'px' }"
        :placeholder="placeholder"
        spellcheck="false"
      ></textarea>
      <div
        v-if="showPreview"
        class="rounded-md border border-ink-200 bg-ink-50/50 px-3 py-2 overflow-auto text-[13px]"
        :style="{ height: rows * 26 + 20 + 'px' }"
      >
        <MarkdownView v-if="modelValue && modelValue.trim()" :content="modelValue" />
        <p v-else class="text-[12px] text-ink-400">预览区（支持 Markdown 与 $LaTeX$）</p>
      </div>
    </div>
    <div class="mt-1 flex justify-between text-[11px] text-ink-400">
      <span>支持 Markdown，行内公式用 $…$，独立公式用 $$…$$</span>
      <span>{{ chars }} 字符</span>
    </div>
  </div>
</template>
