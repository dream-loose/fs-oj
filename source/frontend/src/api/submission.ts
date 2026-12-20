import { get, post } from './http'
import type { CaseDetail, Paged, Submission } from '@/types'

export const submissionApi = {
  create: (payload: { problemId: number; language: string; code: string; contestId?: number }) =>
    post<{ id: number }>('/submissions', payload),
  list: (params: Record<string, any>) => get<Paged<Submission>>('/submissions', params),
  detail: (id: number | string) => get<Submission>(`/submissions/${id}`),
  status: (id: number | string) => get<any>(`/submissions/${id}/status`),
  /** 单点输入/输出/答案对比 */
  caseDetail: (id: number | string, idx: number | string) => get<CaseDetail>(`/submissions/${id}/cases/${idx}`),
  rejudge: (id: number | string) => post(`/admin/submissions/${id}/rejudge`)
}
