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
  <div class="relative min-h-[calc(100vh-14rem)] flex items-center justify-center px-4 py-10 overflow-hidden">
    <!-- 背景：浅蓝光晕 + 淡点阵 -->
    <div class="pointer-events-none absolute inset-0" aria-hidden="true">
      <div class="absolute -top-28 left-1/2 h-72 w-[560px] -translate-x-1/2 rounded-full bg-brand-100/50 blur-3xl"></div>
      <div
        class="absolute inset-0"
        style="background-image: radial-gradient(rgb(var(--brand-500) / 0.1) 1px, transparent 1px); background-size: 18px 18px"
      ></div>
    </div>

    <div class="relative w-full max-w-[400px]">
      <div class="mb-5 text-center">
        <img src="/logo.png" alt="FS OJ" class="mx-auto h-14 w-14 object-contain" />
        <h1 class="mt-3 text-[20px] font-bold tracking-[-0.015em] text-ink-900">登录 FS OJ</h1>
      </div>

      <form
        class="space-y-4 rounded-2xl border border-ink-200 bg-white/95 p-6 shadow-card backdrop-blur-[12px]"
        @submit.prevent="submit"
      >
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

        <p
          v-if="error"
          class="rounded-xl border border-rose-100 bg-rose-50 px-3.5 py-2 text-[12px] leading-5 text-rose-700"
        >
          {{ error }}
        </p>

        <button type="submit" class="btn btn-primary btn-block" :disabled="submitting">
          {{ submitting ? '登录中…' : '登录' }}
        </button>

        <div class="flex items-center justify-between text-[12px] text-ink-500">
          <router-link to="/forgot" class="link">忘记密码？</router-link>
          <span>
            还没有账号？
            <router-link to="/register" class="link">立即注册</router-link>
          </span>
        </div>
      </form>
    </div>
  </div>
</template>
