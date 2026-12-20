<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminApi } from '@/api/admin'
import { problemApi } from '@/api/problem'
import { meApi } from '@/api/me'
import { teamApi } from '@/api/team'
import MdField from '@/components/admin/MdField.vue'
import TagChip from '@/components/common/TagChip.vue'
import AppIcon from '@/components/layout/AppIcon.vue'
import { DIFFICULTIES } from '@/utils/difficulty'
import { useUiStore } from '@/stores/ui'
import type { Problem, Tag } from '@/types'

const route = useRoute()
const router = useRouter()
const ui = useUiStore()

const editId = route.params.id ? Number(route.params.id) : null
// 团队私有题复用这个页面：/teams/:teamId/problem/new 或 /teams/:teamId/problem/:id/edit
const teamId = route.params.teamId ? String(route.params.teamId) : ''
const inTeam = !!teamId
// 个人题库：/my/problem/new、/my/problem/:id/edit
const inMine = route.path.startsWith('/my')
// 后台布局自己带内边距；挂在普通布局下（我的题库 / 团队）要自己补
const inAdminArea = route.path.startsWith('/admin')

const tags = ref<Tag[]>([])
const saving = ref(false)
const deleting = ref(false)
const created = ref<Problem | null>(null)
// 洛谷那种三个 tab：题面设置 / 题目设置 / 数据设置
const tab = ref<'statement' | 'setting' | 'testdata'>('statement')

const form = reactive({
  title: '',
  background: '',
  description: '',
  inputFormat: '',
  outputFormat: '',
  hint: '',
  difficulty: 1,
  timeLimitMs: 1000,
  memoryLimitMb: 256,
  judgeMode: 'normal',
  isPublic: true,
  visibility: 'public' as 'public' | 'private' | 'contest',
  tagIds: [] as number[],
  samples: [{ input: '', output: '', explanation: '' }]
})

const scopeLabel = computed(() => (inTeam ? '团队题库' : inMine ? '我的题库' : '公共题库'))
const pageTitle = computed(() => (editId ? `编辑 ${created.value?.displayId || ''} ${form.title || ''}`.trim() : '新建题目'))
const backTo = computed(() => (inTeam ? `/teams/${teamId}?tab=problems` : inMine ? '/my' : '/admin/problems'))
const viewLink = computed(() => (created.value ? `/problems/${created.value.displayId || created.value.id}` : ''))
const testdataLink = computed(() => {
  const id = editId || created.value?.id
  if (!id) return ''
  return inTeam ? `/teams/${teamId}/problem/${id}/testdata` : inMine ? `/my/problem/${id}/testdata` : `/admin/problems/${id}/testdata`
})

onMounted(async () => {
  // 标签走公开接口：个人题库 / 团队题库里建题的普通用户没有后台权限
  try {
    tags.value = await problemApi.tags()
  } catch {
    tags.value = []
  }
  if (editId) {
    const all = inTeam ? await teamApi.problems(teamId) : inMine ? await meApi.problems() : (await adminApi.problems({ pageSize: 200 })).list
    const p = all.find((x) => x.id === editId)
    if (p) {
      created.value = p
      Object.assign(form, {
        title: p.title,
        background: p.background || '',
        description: p.description,
        inputFormat: p.inputFormat,
        outputFormat: p.outputFormat,
        hint: p.hint || '',
        difficulty: p.difficulty,
        timeLimitMs: p.timeLimitMs,
        memoryLimitMb: p.memoryLimitMb,
        judgeMode: p.judgeMode,
        isPublic: p.isPublic,
        visibility: (p.visibility || (p.isPublic ? 'public' : 'private')) as 'public' | 'private' | 'contest',
        tagIds: p.tags.map((t) => t.id),
        samples: p.samples.length ? p.samples.map((s) => ({ ...s, explanation: s.explanation || '' })) : form.samples
      })
    }
  }
})

function toggleTag(id: number) {
  form.tagIds = form.tagIds.includes(id) ? form.tagIds.filter((t) => t !== id) : [...form.tagIds, id]
}

