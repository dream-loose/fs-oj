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
 * 难度色与洛谷保持一致，语义色，不随主题色切换：
 * 入门红 · 普及− 橙 · 普及 黄 · 普及+/提高− 绿 · 提高 青 · 提高+/省选− 蓝 · 省选/NOI− 紫 · NOI/NOI+/CTS 深黑蓝
 * 档位与洛谷现行 8 级一一对应（洛谷 difficulty 1..8，0 为暂无评定）
 */
export const DIFFICULTIES: DifficultyMeta[] = [
  { value: 1, name: '入门', color: '#fe4c61', bg: '#fff0f1', border: '#ffd1d7' },
  { value: 2, name: '普及−', color: '#f39c11', bg: '#fff7e8', border: '#ffe0b2' },
  { value: 3, name: '普及', color: '#ffc116', bg: '#fffbeb', border: '#ffe9a8' },
  { value: 4, name: '普及+/提高−', color: '#52c41a', bg: '#f6ffed', border: '#b7eb8f' },
  { value: 5, name: '提高', color: '#13c2c2', bg: '#e6fffb', border: '#87e8de' },
  { value: 6, name: '提高+/省选−', color: '#3498db', bg: '#eff8ff', border: '#bbdefb' },
  { value: 7, name: '省选/NOI−', color: '#9d3dcf', bg: '#f9f0ff', border: '#e2c4f5' },
  { value: 8, name: 'NOI/NOI+/CTS', color: '#0e1d69', bg: '#eff0f6', border: '#c3c7da' }
]

export function difficultyMeta(value: number): DifficultyMeta {
  return DIFFICULTIES.find((d) => d.value === value) || DIFFICULTIES[0]
}
