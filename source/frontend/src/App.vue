<script setup lang="ts">
import AppHeader from '@/components/common/AppHeader.vue'
import AppFooter from '@/components/common/AppFooter.vue'
import AppSidebar from '@/components/layout/AppSidebar.vue'
import ToastHost from '@/components/common/ToastHost.vue'
</script>

<template>
  <div class="min-h-full flex flex-col">
    <AppHeader />
    <div class="flex-1 flex items-stretch">
      <AppSidebar />
      <main class="flex-1 min-w-0 flex flex-col">
        <div class="flex-1">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </div>
        <AppFooter />
      </main>
    </div>
    <ToastHost />
  </div>
</template>
