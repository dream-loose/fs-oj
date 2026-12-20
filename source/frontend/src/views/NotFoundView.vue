<template>
  <div class="max-w-[600px] mx-auto px-4 py-24 text-center">
    <p class="text-5xl font-semibold text-slate-200">404</p>
    <h1 class="mt-4 text-lg font-medium text-slate-800">页面不存在</h1>
    <p class="mt-2 text-sm text-slate-400">链接可能已失效，或者你输错了地址。</p>
    <div class="mt-6 flex justify-center gap-2">
      <router-link to="/" class="btn btn-primary btn-sm">返回首页</router-link>
      <router-link to="/problems" class="btn btn-ghost btn-sm">去题库</router-link>
    </div>
  </div>
</template>
