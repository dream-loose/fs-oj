// 主题色与背景图：全部存在浏览器本地（单机自用，不往数据库写）
const PRIMARY_KEY = 'fs_oj_theme_primary'
const BG_KEY = 'fs_oj_theme_bg'

export const DEFAULT_PRIMARY = '#0f8a58'

export const PRESET_COLORS: { name: string; hex: string }[] = [
  { name: '洛谷绿', hex: '#0f8a58' },
  { name: '天空蓝', hex: '#2563eb' },
  { name: '紫罗兰', hex: '#7c3aed' },
  { name: '青碧', hex: '#0d9488' },
  { name: '珊瑚红', hex: '#e11d48' },
  { name: '琥珀', hex: '#d97706' },
  { name: '玫粉', hex: '#db2777' },
  { name: '石墨', hex: '#334155' }
]

export const SHADES = [50, 100, 200, 300, 400, 500, 600, 700, 800, 900] as const

// 每个色阶相对基准色的「向白混合」或「向黑混合」比例
const MIX: Record<number, [number, 'white' | 'black']> = {
  50: [0.93, 'white'],
  100: [0.84, 'white'],
  200: [0.68, 'white'],
  300: [0.48, 'white'],
  400: [0.26, 'white'],
  500: [0.1, 'white'],
  600: [0, 'white'],
  700: [0.14, 'black'],
  800: [0.28, 'black'],
  900: [0.42, 'black']
}

function normalizeHex(input: string): string {
  let hex = (input || '').trim().replace(/^#/, '')
  if (hex.length === 3) hex = hex.split('').map((c) => c + c).join('')
  if (!/^[0-9a-fA-F]{6}$/.test(hex)) return DEFAULT_PRIMARY
  return '#' + hex.toLowerCase()
}

function hexToRgb(hex: string): [number, number, number] {
  const h = normalizeHex(hex).slice(1)
  return [parseInt(h.slice(0, 2), 16), parseInt(h.slice(2, 4), 16), parseInt(h.slice(4, 6), 16)]
}

function mixChannel(value: number, target: number, ratio: number) {
  return Math.round(value + (target - value) * ratio)
}

export function paletteFrom(hex: string): Record<number, string> {
  const [r, g, b] = hexToRgb(hex)
  const out: Record<number, string> = {}
  for (const shade of SHADES) {
    const [ratio, toward] = MIX[shade]
    const target = toward === 'white' ? 255 : 0
    const rr = mixChannel(r, target, ratio)
    const gg = mixChannel(g, target, ratio)
    const bb = mixChannel(b, target, ratio)
    out[shade] = `${rr} ${gg} ${bb}`
  }
  return out
}

/** 把主色写到 :root 的 CSS 变量上，Tailwind 的 brand-* 会立刻跟着变 */
export function applyPrimary(hex: string) {
  const palette = paletteFrom(hex)
  const root = document.documentElement
  for (const shade of SHADES) root.style.setProperty(`--brand-${shade}`, palette[shade])
}

export function applyBackground(image: string | null) {
  const root = document.documentElement
  if (image) {
    root.style.setProperty('--app-bg-image', `url("${image}")`)
    root.classList.add('has-bg')
  } else {
    root.style.removeProperty('--app-bg-image')
    root.classList.remove('has-bg')
  }
}

export function loadPrimary(): string {
  return normalizeHex(localStorage.getItem(PRIMARY_KEY) || DEFAULT_PRIMARY)
}

export function savePrimary(hex: string) {
  localStorage.setItem(PRIMARY_KEY, normalizeHex(hex))
}

export function loadBackground(): string | null {
  return localStorage.getItem(BG_KEY) || null
}

export function saveBackground(image: string | null) {
  if (image) {
    try {
      localStorage.setItem(BG_KEY, image)
    } catch {
      // 图片太大存不下时，让调用方提示用户换小图
      throw new Error('背景图太大，浏览器本地存不下，换成更小的图片试试')
    }
  } else {
    localStorage.removeItem(BG_KEY)
  }
}

/** 图片压缩成最大 1920px 宽的 JPEG，避免把 localStorage 撑爆 */
export function compressImage(file: File, maxWidth = 1920, quality = 0.82): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onerror = () => reject(new Error('读取图片失败'))
    reader.onload = () => {
      const img = new Image()
      img.onerror = () => reject(new Error('这不是一张能识别的图片'))
      img.onload = () => {
        const scale = Math.min(1, maxWidth / img.width)
        const canvas = document.createElement('canvas')
        canvas.width = Math.round(img.width * scale)
        canvas.height = Math.round(img.height * scale)
        const ctx = canvas.getContext('2d')
        if (!ctx) return reject(new Error('浏览器不支持 canvas'))
        ctx.drawImage(img, 0, 0, canvas.width, canvas.height)
        resolve(canvas.toDataURL('image/jpeg', quality))
      }
      img.src = reader.result as string
    }
    reader.readAsDataURL(file)
  })
}
