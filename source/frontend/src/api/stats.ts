import { get } from './http'
import type { StatsOverview } from '@/types'

export const statsApi = {
  overview: () => get<StatsOverview>('/stats/overview'),
  rank: () => get<any[]>('/stats/rank')
}
