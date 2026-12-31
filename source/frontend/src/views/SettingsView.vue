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
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'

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
  <div class="page-wrap">
    <PageHeader title="账号设置" />

    <div class="bento">
      <!-- 主色调 -->
      <SectionCard title="外观 · 主色调" icon="trending" span="col-span-12 lg:col-span-4">
        <template #extra>
          <button class="link text-[12px]" @click="resetPrimary">恢复默认</button>
        </template>
        <div class="flex flex-wrap items-center gap-2.5">
          <button
            v-for="c in PRESET_COLORS"
            :key="c.hex"
            class="relative h-9 w-9 rounded-full border transition-all duration-200 ease-swift hover:-translate-y-0.5 hover:shadow-card"
            :class="
              primary.toLowerCase() === c.hex.toLowerCase()
                ? 'border-transparent ring-2 ring-offset-2 ring-brand-400'
                : 'border-ink-200 hover:scale-105'
            "
            :style="{ backgroundColor: c.hex }"
            :title="c.name"
            @click="pickPrimary(c.hex)"
          >
            <span class="sr-only">{{ c.name }}</span>
          </button>

          <label class="flex cursor-pointer items-center gap-2 pl-1 text-[12px] text-ink-500">
            <input
              type="color"
              :value="primary"
              class="h-9 w-9 cursor-pointer rounded-full border border-ink-200 bg-white p-0"
              @input="pickPrimary(($event.target as HTMLInputElement).value)"
            />
            自定义
          </label>
        </div>
        <p class="num mt-3 text-[12px] text-ink-400">{{ primary }}</p>
      </SectionCard>

      <!-- 背景图 -->
      <SectionCard title="外观 · 背景图" icon="image" span="col-span-12 lg:col-span-8">
        <template #extra>
          <button v-if="background" class="text-[12px] text-rose-600 hover:underline" @click="commitBackground(null)">
            清除背景
          </button>
        </template>
        <div
          v-if="background"
          class="h-28 rounded-2xl border border-ink-200 bg-cover bg-center"
          :style="{ backgroundImage: `url(${background})` }"
        ></div>
        <div
          v-else
          class="grid h-28 place-items-center rounded-2xl border border-dashed border-ink-200 text-[12px] text-ink-400"
        >
          还没有背景图
        </div>

        <div class="mt-3 flex flex-wrap items-center gap-2">
          <input v-model="bgUrl" class="input min-w-[220px] flex-1" placeholder="粘贴图片地址，例如 https://.../bg.jpg" />
          <button class="btn btn-ghost btn-sm" @click="applyBgUrl">使用该地址</button>
          <label class="btn btn-primary btn-sm cursor-pointer">
            {{ bgBusy ? '处理中…' : '上传本地图片' }}
            <input type="file" accept="image/*" class="hidden" @change="onBgFile" />
          </label>
        </div>
      </SectionCard>

      <!-- 头像 -->
      <SectionCard title="头像" icon="user" span="col-span-12 lg:col-span-4">
        <div class="flex items-center gap-4">
          <span class="h-16 w-16 shrink-0 overflow-hidden rounded-full bg-brand-600 text-white grid place-items-center text-xl">
            <img v-if="auth.user?.avatarUrl" :src="assetUrl(auth.user.avatarUrl)" alt="头像" class="h-full w-full object-cover" />
            <template v-else>{{ (auth.user?.nickname || 'U').slice(0, 1) }}</template>
          </span>
          <div class="space-y-1.5">
            <label class="btn btn-ghost btn-sm cursor-pointer">
              {{ avatarBusy ? '上传中…' : '选择图片' }}
              <input
                type="file"
                accept="image/png,image/jpeg,image/webp,image/gif"
                class="hidden"
                :disabled="avatarBusy"
                @change="onAvatar"
              />
            </label>
            <p class="text-[12px] text-ink-400">jpg / png / webp / gif，≤ 2 MB</p>
          </div>
        </div>
      </SectionCard>

      <!-- 个人资料 -->
      <SectionCard title="个人资料" icon="edit" span="col-span-12 lg:col-span-8">
        <div class="space-y-3">
          <div>
            <label class="label">用户名</label>
            <input v-model="profile.nickname" class="input w-full" placeholder="别人看到的名字，随时可以改" />
            <p class="mt-1.5 text-[12px] text-ink-400">
              登录账号 <span class="num text-ink-500">{{ auth.user?.username }}</span> 不可改。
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
      </SectionCard>

      <!-- 修改密码 -->
      <SectionCard title="修改密码" icon="key" span="col-span-12 lg:col-span-4">
        <div class="space-y-3">
          <div>
            <label class="label">当前密码</label>
            <input v-model="password.oldPassword" type="password" class="input w-full" />
          </div>
          <div>
            <label class="label">新密码</label>
            <input v-model="password.newPassword" type="password" class="input w-full" />
          </div>
          <div>
            <label class="label">确认新密码</label>
            <input v-model="password.confirm" type="password" class="input w-full" />
          </div>
          <div class="flex justify-end">
            <button class="btn btn-ghost btn-sm" :disabled="savingPassword" @click="savePassword">
              {{ savingPassword ? '提交中…' : '修改密码' }}
            </button>
          </div>
        </div>
      </SectionCard>

      <!-- 安全问题 -->
      <SectionCard title="安全问题（找回密码用）" icon="shield" span="col-span-12 lg:col-span-8">
        <template #extra>
          <span v-if="security.hasAnswer" class="badge badge-green">已设置</span>
          <span v-else class="badge badge-amber">未设置</span>
        </template>
        <div class="space-y-3">
          <div>
            <label class="label">问题</label>
            <input
              v-model="security.question"
              class="input w-full"
              list="security-presets"
              placeholder="例如：我小学同桌叫什么名字？"
            />
            <datalist id="security-presets">
              <option v-for="q in QUESTION_PRESETS" :key="q" :value="q" />
            </datalist>
          </div>
          <div>
            <label class="label">答案（不区分大小写，别写太容易被猜到）</label>
            <input
              v-model="security.answer"
              class="input w-full"
              :placeholder="security.hasAnswer ? '重新填一次答案才能覆盖旧答案' : '2-60 个字'"
            />
          </div>
          <div class="flex justify-end">
            <button class="btn btn-ghost btn-sm" :disabled="savingSecurity" @click="saveSecurity">
              {{ savingSecurity ? '保存中…' : security.hasAnswer ? '更新安全问题' : '保存安全问题' }}
            </button>
          </div>
        </div>
      </SectionCard>
    </div>
  </div>
</template>
