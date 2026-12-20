import { get, post } from './http'
import type { CreditDetail } from '@/types'

export const creditApi = {
  /** 某人的咕值（公开） */
  of: (username: string) => get<CreditDetail>(`/users/${username}/credit`)
}

export const adminCreditApi = {
  get: (userId: number | string) => get<CreditDetail>(`/admin/users/${userId}/credit`),
  /** 授予成就（唯一的加分口子；扣分只走举报核实工单） */
  grantAchievement: (payload: { username: string; title: string; score: number }) =>
    post<CreditDetail>('/admin/achievements', payload)
}
