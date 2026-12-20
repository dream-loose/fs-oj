import { del, get, post, put } from './http'
import type { Announcement } from '@/types'

export const announcementApi = {
  list: (limit = 5) => get<Announcement[]>('/announcements', { limit }),
  detail: (id: number | string) => get<Announcement>(`/announcements/${id}`),
  adminList: () => get<Announcement[]>('/admin/announcements'),
  create: (payload: Partial<Announcement>) => post<Announcement>('/admin/announcements', payload),
  update: (id: number, payload: Partial<Announcement>) => put<Announcement>(`/admin/announcements/${id}`, payload),
  remove: (id: number) => del<{ deleted: boolean }>(`/admin/announcements/${id}`)
}
