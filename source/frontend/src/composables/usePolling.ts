import { ref, onUnmounted } from 'vue'

/**
 * 通用轮询：fn 返回 true 表示已到终态，自动停止。
 * 默认采用递增退避，避免判题期间高频打接口。
 */
export function usePoller() {
  let timer: number | undefined
  const running = ref(false)

  function stop() {
    if (timer) window.clearTimeout(timer)
    timer = undefined
    running.value = false
  }

  function start(fn: () => Promise<boolean | void> | boolean | void, initialInterval = 1000) {
    stop()
    running.value = true
    let interval = initialInterval
    let attempts = 0

    const tick = async () => {
      if (!running.value) return
      attempts++
      let done = false
      try {
        done = (await fn()) === true
      } catch {
        done = false
      }
      if (done || attempts > 40) {
        stop()
        return
      }
      interval = Math.min(interval + 400, 3000)
      timer = window.setTimeout(tick, interval)
    }

    timer = window.setTimeout(tick, initialInterval)
  }

  onUnmounted(stop)

  return { start, stop, running }
}
