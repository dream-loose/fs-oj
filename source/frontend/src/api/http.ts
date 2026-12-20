import axios from 'axios'
import { mockRequest } from '@/mock'

export const USE_MOCK = import.meta.env.VITE_USE_MOCK !== 'false'
export const API_BASE = import.meta.env.VITE_API_BASE || '/api/v1'
export const TOKEN_KEY = 'oj_token'

const client = axios.create({ baseURL: API_BASE, timeout: 20000 })

client.interceptors.request.use((config) => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

export class ApiError extends Error {
  code: number
  /** 后端附带的结构化信息，例如「题解已被驳回」时带回来的 authorId */
  data?: any
  constructor(message: string, code = 400, data?: any) {
    super(message)
    this.code = code
    this.data = data
  }
}

interface RequestOptions {
  params?: Record<string, any>
  data?: any
}

export async function request<T = any>(method: string, url: string, opts: RequestOptions = {}): Promise<T> {
  let payload: any

  if (USE_MOCK) {
    payload = await mockRequest(method, url, opts.params, opts.data)
  } else {
    try {
      const res = await client.request({ method, url, params: opts.params, data: opts.data })
      payload = res.data
    } catch (err: any) {
      if (err.response?.data) {
        payload = err.response.data
      } else {
        throw new ApiError(err.message || '网络异常，请检查后端服务是否启动', -1)
      }
    }
  }

  if (payload?.code !== 0) {
    throw new ApiError(payload?.message || '请求失败', payload?.code ?? 400, payload?.data ?? undefined)
  }
  return payload.data as T
}

export const get = <T = any>(url: string, params?: Record<string, any>) => request<T>('GET', url, { params })
export const post = <T = any>(url: string, data?: any) => request<T>('POST', url, { data })
export const put = <T = any>(url: string, data?: any) => request<T>('PUT', url, { data })
export const del = <T = any>(url: string, data?: any) => request<T>('DELETE', url, { data })

/** 带 Authorization 下载文件（题目整包导出这类接口不能用普通 <a> 直链） */
export async function downloadFile(path: string, fallbackName = 'download.zip') {
  if (USE_MOCK) {
    throw new ApiError('演示模式（mock）下不提供文件下载，换成真实后端再试', 400)
  }
  const token = localStorage.getItem(TOKEN_KEY)
  const res = await fetch(API_BASE + path, {
    headers: token ? { Authorization: `Bearer ${token}` } : {}
  })
  if (!res.ok) {
    let msg = `下载失败（${res.status}）`
    try {
      const j = await res.json()
      if (j?.message) msg = j.message
    } catch {
      /* 保持默认 */
    }
    throw new ApiError(msg, res.status)
  }
  const cd = res.headers.get('Content-Disposition') || ''
  const m = /filename="?([^";]+)"?/.exec(cd)
  const filename = m ? m[1] : fallbackName
  const blob = await res.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  setTimeout(() => URL.revokeObjectURL(url), 3000)
}
