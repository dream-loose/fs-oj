import { del, get, post } from './http'
import type { Comment, Discussion, Paged } from '@/types'

export const discussionApi = {
  list: (params: Record<string, any>) => get<Paged<Discussion>>('/discussions', params),
  detail: (id: number | string) => get<Discussion>(`/discussions/${id}`),
  create: (payload: { problemId?: number | null; type: string; title: string; content: string }) =>
    post<Discussion>('/discussions', payload),
  // 删除：作者删自己的，管理员删任何一篇
  remove: (id: number | string) => del<{ id: number }>(`/discussions/${id}`),
  toggleLike: (id: number | string) => post<{ liked: boolean; likeCount: number }>(`/discussions/${id}/like`),
  view: (id: number | string) => post(`/discussions/${id}/view`),
  comment: (id: number | string, content: string, parentId?: number) =>
    post<Comment>(`/discussions/${id}/comments`, { content, parentId }),
  likeComment: (id: number | string) => post<{ liked: boolean; likeCount: number }>(`/comments/${id}/like`),
  // 管理员置顶 / 取消置顶（用于把帖子当公告用）
  pin: (id: number | string, pinned: boolean) =>
    post<{ pinned: boolean }>(`/admin/discussions/${id}/pin`, { pinned })
}
