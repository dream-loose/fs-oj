<script setup lang="ts">
/**
 * 通用表格：紧凑行高、悬停浅蓝高亮、表头吸顶、时间单行不换行、数字等宽右对齐。
 * 单元格可用 #cell-<key> 插槽覆写。
 */
import { useRouter } from 'vue-router'

interface TableColumn {
  key: string
  label: string
  width?: string
  align?: 'left' | 'right' | 'center'
  mono?: boolean
  nowrap?: boolean
}

const props = withDefaults(
  defineProps<{
    columns: TableColumn[]
    rows: any[]
    rowKey?: string
    dense?: boolean
    /** 传了就让整行可点，返回值作为跳转地址；点按钮/链接/输入框时不触发 */
    rowTo?: ((row: any) => string) | null
  }>(),
  { rowKey: 'id', dense: false, rowTo: null }
)

const router = useRouter()

function onRowClick(e: MouseEvent, row: any) {
  if (!props.rowTo) return
  const t = e.target as HTMLElement | null
  if (t && t.closest('button, a, input, select, textarea, label, [data-no-row-click]')) return
  const dest = props.rowTo!(row)
  if (dest) router.push(dest)
}

function keyOf(row: any, index: number) {
  const k = row?.[props.rowKey]
  return k ?? index
}

function cellClass(col: TableColumn) {
  return [
    col.align === 'right' ? 'text-right' : col.align === 'center' ? 'text-center' : 'text-left',
    col.mono ? 'font-mono tabular-nums' : '',
    col.nowrap ? 'whitespace-nowrap' : ''
  ]
}
</script>

<template>
  <div class="table-wrap">
    <table class="table-base">
      <thead>
        <tr>
          <th v-for="col in columns" :key="col.key" :style="col.width ? { width: col.width } : undefined" :class="cellClass(col)">
            {{ col.label }}
          </th>
        </tr>
      </thead>
      <tbody>
        <tr
          v-for="(row, i) in rows"
          :key="keyOf(row, i)"
          :class="rowTo ? 'cursor-pointer' : ''"
          @click="onRowClick($event, row)"
        >
          <td v-for="col in columns" :key="col.key" :class="cellClass(col)">
            <slot :name="'cell-' + col.key" :row="row" :value="row?.[col.key]" :index="i">
              {{ row?.[col.key] ?? '' }}
            </slot>
          </td>
        </tr>
      </tbody>
    </table>
    <slot v-if="!rows.length" name="empty" />
  </div>
</template>
