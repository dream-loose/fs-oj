import { get, post } from './http'
import type { NotificationItem, SearchResult } from '@/types'

export const socialApi = {
  // 站内通知
  notifications: (params?: Record<string, any>) =>
    get<{ list: NotificationItem[]; total: number; unread: number }>('/notifications', params),
  notification: (id: number) => get<NotificationItem>(`/notifications/detail/${id}`),
  unreadCount: () => get<{ count: number }>('/notifications/unread'),
  markRead: (payload: { ids?: number[]; all?: boolean }) => post('/notifications/read', payload),

  // 全站搜索
  search: (q: string) => get<SearchResult>('/search', { q }),

  // 头像 / 图片上传（multipart）
  uploadAvatar: (file: File) => upload('/users/me/avatar', file),
  uploadImage: (file: File) => upload('/uploads/image', file),
  uploadVideo: (file: File) => upload('/uploads/video', file)
}

async function upload(url: string, file: File) {
  const form = new FormData()
  form.append('file', file)
  return post<{ url?: string; avatarUrl?: string }>(url, form)
}

// 图片地址：/uploads/... 由前端 dev server 或 serve.mjs 转发到后端
export function assetUrl(path?: string | null) {
  if (!path) return ''
  return path
}
