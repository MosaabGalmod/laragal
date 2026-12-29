<template>
  <!-- ================= FLOATING TOAST NOTIFICATION ================= -->
  <transition
    enter-active-class="transition duration-200 ease-out"
    enter-from-class="opacity-0 -translate-y-2"
    enter-to-class="opacity-100 translate-y-0"
    leave-active-class="transition duration-150 ease-in"
    leave-from-class="opacity-100 translate-y-0"
    leave-to-class="opacity-0 -translate-y-2"
  >
    <div
      v-if="notification"
      class="fixed top-16 inset-x-0 mx-auto w-fit max-w-lg z-[60] flex items-center gap-2.5 px-4 py-2.5 rounded-xl bg-slate-900/95 dark:bg-slate-100/95 text-white dark:text-slate-900 shadow-xl border border-slate-700/80 dark:border-slate-300 text-xs font-medium backdrop-blur-md"
    >
      <Info class="w-4 h-4 text-blue-400 dark:text-blue-600 flex-shrink-0" />
      <span class="truncate"><bdi>{{ notification }}</bdi></span>
      <button @click="notification = ''" class="ms-2 opacity-70 hover:opacity-100 text-sm font-bold leading-none">&times;</button>
    </div>
  </transition>
</template>

<script setup lang="ts">
import { Info } from 'lucide-vue-next'
import { notification } from '../store/ui'
</script>
