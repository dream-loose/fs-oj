import { get, post } from './http'
import type { Paged, Problem, Tag } from '@/types'

export const problemApi = {
  list: (params: Record<string, any>) => get<Paged<Problem>>('/problems', params),
  detail: (displayId: string) => get<Problem>(`/problems/${displayId}`),
  stats: (displayId: string) => get<any>(`/problems/${displayId}/stats`),
  tags: () => get<Tag[]>('/tags'),
  // 收藏 / 取消收藏（登录后），返回最新状态与全站收藏数
  toggleFavorite: (displayId: string) => post<{ favorited: boolean; count: number }>(`/problems/${displayId}/favorite`),
  // 我收藏的题目
  myFavorites: (params?: Record<string, any>) => get<Paged<Problem>>('/users/me/favorites', params)
}
