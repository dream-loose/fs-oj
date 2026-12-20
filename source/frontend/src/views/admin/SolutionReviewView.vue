<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import MarkdownView from '@/components/common/MarkdownView.vue'
import { discussionApi } from '@/api/discussion'
import { useUiStore } from '@/stores/ui'
import type { Discussion } from '@/types'
import { fmtDate, fromNow } from '@/utils/format'

const ui = useUiStore()

const status = ref<'pending' | 'approved' | 'rejected' | 'all'>('pending')
const keyword = ref('')
const list = ref<Discussion[]>([])
const total = ref(0)
const page = ref(1)
const loading = ref(false)
const current = ref<Discussion | null>(null)
const note = ref('')
const acting = ref(false)

const tabs: { value: typeof status.value; label: string }[] = [
  { value: 'pending', label: '待审核' },
  { value: 'approved', label: '已通过' },
  { value: 'rejected', label: '已驳回' },
  { value: 'all', label: '全部' }
]

const emptyText = computed(() => {
  if (status.value === 'pending') return '没有待审的题解，队列是空的'
  if (status.value === 'approved') return '还没有通过审核的题解'
  if (status.value === 'rejected') return '没有被驳回的题解'
  return '还没有题解'
})

async function load() {
  loading.value = true
  try {
    const res = await adminApi.solutions({
      status: status.value,
      keyword: keyword.value.trim() || undefined,
      page: page.value,
      pageSize: 20
    })
    list.value = res.list
    total.value = res.total
    if (!current.value || !res.list.some((x) => x.id === current.value!.id)) {
      current.value = res.list[0] || null
    }
    note.value = ''
  } catch (e: any) {
    ui.toast(e?.message || '加载题解失败', 'error')
  } finally {
    loading.value = false
  }
}

function switchTab(v: typeof status.value) {
  status.value = v
  page.value = 1
  current.value = null
  load()
}

function pick(d: Discussion) {
  current.value = d
  note.value = d.reviewNote || ''
}

async function review(action: 'approve' | 'reject') {
  if (!current.value) return
  if (action === 'reject' && !note.value.trim()) {
    ui.toast('驳回最好写一句理由，作者才知道怎么改', 'error')
    return
  }
  acting.value = true
  try {
    await adminApi.reviewSolution(current.value.id, { action, note: note.value.trim() })
    ui.toast(action === 'approve' ? '已通过，作者会收到通知' : '已驳回，理由已发给作者', 'success')
    current.value = null
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  } finally {
    acting.value = false
  }
}

// 管理员可以直接删掉一篇题解（含已通过的），通过过的会退回 +8 社区贡献
async function removeCurrent() {
  if (!current.value) return
  const d = current.value
  const tip = `删除题解《${d.title}》？\n评论、点赞一起删，删了找不回来。${
    d.status === 'approved' ? '\n它已通过审核并加过社区贡献 8 分，删除会把这 8 分退回。' : ''
  }`
  if (!window.confirm(tip)) return
  acting.value = true
  try {
    await discussionApi.remove(d.id)
    ui.toast('题解已删除', 'success')
    current.value = null
    await load()
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div>
        <h2 class="text-base font-medium text-ink-900">题解审核</h2>
        <p class="text-xs text-ink-400 mt-1">
          选手提交的题解先在这里排队，通过后才会出现在题目页；驳回会自动把理由发给作者
        </p>
      </div>
      <div class="flex items-center gap-2">
        <input
          v-model="keyword"
          class="input w-56"
          placeholder="搜标题或正文"
          @keyup.enter="page = 1; load()"
        />
        <button class="btn btn-ghost btn-sm" @click="page = 1; load()">搜索</button>
      </div>
    </div>

    <div class="flex items-center gap-1.5">
      <button
        v-for="t in tabs"
        :key="t.value"
        class="btn btn-sm"
        :class="status === t.value ? 'btn-primary' : 'btn-ghost'"
        @click="switchTab(t.value)"
      >{{ t.label }}</button>
      <span class="text-[11.5px] text-ink-400 ml-1">共 {{ total }} 篇</span>
    </div>

    <div class="grid lg:grid-cols-[340px_minmax(0,1fr)] gap-4 items-start">
      <div class="card overflow-hidden">
        <div v-if="loading" class="p-8 text-center text-[13px] text-ink-400">加载中…</div>
        <ul v-else-if="list.length" class="divide-y divide-ink-50 max-h-[640px] overflow-y-auto">
          <li v-for="d in list" :key="d.id">
            <button
              class="w-full text-left px-3.5 py-3 hover:bg-ink-50/70 transition-colors"
              :class="current?.id === d.id ? 'bg-brand-50/60' : ''"
              @click="pick(d)"
            >
              <div class="flex items-center gap-1.5">
                <span v-if="d.problemDisplayId" class="font-mono text-[11px] text-ink-400">{{ d.problemDisplayId }}</span>
                <span
                  v-if="d.status && d.status !== 'approved'"
                  class="chip !text-[10px] !py-0 !px-1.5"
                  :class="d.status === 'pending' ? '!bg-amber-50 !text-amber-700' : '!bg-rose-50 !text-rose-600'"
                >{{ d.status === 'pending' ? '待审' : '驳回' }}</span>
              </div>
              <p class="text-[12.5px] text-ink-800 mt-0.5 line-clamp-2">{{ d.title }}</p>
              <p class="text-[11px] text-ink-400 mt-1">{{ d.authorName }} · {{ fromNow(d.createdAt) }}</p>
            </button>
          </li>
        </ul>
        <p v-else class="p-10 text-center text-[13px] text-ink-400">{{ emptyText }}</p>
      </div>

      <div v-if="current" class="card overflow-hidden">
        <div class="px-4 py-3 border-b border-ink-100 flex flex-wrap items-center gap-2">
          <div class="min-w-0 flex-1">
            <h3 class="text-[14px] font-medium text-ink-900 truncate">{{ current.title }}</h3>
            <p class="text-[11.5px] text-ink-400 mt-0.5">
              {{ current.authorName }} · {{ fmtDate(current.createdAt) }}
              <router-link
                v-if="current.problemDisplayId"
                :to="`/problems/${current.problemDisplayId}`"
                class="ml-1 text-brand-700 hover:underline"
              >{{ current.problemDisplayId }}</router-link>
            </p>
          </div>
          <router-link :to="`/discuss/${current.id}`" class="btn btn-ghost btn-sm">在新页打开</router-link>
        </div>

        <div class="p-5 max-h-[420px] overflow-y-auto">
          <MarkdownView :content="current.content" />
        </div>

        <div class="px-4 py-3 border-t border-ink-100 space-y-2">
          <input v-model="note" class="input w-full" placeholder="驳回理由（驳回时必填，会随通知发给作者）" />
          <div class="flex items-center justify-end gap-2">
            <span class="text-[11px] text-ink-400 mr-auto">通过后这篇题解立刻对所有人可见</span>
            <button class="btn btn-ghost btn-sm text-rose-600 hover:bg-rose-50" :disabled="acting" @click="removeCurrent">删除</button>
            <button class="btn btn-ghost btn-sm" :disabled="acting" @click="review('reject')">驳回</button>
            <button class="btn btn-primary btn-sm" :disabled="acting" @click="review('approve')">通过</button>
          </div>
        </div>
      </div>

      <div v-else class="card p-12 text-center text-[13px] text-ink-400">
        左边选一篇题解，这里显示正文和审核按钮
      </div>
    </div>
  </div>
</template>
