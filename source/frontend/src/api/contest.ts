import { get, post } from './http'
import type { Contest, ContestProblem, Paged, Scoreboard, Submission } from '@/types'

export const contestApi = {
  list: () => get<Contest[]>('/contests'),
  detail: (id: number | string) => get<Contest>(`/contests/${id}`),
  problems: (id: number | string) => get<ContestProblem[]>(`/contests/${id}/problems`),
  register: (id: number | string) => post(`/contests/${id}/register`),
  scoreboard: (id: number | string, params: { page?: number } = {}) =>
    get<Scoreboard>(`/contests/${id}/scoreboard`, params),
  submissions: (id: number | string, params: Record<string, any>) =>
    get<Paged<Submission>>('/submissions', { contestId: id, ...params })
}
