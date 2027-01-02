/** 把 Markdown 正文压成一行纯文本摘要（不依赖 markdown-it / highlight.js，首屏列表页可单独引用） */
export function plainText(source: string, limit = 120): string {
  const text = (source || '')
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/@\[video\]\([^)]*\)/gi, '[视频] ')
    .replace(/[#>*`$~\-|]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim()
  return text.length > limit ? text.slice(0, limit) + '…' : text
}