import { API_BASE, TOKEN_KEY, USE_MOCK } from './http'

// 用 fetch + ReadableStream 读 SSE（而不是 EventSource）：
// 这样能带 Authorization 头，也能主动 abort，断开后由调用方决定是否重连/回退轮询。

export interface StreamHandle {
  close: () => void
}

interface StreamOptions {
  onError?: (err: unknown) => void
  onOpen?: () => void
  onEnd?: () => void
}

export function openStream(path: string, onMessage: (data: any) => void, opts: StreamOptions = {}): StreamHandle {
  const ctrl = new AbortController()
  let closed = false

  const token = localStorage.getItem(TOKEN_KEY)
  fetch(`${API_BASE}${path}`, {
    headers: token ? { Authorization: `Bearer ${token}` } : {},
    signal: ctrl.signal
  })
    .then(async (res) => {
      if (!res.ok || !res.body) throw new Error(`HTTP ${res.status}`)
      opts.onOpen?.()
      const reader = res.body.getReader()
      const decoder = new TextDecoder()
      let buf = ''
      while (!closed) {
        const { value, done } = await reader.read()
        if (done) break
        buf += decoder.decode(value, { stream: true })
        let at = buf.indexOf('\n\n')
        while (at >= 0) {
          const chunk = buf.slice(0, at)
          buf = buf.slice(at + 2)
          for (const line of chunk.split('\n')) {
            if (!line.startsWith('data:')) continue
            const raw = line.slice(5).trim()
            if (!raw) continue
            try {
              onMessage(JSON.parse(raw))
            } catch {
              /* 忽略坏帧 */
            }
          }
          at = buf.indexOf('\n\n')
        }
      }
    })
    .catch((err) => {
      if (!closed) opts.onError?.(err)
    })
    .finally(() => {
      if (!closed) {
        closed = true
        opts.onEnd?.()
      }
    })

  return {
    close() {
      closed = true
      ctrl.abort()
    }
  }
}

export const STREAM_AVAILABLE = !USE_MOCK
