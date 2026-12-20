import { get, post, put } from './http'
import type { User } from '@/types'

export const authApi = {
  login: (username: string, password: string) =>
    post<{ token: string; user: User }>('/auth/login', { username, password }),
  register: (payload: { username: string; password: string; email?: string }) =>
    post<{ token: string; user: User }>('/auth/register', payload),
  logout: () => post('/auth/logout'),
  me: () => get<User>('/auth/me'),
  changePassword: (oldPassword: string, newPassword: string) => put('/auth/password', { oldPassword, newPassword }),

  // 找回密码：密码由用户自己设置，管理员只发一次性重置码
  forgotQuestion: (username: string) =>
    get<{ username: string; question: string }>('/auth/forgot/question', { username }),
  forgotVerify: (username: string, answer: string) =>
    post<{ code: string; expiresAt: string }>('/auth/forgot/verify', { username, answer }),
  forgotReset: (username: string, code: string, newPassword: string) =>
    post<{ reset: boolean; token?: string; user?: User }>('/auth/forgot/reset', { username, code, newPassword }),

  // 安全问题（登录后设置）
  getSecurity: () => get<{ question: string; hasAnswer: boolean }>('/users/me/security'),
  setSecurity: (question: string, answer: string) => put<{ question: string; hasAnswer: boolean }>('/users/me/security', { question, answer })
}
