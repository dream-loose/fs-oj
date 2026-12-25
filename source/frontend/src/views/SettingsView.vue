<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { authApi } from '@/api/auth'
import { userApi } from '@/api/user'
import { assetUrl, socialApi } from '@/api/social'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import {
  DEFAULT_PRIMARY,
  PRESET_COLORS,
  applyBackground,
  applyPrimary,
  compressImage,
  loadBackground,
  loadPrimary,
  saveBackground,
  savePrimary
} from '@/utils/theme'

const auth = useAuthStore()
const ui = useUiStore()

const profile = ref({ nickname: '', bio: '', email: '' })
const password = ref({ oldPassword: '', newPassword: '', confirm: '' })
const savingProfile = ref(false)
const savingPassword = ref(false)
const avatarBusy = ref(false)

// 安全问题：忘了密码时靠它自助重设（密码始终由用户自己设置）
const QUESTION_PRESETS = [
  '我最喜欢的科目是什么？',
  '我小学同桌叫什么名字？',
  '我第一台电脑的品牌是什么？',
  '我最常用的一门编程语言是什么？'
]
const security = ref({ question: '', answer: '', hasAnswer: false })
const savingSecurity = ref(false)

async function loadSecurity() {
  try {
    const res = await authApi.getSecurity()
    security.value.question = res.question
    security.value.hasAnswer = res.hasAnswer
  } catch {
    /* 未登录时静默 */
  }
}

async function saveSecurity() {
  if (!security.value.question.trim()) return ui.toast('请先写一个问题', 'error')
  if (!security.value.answer.trim()) return ui.toast('请填写答案', 'error')
  savingSecurity.value = true
  try {
    await authApi.setSecurity(security.value.question.trim(), security.value.answer.trim())
    security.value.hasAnswer = true
    security.value.answer = ''
    ui.toast('安全问题已保存', 'success')
  } catch (e: any) {
    ui.toast(e.message || '保存失败', 'error')
  } finally {
    savingSecurity.value = false
  }
}

async function onAvatar(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  if (file.size > 2 * 1024 * 1024) return ui.toast('头像最多 2 MB', 'error')
  avatarBusy.value = true
  try {
    const res = await socialApi.uploadAvatar(file)
    if (auth.user && res.avatarUrl) auth.user.avatarUrl = res.avatarUrl
    ui.toast('头像已更新', 'success')
  } catch (err: any) {
    ui.toast(err.message || '上传失败', 'error')
  } finally {
    avatarBusy.value = false
    ;(e.target as HTMLInputElement).value = ''
  }
}

// ---- 外观：主题色 + 背景图，存在浏览器本地 ----
const primary = ref(loadPrimary())
const background = ref<string | null>(loadBackground())
const bgUrl = ref('')
const bgBusy = ref(false)

function pickPrimary(hex: string) {
  primary.value = hex
  applyPrimary(hex)
  savePrimary(hex)
}

function resetPrimary() {
  pickPrimary(DEFAULT_PRIMARY)
  ui.toast('已恢复默认主色', 'success')
}

function commitBackground(image: string | null) {
  try {
    saveBackground(image)
    background.value = image
    applyBackground(image)
    ui.toast(image ? '背景已更新' : '背景已清除', 'success')
  } catch (e: any) {
    ui.toast(e.message || '保存失败', 'error')
  }
}

function applyBgUrl() {
  const url = bgUrl.value.trim()
  if (!url) return ui.toast('先填写图片地址', 'error')
  commitBackground(url)
  bgUrl.value = ''
}

async function onBgFile(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0]
  if (!file) return
  bgBusy.value = true
  try {
    const dataUrl = await compressImage(file)
    commitBackground(dataUrl)
  } catch (err: any) {
    ui.toast(err.message || '处理图片失败', 'error')
  } finally {
    bgBusy.value = false
    ;(e.target as HTMLInputElement).value = ''
  }
}

onMounted(async () => {
  await auth.fetchMe(true)
  profile.value = {
    nickname: auth.user?.nickname || '',
    bio: auth.user?.bio || '',
    email: auth.user?.email || ''
  }
  await loadSecurity()
})

