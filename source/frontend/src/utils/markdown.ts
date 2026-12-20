import MarkdownIt from 'markdown-it'
import hljs from 'highlight.js'
import katex from 'katex'
import DOMPurify from 'dompurify'
import 'katex/dist/katex.min.css'
import 'highlight.js/styles/github-dark.css'

const md = new MarkdownIt({
  html: false,
  linkify: true,
  breaks: true,
  highlight(str: string, lang: string): string {
    if (lang && hljs.getLanguage(lang)) {
      try {
        return `<pre><code class="hljs language-${lang}">${hljs.highlight(str, { language: lang }).value}</code></pre>`
      } catch {
        /* ignore */
      }
    }
    return `<pre><code class="hljs">${md.utils.escapeHtml(str)}</code></pre>`
  }
})

function katexHtml(tex: string, displayMode: boolean): string {
  try {
    return katex.renderToString(tex, {
      displayMode,
      throwOnError: false,
      strict: 'ignore',
      trust: false,
      output: 'html'
    })
  } catch {
    return `<code>${md.utils.escapeHtml(tex)}</code>`
  }
}

/* ------------------------------ 视频 ------------------------------ */

// 正文视频语法：@[video](地址)。B 站 / YouTube / 腾讯 / 优酷 走 iframe 播放器，其余当直链 <video>。
const PLAYER_HOSTS = ['bilibili.com', 'youtube.com', 'youtu.be', 'v.qq.com', 'youku.com']

function esc(s: string): string {
  return s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

function normalizeUrl(url: string): string {
  const u = url.trim()
  // 站内相对路径（/uploads/videos/xxx.mp4）原样保留，别补协议
  if (u.startsWith('/')) return u
  if (/^\/\//.test(u)) return 'https:' + u
  if (/^https?:\/\//i.test(u)) return u
  return 'https://' + u
}

function iframeHtml(src: string): string {
  return `<div class="md-video"><iframe src="${esc(src)}" loading="lazy" frameborder="0" scrolling="no" allowfullscreen allow="autoplay; fullscreen; picture-in-picture"></iframe></div>`
}

/** 把 @[video](url) 变成真正的播放器；地址不合规返回空串，由调用方退回文字提示 */
export function videoBlockHtml(rawUrl: string): string {
  try {
    const url = normalizeUrl(rawUrl)
    // 站内上传的视频：相对路径直接给 <video>，不走 URL 解析
    if (url.startsWith('/')) {
      return `<div class="md-video"><video class="md-video-el" controls preload="metadata" playsinline src="${esc(url)}"></video></div>`
    }
    const u = new URL(url)
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return ''
    const host = u.hostname.replace(/^www\./, '')
    const isPlayer = PLAYER_HOSTS.some((h) => host === h || host.endsWith('.' + h))

    if (isPlayer) {
      if (host.includes('bilibili')) {
        const bv = (url.match(/BV[0-9A-Za-z]{10}/) || [])[0]
        if (bv) return iframeHtml(`https://player.bilibili.com/player.html?bvid=${bv}&page=1&high_quality=1&danmaku=0&autoplay=0`)
        const av = (url.match(/av(\d+)/i) || [])[1]
        if (av) return iframeHtml(`https://player.bilibili.com/player.html?aid=${av}&page=1&high_quality=1&danmaku=0&autoplay=0`)
        return ''
      }
      if (host.includes('youtu')) {
        const id =
          (url.match(/[?&]v=([\w-]{6,})/) || [])[1] ||
          (url.match(/youtu\.be\/([\w-]{6,})/) || [])[1] ||
          (url.match(/youtube\.com\/(?:embed|shorts)\/([\w-]{6,})/) || [])[1]
        return id ? iframeHtml(`https://www.youtube.com/embed/${esc(id)}`) : ''
      }
      if (host.includes('v.qq.com')) {
        const vid = (url.match(/\/([a-zA-Z0-9]{11,})\.html/) || [])[1]
        return vid ? iframeHtml(`https://v.qq.com/txp/iframe/player.html?vid=${esc(vid)}`) : ''
      }
      if (host.includes('youku.com')) {
        const id = (url.match(/id_([\w=]+)/) || [])[1]
        return id ? iframeHtml(`https://player.youku.com/embed/${esc(id)}`) : ''
      }
      return ''
    }

    // 其它一律当直链视频文件：本站 /uploads/videos 或用户自己的地址
    return `<div class="md-video"><video class="md-video-el" controls preload="metadata" playsinline src="${esc(url)}"></video></div>`
  } catch {
    return ''
  }
}

/**
 * 渲染题目/题解 Markdown：支持 $行内公式$、$$块公式$$、代码高亮、@[video](地址) 视频，输出前做 XSS 清洗。
 * 公式与视频先转成占位符，避免被 sanitize 破坏结构，清洗后再回填。
 */
export function renderMarkdown(source: string): string {
  if (!source) return ''
  const holds: string[] = []
  const hold = (html: string) => {
    holds.push(html)
    return `XKHOLDPLACE${holds.length - 1}HOLDER`
  }

  const segments = source.split(/(```[\s\S]*?```)/g)
  const processed = segments
    .map((seg) => {
      if (seg.startsWith('```')) return seg
      return seg
        .replace(/@\[video\]\(\s*([^\s)]+)\s*\)/gi, (_m, u) => {
          const html = videoBlockHtml(String(u))
          return html ? '\n\n' + hold(html) + '\n\n' : `（视频地址无效：${u}）`
        })
        .replace(/\$\$([\s\S]+?)\$\$/g, (_m, tex) => hold(katexHtml(String(tex).trim(), true)))
        .replace(/\$([^$\n]+?)\$/g, (_m, tex) => hold(katexHtml(String(tex).trim(), false)))
    })
    .join('')

  const raw = md.render(processed)
  const safe = DOMPurify.sanitize(raw, { ADD_ATTR: ['target', 'rel'] })
  return safe.replace(/XKHOLDPLACE(\d+)HOLDER/g, (_m, i) => holds[Number(i)] || '')
}

export function plainText(source: string, limit = 120): string {
  const text = (source || '')
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/@\[video\]\([^)]*\)/gi, '[视频] ')
    .replace(/[#>*`$~\-|]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return text.length > limit ? text.slice(0, limit) + '…' : text
}
