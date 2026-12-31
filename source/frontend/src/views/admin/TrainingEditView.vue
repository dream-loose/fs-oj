<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminTrainingApi, trainingApi } from '@/api/training'
import { teamApi } from '@/api/team'
import { problemApi } from '@/api/problem'
import { useUiStore } from '@/stores/ui'
import { useDragSort } from '@/composables/useDragSort'
import type { Problem } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()

const id = computed(() => String(route.params.id || ''))
// 团队私有题单：/teams/:teamId/training/:id
const teamId = route.params.teamId ? String(route.params.teamId) : ''
const inTeam = !!teamId
const loading = ref(true)
const saving = ref(false)

const form = ref({ slug: '', title: '', intro: '', accent: '#0f8a58', sort: 0, isPublic: true })
// 已选题目（顺序即做题顺序）
const picked = ref<{ problemId: number; displayId: string; title: string; difficulty: number; note: string }[]>([])

const keyword = ref('')
const pool = ref<Problem[]>([])
const searching = ref(false)

async function load() {
  loading.value = true
  try {
    const lists = inTeam ? await teamApi.training(teamId) : await adminTrainingApi.list()
    const t = lists.find((x) => String(x.id) === id.value)
    if (!t) {
      ui.toast('题单不存在', 'error')
      router.replace(inTeam ? `/teams/${teamId}?tab=training` : '/admin/training')
      return
    }
    form.value = { slug: t.slug, title: t.title, intro: t.intro, accent: t.accent, sort: t.sort, isPublic: t.isPublic }
    // 详情接口对 admin 也返回隐藏题单
    const detail = await trainingApi.detail(t.slug)
    picked.value = detail.items.map((it) => ({
      problemId: it.problemId,
      displayId: it.displayId,
      title: it.title,
      difficulty: it.difficulty,
      note: it.note
    }))
  } finally {
    loading.value = false
  }
}

async function search() {
  const q = keyword.value.trim()
  searching.value = true
  try {
    const res = await problemApi.list({ keyword: q, pageSize: 30 })
    const have = new Set(picked.value.map((p) => p.problemId))
    pool.value = res.list.filter((p) => !have.has(p.id))
  } finally {
    searching.value = false
  }
}

function add(p: Problem) {
  if (picked.value.some((x) => x.problemId === p.id)) return
  picked.value.push({ problemId: p.id, displayId: p.displayId, title: p.title, difficulty: p.difficulty, note: '' })
  pool.value = pool.value.filter((x) => x.id !== p.id)
}

function addFromPoolRow(p: Problem) {
  add(p)
}

function removeAt(i: number) {
  picked.value.splice(i, 1)
}

// 长按左侧三条杠拖动排序，顺序在点「保存」时一起提交
const { dragIndex, down: onHandleDown } = useDragSort(picked, {
  onCommit: () => {
    ui.toast('顺序已调整，记得点保存', 'success')
  }
})

