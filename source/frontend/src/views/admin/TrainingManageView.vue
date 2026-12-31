<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminTrainingApi } from '@/api/training'
import { useUiStore } from '@/stores/ui'
import type { TrainingList } from '@/types'
import PageHeader from '@/components/common/PageHeader.vue'
import DataTable from '@/components/common/DataTable.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const ui = useUiStore()
const lists = ref<TrainingList[]>([])
const loading = ref(true)
const showNew = ref(false)
const form = ref({ slug: '', title: '', intro: '', accent: '#0f8a58', sort: 0, isPublic: true })
const saving = ref(false)

async function load() {
  loading.value = true
  try {
    lists.value = await adminTrainingApi.list()
  } finally {
    loading.value = false
  }
}

async function create() {
  if (!form.value.slug.trim() || !form.value.title.trim()) return ui.toast('标识和标题都要填', 'error')
  saving.value = true
  try {
    await adminTrainingApi.create({ ...form.value, slug: form.value.slug.trim(), title: form.value.title.trim() })
    ui.toast('题单已建好，接着加题目', 'success')
    showNew.value = false
    form.value = { slug: '', title: '', intro: '', accent: '#0f8a58', sort: lists.value.length + 1, isPublic: true }
    load()
  } catch (e: any) {
    ui.toast(e?.message || '创建失败', 'error')
  } finally {
    saving.value = false
  }
}

async function togglePublic(t: TrainingList) {
  await adminTrainingApi.update(t.id, { slug: t.slug, title: t.title, intro: t.intro, sort: t.sort, isPublic: !t.isPublic })
  t.isPublic = !t.isPublic
  ui.toast(t.isPublic ? '已公开' : '已隐藏', 'success')
}

async function remove(t: TrainingList) {
  if (!window.confirm(`删除题单「${t.title}」？题目本身不会被删。`)) return
  await adminTrainingApi.remove(t.id)
  ui.toast('已删除', 'success')
  load()
}

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <PageHeader title="题单管理">
      <template #title-extra>
        <span class="chip chip-outline num">{{ lists.length }} 个题单</span>
      </template>
      <template #actions>
        <button class="btn btn-primary btn-sm" @click="showNew = !showNew">{{ showNew ? '收起' : '新建题单' }}</button>
      </template>
    </PageHeader>

    <SectionCard v-if="showNew" title="新建题单" icon="plus">
      <div class="space-y-3">
        <div class="grid sm:grid-cols-2 gap-3">
          <label class="block">
            <span class="label">标题</span>
            <input v-model="form.title" class="input w-full" placeholder="如：二分与双指针" />
          </label>
          <label class="block">
            <span class="label">标识（网址里用，只能小写字母数字 - _）</span>
            <input v-model="form.slug" class="input w-full font-mono" placeholder="binary-search" />
          </label>
        </div>
        <label class="block">
          <span class="label">简介</span>
          <input v-model="form.intro" class="input w-full" placeholder="一句话说明这个题单练什么" />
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
          <button class="btn btn-primary btn-sm ml-auto" :disabled="saving" @click="create">创建</button>
        </div>
      </div>
    </SectionCard>

    <div class="card overflow-hidden">
      <DataTable
        :columns="[
          { key: 'sort', label: '排序', width: '80px', mono: true },
          { key: 'title', label: '题单' },
          { key: 'slug', label: '标识', width: '168px', mono: true },
          { key: 'total', label: '题数', width: '88px', align: 'center', mono: true },
          { key: 'status', label: '状态', width: '160px' },
          { key: 'actions', label: '操作', width: '168px', align: 'right' }
        ]"
        :rows="lists"
      >
        <template #cell-sort="{ row }">
          <span class="font-mono text-[12px] text-ink-400">{{ row.sort }}</span>
        </template>
        <template #cell-title="{ row }">
          <div class="flex items-center gap-2">
            <span class="w-1.5 h-4 rounded-full shrink-0" :style="{ backgroundColor: row.accent }"></span>
            <span class="item-title truncate">{{ row.title }}</span>
          </div>
          <p class="mt-0.5 text-[12px] text-ink-400 truncate max-w-[420px] pl-3.5">{{ row.intro }}</p>
        </template>
        <template #cell-slug="{ row }">
          <span class="font-mono text-[12px] text-ink-500">{{ row.slug }}</span>
        </template>
        <template #cell-total="{ row }">
          <span class="text-[12px] text-ink-600 num">{{ row.total }}</span>
        </template>
        <template #cell-status="{ row }">
          <button
            class="chip cursor-pointer transition-colors"
            :class="row.isPublic ? '!bg-brand-50 !text-brand-700' : '!bg-ink-100 !text-ink-500'"
            @click="togglePublic(row)"
          >{{ row.isPublic ? '公开' : '隐藏' }}</button>
          <span v-if="row.ownerTeamId" class="chip !bg-sky-50 !text-sky-700 ml-1">
            {{ row.teamName || '团队' }} 的题单
          </span>
        </template>
        <template #cell-actions="{ row }">
          <div class="action-group justify-end">
            <router-link :to="`/admin/training/${row.id}`" class="action-btn">编辑题目</router-link>
            <button class="action-btn action-btn-danger" @click="remove(row)">删除</button>
          </div>
        </template>
        <template #empty>
          <p v-if="loading" class="py-10 text-center text-[13px] text-ink-400">加载中…</p>
          <EmptyState v-else icon="link" title="还没有题单，点右上「新建题单」开始" compact />
        </template>
      </DataTable>
    </div>
  </div>
</template>

