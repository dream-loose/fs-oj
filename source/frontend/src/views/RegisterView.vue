<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()

const form = ref({ username: '', password: '', confirm: '', email: '' })
const error = ref('')
const submitting = ref(false)

async function submit() {
  error.value = ''
  const uname = form.value.username.trim()
  if (!/^[A-Za-z0-9_]{3,20}$/.test(uname)) {
    return (error.value = '用户名需为 3–20 位字母、数字或下划线')
  }
  if (/^[0-9]+$/.test(uname)) {
    return (error.value = '用户名不能全是数字，纯数字是 UID')
  }
  if (form.value.password.length < 6) return (error.value = '密码至少 6 位')
  if (form.value.password !== form.value.confirm) return (error.value = '两次输入的密码不一致')

  submitting.value = true
  try {
    await auth.register({
      username: form.value.username.trim(),
      password: form.value.password,
      email: form.value.email || undefined
    })
    ui.toast('注册成功，已自动登录', 'success')
    router.replace('/problems')
  } catch (e: any) {
    error.value = e.message || '注册失败'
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
        <h1 class="mt-3 text-xl font-semibold text-slate-900">创建账号</h1>
        <p class="mt-1 text-xs text-slate-400">密码使用 bcrypt 加盐哈希后入库</p>
      </div>

      <form class="card card-pad space-y-4" @submit.prevent="submit">
        <div>
          <label class="label">用户名</label>
          <input v-model="form.username" class="input w-full" placeholder="3–20 位字母/数字/下划线，不能纯数字" />
        </div>
        <div>
          <label class="label">昵称 / 邮箱（可选）</label>
          <input v-model="form.email" class="input w-full" placeholder="仅本地使用，可留空" />
        </div>
        <div>
          <label class="label">密码</label>
          <input v-model="form.password" type="password" class="input w-full" placeholder="至少 6 位" />
        </div>
        <div>
          <label class="label">确认密码</label>
          <input v-model="form.confirm" type="password" class="input w-full" placeholder="再输入一次" @keyup.enter="submit" />
        </div>
        <p v-if="error" class="text-xs text-rose-600 bg-rose-50 border border-rose-100 rounded px-3 py-2">{{ error }}</p>
        <button type="submit" class="btn btn-primary w-full" :disabled="submitting">
          {{ submitting ? '注册中…' : '注册并登录' }}
        </button>
        <p class="text-xs text-center text-slate-400">
          已有账号？<router-link to="/login" class="text-brand-600 hover:underline">去登录</router-link>
        </p>
      </form>
    </div>
  </div>
</template>
