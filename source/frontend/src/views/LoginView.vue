<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const route = useRoute()
const router = useRouter()

const form = ref({ username: '', password: '' })
const error = ref('')
const submitting = ref(false)

async function submit() {
  error.value = ''
  if (!form.value.username || !form.value.password) {
    error.value = '请输入用户名和密码'
    return
  }
  submitting.value = true
  try {
    await auth.login(form.value.username, form.value.password)
    ui.toast(`欢迎回来，${auth.user?.nickname}`, 'success')
    const redirect = (route.query.redirect as string) || '/'
    router.replace(redirect)
  } catch (e: any) {
    error.value = e.message || '登录失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-[calc(100vh-14rem)] flex items-center justify-center px-4 py-10">
    <div class="w-full max-w-sm">
      <div class="text-center mb-6">
        <img src="/logo.png" alt="FS OJ" class="w-16 h-16 mx-auto object-contain" />
        <h1 class="mt-3 text-[18px] font-bold text-ink-900">登录 FS OJ</h1>
      </div>

      <form class="card card-pad space-y-4" @submit.prevent="submit">
        <div>
          <label class="label">用户名</label>
          <input v-model="form.username" class="input w-full" placeholder="请输入用户名" autocomplete="username" />
        </div>
        <div>
          <label class="label">密码</label>
          <input
            v-model="form.password"
            type="password"
            class="input w-full"
            placeholder="请输入密码"
            autocomplete="current-password"
            @keyup.enter="submit"
          />
        </div>
        <p v-if="error" class="text-[12px] text-rose-600 bg-rose-50 border border-rose-200 rounded-[4px] px-3 py-2">{{ error }}</p>
        <button type="submit" class="btn btn-primary w-full" :disabled="submitting">
          {{ submitting ? '登录中…' : '登录' }}
        </button>
        <div class="flex items-center justify-between text-xs text-ink-400">
          <router-link to="/forgot" class="text-brand-600 hover:underline">忘记密码？</router-link>
          <span>还没有账号？<router-link to="/register" class="text-brand-600 hover:underline">立即注册</router-link></span>
        </div>
      </form>

    </div>
  </div>
</template>
