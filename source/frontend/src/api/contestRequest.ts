import { get, post } from './http'
import type { ContestRequest } from '@/types'

/** 公开 Rated 赛审核：团队发起申请，管理员审 */
export const contestRequestApi = {
  /** 这场比赛的最新申请（团队赛仅队员可见） */
  of: (contestId: number | string) => get<ContestRequest | null>(`/contests/${contestId}/request-rated`),
  /** 团队提交申请 */
  submit: (contestId: number | string, payload: { note: string; div: number }) =>
    post<{ id: number; status: string; problemCount: number; div: number }>(`/contests/${contestId}/request-rated`, payload)
}

export const adminContestRequestApi = {
  list: (status = '') => get<ContestRequest[]>('/admin/contest-requests', status ? { status } : undefined),
  review: (id: number, payload: { approve: boolean; rated?: boolean; div?: number; note?: string }) =>
    post<{ status: string; rated?: boolean; div?: number }>(`/admin/contest-requests/${id}/review`, payload)
}
