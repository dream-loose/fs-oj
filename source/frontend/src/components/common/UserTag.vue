<script setup lang="ts">
/**
 * 用户名后面的身份小牌子：
 *   管理员   —— role === 'admin'
 *   作弊者   —— 学术不端被核实打上的棕名（cheatMark）
 */
defineProps<{ role?: string; cheat?: boolean }>()
</script>

<template>
  <span
    v-if="role === 'admin'"
    class="ml-1 inline-flex shrink-0 items-center h-[18px] rounded-[3px] bg-violet-50 px-1.5 text-[10px] font-semibold leading-none text-violet-700 border border-violet-200"
  >管理员</span>
  <span
    v-if="cheat"
    class="ml-1 inline-flex shrink-0 items-center h-[18px] rounded-[3px] bg-amber-800 px-1.5 text-[10px] font-semibold leading-none text-white"
    title="学术不端被举报并核实"
  >作弊者</span>
</template>
