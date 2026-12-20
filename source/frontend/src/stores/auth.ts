import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '@/api/auth'
import { TOKEN_KEY } from '@/api/http'
import type { User } from '@/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string>(localStorage.getItem(TOKEN_KEY) || '')
  const user = ref<User | null>(null)
  const loading = ref(false)
  const initialized = ref(false)

  const isLoggedIn = computed(() => !!token.value)
  const isAdmin = computed(() => user.value?.role === 'admin')

  function persist(newToken: string) {
    token.value = newToken
    localStorage.setItem(TOKEN_KEY, newToken)
  }

  function clear() {
    token.value = ''
    user.value = null
    localStorage.removeItem(TOKEN_KEY)
  }

  async function login(username: string, password: string) {
    loading.value = true
    try {
      const res = await authApi.login(username, password)
      persist(res.token)
      user.value = res.user
      return res.user
    } finally {
      loading.value = false
    }
  }

  async function register(payload: { username: string; password: string; email?: string }) {
    loading.value = true
    try {
      const res = await authApi.register(payload)
      persist(res.token)
      user.value = res.user
      return res.user
    } finally {
      loading.value = false
    }
  }

  async function fetchMe(force = false) {
    if (!token.value) {
      initialized.value = true
      return null
    }
    if (user.value && !force) return user.value
    try {
      user.value = await authApi.me()
    } catch {
      clear()
    } finally {
      initialized.value = true
    }
    return user.value
  }

  async function logout() {
    try {
      await authApi.logout()
    } catch {
      /* 本地自用，忽略登出接口错误 */
    }
    clear()
  }

  return { token, user, loading, initialized, isLoggedIn, isAdmin, login, register, fetchMe, logout, clear }
})
