<template>
  <div class="max-w-[600px] mx-auto px-4 py-24 text-center">
    <p class="text-5xl font-semibold text-slate-200">403</p>
    <h1 class="mt-4 text-lg font-medium text-slate-800">需要管理员权限</h1>
    <p class="mt-2 text-sm text-slate-400">当前账号没有访问该页面的权限，可切换管理员账号后重试。</p>
    <div class="mt-6 flex justify-center gap-2">
      <router-link to="/" class="btn btn-primary btn-sm">返回首页</router-link>
      <router-link to="/login" class="btn btn-ghost btn-sm">切换账号</router-link>
    </div>
  </div>
</template>
