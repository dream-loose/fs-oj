import { del, get, post, put } from './http'
import type {
  Contest,
  Discussion,
  JudgeHealth,
  Paged,
  PlagiarismDetail,
  PlagiarismPair,
  PlagiarismScanResult,
  Problem,
  SelfCheckResult,
  Tag,
  TestdataVersion,
  TestdataVersionDetail,
  User
} from '@/types'

export const adminApi = {
  problems: (params: Record<string, any>) => get<Paged<Problem>>('/admin/problems', params),
  createProblem: (payload: Record<string, any>) => post<Problem>('/admin/problems', payload),
  updateProblem: (id: number | string, payload: Record<string, any>) => put<Problem>(`/admin/problems/${id}`, payload),
  deleteProblem: (id: number | string) => del(`/admin/problems/${id}`),
  testdata: (id: number | string) => get<TestdataVersion[]>(`/admin/problems/${id}/testdata`),
  testdataVersion: (id: number | string, version: number | string) =>
    get<TestdataVersionDetail>(`/admin/problems/${id}/testdata/${version}`),
  uploadTestdata: (id: number | string, payload: Record<string, any>) =>
    post(`/admin/problems/${id}/testdata`, payload),
  uploadChecker: (id: number | string, payload: Record<string, any>) => post(`/admin/problems/${id}/checker`, payload),
  rejudgeProblem: (id: number | string) => post(`/admin/problems/${id}/rejudge`),
  // 题目整包导入导出（含测试点，zip）
  importProblems: (file: File, onConflict: 'rename' | 'skip' = 'rename') => {
    const fd = new FormData()
    fd.append('file', file)
    return post<{ imported: any[]; skipped: any[]; failed: any[]; summary: any }>(
      `/admin/problems/import?onConflict=${onConflict}`,
      fd
    )
  },

  // 代码查重
  plagiarismScan: (problemId: number | string, payload: { days?: number; threshold?: number; limit?: number }) =>
    post<PlagiarismScanResult>(`/admin/problems/${problemId}/plagiarism`, payload),
  plagiarismList: (params: { problemId?: number | string; minScore?: number; limit?: number }) =>
    get<{ list: PlagiarismPair[]; total: number }>('/admin/plagiarism', params),
  plagiarismDetail: (id: number | string) => get<PlagiarismDetail>(`/admin/plagiarism/${id}`),
  plagiarismDelete: (id: number | string) => del(`/admin/plagiarism/${id}`),

  tags: () => get<Tag[]>('/admin/tags'),
  createTag: (payload: { name: string; category: string }) => post<Tag>('/admin/tags', payload),
  updateTag: (id: number | string, payload: Record<string, any>) => put<Tag>(`/admin/tags/${id}`, payload),
  deleteTag: (id: number | string) => del(`/admin/tags/${id}`),

  users: (params: Record<string, any>) => get<Paged<User>>('/admin/users', params),
  // 按用户名或 UID（000002）确认是谁，扣咕值前先核对
  userLookup: (ref: string) => get<{ id: number; username: string; nickname: string; role: string }>('/admin/users/lookup', { ref }),
  banUser: (id: number | string, banned: boolean) => put(`/admin/users/${id}/ban`, { banned }),
  setRole: (id: number | string, role: string) => put(`/admin/users/${id}/role`, { role }),
  setCheatMark: (id: number | string, on: boolean, reason = '') =>
    post<{ cheatMark: boolean }>(`/admin/users/${id}/cheat-mark`, { on, reason }),
  // 生成一次性重置码（不设置密码，用户自己设）
  resetCode: (id: number | string) =>
    post<{ username: string; code: string; expiresAt: string; minutes: number }>(`/admin/users/${id}/reset-code`, {}),

  contests: () => get<Contest[]>('/admin/contests'),
  createContest: (payload: Record<string, any>) => post<Contest>('/admin/contests', payload),
  updateContest: (id: number | string, payload: Record<string, any>) => put<Contest>(`/admin/contests/${id}`, payload),
  deleteContest: (id: number | string) => del(`/admin/contests/${id}`),

  // 题解审核
  solutions: (params: { status?: string; keyword?: string; page?: number; pageSize?: number }) =>
    get<Paged<Discussion>>('/admin/solutions', params),
  reviewSolution: (id: number | string, payload: { action: 'approve' | 'reject'; note?: string }) =>
    post<{ id: number; status: string }>(`/admin/solutions/${id}/review`, payload),

  judgeHealth: () => get<JudgeHealth>('/admin/judge/health'),
  judgeSelfCheck: () => post<SelfCheckResult>('/admin/judge/selfcheck')
}
