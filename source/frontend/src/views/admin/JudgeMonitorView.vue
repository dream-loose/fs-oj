<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { submissionApi } from '@/api/submission'
import { useUiStore } from '@/stores/ui'
import { fmtMemory, fmtTime } from '@/utils/format'
import type { JudgeHealth, SelfCheckResult, Submission } from '@/types'

const ui = useUiStore()
const health = ref<JudgeHealth | null>(null)
const loading = ref(true)
const logs = ref<Submission[]>([])

// 判题链路自检：编译 + 运行 + 比对，哪一步断了直接显示原始报错
const checking = ref(false)
const check = ref<SelfCheckResult | null>(null)
async function runSelfCheck() {
  checking.value = true
  try {
    check.value = await adminApi.judgeSelfCheck()
  } catch (e: any) {
    ui.toast(e?.message || '自检失败', 'error')
  } finally {
    checking.value = false
  }
}

const dotClass = (st: string) =>
  ({
    ok: 'bg-emerald-500',
    fail: 'bg-rose-500',
    skip: 'bg-slate-300',
    info: 'bg-sky-400'
  } as Record<string, string>)[st] || 'bg-slate-300'

async function load() {
  loading.value = true
  try {
    const [h, subs] = await Promise.all([adminApi.judgeHealth(), submissionApi.list({ pageSize: 5 })])
    health.value = h
    logs.value = subs.list
  } finally {
    loading.value = false
  }
}

const mode = computed(() => health.value?.mode || (health.value?.version?.startsWith('native') ? 'native' : 'mock'))

// 限制参数按当前模式展示，别把 go-judge 的沙箱能力安到 native 头上
const limits = computed(() => {
  if (mode.value === 'gojudge') {
    return [
      { key: 'CPU 时间', value: '题目时限（cpuLimit）' },
      { key: '内存', value: '题目内存限制（cgroup）' },
      { key: '栈空间', value: '256 MB' },
      { key: '进程数', value: '64' },
      { key: '输出上限', value: '64 MB' },
      { key: '网络', value: '禁用' },
      { key: '文件系统', value: '容器内隔离' },
      { key: '编译超时', value: '10s / 1GB' }
    ]
  }
  if (mode.value === 'native') {
    return [
      { key: 'CPU 时间', value: 'prlimit --cpu 限制 + 墙钟 2×时限 超时' },
      { key: '内存', value: 'prlimit --as 地址空间（题目限制 + 64MB 余量）' },
      { key: '栈空间', value: '256 MB' },
      { key: '进程数', value: '不限制（本机进程）' },
      { key: '输出上限', value: '64 MB' },
      { key: '网络', value: '不隔离（无沙箱）' },
      { key: '文件系统', value: '临时目录，运行结束即删除' },
      { key: '编译超时', value: '20s' }
    ]
  }
  return [
    { key: '判题方式', value: 'mock：不编译不运行，随机给结果' },
    { key: 'CPU / 内存', value: '不生效' },
    { key: '输出上限', value: '不生效' },
    { key: '说明', value: '只用来跑通页面与数据流，切 native 或 gojudge 才有真实评测' }
  ]
})

