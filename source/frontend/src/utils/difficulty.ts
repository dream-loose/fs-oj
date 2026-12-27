export interface DifficultyMeta {
  value: number
  name: string
  /** 文字与图形的实色（难度条形、圆点） */
  color: string
  /** 浅底 */
  bg: string
  /** 胶囊描边 */
  border: string
}

/**
 * 难度色是语义色，不随主题色切换：
 * 入门粉 · 普及黄 · 普及/提高橙 · 省选蓝 · NOI 紫
 */
export const DIFFICULTIES: DifficultyMeta[] = [
  { value: 1, name: '入门', color: '#d6336c', bg: '#fff0f5', border: '#fbcfe8' },
  { value: 2, name: '普及−', color: '#a16207', bg: '#fefce8', border: '#fde68a' },
  { value: 3, name: '普及/提高−', color: '#c2410c', bg: '#fff7ed', border: '#fed7aa' },
  { value: 4, name: '普及+/提高', color: '#c2410c', bg: '#fff7ed', border: '#fed7aa' },
  { value: 5, name: '提高+/省选−', color: '#1d4ed8', bg: '#eff6ff', border: '#bfdbfe' },
  { value: 6, name: '省选/NOI−', color: '#7c3aed', bg: '#f5f3ff', border: '#ddd6fe' },
  { value: 7, name: 'NOI/NOI+', color: '#6d28d9', bg: '#f5f3ff', border: '#ddd6fe' }
]

export function difficultyMeta(value: number): DifficultyMeta {
  return DIFFICULTIES.find((d) => d.value === value) || DIFFICULTIES[0]
}
