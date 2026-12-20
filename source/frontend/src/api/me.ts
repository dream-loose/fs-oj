import { del, get, post, put } from './http'
import type { Problem, TestdataVersion, TestdataVersionDetail } from '@/types'

// 个人题库：只放自己的题（owner_user_id = 我），可公开 / 仅自己可见 / 赛时可见
export const meApi = {
  problems: () => get<Problem[]>('/me/problems'),
  createProblem: (payload: Record<string, any>) => post<Problem>('/me/problems', payload),
  updateProblem: (id: number | string, payload: Record<string, any>) => put<Problem>(`/me/problems/${id}`, payload),
  deleteProblem: (id: number | string) => del(`/me/problems/${id}`),
  copyProblem: (problemId: number | string) => post<Problem>('/me/problem-copy', { problemId }),

  testdata: (id: number | string) => get<TestdataVersion[]>(`/me/problems/${id}/testdata`),
  testdataVersion: (id: number | string, v: number | string) =>
    get<TestdataVersionDetail>(`/me/problems/${id}/testdata/${v}`),
  uploadTestdata: (id: number | string, payload: Record<string, any>) => post(`/me/problems/${id}/testdata`, payload),
  uploadChecker: (id: number | string, payload: Record<string, any>) => post(`/me/problems/${id}/checker`, payload),
  rejudgeProblem: (id: number | string) => post(`/me/problems/${id}/rejudge`, {})
}
