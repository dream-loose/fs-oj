import { onBeforeUnmount, ref, type Ref } from 'vue'

/**
 * 长按拖动排序：按住手柄约 180ms 后进入拖动，指针移动时实时换位，松手回调 onCommit。
 * 列表每一项加 data-drag-row（默认选择器），手柄上绑 @pointerdown="down($event, i)"。
 */
export function useDragSort<T>(
  list: Ref<T[]>,
  options: { onCommit?: () => void | Promise<void>; selector?: string } = {}
) {
  const dragIndex = ref(-1)
  const selector = options.selector || '[data-drag-row]'
  let timer: number | null = null
  let dragging = false

  function lock(on: boolean) {
    document.body.style.userSelect = on ? 'none' : ''
  }

  function detach() {
    if (timer !== null) {
      window.clearTimeout(timer)
      timer = null
    }
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onUp)
    lock(false)
  }

  function onMove(e: PointerEvent) {
    if (!dragging) return
    const rows = Array.from(document.querySelectorAll<HTMLElement>(selector))
    if (!rows.length) return
    let target = rows.length - 1
    for (let k = 0; k < rows.length; k++) {
      const box = rows[k].getBoundingClientRect()
      if (e.clientY < box.top + box.height / 2) {
        target = k
        break
      }
    }
    if (target < 0 || target === dragIndex.value) return
    const arr = list.value.slice()
    const [item] = arr.splice(dragIndex.value, 1)
    arr.splice(target, 0, item)
    list.value = arr
    dragIndex.value = target
  }

  async function onUp() {
    const moved = dragging
    dragging = false
    dragIndex.value = -1
    detach()
    if (moved && options.onCommit) await options.onCommit()
  }

  function down(e: PointerEvent, i: number) {
    if (e.pointerType === 'mouse' && e.button !== 0) return
    e.preventDefault()
    detach()
    timer = window.setTimeout(() => {
      timer = null
      dragging = true
      dragIndex.value = i
      lock(true)
      window.addEventListener('pointermove', onMove)
      window.addEventListener('pointerup', onUp)
      window.addEventListener('pointercancel', onUp)
    }, 180)
  }

  onBeforeUnmount(detach)
  return { dragIndex, down }
}