function addSample() {
  form.samples.push({ input: '', output: '', explanation: '' })
}

function removeSample(i: number) {
  if (form.samples.length <= 1) return ui.toast('至少留一组样例', 'error')
  form.samples.splice(i, 1)
}

async function save() {
  if (!form.title.trim()) {
    tab.value = 'statement'
    return ui.toast('请填写题目名称', 'error')
  }
  if (!form.description.trim()) {
    tab.value = 'statement'
    return ui.toast('请填写题目描述', 'error')
  }
  saving.value = true
  try {
    const payload = { ...form }
    if (inMine) {
      if (editId) {
        await meApi.updateProblem(editId, payload)
        ui.toast('题目已保存', 'success')
      } else {
        const p = await meApi.createProblem(payload)
        created.value = p
        ui.toast(`已创建 ${p.displayId}，接着传测试数据`, 'success')
        tab.value = 'testdata'
      }
      return
    }
    if (inTeam) {
      if (editId) {
        await teamApi.updateProblem(teamId, editId, payload)
        ui.toast('题目已保存', 'success')
      } else {
        const p = await teamApi.createProblem(teamId, payload)
        created.value = p
        ui.toast(`已创建 ${p.displayId}，接着传测试数据`, 'success')
        tab.value = 'testdata'
      }
      return
    }
    if (editId) {
      await adminApi.updateProblem(editId, payload)
      ui.toast('题目已保存', 'success')
    } else {
      const p = await adminApi.createProblem(payload)
      created.value = p
      ui.toast(`已创建 ${p.displayId}，接着传测试数据`, 'success')
      tab.value = 'testdata'
    }
  } catch (e: any) {
    ui.toast(e.message || '保存失败', 'error')
  } finally {
    saving.value = false
  }
}

async function removeProblem() {
  const id = editId || created.value?.id
  if (!id) return
  if (!window.confirm('确定删除这道题吗？已有提交记录时只会下架，数据不会丢。')) return
  deleting.value = true
  try {
    if (inTeam) await teamApi.deleteProblem(teamId, id)
    else if (inMine) await meApi.deleteProblem(id)
    else await adminApi.deleteProblem(id)
    ui.toast('已删除', 'success')
    router.push(backTo.value)
  } catch (e: any) {
    ui.toast(e.message || '删除失败', 'error')
  } finally {
    deleting.value = false
  }
}
</script>

