<template>
  <div
    v-if="appUpdate.latest"
    role="status"
    class="flex flex-wrap items-center justify-between gap-3 px-4 py-3 rounded-xl border border-blue-300 dark:border-blue-800 bg-blue-50 dark:bg-blue-950/40 text-sm text-blue-900 dark:text-blue-100"
  >
    <span class="font-semibold">{{ t('app_update_available', { version: appUpdate.latest }) }}</span>
    <button
      type="button"
      class="min-h-9 px-3 rounded-lg bg-blue-600 hover:bg-blue-700 text-white text-xs font-bold cursor-pointer"
      @click="openBrowser(appUpdate.url)"
    >
      {{ t('app_update_open') }}
    </button>
  </div>


  <div
    v-for="rt in unsupportedRuntimes"
    :key="rt.name"
    role="alert"
    class="flex flex-wrap items-center justify-between gap-2 rounded-xl border px-4 py-2.5 text-xs font-semibold"
    :class="rt.support === 'ended' ? 'border-rose-300 bg-rose-50 text-rose-800 dark:border-rose-900 dark:bg-rose-950/40 dark:text-rose-200' : 'border-amber-300 bg-amber-50 text-amber-800 dark:border-amber-900 dark:bg-amber-950/40 dark:text-amber-200'"
  >
    <span class="flex items-center gap-2">
      <ShieldAlert class="w-4 h-4 flex-shrink-0" />
      <!-- LRI…PDI keeps the name and ISO date in reading order inside Arabic text -->
      <span>{{ t(`support_alert_${rt.support}`, { name: `\u2066${runtimeTitle(rt.name)}\u2069`, date: `\u2066${rt.support_end}\u2069` }) }}</span>
    </span>
    <button type="button" class="min-h-[36px] px-3 rounded-lg border border-current cursor-pointer" @click="showDownloadModal = true">
      {{ t('support_alert_action') }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { ShieldAlert } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { openBrowser, appUpdate } from '../store/ui'
import { showDownloadModal, runtimeTitle, unsupportedRuntimes } from '../store/runtimes'
</script>
