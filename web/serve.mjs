// FS OJ 全栈一键运行：静态托管 dist + 把 /api 反向代理到本地 Go 后端
// 用法：node serve.mjs                     （前端 http://127.0.0.1:5173，后端默认 127.0.0.1:8080）
//      OJ_API=http://127.0.0.1:18090 node serve.mjs   （后端换了端口时）
//      PORT=5273 node serve.mjs
import http from 'node:http'
import { createReadStream, existsSync, statSync } from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { spawn } from 'node:child_process'

const HERE = path.dirname(fileURLToPath(import.meta.url))
const ROOT = path.join(HERE, 'dist')
const BACKEND = new URL(process.env.OJ_API || 'http://127.0.0.1:8080')

const MIME = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
  '.jpg': 'image/jpeg',
  '.jpeg': 'image/jpeg',
  '.ico': 'image/x-icon',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
  '.ttf': 'font/ttf',
  '.map': 'application/json; charset=utf-8'
}

if (!existsSync(path.join(ROOT, 'index.html'))) {
  console.error('[x] 找不到 dist/index.html，请确认解压完整。')
  process.exit(1)
}

function sendJson(res, status, body) {
  const text = JSON.stringify(body)
  res.writeHead(status, { 'Content-Type': 'application/json; charset=utf-8', 'Content-Length': Buffer.byteLength(text) })
  res.end(text)
}

// 把 /api/... 原样转发给 Go 后端（保留查询串、请求体与 Authorization 头），避免浏览器跨域
function proxy(req, res) {
  const chunks = []
  req.on('data', (c) => chunks.push(c))
  req.on('end', () => {
    const body = Buffer.concat(chunks)
    const headers = { ...req.headers, host: BACKEND.host }
    if (body.length) headers['content-length'] = String(body.length)

    const upstream = http.request(
      {
        protocol: BACKEND.protocol,
        hostname: BACKEND.hostname,
        port: BACKEND.port || 80,
        method: req.method,
        path: req.url,
        headers
      },
      (up) => {
        res.writeHead(up.statusCode || 502, up.headers)
        up.pipe(res)
      }
    )

    upstream.on('error', (err) => {
      sendJson(res, 502, {
        code: -1,
        message: `连不上后端 ${BACKEND.origin}（${err.code || err.message}）。请先双击 start-oj.cmd 启动后端`,
        data: null
      })
    })

    if (body.length) upstream.write(body)
    upstream.end()
  })
}

const server = http.createServer((req, res) => {
  let pathname = '/'
  try {
    pathname = decodeURIComponent((req.url || '/').split('?')[0])
  } catch {
    /* 非法转义按根路径处理 */
  }

  if (pathname.startsWith('/api/') || pathname.startsWith('/uploads/')) return proxy(req, res)

  const candidate = path.normalize(path.join(ROOT, pathname))
  const safe = candidate.startsWith(ROOT) ? candidate : ROOT
  const isFile = existsSync(safe) && statSync(safe).isFile()
  // 命中静态资源就直出，其余（/problems/P1001 等）一律回退到 index.html
  const file = isFile ? safe : path.join(ROOT, 'index.html')
  const ext = path.extname(file).toLowerCase()

  res.writeHead(200, {
    'Content-Type': MIME[ext] || 'application/octet-stream',
    'Cache-Control': isFile ? 'public, max-age=3600' : 'no-cache'
  })
  createReadStream(file).pipe(res)
})

function openBrowser(url) {
  try {
    if (process.platform === 'win32') spawn('cmd', ['/c', 'start', '', url], { detached: true, stdio: 'ignore' }).unref()
    else if (process.platform === 'darwin') spawn('open', [url], { detached: true, stdio: 'ignore' }).unref()
    else spawn('xdg-open', [url], { detached: true, stdio: 'ignore' }).unref()
  } catch {
    /* 打不开就让用户手动访问 */
  }
}

// 启动前探一下后端，没起来也照常启动（页面里会给出明确提示）
function probeBackend() {
  return new Promise((resolve) => {
    const req = http.get(
      { protocol: BACKEND.protocol, hostname: BACKEND.hostname, port: BACKEND.port || 80, path: '/api/v1/health', timeout: 1200 },
      (up) => {
        up.resume()
        resolve(up.statusCode === 200)
      }
    )
    req.on('error', () => resolve(false))
    req.on('timeout', () => {
      req.destroy()
      resolve(false)
    })
  })
}

const preferred = Number(process.env.PORT) || 5173

function listen(port, retried = false) {
  server.once('error', (err) => {
    if (err.code === 'EADDRINUSE' && !retried) {
      console.log(`[!] ${port} 已被占用，改用 ${port + 1}`)
      listen(port + 1, true)
    } else {
      console.error('[x] 启动失败：', err.message)
      process.exit(1)
    }
  })
  server.listen(port, '127.0.0.1', async () => {
    const url = `http://127.0.0.1:${port}`
    const backendUp = await probeBackend()
    console.log('')
    console.log('  FS OJ 已启动：' + url)
    console.log('  后端地址：' + BACKEND.origin + (backendUp ? '（连接正常）' : '（未连通，请先双击 start-oj.cmd）'))
    console.log('  演示账号：demo / 123456    管理员：admin / admin123')
    console.log('  按 Ctrl+C 停止。')
    console.log('')
    if (!process.env.NO_OPEN) openBrowser(url)
  })
}

listen(preferred)