<template>
  <div class="space-y-4" :class="inAdminArea ? '' : 'px-4 lg:px-6 py-4'">
    <!-- 头部：标题 + 右上操作（对齐洛谷编辑题目页） -->
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div class="min-w-0">
        <div class="flex items-center gap-2 flex-wrap">
          <h1 class="text-[17px] font-semibold text-ink-900 truncate">{{ pageTitle }}</h1>
          <span class="chip !bg-brand-50 !text-brand-700 !text-[11px]">{{ scopeLabel }}</span>
          <span v-if="created" class="chip !bg-ink-100 !text-ink-600 !text-[11px]">{{ created.caseCount }} 个测试点</span>
        </div>
        <p class="mt-1 text-[12px] text-ink-400">
          题面写 Markdown 就行，公式用 $…$；建好以后在题目页点「编辑题目」随时回来改。当前状态：
          <span class="text-ink-600">{{ form.visibility === 'public' ? '公开可见' : form.visibility === 'contest' ? '赛时可见' : inTeam ? '仅团队可见' : '仅自己可见' }}</span>
        </p>
      </div>
      <div class="flex items-center gap-2">
        <router-link v-if="viewLink" :to="viewLink" class="btn btn-ghost btn-sm">
          <AppIcon name="external" size="w-3.5 h-3.5 mr-1" />查看题目
        </router-link>
        <button v-if="editId || created" class="btn btn-ghost btn-sm !text-rose-600" :disabled="deleting" @click="removeProblem">删除题目</button>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </div>
    </div>

    <!-- tabs -->
    <div class="flex items-center gap-1 border-b border-ink-200">
      <button class="tab" :class="{ 'tab-active': tab === 'statement' }" @click="tab = 'statement'">题面设置</button>
      <button class="tab" :class="{ 'tab-active': tab === 'setting' }" @click="tab = 'setting'">题目设置</button>
      <button class="tab" :class="{ 'tab-active': tab === 'testdata' }" @click="tab = 'testdata'">数据设置</button>
      <button class="tab ml-auto !text-ink-400" @click="router.push(backTo)">返回列表</button>
    </div>

    <!-- 题面设置 -->
    <div v-if="tab === 'statement'" class="card px-5 pb-2">
      <div class="py-4 border-b border-ink-100">
        <label class="text-[13px] font-medium text-ink-800">题目名称<span class="text-rose-500 ml-0.5">*</span></label>
        <input v-model="form.title" class="input w-full mt-2" maxlength="80" placeholder="例如：中位数" />
      </div>

      <MdField v-model="form.background" label="题目背景" tip="可留空" :rows="4" placeholder="交代题目由来，例如：受 noip2026 启发…" />
      <MdField v-model="form.description" label="题目描述" required :rows="8" placeholder="把题意、约束写清楚；含数据范围" />
      <MdField v-model="form.inputFormat" label="输入格式" :rows="4" placeholder="第一行一个整数 $T$，表示数据组数…" />
      <MdField v-model="form.outputFormat" label="输出格式" :rows="4" placeholder="对每组数据输出一行…" />

      <!-- 样例：可多组，每组输入/输出/说明 -->
      <div class="py-4 border-b border-ink-100">
        <div class="flex items-center gap-2 mb-2">
          <label class="text-[13px] font-medium text-ink-800">输入输出样例</label>
          <span class="text-[11.5px] text-ink-400">至少一组，可以加多组</span>
          <button class="ml-auto btn btn-ghost btn-sm" type="button" @click="addSample">+ 添加样例</button>
        </div>
        <div v-for="(s, i) in form.samples" :key="i" class="rounded-md border border-ink-200 p-3 mb-2.5">
          <div class="flex items-center justify-between mb-2">
            <span class="text-[12px] font-medium text-ink-600">样例 #{{ i + 1 }}</span>
            <button class="text-[11.5px] text-rose-500 hover:underline" type="button" @click="removeSample(i)">删除</button>
          </div>
          <div class="grid lg:grid-cols-2 gap-2">
            <div>
              <p class="text-[11px] text-ink-400 mb-1">输入</p>
              <textarea v-model="s.input" class="textarea w-full h-24 font-mono text-[12.5px] leading-6" placeholder="1&#10;3 5" spellcheck="false"></textarea>
            </div>
            <div>
              <p class="text-[11px] text-ink-400 mb-1">输出</p>
              <textarea v-model="s.output" class="textarea w-full h-24 font-mono text-[12.5px] leading-6" placeholder="4 3" spellcheck="false"></textarea>
            </div>
          </div>
          <input v-model="s.explanation" class="input w-full mt-2 text-[12.5px]" placeholder="样例说明（可选），例如：取 $n=2,m=2$ 时最优方案为…" />
        </div>
      </div>

      <MdField v-model="form.hint" label="提示 / 说明" tip="数据范围、来源、附件说明都可以写在这" :rows="4" placeholder="例如：$1\le n\le 10^6$。" />

      <div class="flex justify-end gap-2 py-3">
        <button class="btn btn-ghost btn-sm" @click="router.push(backTo)">取消</button>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </div>
    </div>

    <!-- 题目设置 -->
    <div v-else-if="tab === 'setting'" class="card card-pad space-y-5">
      <div class="grid sm:grid-cols-3 gap-3">
        <div>
          <label class="label">难度</label>
          <select v-model.number="form.difficulty" class="select w-full">
            <option v-for="d in DIFFICULTIES" :key="d.value" :value="d.value">{{ d.name }}</option>
          </select>
        </div>
        <div>
          <label class="label">时间限制（ms）</label>
          <input v-model.number="form.timeLimitMs" type="number" min="100" step="100" class="input w-full" />
        </div>
        <div>
          <label class="label">内存限制（MB）</label>
          <input v-model.number="form.memoryLimitMb" type="number" min="16" step="16" class="input w-full" />
        </div>
      </div>

      <div>
        <label class="label">判题方式</label>
        <div class="flex gap-2">
          <button
            v-for="opt in [
              { v: 'normal', t: '普通比对', d: '逐行比对输出，忽略行末空格与文末换行' },
              { v: 'spj', t: 'SPJ 特殊判题', d: '答案不唯一时自己写校验器' }
            ]"
            :key="opt.v"
            type="button"
            class="btn btn-sm"
            :class="form.judgeMode === opt.v ? 'btn-primary' : 'btn-ghost'"
            :title="opt.d"
            @click="form.judgeMode = opt.v"
          >{{ opt.t }}</button>
        </div>
      </div>

      <div>
        <label class="label">可见性</label>
        <div class="flex flex-wrap gap-2">
          <button
            v-for="opt in [
              { v: 'public', t: '公开' },
              { v: 'private', t: inTeam ? '仅团队可见' : '仅自己可见' },
              { v: 'contest', t: '赛时可见' }
            ]"
            :key="opt.v"
            type="button"
            class="btn btn-sm"
            :class="form.visibility === opt.v ? 'btn-primary' : 'btn-ghost'"
            @click="form.visibility = opt.v as any"
          >{{ opt.t }}</button>
        </div>
        <p class="mt-1.5 text-[11.5px] text-ink-400">
          <template v-if="form.visibility === 'public'">公开：出现在题库，谁都能做。</template>
          <template v-else-if="form.visibility === 'contest'">赛时可见：平时谁都看不到，只有放进比赛、比赛进行中且对方报名才可见。</template>
          <template v-else>仅{{ inTeam ? '本团队' : '自己' }}可见：不进公共题库。比赛只能从个人题库 / 团队题库出题。</template>
        </p>
      </div>

      <div>
        <label class="label">标签</label>
        <div v-if="tags.length" class="flex flex-wrap gap-1.5">
          <TagChip v-for="t in tags" :key="t.id" :name="t.name" :active="form.tagIds.includes(t.id)" clickable @click="toggleTag(t.id)" />
        </div>
        <p v-else class="text-[11.5px] text-ink-400">还没有标签，管理员可以在后台「标签管理」里加。</p>
      </div>

      <div class="flex justify-end gap-2 pt-1">
        <button class="btn btn-ghost btn-sm" @click="tab = 'statement'">上一步</button>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存' }}</button>
      </div>
    </div>

    <!-- 数据设置 -->
    <div v-else class="card card-pad space-y-3">
      <div class="flex items-center gap-2">
        <h3 class="text-sm font-medium text-ink-800">测试数据</h3>
        <span class="chip !bg-ink-100 !text-ink-600 !text-[11px]">{{ created?.caseCount ?? 0 }} 个测试点</span>
      </div>
      <template v-if="testdataLink">
        <p class="text-[12.5px] text-ink-500">
          测试点单独一页管理：上传 .in/.out、设每个点的时限与分值、配 SPJ 校验器、版本回滚，都在里面。
        </p>
        <div class="flex gap-2">
          <router-link :to="testdataLink" class="btn btn-primary btn-sm">去管理测试数据</router-link>
          <router-link v-if="viewLink" :to="viewLink" class="btn btn-ghost btn-sm">查看题目</router-link>
        </div>
        <p v-if="!created?.caseCount" class="text-[11.5px] text-amber-600">
          现在还没有测试点，没传数据前这道题的提交会直接判成「无测试数据」，记得补上。
        </p>
      </template>
      <template v-else>
        <p class="text-[12.5px] text-ink-500">先把上面的题面保存，题目建出来后再传测试数据。</p>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">{{ saving ? '保存中…' : '保存并去传数据' }}</button>
      </template>
    </div>
  </div>
</template>
