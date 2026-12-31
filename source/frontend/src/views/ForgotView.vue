<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { authApi } from '@/api/auth'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'

// 找回密码：密码永远由用户自己在这里输入，管理员只经手一次性重置码
const auth = useAuthStore()
const ui = useUiStore()
const router = useRouter()

type Mode = 'question' | 'code'
const mode = ref<Mode>('question')
const step = ref<1 | 2 | 3>(1)

const username = ref('')
const answer = ref('')
const code = ref('')
const question = ref('')
const resolvedCode = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const error = ref('')
const busy = ref(false)

const canSubmit = computed(() => !busy.value)

function switchMode(m: Mode) {
  mode.value = m
  step.value = 1
  error.value = ''
  question.value = ''
  resolvedCode.value = ''
  answer.value = ''
  code.value = ''
  newPassword.value = ''
  confirmPassword.value = ''
}

// 第一步：安全问题 → 拉问题；重置码 → 直接进第二步
async function next() {
  error.value = ''
  if (!username.value.trim()) return (error.value = '请先填写用户名')
  if (mode.value === 'code') {
    if (!code.value.trim()) return (error.value = '请填写管理员给你的 8 位重置码')
    step.value = 3
    return
  }
  busy.value = true
  try {
    const res = await authApi.forgotQuestion(username.value.trim())
    question.value = res.question
    step.value = 2
  } catch (e: any) {
    error.value = e.message || '查询失败'
  } finally {
    busy.value = false
  }
}

// 第二步（安全问题）：答对后换重置码，再进第三步
async function verify() {
  error.value = ''
  if (!answer.value.trim()) return (error.value = '请填写答案')
  busy.value = true
  try {
    const res = await authApi.forgotVerify(username.value.trim(), answer.value.trim())
    resolvedCode.value = res.code
    step.value = 3
  } catch (e: any) {
    error.value = e.message || '答案不正确'
  } finally {
    busy.value = false
  }
}

// 最后一步：自己设新密码
async function reset() {
  error.value = ''
  if (newPassword.value.length < 6) return (error.value = '新密码至少 6 位')
  if (newPassword.value !== confirmPassword.value) return (error.value = '两次输入的新密码不一致')
  const useCode = mode.value === 'code' ? code.value.trim() : resolvedCode.value
  busy.value = true
  try {
    await authApi.forgotReset(username.value.trim(), useCode, newPassword.value)
    ui.toast('密码已重设，正在登录…', 'success')
    await auth.login(username.value.trim(), newPassword.value)
    router.replace('/')
  } catch (e: any) {
    error.value = e.message || '重设失败'
  } finally {
    busy.value = false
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

    <div class="relative w-full max-w-[420px]">
      <div class="mb-5 text-center">
        <img src="/logo.png" alt="FS OJ" class="mx-auto h-14 w-14 object-contain" />
        <h1 class="mt-3 text-[20px] font-bold tracking-[-0.015em] text-ink-900">找回密码</h1>
      </div>

      <div class="space-y-4 rounded-2xl border border-ink-200 bg-white/95 p-6 shadow-card backdrop-blur-[12px]">
        <!-- 方式切换 -->
        <div class="seg w-full">
          <button
            class="seg-item flex-1 justify-center"
            :class="{ 'seg-item-active': mode === 'question' }"
            @click="switchMode('question')"
          >
            回答安全问题
          </button>
          <button
            class="seg-item flex-1 justify-center"
            :class="{ 'seg-item-active': mode === 'code' }"
            @click="switchMode('code')"
          >
            用重置码
          </button>
        </div>

        <!-- 用户名 -->
        <div v-if="step === 1">
          <label class="label">用户名</label>
          <input v-model="username" class="input w-full" placeholder="注册时用的用户名" @keyup.enter="next" />
        </div>

        <template v-if="mode === 'question'">
          <div v-if="step === 2" class="space-y-3">
            <div class="rounded-xl border border-brand-100 bg-brand-50/70 px-3.5 py-3">
              <p class="text-[12px] font-medium text-brand-700">安全问题</p>
              <p class="mt-1 text-[13px] leading-6 text-ink-800">{{ question }}</p>
            </div>
            <div>
              <label class="label">你的答案</label>
              <input v-model="answer" class="input w-full" placeholder="不区分大小写" @keyup.enter="verify" />
            </div>
          </div>
        </template>

        <template v-else>
          <div v-if="step === 1">
            <label class="label">8 位重置码</label>
            <input
              v-model="code"
              class="input w-full font-mono tracking-[0.2em] uppercase"
              placeholder="例如 ms cr xe dm"
              maxlength="12"
            />
            <p class="mt-2 text-[12px] leading-5 text-ink-500">找管理员拿一个重置码，30 分钟内有效、只能用一次。</p>
          </div>
        </template>

        <!-- 设置新密码 -->
        <template v-if="step === 3">
          <div class="rounded-xl border border-ok-100 bg-ok-50 px-3.5 py-2.5 text-[12px] text-ok-700">
            {{ mode === 'question' ? '答案验证通过，请设置新密码' : '重置码可用，请设置新密码' }}
          </div>
          <div>
            <label class="label">新密码</label>
            <input v-model="newPassword" type="password" class="input w-full" placeholder="至少 6 位" autocomplete="new-password" />
          </div>
          <div>
            <label class="label">再输一次</label>
            <input
              v-model="confirmPassword"
              type="password"
              class="input w-full"
              placeholder="确认新密码"
              autocomplete="new-password"
              @keyup.enter="reset"
            />
          </div>
        </template>

        <p
          v-if="error"
          class="rounded-xl border border-rose-100 bg-rose-50 px-3.5 py-2 text-[12px] leading-5 text-rose-700"
        >
          {{ error }}
        </p>

        <div class="flex gap-2">
          <button
            v-if="step > 1"
            class="btn btn-ghost flex-1"
            :disabled="busy"
            @click="step = step === 3 ? (mode === 'question' ? 2 : 1) : 1"
          >
            上一步
          </button>
          <button v-if="step === 1" class="btn btn-primary flex-1" :disabled="!canSubmit" @click="next">
            {{ mode === 'code' ? '下一步' : '下一步' }}
          </button>
          <button
            v-else-if="step === 2 && mode === 'question'"
            class="btn btn-primary flex-1"
            :disabled="!canSubmit"
            @click="verify"
          >
            验证答案
          </button>
          <button v-else-if="step === 2 && mode === 'code'" class="btn btn-primary flex-1" :disabled="!canSubmit" @click="step = 3">
            下一步
          </button>
          <button v-else class="btn btn-primary flex-1" :disabled="!canSubmit" @click="reset">
            {{ busy ? '处理中…' : '设置新密码并登录' }}
          </button>
        </div>

        <p class="text-center text-[12px] text-ink-500">
          想起来了？
          <router-link to="/login" class="link">回登录页</router-link>
        </p>
      </div>
    </div>
  </div>
</template>
