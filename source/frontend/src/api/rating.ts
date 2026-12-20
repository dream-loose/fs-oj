import { get, post } from './http'
import type { RatingDetail, RatingEntry } from '@/types'

export const ratingApi = {
  /** 某人的 rating 与逐场变化（公开） */
  of: (username: string) => get<RatingDetail>(`/users/${username}/rating`),
  /** 全站等级分排行 */
  board: (page = 1, pageSize = 30) =>
    get<{ list: RatingEntry[]; total: number; page: number; pageSize: number; me?: { rank: number; rating: number; maxRating: number } }>(
      '/rating',
      { page, pageSize }
    )
}

export const adminRatingApi = {
  /** 手动补算某场已结束的 rated 比赛（幂等） */
  settle: (contestId: number | string) => post(`/admin/contests/${contestId}/settle`, {})
}
