import { del, get, post, put } from './http'
import type { Chapter, ChapterDetail, ChapterProblem } from '@/types'

export interface AdminChapter extends Chapter {
  // 后台列表额外带题数（复用 total）
}

export const chapterApi = {
  /** 章节路线：带各自题数、我的完成度、是否解锁 */
  list: () => get<Chapter[]>('/chapters'),
  /** 章节详情：讲解 + 练习；锁着的章不下发正文 */
  detail: (id: number | string) => get<ChapterDetail>(`/chapters/${id}`)
}

export const adminChapterApi = {
  list: () => get<AdminChapter[]>('/admin/chapters'),
  detail: (id: number | string) =>
    get<{ chapter: Chapter; problems: ChapterProblem[] }>(`/admin/chapters/${id}`),
  create: (payload: Record<string, any>) => post<{ id: number }>('/admin/chapters', payload),
  update: (id: number | string, payload: Record<string, any>) => put<{ id: number }>(`/admin/chapters/${id}`, payload),
  remove: (id: number | string) => del(`/admin/chapters/${id}`),
  /** 整串章节 id，按数组顺序落到 ordinal */
  reorder: (ids: number[]) => put<{ count: number }>('/admin/chapter-order', { ids }),
  /** 整体替换章内练习题目与顺序 */
  saveProblems: (id: number | string, problemIds: number[]) =>
    put<{ count: number }>(`/admin/chapters/${id}/problems`, { problemIds })
}
