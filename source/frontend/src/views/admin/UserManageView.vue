<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import Pagination from '@/components/common/Pagination.vue'
import { fmtDate, formatUid } from '@/utils/format'
import { useAuthStore } from '@/stores/auth'
import { useUiStore } from '@/stores/ui'
import type { User } from '@/types'

const auth = useAuthStore()
const ui = useUiStore()

const list = ref<User[]>([])
const total = ref(0)
const loading = ref(true)
const keyword = ref('')
const page = ref(1)
const pageSize = 20

async function load() {
  loading.value = true
  try {
    const res = await adminApi.users({ keyword: keyword.value || undefined, page: page.value, pageSize })
    list.value = res.list
    total.value = res.total
  } finally {
    loading.value = false
  }
}

async function toggleBan(u: User) {
  if (u.id === auth.user?.id) return ui.toast('不能封禁自己', 'error')
  await adminApi.banUser(u.id, !u.isBanned)
  u.isBanned = !u.isBanned
  ui.toast(u.isBanned ? '已封禁' : '已解封', 'success')
}

// 棕名：学术不端核实的标记，名字后面挂「作弊者」牌子；管理员可撤销
async function toggleCheat(u: any) {
  const on = !u.cheatMark
  const tip = on
    ? `给 ${u.nickname || u.username} 打上「作弊者」标记？\n说明：仅用于学术不端被核实的情况，会在他的用户名旁显示标记并通知本人。`
    : `撤销 ${u.nickname || u.username} 的棕名标记？`
  if (!window.confirm(tip)) return
  try {
    await adminApi.setCheatMark(u.id, on)
    u.cheatMark = on
    ui.toast(on ? '已标记为作弊者' : '已撤销棕名', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

async function changeRole(u: User) {
  if (!auth.user?.isSuper) return ui.toast('只有超级账号能设置管理员', 'error')
  if (u.isSuper) return ui.toast('超级账号的角色不能改', 'error')
  const next = u.role === 'admin' ? 'user' : 'admin'
  if (u.id === auth.user?.id) return ui.toast('不能修改自己的角色', 'error')
  try {
    await adminApi.setRole(u.id, next)
    u.role = next
    ui.toast(next === 'admin' ? '已设为管理员' : '已取消管理员', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

// 只发一次性重置码，密码由对方在「忘记密码」页自己设置
const resetInfo = ref<{ username: string; code: string; minutes: number } | null>(null)
const copied = ref(false)

async function makeResetCode(u: User) {
  const res: any = await adminApi.resetCode(u.id)
  resetInfo.value = { username: res.username, code: res.code, minutes: res.minutes || 30 }
  copied.value = false
}

async function copyCode() {
  if (!resetInfo.value) return
  const text = resetInfo.value.code
  try {
    await navigator.clipboard.writeText(text)
  } catch {
    const el = document.createElement('textarea')
    el.value = text
    document.body.appendChild(el)
    el.select()
    document.execCommand('copy')
    el.remove()
  }
  copied.value = true
  ui.toast('重置码已复制', 'success')
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h2 class="text-base font-medium text-slate-900">用户管理</h2>
        <p class="text-xs text-slate-400 mt-1">共 {{ total }} 个账号</p>
      </div>
      <div class="flex items-center gap-2">
        <input v-model="keyword" class="input w-56" placeholder="用户名 / 昵称 / UID（如 000002）" @keyup.enter="(page = 1), load()" />
        <button class="btn btn-ghost btn-sm" @click="(page = 1), load()">搜索</button>
      </div>
    </div>

    <div class="card overflow-hidden">
      <table class="table-base">
        <thead>
          <tr>
            <th class="w-20">UID</th>
            <th class="w-40">用户名</th>
            <th class="whitespace-nowrap">昵称</th>
            <th class="w-24">角色</th>
            <th class="w-24 text-center">通过</th>
            <th class="w-24 text-center">提交</th>
            <th class="w-32">状态</th>
            <th class="w-40">注册时间</th>
            <th class="w-64 text-right">操作</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="u in list" :key="u.id">
            <td class="font-mono text-xs text-slate-400">{{ formatUid(u.id) }}</td>
            <td class="text-sm">
              <router-link :to="`/u/${u.username}`" class="text-slate-700 hover:text-brand-700 hover:underline">{{ u.username }}</router-link>
            </td>
            <td class="text-sm text-slate-600 whitespace-nowrap">{{ u.nickname }}</td>
            <td class="whitespace-nowrap">
              <span class="chip" :class="u.role === 'admin' ? '!bg-violet-50 !text-violet-600' : ''">
                {{ u.role === 'admin' ? '管理员' : '普通用户' }}
              </span>
              <span v-if="u.isSuper" class="chip !bg-amber-50 !text-amber-700 !text-[10px] ml-1">超级</span>
              <span v-if="(u as any).cheatMark" class="chip !bg-amber-800 !text-white !text-[10px] ml-1">作弊者</span>
            </td>
            <td class="text-center text-xs font-mono">{{ u.solvedCount }}</td>
            <td class="text-center text-xs font-mono">{{ u.submitCount }}</td>
            <td>
              <span class="text-xs" :class="u.isBanned ? 'text-rose-600' : 'text-emerald-600'">{{ u.isBanned ? '已封禁' : '正常' }}</span>
            </td>
            <td class="text-xs text-slate-400">{{ fmtDate(u.createdAt) }}</td>
            <td class="text-right">
              <div class="inline-flex gap-1 whitespace-nowrap">
                <!-- 角色变更只有超级账号能做：普通管理员连按钮都不显示 -->
                <template v-if="auth.user?.isSuper">
                  <span v-if="u.isSuper" class="btn btn-ghost btn-sm !h-7 !px-2 opacity-40 cursor-not-allowed" title="超级账号不能改">
                    超级账号
                  </span>
                  <button v-else class="btn btn-ghost btn-sm !h-7 !px-2" @click="changeRole(u)">
                    {{ u.role === 'admin' ? '降为普通' : '设为管理' }}
                  </button>
                </template>
                <button class="btn btn-ghost btn-sm !h-7 !px-2" @click="makeResetCode(u)">生成重置码</button>
                <button
                  v-if="(u as any).cheatMark"
                  class="btn btn-ghost btn-sm !h-7 !px-2"
                  @click="toggleCheat(u)"
                >撤销棕名</button>
                <button
                  v-else
                  class="btn btn-ghost btn-sm !h-7 !px-2 text-amber-700"
                  @click="toggleCheat(u)"
                >标记作弊</button>
                <button class="btn btn-danger btn-sm !h-7 !px-2" @click="toggleBan(u)">{{ u.isBanned ? '解封' : '封禁' }}</button>
              </div>
            </td>
          </tr>
          <tr v-if="!loading && !list.length"><td colspan="10" class="text-center text-sm text-slate-400 py-10">没有用户</td></tr>
          <tr v-if="loading"><td colspan="10" class="text-center text-sm text-slate-400 py-10">加载中…</td></tr>
        </tbody>
      </table>
    </div>

    <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => ((page = p), load())" />

    <!-- 重置码弹窗：管理员只经手码，密码由对方自己设置 -->
    <div v-if="resetInfo" class="fixed inset-0 z-50 bg-black/30 grid place-items-center px-4 py-6 overflow-y-auto" @click.self="resetInfo = null">
      <div class="w-full max-w-sm rounded-xl bg-white shadow-xl p-5 space-y-4">
        <div>
          <h3 class="text-sm font-medium text-slate-900">给 {{ resetInfo.username }} 的重置码</h3>
          <p class="mt-1 text-[11.5px] text-slate-400">
            {{ resetInfo.minutes }} 分钟内有效、只能用一次。发给他之后，他自己在「忘记密码 → 用重置码」里设置新密码，你不会看到新密码。
          </p>
        </div>
        <div class="flex items-center gap-2">
          <code class="flex-1 text-center text-lg font-mono tracking-[0.15em] py-2.5 rounded-lg bg-slate-50 border border-slate-200 text-slate-800">
            {{ resetInfo.code }}
          </code>
          <button class="btn btn-ghost btn-sm !h-10" @click="copyCode">{{ copied ? '已复制' : '复制' }}</button>
        </div>
        <div class="flex justify-end">
          <button class="btn btn-primary btn-sm" @click="resetInfo = null">知道了</button>
        </div>
      </div>
    </div>
  </div>
</template>
