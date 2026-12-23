<template>
  <!-- ================= 8. DOWNLOAD RUNTIMES MODAL ================= -->
  <div v-if="showDownloadModal" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-xs">
    <div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-6 space-y-5 animate-scale-in">
      <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
        <div class="flex items-center gap-2">
          <Download class="w-4 h-4 text-blue-600" />
          <h3 class="font-bold text-base text-slate-900 dark:text-white">{{ t('modal_download_title') }}</h3>
        </div>
        <div class="flex items-center gap-2">
          <button
            type="button"
            @click="checkUpdatesNow"
            :disabled="isCheckingUpdates"
            class="px-2.5 py-1 text-xs font-semibold rounded-lg border border-slate-200 dark:border-slate-700 hover:bg-slate-100 dark:hover:bg-slate-800 text-slate-600 dark:text-slate-300 transition-colors flex items-center gap-1.5 cursor-pointer"
            title="فحص التحديثات الرسمية والأمنية"
          >
            <RefreshCw class="w-3 h-3 text-blue-500" :class="{ 'animate-spin': isCheckingUpdates }" />
            <span>{{ isCheckingUpdates ? 'جاري الفحص...' : 'فحص التحديثات' }}</span>
          </button>
          <button @click="showDownloadModal = false" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 font-bold text-lg leading-none cursor-pointer">&times;</button>
        </div>
      </div>

      <div class="space-y-3 max-h-[60vh] overflow-y-auto px-0.5">
        <div
          v-for="rt in availableRuntimes"
          :key="rt.name"
          class="p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-slate-50 dark:bg-slate-800/60 space-y-2 transition-all"
          :class="{ 'border-rose-300 dark:border-rose-900/60 bg-rose-50/20 dark:bg-rose-950/20': runtimeUpdates[rt.name]?.has_update && runtimeUpdates[rt.name]?.is_security_fix }"
        >
          <div class="flex items-center justify-between gap-2">
            <div class="space-y-0.5">
              <div class="flex items-center gap-1.5 flex-wrap">
                <h4 class="text-sm font-bold text-slate-800 dark:text-slate-200">{{ rt.label }}</h4>
                <span
                  v-if="runtimeUpdates[rt.name]?.has_update && runtimeUpdates[rt.name]?.is_security_fix"
                  class="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded font-bold bg-rose-100 text-rose-700 dark:bg-rose-950/80 dark:text-rose-300 border border-rose-200 dark:border-rose-900"
                >
                  <ShieldAlert class="w-2.5 h-2.5" /> ترقية أمنية v{{ runtimeUpdates[rt.name].latest_version }}
                </span>
                <span
                  v-else-if="runtimeUpdates[rt.name]?.has_update"
                  class="inline-flex items-center gap-1 text-[10px] px-1.5 py-0.5 rounded font-bold bg-amber-100 text-amber-700 dark:bg-amber-950/80 dark:text-amber-300 border border-amber-200 dark:border-amber-900"
                >
                  <ArrowUpCircle class="w-2.5 h-2.5" /> تحديث متاح v{{ runtimeUpdates[rt.name].latest_version }}
                </span>
              </div>
              <p class="text-[11px] text-slate-400 font-mono">{{ rt.desc }}</p>
              <p v-if="isInstalled(rt.name)" class="text-[11px] font-bold text-emerald-700 dark:text-emerald-300">
                {{ t('installed_version') }} <bdi dir="ltr" class="font-mono">{{ runtimeUpdates[rt.name]?.current_version }}</bdi>
              </p>
            </div>
            <button
              @click="triggerDownloadRuntime(rt.name)"
              :disabled="isDownloading(rt.name)"
              class="min-h-[36px] px-3 py-1.5 rounded-lg text-xs font-bold transition-colors flex items-center gap-1.5 cursor-pointer flex-shrink-0 disabled:opacity-60 disabled:cursor-wait"
              :class="runtimeUpdates[rt.name]?.has_update ? 'bg-emerald-600 hover:bg-emerald-700 text-white' : isInstalled(rt.name) ? 'border border-slate-300 dark:border-slate-700 text-slate-700 dark:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800' : 'bg-blue-600 hover:bg-blue-700 text-white'"
            >
              <Download class="w-3.5 h-3.5" :class="isDownloading(rt.name) ? 'motion-safe:animate-pulse' : ''" />
              <span>
                {{ isDownloading(rt.name) ? t('download_busy') : downloads[rt.name]?.stage === 'error' ? t('download_retry') : (runtimeUpdates[rt.name]?.has_update ? 'ترقية بنقرة واحدة' : isInstalled(rt.name) ? t('reinstall') : t('download_now')) }}
              </span>
            </button>
          </div>
          <RuntimeRemoval
            v-if="isInstalled(rt.name) && !isDownloading(rt.name)"
            :name="runtimeTitle(rt.name)"
            :support="runtimeUpdates[rt.name]?.support"
            :support-end="runtimeUpdates[rt.name]?.support_end"
            :removable="Boolean(runtimeUpdates[rt.name]?.removable)"
            :external="/^(php-|redis$|mailpit$)/.test(rt.name)"
            :t="t"
            @remove="removeRuntime(rt.name)"
          />
          <DownloadStatus v-if="downloads[rt.name]" v-bind="downloads[rt.name]" :t="t" />
        </div>
      </div>

      <div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between gap-3">
        <p class="text-[11px] text-slate-500 dark:text-slate-400">{{ t('download_keep_open') }}</p>
        <button
          @click="showDownloadModal = false"
          class="px-3 py-1.5 text-xs font-semibold rounded-lg text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800"
        >
          {{ t('cancel_btn') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import RuntimeRemoval from '../components/RuntimeRemoval.vue'
import DownloadStatus from '../components/DownloadStatus.vue'
import { Download, RefreshCw, ShieldAlert, ArrowUpCircle } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { showDownloadModal, runtimeUpdates, isCheckingUpdates, downloads, runtimeTitle, isInstalled, removeRuntime, isDownloading, availableRuntimes, checkUpdatesNow, triggerDownloadRuntime } from '../store/runtimes'
</script>
