import type { Verdict } from '@/types'

export interface VerdictMeta {
  label: string
  text: string
  bg: string
  border: string
  dot: string
}

const META: Record<string, VerdictMeta> = {
  AC: { label: 'Accepted', text: 'text-emerald-600', bg: 'bg-emerald-50', border: 'border-emerald-200', dot: 'bg-emerald-500' },
  WA: { label: 'Wrong Answer', text: 'text-rose-600', bg: 'bg-rose-50', border: 'border-rose-200', dot: 'bg-rose-500' },
  TLE: { label: 'Time Limit Exceeded', text: 'text-amber-600', bg: 'bg-amber-50', border: 'border-amber-200', dot: 'bg-amber-500' },
  MLE: { label: 'Memory Limit Exceeded', text: 'text-violet-600', bg: 'bg-violet-50', border: 'border-violet-200', dot: 'bg-violet-500' },
  RE: { label: 'Runtime Error', text: 'text-orange-600', bg: 'bg-orange-50', border: 'border-orange-200', dot: 'bg-orange-500' },
  CE: { label: 'Compile Error', text: 'text-slate-600', bg: 'bg-slate-100', border: 'border-slate-200', dot: 'bg-slate-500' },
  OLE: { label: 'Output Limit Exceeded', text: 'text-cyan-600', bg: 'bg-cyan-50', border: 'border-cyan-200', dot: 'bg-cyan-500' },
  PE: { label: 'Presentation Error', text: 'text-yellow-600', bg: 'bg-yellow-50', border: 'border-yellow-200', dot: 'bg-yellow-500' },
  SE: { label: 'System Error', text: 'text-fuchsia-600', bg: 'bg-fuchsia-50', border: 'border-fuchsia-200', dot: 'bg-fuchsia-500' },
  HIDDEN: { label: '已封榜', text: 'text-slate-500', bg: 'bg-slate-100', border: 'border-slate-200', dot: 'bg-slate-400' },
  PENDING: { label: 'Waiting', text: 'text-sky-600', bg: 'bg-sky-50', border: 'border-sky-200', dot: 'bg-sky-400' },
  JUDGING: { label: 'Judging', text: 'text-brand-600', bg: 'bg-brand-50', border: 'border-brand-200', dot: 'bg-brand-500' }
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

export const LANGUAGES = [{ value: 'cpp17', label: 'C++17 (g++)' }]

export function languageLabel(v: string): string {
  return LANGUAGES.find((l) => l.value === v)?.label || v
}