async function save() {
  if (!form.value.title.trim()) return ui.toast('标题不能为空', 'error')
  saving.value = true
  try {
    const items = picked.value.map((p) => ({ problemId: p.problemId, note: p.note }))
    if (inTeam) {
      await teamApi.updateTraining(teamId, id.value, { ...form.value, title: form.value.title.trim() })
      await teamApi.trainingItems(teamId, id.value, items)
      ui.toast('已保存', 'success')
      router.push(`/teams/${teamId}?tab=training`)
      return
    }
    await adminTrainingApi.update(id.value, { ...form.value, title: form.value.title.trim() })
    await adminTrainingApi.saveItems(id.value, items)
    ui.toast('已保存', 'success')
    router.push('/admin/training')
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  await load()
  search()
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center gap-1.5 text-[12px] text-ink-400">
      <router-link :to="inTeam ? `/teams/${teamId}?tab=training` : '/admin/training'" class="hover:text-brand-700">
        {{ inTeam ? '团队题单' : '题单管理' }}
      </router-link>
      <span>/</span>
      <span class="text-ink-600">编辑</span>
    </div>

    <PageHeader :title="form.title || '编辑题单'">
      <template #title-extra>
        <span class="chip chip-outline num">共 {{ picked.length }} 题</span>
      </template>
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="router.push(inTeam ? `/teams/${teamId}?tab=training` : '/admin/training')">取消</button>
        <button class="btn btn-primary btn-sm" :disabled="saving || loading" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </button>
      </template>
    </PageHeader>

    <div v-if="loading" class="card p-10 text-center text-[13px] text-ink-400">加载中…</div>

    <template v-else>
      <SectionCard title="题单信息" icon="link">
        <div class="space-y-3">
          <div class="grid sm:grid-cols-2 gap-3">
            <label class="block">
              <span class="label">标题</span>
              <input v-model="form.title" class="input w-full" />
            </label>
            <label v-if="!inTeam" class="block">
              <span class="label">标识（网址）</span>
              <input v-model="form.slug" class="input w-full font-mono" />
            </label>
          </div>
          <label class="block">
            <span class="label">简介</span>
            <input v-model="form.intro" class="input w-full" />
          </label>
          <div class="flex flex-wrap items-center gap-3 pt-1">
            <label class="flex items-center gap-2 text-[12px] text-ink-600">
              颜色
              <input v-model="form.accent" type="color" class="w-9 h-8 rounded-lg border border-ink-200 bg-white cursor-pointer" />
            </label>
            <label class="flex items-center gap-2 text-[12px] text-ink-600">
              排序
              <input v-model.number="form.sort" type="number" class="input !h-8 w-16" />
            </label>
            <label class="flex items-center gap-2 text-[12px] text-ink-600">
              <input v-model="form.isPublic" type="checkbox" class="accent-brand-600" /> 公开可见
            </label>
          </div>
        </div>
      </SectionCard>

      <div class="grid lg:grid-cols-[minmax(0,1fr)_320px] gap-4 items-start">
        <div class="card overflow-hidden">
          <div class="panel-head">
            <span class="panel-title">题目顺序</span>
            <span class="text-[12px] text-ink-400">从上到下就是第 1、2、3… 题，按住左侧三横拖动排序</span>
          </div>
          <div class="table-wrap">
            <table class="table-base">
              <thead>
                <tr>
                  <th class="!w-20 text-center">顺序</th>
                  <th>题目</th>
                  <th class="!w-56">备注（可选）</th>
                  <th class="!w-16 text-right">删</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(p, i) in picked"
                  :key="p.problemId"
                  data-drag-row
                  :class="dragIndex === i ? 'bg-brand-50/70' : ''"
                >
                  <td class="text-center">
                    <div class="inline-flex items-center gap-1">
                      <span
                        class="inline-flex h-5 w-[18px] cursor-grab touch-none select-none items-center justify-center rounded-lg text-ink-300 hover:bg-ink-100 hover:text-brand-700 active:cursor-grabbing transition-colors"
                        title="按住拖动调整顺序"
                        @pointerdown="onHandleDown($event, i)"
                      >
                        <svg viewBox="0 0 12 12" width="12" height="12" aria-hidden="true">
                          <path d="M2 3.2h8M2 6h8M2 8.8h8" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round" />
                        </svg>
                      </span>
                      <span class="text-[12px] text-ink-400 num w-5">{{ i + 1 }}</span>
                    </div>
                  </td>
                  <td>
                    <router-link :to="`/problems/${p.displayId}`" target="_blank" class="item-title hover:text-brand-700">
                      <span class="text-brand-700 mr-1.5 font-mono text-[12px]">{{ p.displayId }}</span>{{ p.title }}
                    </router-link>
                  </td>
                  <td>
                    <input v-model="p.note" class="input !h-8 w-full text-[12px]" placeholder="如：先想清楚边界" />
                  </td>
                  <td class="text-right">
                    <button class="btn btn-danger btn-sm !h-7 !px-1.5" @click="removeAt(i)">×</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <EmptyState v-if="!picked.length" icon="inbox" title="右边搜题，点 + 加进来" compact />
        </div>

        <div class="card overflow-hidden">
          <div class="panel-head">
            <span class="panel-title">从题库添加</span>
          </div>
          <div class="p-3 border-b border-ink-100">
            <div class="flex gap-2">
              <input
                v-model="keyword"
                class="input !h-8 w-full"
                placeholder="题号 / 标题关键词"
                @keyup.enter="search"
              />
              <button class="btn btn-ghost btn-sm shrink-0" :disabled="searching" @click="search">搜索</button>
            </div>
          </div>
          <ul class="max-h-[460px] overflow-auto divide-y divide-ink-100">
            <li v-for="p in pool" :key="p.id" class="flex items-center gap-2 px-3 py-2 hover:bg-brand-50/50 transition-colors">
              <div class="min-w-0 flex-1">
                <p class="text-[12.5px] text-ink-700 truncate">
                  <span class="font-mono text-[12px] text-brand-700 mr-1">{{ p.displayId }}</span>{{ p.title }}
                </p>
                <p class="text-[12px] text-ink-400 num">难度 {{ p.difficulty }} · 提交 {{ p.submitCount }}</p>
              </div>
              <button class="btn btn-ghost btn-sm !h-6 !px-2 shrink-0" @click="addFromPoolRow(p)">+</button>
            </li>
          </ul>
          <EmptyState v-if="!pool.length" icon="search" title="没有可加的题目了" compact />
        </div>
      </div>
    </template>
  </div>
</template>

