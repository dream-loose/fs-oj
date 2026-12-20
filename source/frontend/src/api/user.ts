import { get, put } from './http'
import type { Paged, Submission, SubmitCalendar, User } from '@/types'

export const userApi = {
  profile: (username: string) => get<User>(`/users/${username}`),
  stats: (username: string) => get<any>(`/users/${username}/stats`),
  submissions: (username: string, params: { page?: number; pageSize?: number }) =>
    get<Paged<Submission>>(`/users/${username}/submissions`, params),
  updateMe: (payload: { nickname?: string; bio?: string; email?: string }) => put<User>('/users/me', payload),
  // 提交日历（洛谷那种绿格子）：按本地日期分天给出提交数与 AC 数
  calendar: (username: string, days = 182) => get<SubmitCalendar>(`/users/${username}/calendar`, { days })
}
