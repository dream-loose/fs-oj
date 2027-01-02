import type { Verdict } from '@/types'

export interface VerdictMeta {
  label: string
  text: string
  bg: string
  border: string
  dot: string
}

const META: Record<string, VerdictMeta> = {
  AC: { label: 'Accepted', text: 'text-ok-700', bg: 'bg-ok-50', border: 'border-ok-100', dot: 'bg-ok-600' },
  WA: { label: 'Wrong Answer', text: 'text-err-700', bg: 'bg-err-50', border: 'border-err-100', dot: 'bg-err-600' },
  TLE: { label: 'Time Limit Exceeded', text: 'text-accent-700', bg: 'bg-accent-50', border: 'border-accent-200', dot: 'bg-accent-500' },
  MLE: { label: 'Memory Limit Exceeded', text: 'text-orange-700', bg: 'bg-orange-50', border: 'border-orange-200', dot: 'bg-orange-500' },
  RE: { label: 'Runtime Error', text: 'text-rose-700', bg: 'bg-rose-50', border: 'border-rose-200', dot: 'bg-rose-500' },
  CE: { label: 'Compile Error', text: 'text-ink-600', bg: 'bg-ink-50', border: 'border-ink-200', dot: 'bg-ink-400' },
  OLE: { label: 'Output Limit Exceeded', text: 'text-cyan-700', bg: 'bg-cyan-50', border: 'border-cyan-200', dot: 'bg-cyan-500' },
  PE: { label: 'Presentation Error', text: 'text-yellow-700', bg: 'bg-yellow-50', border: 'border-yellow-200', dot: 'bg-yellow-400' },
  SE: { label: 'System Error', text: 'text-violet-700', bg: 'bg-violet-50', border: 'border-violet-200', dot: 'bg-violet-500' },
  HIDDEN: { label: '已封榜', text: 'text-ink-500', bg: 'bg-ink-50', border: 'border-ink-200', dot: 'bg-ink-300' },
  PENDING: { label: 'Waiting', text: 'text-brand-700', bg: 'bg-brand-50', border: 'border-brand-200', dot: 'bg-brand-400' },
  JUDGING: { label: 'Judging', text: 'text-accent-700', bg: 'bg-accent-50', border: 'border-accent-200', dot: 'bg-accent-500' }
}

export function verdictMeta(v?: Verdict | string): VerdictMeta {
  return META[v || 'PENDING'] || META.PENDING
}

export const VERDICT_OPTIONS = [
  { value: '', label: '全部结果' },
  { value: 'AC', label: 'Accepted' },
  { value: 'WA', label: 'Wrong Answer' },
  { value: 'TLE', label: 'Time Limit Exceeded' },
  { value: 'MLE', label: 'Memory Limit Exceeded' },
  { value: 'RE', label: 'Runtime Error' },
  { value: 'CE', label: 'Compile Error' }
]

export const LANGUAGES = [
  { value: 'cpp14', label: 'C++14 (g++)' },
  { value: 'cpp17', label: 'C++17 (g++)' },
  { value: 'cpp20', label: 'C++20 (g++)' }
]

export function languageLabel(v: string): string {
  return LANGUAGES.find((l) => l.value === v)?.label || v
}