const modeLabel = computed(
  () => ({ mock: 'mock 演示', native: 'native 本机', gojudge: 'go-judge 沙箱' } as Record<string, string>)[mode.value] || mode.value
)

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <div>
        <h2 class="text-base font-medium text-slate-900">评测机状态</h2>
        <p class="text-xs text-slate-400 mt-1">
          判题机连通性、队列与资源占用 · 当前模式
          <span class="chip ml-1 !py-0 !px-1.5 !text-[11px]" :class="mode === 'mock' ? '!bg-ink-100 !text-ink-500' : '!bg-brand-50 !text-brand-700'">{{ modeLabel }}</span>
        </p>
      </div>
      <button class="btn btn-ghost btn-sm" @click="load">刷新</button>
    </div>

    <div v-if="loading" class="card card-pad text-center py-12 text-sm text-slate-400">检测中…</div>

    <template v-else-if="health">
      <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <div class="card card-pad">
          <p class="text-xs text-slate-400">沙箱状态</p>
          <p class="mt-2 flex items-center gap-2 text-sm font-medium" :class="health.online ? 'text-emerald-600' : 'text-rose-600'">
            <span class="w-2 h-2 rounded-full" :class="health.online ? 'bg-emerald-500' : 'bg-rose-500'"></span>
            {{ health.online ? '在线' : '离线' }}
          </p>
          <p class="mt-1 text-xs text-slate-400 font-mono">{{ health.version }}</p>
        </div>
        <div class="card card-pad">
          <p class="text-xs text-slate-400">并发 worker</p>
          <p class="mt-2 text-2xl font-semibold text-slate-900">{{ health.workers }}</p>
          <p class="mt-1 text-xs text-slate-400">运行中 {{ health.running }} · 可同时判 {{ health.workers }} 题</p>
        </div>
        <div class="card card-pad">
          <p class="text-xs text-slate-400">等待队列</p>
          <p class="mt-2 text-2xl font-semibold" :class="health.queueLength > 5 ? 'text-amber-600' : 'text-slate-900'">{{ health.queueLength }}</p>
          <p class="mt-1 text-xs text-slate-400">排队不影响正确性，只是等前面判完</p>
        </div>
        <div class="card card-pad">
          <p class="text-xs text-slate-400">运行时长</p>
          <p class="mt-2 text-lg font-medium text-slate-900">{{ health.uptime }}</p>
          <p class="mt-1 text-xs text-slate-400">CPU {{ health.cpuUsage.toFixed(1) }}% · 内存 {{ health.memoryUsage.toFixed(0) }} MB</p>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="px-5 py-3.5 border-b border-slate-100 flex items-center justify-between gap-3">
          <div>
            <h3 class="text-sm font-medium text-slate-700">判题链路自检</h3>
            <p class="text-xs text-slate-400 mt-0.5">用一段 A+B 真编译、真运行、真比对，全程和正式判题走同一条路</p>
          </div>
          <button class="btn btn-primary btn-sm shrink-0" :disabled="checking" @click="runSelfCheck">
            {{ checking ? '正在跑…' : check ? '再跑一次' : '跑一次自检' }}
          </button>
        </div>
        <div class="px-5 py-3">
          <p v-if="!check" class="text-xs text-slate-400 py-2">
            判题结果不对、或者提交全是 SE / CE 的时候，先跑一次这个：它会告诉你卡在「找不到编译器」「编译报错」还是「运行出错」，并给出原始输出。
          </p>
          <template v-else>
            <div class="flex items-center gap-2 mb-3 text-xs">
              <span class="w-1.5 h-1.5 rounded-full" :class="check.ok ? 'bg-emerald-500' : 'bg-rose-500'"></span>
              <span :class="check.ok ? 'text-emerald-700' : 'text-rose-700'" class="font-medium">
                {{ check.ok ? '整条链路通' : '有环节没通过' }}
              </span>
              <span class="text-slate-400">· {{ check.spentMs }} ms · 模式 {{ check.mode }}</span>
            </div>
            <ul class="space-y-2">
              <li v-for="st in check.steps" :key="st.name" class="flex gap-2.5">
                <span class="mt-1.5 w-1.5 h-1.5 rounded-full shrink-0" :class="dotClass(st.status)"></span>
                <div class="min-w-0">
                  <p class="text-xs font-medium text-slate-700">{{ st.name }}</p>
                  <pre class="mt-0.5 text-[11px] leading-relaxed text-slate-500 whitespace-pre-wrap break-all font-mono">{{ st.detail }}</pre>
                </div>
              </li>
            </ul>
          </template>
        </div>
      </div>

      <div class="grid lg:grid-cols-2 gap-4">
        <div class="card overflow-hidden">
          <div class="px-5 py-3.5 border-b border-slate-100">
            <h3 class="text-sm font-medium text-slate-700">{{ mode === 'mock' ? '判题参数' : '限制参数' }}</h3>
          </div>
          <table class="table-base">
            <tbody>
              <tr v-for="l in limits" :key="l.key">
                <td class="w-32 text-xs text-slate-400">{{ l.key }}</td>
                <td class="text-sm text-slate-700">{{ l.value }}</td>
              </tr>
            </tbody>
          </table>
        </div>

        <div class="card overflow-hidden">
          <div class="px-5 py-3.5 border-b border-slate-100 flex items-center justify-between">
            <h3 class="text-sm font-medium text-slate-700">最近判题记录</h3>
            <router-link to="/submissions" class="text-xs text-brand-600 hover:underline">全部 →</router-link>
          </div>
          <ul class="divide-y divide-slate-100 text-xs">
            <li v-for="s in logs" :key="s.id" class="px-5 py-2.5 flex items-center gap-3">
              <router-link :to="`/submissions/${s.id}`" class="font-mono text-ink-400 hover:text-brand-700">#{{ s.id }}</router-link>
              <span class="font-mono text-ink-500">{{ s.problemDisplayId }}</span>
              <span
                class="px-1.5 py-0.5 rounded"
                :class="
                  s.verdict === 'AC'
                    ? 'bg-emerald-50 text-emerald-600'
                    : s.verdict === 'CE'
                    ? 'bg-slate-100 text-slate-500'
                    : 'bg-rose-50 text-rose-600'
                "
              >
                {{ s.verdict }}
              </span>
              <span class="text-ink-500 font-mono">{{ fmtTime(s.timeUsedMs) }}</span>
              <span class="text-ink-500 font-mono">{{ fmtMemory(s.memoryUsedKb) }}</span>
              <span class="ml-auto text-ink-400">{{ modeLabel }}</span>
            </li>
            <li v-if="!logs.length" class="px-5 py-6 text-center text-ink-400">还没有评测记录</li>
          </ul>
        </div>
      </div>
    </template>
  </div>
</template>