async function saveProfile() {
  savingProfile.value = true
  try {
    const user = await userApi.updateMe(profile.value)
    auth.user = user
    ui.toast('资料已更新', 'success')
  } catch (e: any) {
    ui.toast(e.message || '保存失败', 'error')
  } finally {
    savingProfile.value = false
  }
}

async function savePassword() {
  if (password.value.newPassword.length < 6) return ui.toast('新密码至少 6 位', 'error')
  if (password.value.newPassword !== password.value.confirm) return ui.toast('两次输入不一致', 'error')
  savingPassword.value = true
  try {
    await authApi.changePassword(password.value.oldPassword, password.value.newPassword)
    password.value = { oldPassword: '', newPassword: '', confirm: '' }
    ui.toast('密码已修改', 'success')
  } catch (e: any) {
    ui.toast(e.message || '修改失败', 'error')
  } finally {
    savingPassword.value = false
  }
}
</script>

<template>
  <div class="px-4 lg:px-6 py-4 max-w-[820px] space-y-4">
    <h1 class="text-lg font-semibold text-ink-900">账号设置</h1>

    <div class="card card-pad space-y-4">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-medium text-ink-700">外观 · 主色调</h2>
        <button class="text-[12px] text-brand-700 hover:underline" @click="resetPrimary">恢复默认</button>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <button
          v-for="c in PRESET_COLORS"
          :key="c.hex"
          class="group relative w-9 h-9 rounded border transition"
          :class="primary.toLowerCase() === c.hex.toLowerCase() ? 'ring-2 ring-offset-2 ring-ink-300 border-transparent' : 'border-ink-200 hover:scale-105'"
          :style="{ backgroundColor: c.hex }"
          :title="c.name"
          @click="pickPrimary(c.hex)"
        >
          <span class="sr-only">{{ c.name }}</span>
        </button>

        <label class="flex items-center gap-2 pl-2 text-[12px] text-ink-500 cursor-pointer">
          <input type="color" :value="primary" class="w-8 h-8 p-0 border border-ink-200 rounded cursor-pointer bg-white" @input="pickPrimary(($event.target as HTMLInputElement).value)" />
          自定义
        </label>
        <span class="ml-auto text-[12px] text-ink-400 tabular-nums">{{ primary }}</span>
      </div>
      <p class="text-[11.5px] text-ink-400">主色会立刻套用到按钮、链接、侧栏高亮和进度条，刷新后保持。</p>
    </div>

    <div class="card card-pad space-y-3">
      <div class="flex items-center justify-between">
        <h2 class="text-sm font-medium text-ink-700">外观 · 背景图</h2>
        <button v-if="background" class="text-[12px] text-rose-600 hover:underline" @click="commitBackground(null)">清除背景</button>
      </div>

      <div v-if="background" class="h-28 rounded border border-ink-200 bg-cover bg-center" :style="{ backgroundImage: `url(${background})` }"></div>
      <div v-else class="h-28 rounded border border-dashed border-ink-200 grid place-items-center text-[12px] text-ink-400">
        还没有背景图，整页会使用浅灰底色
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <input v-model="bgUrl" class="input flex-1 min-w-[220px]" placeholder="粘贴图片地址，例如 https://.../bg.jpg" />
        <button class="btn btn-ghost btn-sm" @click="applyBgUrl">使用该地址</button>
        <label class="btn btn-primary btn-sm cursor-pointer">
          {{ bgBusy ? '处理中…' : '上传本地图片' }}
          <input type="file" accept="image/*" class="hidden" @change="onBgFile" />
        </label>
      </div>
      <p class="text-[11.5px] text-ink-400">
        上传的图片会自动压到 1920px 宽再存进浏览器本地（不上传服务器）；建议用浅色或低对比度的图，页面会自动加一层浅色蒙版保证文字可读。
      </p>
    </div>

    <div class="card card-pad space-y-4">
      <h2 class="text-sm font-medium text-ink-700">头像</h2>
      <div class="flex items-center gap-4">
        <span class="w-16 h-16 rounded-full bg-brand-600 text-white grid place-items-center text-xl overflow-hidden">
          <img v-if="auth.user?.avatarUrl" :src="assetUrl(auth.user.avatarUrl)" alt="头像" class="w-full h-full object-cover" />
          <template v-else>{{ (auth.user?.nickname || 'U').slice(0, 1) }}</template>
        </span>
        <div class="space-y-1">
          <label class="btn btn-ghost btn-sm cursor-pointer">
            {{ avatarBusy ? '上传中…' : '选择图片' }}
            <input type="file" accept="image/png,image/jpeg,image/webp,image/gif" class="hidden" :disabled="avatarBusy" @change="onAvatar" />
          </label>
          <p class="text-[11.5px] text-ink-400">jpg / png / webp / gif，最多 2 MB，会显示在顶栏、个人主页和讨论区</p>
        </div>
      </div>
    </div>

    <div class="card card-pad space-y-4">
      <h2 class="text-sm font-medium text-ink-700">个人资料</h2>
      <div>
        <label class="label">用户名</label>
        <input v-model="profile.nickname" class="input w-full" placeholder="别人看到的名字，随时可以改" />
        <p class="mt-1 text-[11.5px] text-ink-400">
          登录账号 <span class="font-mono text-ink-500">{{ auth.user?.username }}</span> 不可改。
        </p>
      </div>
      <div>
        <label class="label">邮箱 / 备注</label>
        <input v-model="profile.email" class="input w-full" placeholder="仅本地使用" />
      </div>
      <div>
        <label class="label">个人简介</label>
        <textarea v-model="profile.bio" class="textarea h-24" placeholder="写点什么，会显示在个人主页"></textarea>
      </div>
      <div class="flex justify-end">
        <button class="btn btn-primary btn-sm" :disabled="savingProfile" @click="saveProfile">
          {{ savingProfile ? '保存中…' : '保存资料' }}
        </button>
      </div>
    </div>

    <div class="card card-pad space-y-4">
      <h2 class="text-sm font-medium text-ink-700">修改密码</h2>
      <div>
        <label class="label">当前密码</label>
        <input v-model="password.oldPassword" type="password" class="input w-full" />
      </div>
      <div class="grid sm:grid-cols-2 gap-3">
        <div>
          <label class="label">新密码</label>
          <input v-model="password.newPassword" type="password" class="input w-full" />
        </div>
        <div>
          <label class="label">确认新密码</label>
          <input v-model="password.confirm" type="password" class="input w-full" />
        </div>
      </div>
      <div class="flex justify-end">
        <button class="btn btn-ghost btn-sm" :disabled="savingPassword" @click="savePassword">
          {{ savingPassword ? '提交中…' : '修改密码' }}
        </button>
      </div>
    </div>

    <div class="card card-pad space-y-4">
      <div class="flex items-start justify-between">
        <div>
          <h2 class="text-sm font-medium text-ink-700">安全问题（找回密码用）</h2>
          <p class="mt-1 text-[11.5px] text-ink-400">
            设好之后，忘记密码可以在「忘记密码」页答对问题，自己设置新密码，不用找管理员。
          </p>
        </div>
        <span v-if="security.hasAnswer" class="chip !bg-emerald-50 !text-emerald-600 shrink-0">已设置</span>
        <span v-else class="chip !bg-amber-50 !text-amber-600 shrink-0">未设置</span>
      </div>
      <div>
        <label class="label">问题</label>
        <input v-model="security.question" class="input w-full" list="security-presets" placeholder="例如：我小学同桌叫什么名字？" />
        <datalist id="security-presets">
          <option v-for="q in QUESTION_PRESETS" :key="q" :value="q" />
        </datalist>
      </div>
      <div>
        <label class="label">答案（不区分大小写，别写太容易被猜到）</label>
        <input v-model="security.answer" class="input w-full" :placeholder="security.hasAnswer ? '重新填一次答案才能覆盖旧答案' : '2-60 个字'" />
      </div>
      <div class="flex justify-end">
        <button class="btn btn-ghost btn-sm" :disabled="savingSecurity" @click="saveSecurity">
          {{ savingSecurity ? '保存中…' : security.hasAnswer ? '更新安全问题' : '保存安全问题' }}
        </button>
      </div>
    </div>
  </div>
</template>
