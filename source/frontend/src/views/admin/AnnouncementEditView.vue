<script setup lang="ts">
/**
 * 公告编辑页（独立路由）：/admin/announcements/new 或 /admin/announcements/:id/edit
 * 从列表页用新标签打开，编辑长公告时不受弹窗高度限制。
 */
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { announcementApi } from '@/api/announcement'
import { useUiStore } from '@/stores/ui'
import MdField from '@/components/admin/MdField.vue'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()

const id = computed(() => Number(route.params.id || 0))
const loading = ref(false)
const saving = ref(false)

const form = reactive({
  title: '',
  content: '',
  level: 'info' as 'info' | 'tip' | 'warn',
  isPinned: false,
  isVisible: true
})

function back() {
  router.push('/admin/announcements')
}

onMounted(async () => {
  if (!id.value) return
  loading.value = true
  try {
    const list = await announcementApi.adminList()
    const a = list.find((x) => x.id === id.value)
    if (!a) {
      ui.toast('公告不存在或已被删除', 'error')
      back()
      return
    }
    Object.assign(form, {
      title: a.title,
      content: a.content,
      level: a.level,
      isPinned: a.isPinned,
      isVisible: a.isVisible
    })
  } catch (e: any) {
    ui.toast(e?.message || '读取公告失败', 'error')
  } finally {
    loading.value = false
  }
})

async function save() {
  if (!form.title.trim()) return ui.toast('标题不能为空', 'error')
  saving.value = true
  try {
    if (id.value) {
      await announcementApi.update(id.value, { ...form })
      ui.toast('公告已更新', 'success')
    } else {
      await announcementApi.create({ ...form })
      ui.toast('公告已发布', 'success')
    }
    back()
  } catch (e: any) {
    ui.toast(e?.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="max-w-[1100px]">
    <div class="flex items-center justify-between mb-3">
      <div>
        <h2 class="text-base font-medium text-ink-900">{{ id ? '编辑公告' : '新建公告' }}</h2>
        <p class="text-xs text-ink-400 mt-1">保存后回到列表，首页右栏按「置顶 + 时间」倒序显示</p>
      </div>
      <div class="flex items-center gap-2">
        <button class="btn btn-ghost btn-sm" @click="back">返回列表</button>
        <button class="btn btn-primary btn-sm" :disabled="saving || loading" @click="save">
          {{ saving ? '保存中…' : '保存' }}
        </button>
      </div>
    </div>

    <div class="card card-pad space-y-4">
      <div v-if="loading" class="text-sm text-ink-400">加载中…</div>
      <template v-else>
        <div>
          <label class="block text-xs text-ink-500 mb-1">标题</label>
          <input v-model="form.title" class="input w-full" maxlength="80" placeholder="例如：本站已支持真实判题" />
        </div>

        <MdField
          v-model="form.content"
          label="正文"
          :rows="20"
          placeholder="支持 Markdown、$LaTeX$、代码块、视频"
        />

        <div class="flex flex-wrap items-center gap-4">
          <label class="text-xs text-ink-500 flex items-center gap-2">
            级别
            <select v-model="form.level" class="input !h-8 !py-0 w-24">
              <option value="info">普通</option>
              <option value="tip">提示</option>
              <option value="warn">注意</option>
            </select>
          </label>
          <label class="text-xs text-ink-500 flex items-center gap-1.5">
            <input v-model="form.isPinned" type="checkbox" /> 置顶
          </label>
          <label class="text-xs text-ink-500 flex items-center gap-1.5">
            <input v-model="form.isVisible" type="checkbox" /> 公开可见
          </label>
        </div>
      </template>
    </div>
  </div>
</template>
