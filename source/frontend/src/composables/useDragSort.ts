import { onBeforeUnmount, ref, type Ref } from 'vue'

/**
 * 长按拖动排序（增强反馈版）。
 * 使用方式不变：列表项加 data-drag-row，手柄上绑 @pointerdown="down($event, i)"。
 *
 * 交互：
 * - 按下手柄立刻变主色（按住反馈），满 100ms 就进入拖动，按下过程中手柄外圈有进度环；
 * - 拖动时被拖行浮起跟手（白底 + 主色描边 + 阴影），原位置留出空槽；
 * - 悬停处画一条蓝色落位指示线，光标旁跟一个「放到第 N 位 · 松手保存」的胶囊；
 * - 松手才换位，换位后该行闪一下主色，再回调 onCommit(moved)。
 */
export function useDragSort<T>(
  list: Ref<T[]>,
  options: { onCommit?: (moved: boolean) => void | Promise<void>; selector?: string } = {}
) {
  const dragIndex = ref(-1)
  const dragging = ref(false)
  const selector = options.selector || '[data-drag-row]'

  let timer: number | null = null
  let rowEl: HTMLElement | null = null
  let handleEl: HTMLElement | null = null
  let startY = 0
  let targetIndex = -1
  let lineEl: HTMLDivElement | null = null
  let hintEl: HTMLDivElement | null = null
  let ringEl: HTMLDivElement | null = null
  let rafId: number | null = null

  const ACCENT = '#1e6fd9'
  const HOLD_MS = 100

  function allRows(): HTMLElement[] {
    return Array.from(document.querySelectorAll<HTMLElement>(selector))
  }

  function ensureLine(): HTMLDivElement {
    if (!lineEl) {
      const d = document.createElement('div')
      d.style.cssText =
        'position:fixed;height:2px;border-radius:2px;background:' + ACCENT +
        ';box-shadow:0 0 0 3px rgba(30,111,217,.14);pointer-events:none;z-index:99998;' +
        'transition:top .12s ease,left .12s ease,width .12s ease'
      document.body.appendChild(d)
      lineEl = d
    }
    return lineEl
  }

  function ensureHint(): HTMLDivElement {
    if (!hintEl) {
      const d = document.createElement('div')
      d.style.cssText =
        'position:fixed;z-index:99999;pointer-events:none;padding:6px 10px;border-radius:999px;' +
        'background:#0b1220;color:#fff;font-size:12px;line-height:1;' +
        'box-shadow:0 6px 18px rgba(15,23,42,.25);white-space:nowrap'
      document.body.appendChild(d)
      hintEl = d
    }
    return hintEl
  }

  function showRing(handle: HTMLElement) {
    hideRing()
    const b = handle.getBoundingClientRect()
    const size = Math.max(b.width, b.height) + 18
    const d = document.createElement('div')
    d.style.cssText =
      'position:fixed;pointer-events:none;z-index:99999;border-radius:50%;' +
      'left:' + (b.left + b.width / 2 - size / 2) + 'px;' +
      'top:' + (b.top + b.height / 2 - size / 2) + 'px;' +
      'width:' + size + 'px;height:' + size + 'px;' +
      '-webkit-mask:radial-gradient(farthest-side,transparent calc(100% - 3px),#000 calc(100% - 3px));' +
      'mask:radial-gradient(farthest-side,transparent calc(100% - 3px),#000 calc(100% - 3px))'
    document.body.appendChild(d)
    ringEl = d
    const t0 = performance.now()
    const tick = () => {
      if (!ringEl) return
      const pr = Math.min(1, (performance.now() - t0) / HOLD_MS)
      ringEl.style.background =
        'conic-gradient(' + ACCENT + ' ' + pr * 360 + 'deg, rgba(30,111,217,.16) 0deg)'
      rafId = pr < 1 ? window.requestAnimationFrame(tick) : null
    }
    rafId = window.requestAnimationFrame(tick)
  }

  function hideRing() {
    if (rafId !== null) {
      window.cancelAnimationFrame(rafId)
      rafId = null
    }
    if (ringEl) {
      ringEl.remove()
      ringEl = null
    }
  }

  function clearRow() {
    if (rowEl) {
      rowEl.style.position = ''
      rowEl.style.top = ''
      rowEl.style.zIndex = ''
      rowEl.style.background = ''
      rowEl.style.boxShadow = ''
      rowEl.style.cursor = ''
    }
    if (handleEl) {
      handleEl.style.color = ''
      handleEl.style.background = ''
      handleEl.style.cursor = ''
    }
  }

  function clearOverlay() {
    if (lineEl) {
      lineEl.remove()
      lineEl = null
    }
    if (hintEl) {
      hintEl.remove()
      hintEl = null
    }
  }

  function detach() {
    if (timer !== null) {
      window.clearTimeout(timer)
      timer = null
    }
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onUp)
    clearRow()
    clearOverlay()
    hideRing()
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    rowEl = null
    handleEl = null
  }

  function onMove(e: PointerEvent) {
    if (!dragging.value || !rowEl) return
    e.preventDefault()

    // 被拖行跟手（用 relative + top，对 table row 也稳）
    rowEl.style.top = e.clientY - startY + 'px'

    const others = allRows().filter((r) => r !== rowEl)
    const boxes = others.map((r) => r.getBoundingClientRect())
    let k = boxes.length
    for (let i = 0; i < boxes.length; i++) {
      if (e.clientY < boxes[i].top + boxes[i].height / 2) {
        k = i
        break
      }
    }
    targetIndex = k

    const host = (rowEl.closest('table') as HTMLElement) || rowEl
    const hostBox = host.getBoundingClientRect()
    const y = k < boxes.length
      ? boxes[k].top
      : boxes.length
        ? boxes[boxes.length - 1].bottom
        : hostBox.bottom

    const ln = ensureLine()
    ln.style.left = hostBox.left - 4 + 'px'
    ln.style.width = hostBox.width + 8 + 'px'
    ln.style.top = y - 1 + 'px'

    const hint = ensureHint()
    hint.textContent = k === dragIndex.value ? '原位 · 松手不移动' : '放到第 ' + (k + 1) + ' 位 · 松手保存'
    hint.style.left = Math.max(8, Math.min(e.clientX + 14, window.innerWidth - 190)) + 'px'
    hint.style.top = e.clientY + 14 + 'px'
  }

  async function onUp() {
    const moved = dragging.value && rowEl !== null && targetIndex >= 0 && targetIndex !== dragIndex.value
    const src = dragIndex.value
    const dst = targetIndex
    const done = rowEl

    dragging.value = false
    dragIndex.value = -1
    window.removeEventListener('pointermove', onMove)
    window.removeEventListener('pointerup', onUp)
    window.removeEventListener('pointercancel', onUp)
    clearRow()
    clearOverlay()
    hideRing()
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    rowEl = null
    handleEl = null

    if (moved && src >= 0 && done) {
      const arr = list.value.slice()
      const [item] = arr.splice(src, 1)
      arr.splice(dst, 0, item)
      list.value = arr
      try {
        done.animate(
          [{ backgroundColor: 'rgba(30,111,217,.20)' }, { backgroundColor: 'rgba(30,111,217,0)' }],
          { duration: 700, easing: 'ease-out' }
        )
      } catch (_) {
        /* 老浏览器不支持 Web Animations，忽略 */
      }
    }
    if (options.onCommit) await options.onCommit(moved)
  }

  function down(e: PointerEvent, i: number) {
    if (e.pointerType === 'mouse' && e.button !== 0) return
    e.preventDefault()
    detach()

    const handle = e.currentTarget as HTMLElement | null
    const row = handle ? (handle.closest(selector) as HTMLElement | null) : null
    if (!handle || !row) return

    handleEl = handle
    handle.style.color = ACCENT
    handle.style.background = 'rgba(30,111,217,.10)'
    showRing(handle)
    const pressedY = e.clientY

    timer = window.setTimeout(() => {
      timer = null
      rowEl = row
      dragging.value = true
      dragIndex.value = i
      targetIndex = i
      startY = pressedY
      hideRing()
      handle.style.cursor = 'grabbing'
      row.style.position = 'relative'
      row.style.zIndex = '40'
      row.style.background = '#fff'
      row.style.boxShadow = '0 14px 30px rgba(15,23,42,.16), 0 0 0 2px ' + ACCENT + ' inset'
      row.style.cursor = 'grabbing'
      document.body.style.userSelect = 'none'
      document.body.style.cursor = 'grabbing'
      window.addEventListener('pointermove', onMove)
      window.addEventListener('pointerup', onUp)
      window.addEventListener('pointercancel', onUp)
    }, HOLD_MS)
  }

  onBeforeUnmount(detach)

  return { dragIndex, dragging, down }
}
