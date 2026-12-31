<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { adminApi } from '@/api/admin'
import { submissionApi } from '@/api/submission'
import { useUiStore } from '@/stores/ui'
import { fmtMemory, fmtTime } from '@/utils/format'
import PageHeader from '@/components/common/PageHeader.vue'
import SectionCard from '@/components/common/SectionCard.vue'
import StatTile from '@/components/common/StatTile.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import VerdictBadge from '@/components/common/VerdictBadge.vue'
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
    skip: 'bg-ink-300',
    info: 'bg-sky-400'
  } as Record<string, string>)[st] || 'bg-ink-300'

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

const mode = computed(() => health.value?.mode || (health.value?.version?.startsWith('native') ? 'native' : 'client'))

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
    { key: '判题方式', value: '客户端判题：下发源码与测试输入，节点回传输出，服务端比对答案' },
    { key: 'CPU / 内存', value: '由判题节点所在机器限制' },
    { key: '沙箱', value: '由节点自己负责，标准答案始终留在服务器' },
    { key: '说明', value: '学生机器上的 oj-judge-node 领任务；没有节点在线时任务会排队等' }
  ]
})

const modeLabel = computed(
  () => ({ client: '客户端判题', native: 'native 本机', gojudge: 'go-judge 沙箱' } as Record<string, string>)[mode.value] || mode.value
)

onMounted(load)
</script>

<template>
  <div class="space-y-4">
    <PageHeader title="评测机状态">
      <template #title-extra>
        <span class="chip chip-brand">{{ modeLabel }}</span>
      </template>
      <template #actions>
        <button class="btn btn-ghost btn-sm" @click="load">刷新</button>
      </template>
    </PageHeader>

    <div v-if="loading" class="card card-pad text-center py-12 text-[13px] text-ink-400">检测中…</div>

    <template v-else-if="health">
      <div class="grid sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <StatTile label="沙箱状态" :value="health.online ? '在线' : '离线'" :tone="health.online ? 'ok' : 'accent'" icon="check" />
        <StatTile label="并发 worker" :value="health.workers" unit="个" tone="brand" icon="cpu" />
        <StatTile label="等待队列" :value="health.queueLength" unit="条" :tone="health.queueLength > 5 ? 'accent' : 'ink'" icon="clock" />
        <StatTile label="运行时长" :value="health.uptime" tone="ink" icon="trending" />
      </div>

      <p class="text-[12px] text-ink-500">
        运行中 <span class="num">{{ health.running }}</span> · 可同时判 <span class="num">{{ health.workers }}</span> 题 ·
        CPU <span class="num">{{ health.cpuUsage.toFixed(1) }}%</span> · 内存 <span class="num">{{ health.memoryUsage.toFixed(0) }} MB</span> ·
        版本 <span class="num">{{ health.version }}</span>
      </p>

      <SectionCard title="判题链路自检" icon="check">
        <template #extra>
          <button class="btn btn-primary btn-sm shrink-0" :disabled="checking" @click="runSelfCheck">
            {{ checking ? '正在跑…' : check ? '再跑一次' : '跑一次自检' }}
          </button>
        </template>
        <p v-if="!check" class="text-[12px] text-ink-500">
          判题结果不对、或者提交全是 SE / CE 的时候，先跑一次这个：它会告诉你卡在「找不到编译器」「编译报错」还是「运行出错」，并给出原始输出。
        </p>
        <template v-else>
          <div class="flex items-center gap-2 mb-3 text-[12px]">
            <span class="w-1.5 h-1.5 rounded-full" :class="check.ok ? 'bg-emerald-500' : 'bg-rose-500'"></span>
            <span :class="check.ok ? 'text-emerald-700' : 'text-rose-700'" class="font-medium">
              {{ check.ok ? '整条链路通' : '有环节没通过' }}
            </span>
            <span class="text-ink-400 num">· {{ check.spentMs }} ms · 模式 {{ check.mode }}</span>
          </div>
          <ul class="space-y-2">
            <li v-for="st in check.steps" :key="st.name" class="flex gap-2.5">
              <span class="mt-1.5 w-1.5 h-1.5 rounded-full shrink-0" :class="dotClass(st.status)"></span>
              <div class="min-w-0 flex-1">
                <p class="text-[12px] font-medium text-ink-700">{{ st.name }}</p>
                <pre class="mt-1 rounded-xl bg-[#101725] text-[#d7dce5] border border-[#1e293b] px-3 py-2 text-[12px] leading-6 font-mono whitespace-pre-wrap break-all overflow-x-auto">{{ st.detail }}</pre>
              </div>
            </li>
          </ul>
        </template>
      </SectionCard>

      <div class="grid lg:grid-cols-2 gap-4">
        <div class="card overflow-hidden">
          <div class="panel-head">
            <span class="panel-title">{{ mode === 'client' ? '判题方式' : '限制参数' }}</span>
          </div>
          <div class="table-wrap">
            <table class="table-base">
              <tbody>
                <tr v-for="l in limits" :key="l.key">
                  <td class="w-32 text-[12px] text-ink-500">{{ l.key }}</td>
                  <td class="text-[13px] text-ink-700">{{ l.value }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <div class="card overflow-hidden">
          <div class="panel-head">
            <span class="panel-title">最近判题记录</span>
            <router-link to="/submissions" class="text-[12px] link">全部 →</router-link>
          </div>
          <ul class="divide-y divide-ink-100">
            <li v-for="s in logs" :key="s.id" class="px-4 py-2.5 flex items-center gap-3 hover:bg-brand-50/40 transition-colors">
              <router-link :to="`/submissions/${s.id}`" class="font-mono text-[12px] text-ink-400 hover:text-brand-700">#{{ s.id }}</router-link>
              <span class="font-mono text-[12px] text-ink-500">{{ s.problemDisplayId }}</span>
              <VerdictBadge :verdict="s.verdict" />
              <span class="text-[12px] text-ink-500 font-mono">{{ fmtTime(s.timeUsedMs) }}</span>
              <span class="text-[12px] text-ink-500 font-mono">{{ fmtMemory(s.memoryUsedKb) }}</span>
              <span class="ml-auto text-[12px] text-ink-400">{{ modeLabel }}</span>
            </li>
          </ul>
          <EmptyState v-if="!logs.length" icon="inbox" title="还没有评测记录" compact />
        </div>
      </div>
    </template>
  </div>
</template>

