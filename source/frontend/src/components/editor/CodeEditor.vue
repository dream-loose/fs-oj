<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as monaco from 'monaco-editor'
import EditorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker'

;(self as any).MonacoEnvironment = {
  getWorker: () => new EditorWorker()
}

const props = withDefaults(
  defineProps<{
    modelValue: string
    language?: string
    readOnly?: boolean
    height?: string
    fontSize?: number
  }>(),
  { language: 'cpp', readOnly: false, height: '380px', fontSize: 13 }
)

const emit = defineEmits<{ (e: 'update:modelValue', v: string): void }>()

const container = ref<HTMLElement>()
let editor: monaco.editor.IStandaloneCodeEditor | null = null

onMounted(() => {
  if (!container.value) return
  editor = monaco.editor.create(container.value, {
    value: props.modelValue,
    language: 'cpp',
    theme: 'vs',
    fontSize: props.fontSize,
    fontFamily: '"JetBrains Mono", Menlo, Consolas, monospace',
    minimap: { enabled: false },
    automaticLayout: true,
    scrollBeyondLastLine: false,
    readOnly: props.readOnly,
    tabSize: 4,
    renderLineHighlight: 'line',
    padding: { top: 10, bottom: 10 }
  })
  editor.onDidChangeModelContent(() => {
    emit('update:modelValue', editor!.getValue())
  })
})

watch(
  () => props.modelValue,
  (val) => {
    if (editor && editor.getValue() !== val) editor.setValue(val || '')
  }
)

watch(
  () => props.readOnly,
  (v) => editor?.updateOptions({ readOnly: v })
)

onBeforeUnmount(() => {
  editor?.dispose()
  editor = null
})
</script>

<template>
  <div ref="container" class="w-full rounded-xl overflow-hidden border border-ink-200" :style="{ height }"></div>
</template>
