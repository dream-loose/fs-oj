import { del, get, post, put } from './http'

export interface LearningItem {
  id: number
  title: string
  category: string
  level: string
  summary: string
  content: string
  linkUrl: string
  problemRefs: string
  isVisible: boolean
  viewCount: number
  authorId: number
  authorName: string
  createdAt: string
  updatedAt: string
}

export const LEARNING_CATEGORIES = [
  { key: '', label: '全部资料', icon: 'book' },
  { key: 'basic', label: '语言入门', icon: 'code' },
  { key: 'algo', label: '算法专题', icon: 'cpu' },
  { key: 'ds', label: '数据结构', icon: 'book' },
  { key: 'math', label: '数学', icon: 'trending' },
  { key: 'contest', label: '比赛经验', icon: 'trophy' },
  { key: 'tool', label: '工具配置', icon: 'settings' },
  { key: 'other', label: '其他', icon: 'link' }
] as const

export const LEARNING_LEVELS: Record<string, { label: string; cls: string }> = {
  easy: { label: '入门', cls: 'bg-brand-50 text-brand-700 border-brand-200' },
  medium: { label: '普及', cls: 'bg-sky-50 text-sky-700 border-sky-200' },
  hard: { label: '提高', cls: 'bg-amber-50 text-amber-700 border-amber-200' },
  expert: { label: '省选', cls: 'bg-rose-50 text-rose-600 border-rose-200' }
}

export const learningApi = {
  list: (params?: { category?: string; keyword?: string }) => get<LearningItem[]>('/learning', params),
  detail: (id: number | string) => get<LearningItem>(`/learning/${id}`)
}

export const adminLearningApi = {
  list: () => get<LearningItem[]>('/admin/learning'),
  create: (payload: Partial<LearningItem>) => post<LearningItem>('/admin/learning', payload),
  update: (id: number, payload: Partial<LearningItem>) => put<LearningItem>(`/admin/learning/${id}`, payload),
  remove: (id: number) => del<{ deleted: boolean }>(`/admin/learning/${id}`)
}
