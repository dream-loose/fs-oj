export interface DifficultyMeta {
  value: number
  name: string
  color: string
  bg: string
}

export const DIFFICULTIES: DifficultyMeta[] = [
  { value: 1, name: '入门', color: '#fe4c61', bg: '#fe4c611a' },
  { value: 2, name: '普及−', color: '#f39c11', bg: '#f39c111a' },
  { value: 3, name: '普及/提高−', color: '#d4a017', bg: '#d4a0171a' },
  { value: 4, name: '普及+/提高', color: '#52c41a', bg: '#52c41a1a' },
  { value: 5, name: '提高+/省选−', color: '#3498db', bg: '#3498db1a' },
  { value: 6, name: '省选/NOI−', color: '#9d3dcf', bg: '#9d3dcf1a' },
  { value: 7, name: 'NOI/NOI+', color: '#0e1d69', bg: '#0e1d691a' }
]

export function difficultyMeta(value: number): DifficultyMeta {
  return DIFFICULTIES.find((d) => d.value === value) || DIFFICULTIES[0]
}
