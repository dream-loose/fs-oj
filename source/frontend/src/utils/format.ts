function pad(n: number): string {
  return n < 10 ? '0' + n : String(n)
}

/** 用户编号：全站从 1 递增分配，展示成 6 位（000001 ~ 999999） */
export function formatUid(id?: number | null): string {
  if (id === undefined || id === null) return '------'
  return String(id).padStart(6, '0')
}

export function fmtDate(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return '-'
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function fmtShortDate(iso?: string): string {
  if (!iso) return '-'
  const d = new Date(iso)
  return `${d.getMonth() + 1}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

export function fromNow(iso?: string): string {
  if (!iso) return '-'
  const diff = Date.now() - new Date(iso).getTime()
  if (diff < 0) return '刚刚'
  const s = Math.floor(diff / 1000)
  if (s < 60) return `${s} 秒前`
  const m = Math.floor(s / 60)
  if (m < 60) return `${m} 分钟前`
  const h = Math.floor(m / 60)
  if (h < 24) return `${h} 小时前`
  const d = Math.floor(h / 24)
  if (d < 30) return `${d} 天前`
  return fmtDate(iso).slice(0, 10)
}

export function fmtTime(ms?: number): string {
  if (ms === undefined || ms === null) return '-'
  return `${ms} ms`
}

export function fmtMemory(kb?: number): string {
  if (!kb) return '-'
  if (kb < 1024) return `${kb} KB`
  return `${(kb / 1024).toFixed(1)} MB`
}

export function percent(part: number, total: number): string {
  if (!total) return '0.0%'
  return `${((part / total) * 100).toFixed(1)}%`
}

export function fmtCount(n?: number): string {
  const v = n || 0
  if (v >= 10000) return `${(v / 10000).toFixed(1)}w`
  return String(v)
}

export function countdownText(target: string): string {
  const diff = new Date(target).getTime() - Date.now()
  if (diff <= 0) return '00:00:00'
  const total = Math.floor(diff / 1000)
  const d = Math.floor(total / 86400)
  const h = Math.floor((total % 86400) / 3600)
  const m = Math.floor((total % 3600) / 60)
  const s = total % 60
  return `${d > 0 ? d + ' 天 ' : ''}${pad(h)}:${pad(m)}:${pad(s)}`
}
