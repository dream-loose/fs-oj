import { get, post } from './http'
import type { Ticket } from '@/types'

export interface TicketDraft {
  kind: string
  category: string
  title: string
  content: string
  targetType?: string
  targetLabel?: string
}

/** 工单：用户侧 */
export const ticketApi = {
  mine: (status = '') => get<Ticket[]>('/tickets/mine', status ? { status } : undefined),
  detail: (id: number | string) => get<Ticket>(`/tickets/${id}`),
  create: (payload: TicketDraft) => post<{ id: number; status: string }>('/tickets', payload),
  close: (id: number) => post<boolean>(`/tickets/${id}/close`)
}

/** 工单：管理员侧 */
export const adminTicketApi = {
  list: (params: { status?: string; kind?: string } = {}) =>
    get<{ list: Ticket[]; counts: Record<string, number> }>('/admin/tickets', params),
  claim: (id: number) => post<{ status: string; handlerName: string }>(`/admin/tickets/${id}/claim`),
  handle: (id: number, payload: { status: string; reply: string; creditAction?: string; targetUsername?: string }) =>
    post<{ status: string; creditAction: string }>(`/admin/tickets/${id}/handle`, payload)
}
