<template>
  <div class="page-wrap-narrow">
    <div class="flex min-h-[calc(100vh-14rem)] items-center justify-center py-12">
      <div class="w-full max-w-[460px] overflow-hidden rounded-2xl border border-ink-200 bg-white shadow-card">
        <div class="empty py-14">
          <p class="num text-[64px] font-bold leading-none tracking-tight text-ink-200">404</p>
          <p class="mt-4 text-[15px] font-semibold text-ink-800">页面不存在</p>
          <div class="mt-6 flex items-center justify-center gap-2">
            <router-link to="/" class="btn btn-primary btn-sm">返回首页</router-link>
            <router-link to="/problems" class="btn btn-ghost btn-sm">去题库</router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
