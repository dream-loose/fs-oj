<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import Pagination from '@/components/common/Pagination.vue'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import AppModal from '@/components/common/AppModal.vue'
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
    <PageHeader title="用户管理">
      <template #title-extra>
        <span class="chip chip-outline num">{{ total }} 个账号</span>
      </template>
      <template #actions>
        <input
          v-model="keyword"
          class="input !h-8 w-64"
          placeholder="用户名 / 昵称 / UID（如 000002）"
          @keyup.enter="(page = 1), load()"
        />
        <button class="btn btn-ghost btn-sm" @click="(page = 1), load()">搜索</button>
      </template>
    </PageHeader>

    <div class="card overflow-hidden">
      <DataTable
        :columns="[
          { key: 'id', label: 'UID', width: '96px', mono: true },
          { key: 'username', label: '用户名', width: '160px' },
          { key: 'nickname', label: '昵称' },
          { key: 'role', label: '角色', width: '184px' },
          { key: 'solvedCount', label: '通过', width: '80px', align: 'center', mono: true },
          { key: 'submitCount', label: '提交', width: '80px', align: 'center', mono: true },
          { key: 'status', label: '状态', width: '96px' },
          { key: 'createdAt', label: '注册时间', width: '176px' },
          { key: 'actions', label: '操作', width: '352px', align: 'right' }
        ]"
        :rows="list"
      >
        <template #cell-id="{ row }">
          <span class="font-mono text-[12px] text-ink-400">{{ formatUid(row.id) }}</span>
        </template>
        <template #cell-username="{ row }">
          <router-link :to="`/u/${row.username}`" class="item-title hover:text-brand-700">{{ row.username }}</router-link>
        </template>
        <template #cell-nickname="{ row }">
          <span class="text-[13px] text-ink-600 whitespace-nowrap">{{ row.nickname }}</span>
        </template>
        <template #cell-role="{ row }">
          <span class="badge" :class="row.role === 'admin' ? 'badge-violet' : 'badge-gray'">
            {{ row.role === 'admin' ? '管理员' : '普通用户' }}
          </span>
          <span v-if="row.isSuper" class="badge badge-amber ml-1">超级</span>
          <span v-if="(row as any).cheatMark" class="badge badge-red ml-1">作弊者</span>
        </template>
        <template #cell-solvedCount="{ row }">
          <span class="text-[12px] text-ink-700 num">{{ row.solvedCount }}</span>
        </template>
        <template #cell-submitCount="{ row }">
          <span class="text-[12px] text-ink-700 num">{{ row.submitCount }}</span>
        </template>
        <template #cell-status="{ row }">
          <span class="badge" :class="row.isBanned ? 'badge-red' : 'badge-green'">{{ row.isBanned ? '已封禁' : '正常' }}</span>
        </template>
        <template #cell-createdAt="{ row }">
          <span class="table-time">{{ fmtDate(row.createdAt) }}</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <template v-if="auth.user?.isSuper">
              <span v-if="row.isSuper" class="action-btn opacity-40 cursor-not-allowed" title="超级账号不能改">超级账号</span>
              <button v-else class="action-btn" @click="changeRole(row)">
                {{ row.role === 'admin' ? '降为普通' : '设为管理' }}
              </button>
            </template>
            <button class="action-btn" @click="makeResetCode(row)">生成重置码</button>
            <button v-if="(row as any).cheatMark" class="action-btn" @click="toggleCheat(row)">撤销棕名</button>
            <button v-else class="action-btn !text-amber-700" @click="toggleCheat(row)">标记作弊</button>
            <button class="action-btn action-btn-danger" @click="toggleBan(row)">{{ row.isBanned ? '解封' : '封禁' }}</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="user" title="没有用户" compact />
        </template>
      </DataTable>
    </div>

    <Pagination :page="page" :page-size="pageSize" :total="total" @update:page="(p) => ((page = p), load())" />

    <!-- 重置码弹窗：管理员只经手码，密码由对方自己设置 -->
    <AppModal :open="!!resetInfo" title="重置码" width="420px" @update:open="resetInfo = null">
      <div v-if="resetInfo" class="space-y-4">
        <div>
          <h3 class="text-[14px] font-semibold text-ink-900">给 {{ resetInfo.username }} 的重置码</h3>
          <p class="mt-1 text-[12px] text-ink-500">
            {{ resetInfo.minutes }} 分钟内有效、只能用一次。发给他之后，他自己在「忘记密码 → 用重置码」里设置新密码，你不会看到新密码。
          </p>
        </div>
        <div class="flex items-center gap-2">
          <code class="flex-1 text-center text-[18px] font-mono tracking-[0.15em] py-2.5 rounded-xl bg-ink-50 border border-ink-200 text-ink-800">
            {{ resetInfo.code }}
          </code>
          <button class="btn btn-ghost btn-sm !h-10" @click="copyCode">{{ copied ? '已复制' : '复制' }}</button>
        </div>
      </div>
      <template #footer>
        <button class="btn btn-primary btn-sm" @click="resetInfo = null">知道了</button>
      </template>
    </AppModal>
  </div>
</template>

