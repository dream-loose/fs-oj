import { del, get, post, put } from './http'
import type { TrainingDetail, TrainingList } from '@/types'

export const trainingApi = {
  /** 题单广场（只返回公开题单，带每题总数与我已过数） */
  list: () => get<TrainingList[]>('/training'),
  /** 题单详情：题目按管理员排的顺序返回，含逐题状态与备注 */
  detail: (slug: string) => get<TrainingDetail>(`/training/${slug}`)
}

export const adminTrainingApi = {
  list: () => get<TrainingList[]>('/admin/training'),
  create: (payload: Record<string, any>) => post<TrainingList>('/admin/training', payload),
  update: (id: number | string, payload: Record<string, any>) => put<TrainingList>(`/admin/training/${id}`, payload),
  remove: (id: number | string) => del(`/admin/training/${id}`),
  /** 整体替换题目顺序与备注 */
  saveItems: (id: number | string, items: { problemId: number; note?: string }[]) =>
    put<{ total: number }>(`/admin/training/${id}/items`, { items })
}
