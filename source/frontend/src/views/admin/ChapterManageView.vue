<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { adminChapterApi, type AdminChapter } from '@/api/chapter'
import { useUiStore } from '@/stores/ui'
import { useDragSort } from '@/composables/useDragSort'
import PageHeader from '@/components/common/PageHeader.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const ui = useUiStore()
const router = useRouter()
const rows = ref<AdminChapter[]>([])
const loading = ref(true)
const busy = ref(false)

async function load() {
  loading.value = true
  try {
    rows.value = await adminChapterApi.list()
  } catch (e: any) {
    ui.toast(e?.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}
onMounted(load)

const enabledCount = computed(() => rows.value.filter((r) => r.enabled).length)

async function create() {
  busy.value = true
  try {
    const res = await adminChapterApi.create({ title: '新章节', group: '', summary: '', content: '', passPercent: 60, enabled: true })
    ui.toast('章节已建好，接着写内容', 'success')
    router.push(`/admin/chapters/${res.id}`)
  } catch (e: any) {
    ui.toast(e?.message || '新建失败', 'error')
  } finally {
    busy.value = false
  }
}

async function toggle(r: AdminChapter) {
  try {
    await adminChapterApi.update(r.id, {
      group: r.group,
      title: r.title,
      summary: r.summary,
      passPercent: r.passPercent,
      enabled: !r.enabled
    })
    r.enabled = !r.enabled
    ui.toast(r.enabled ? '已启用' : '已隐藏', 'success')
  } catch (e: any) {
    ui.toast(e?.message || '操作失败', 'error')
  }
}

// 长按左侧三条杠拖动排序，松手后把新顺序写回后台
const { dragIndex, down: onHandleDown } = useDragSort(rows, {
  onCommit: async () => {
    try {
      await adminChapterApi.reorder(rows.value.map((x) => x.id))
      ui.toast('顺序已更新', 'success')
    } catch (e: any) {
      ui.toast(e?.message || '排序失败', 'error')
      load()
    }
  }
})

async function remove(r: AdminChapter) {
  if (!window.confirm(`删除《${r.title}》？章节里的练习关联会一起清掉，题目本身不动。`)) return
  try {
    await adminChapterApi.remove(r.id)
    ui.toast('已删除', 'success')
    load()
  } catch (e: any) {
    ui.toast(e?.message || '删除失败', 'error')
  }
}
</script>

<template>
  <div class="space-y-4">
    <PageHeader title="训练管理">
      <template #title-extra>
        <span class="chip chip-outline num">{{ rows.length }} 章 · 启用 {{ enabledCount }}</span>
      </template>
      <template #actions>
        <button class="btn btn-primary btn-sm" :disabled="busy" @click="create">新建章节</button>
      </template>
    </PageHeader>

    <div v-if="loading" class="card card-pad text-center py-12 text-[13px] text-ink-400">加载中…</div>

    <div v-else class="card overflow-hidden">
      <div v-if="rows.length" class="table-wrap">
        <table class="table-base">
          <thead>
            <tr>
              <th class="!w-20 text-center">顺序</th>
              <th class="!w-32">分组</th>
              <th>章节</th>
              <th class="!w-16 text-center">题数</th>
              <th class="!w-20 text-center">解锁线</th>
              <th class="!w-24 text-center">状态</th>
              <th class="!w-32 text-right">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(r, i) in rows"
              :key="r.id"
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
              <td class="text-[12px] text-ink-500">{{ r.group || '—' }}</td>
              <td>
                <router-link :to="`/admin/chapters/${r.id}`" class="item-title hover:text-brand-700">
                  {{ r.title }}
                </router-link>
                <p v-if="r.summary" class="mt-0.5 text-[12px] text-ink-400 truncate max-w-[520px]">{{ r.summary }}</p>
              </td>
              <td class="text-center text-[12px] text-ink-500 num">{{ r.total }}</td>
              <td class="text-center text-[12px] text-ink-500 num">{{ r.passPercent }}%</td>
              <td class="text-center">
                <button
                  class="badge cursor-pointer transition-colors"
                  :class="r.enabled ? 'badge-green' : 'badge-gray'"
                  @click="toggle(r)"
                >{{ r.enabled ? '已启用' : '已隐藏' }}</button>
              </td>
              <td class="text-right">
                <div class="action-group justify-end">
                  <router-link :to="`/admin/chapters/${r.id}`" class="action-btn">编辑</router-link>
                  <button class="action-btn action-btn-danger" @click="remove(r)">删除</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <EmptyState v-else icon="book" title="还没有章节，点右上「新建章节」开始" compact />
    </div>
  </div>
</template>

