import { get } from './http'

export interface PublicAdmin {
  id: number
  username: string
  nickname: string
  avatarUrl?: string
}

export const siteApi = {
  admins: () => get<PublicAdmin[]>('/admins')
}
