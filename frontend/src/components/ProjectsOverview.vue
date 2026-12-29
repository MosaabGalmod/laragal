<template>
  <!-- Projects Directory Strip -->
  <div class="flex flex-wrap items-center justify-between gap-3 p-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-white/70 dark:bg-slate-900/70 backdrop-blur-xs text-xs">
    <div class="flex items-center gap-2 text-slate-600 dark:text-slate-400">
      <Folder class="w-4 h-4 text-blue-600 dark:text-blue-400 flex-shrink-0" />
      <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('root_directory') }}:</span>
      <bdi dir="ltr" class="font-mono text-[11px] font-bold px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-slate-800 dark:text-slate-200 select-all">{{ projectsDirectory }}</bdi>
      <button
        @click="changeProjectsDirectory"
        class="text-[11px] font-bold text-blue-600 hover:text-blue-700 dark:text-blue-400 hover:underline ms-1"
      >
        {{ t('change_btn') }}
      </button>
    </div>
    <div class="flex items-center gap-2 text-[11px] text-slate-500 dark:text-slate-400 font-mono">
      <span class="px-2 py-0.5 rounded-md bg-emerald-50 text-emerald-700 dark:bg-emerald-950/70 dark:text-emerald-300 font-semibold border border-emerald-200 dark:border-emerald-800">
        <bdi>{{ webSitesCount }}</bdi> {{ t('web_count') }}
      </span>
      <span v-if="nonWebCount > 0" class="px-2 py-0.5 rounded-md bg-slate-100 text-slate-600 dark:bg-slate-800 dark:text-slate-400 font-semibold border border-slate-200 dark:border-slate-700">
        <bdi>{{ nonWebCount }}</bdi> {{ t('non_web_count') }}
      </span>
    </div>
  </div>
  <!-- Services Section -->
  <section>
    <div class="flex items-center justify-between mb-3.5">
      <h2 class="text-base font-bold flex items-center gap-2 text-slate-900 dark:text-white">
        <Server class="w-4 h-4 text-blue-600" />
        {{ t('services_title') }}
      </h2>
      <div class="flex items-center gap-3">
        <button
          @click="showDownloadModal = true"
          class="text-xs text-blue-600 hover:text-blue-700 dark:text-blue-400 font-semibold flex items-center gap-1 hover:underline"
        >
          <Download class="w-3.5 h-3.5" />
          <span>{{ t('download_runtimes_btn') }}</span>
        </button>
        <span class="text-xs text-slate-500 dark:text-slate-400 font-mono"><bdi>{{ services.filter(s => s.running).length }}/{{ services.length }}</bdi> {{ t('status_running') }}</span>
      </div>
    </div>

    <!-- Services Grid -->
    <div class="grid gap-3 grid-cols-[repeat(auto-fill,minmax(15rem,1fr))]">
      <ServiceCard
        v-for="service in services"
        :key="service.id"
        :service="service"
        :busy="togglingServices.has(service.id)"
        :copied-item="copiedItem"
        :t="t"
        @toggle="promptToggleService(service)"
        @open-adminer="openAdminer()"
        @open-phpmyadmin="openPhpMyAdmin()"
        @open-url="openBrowser"
        @copy="copyText"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import ServiceCard from '../components/ServiceCard.vue'
import { Server, Download, Folder } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { copiedItem, copyText, openAdminer, openPhpMyAdmin, openBrowser } from '../store/ui'
import { webSitesCount, nonWebCount } from '../store/sites'
import { projectsDirectory, changeProjectsDirectory } from '../store/directories'
import { services, togglingServices, promptToggleService } from '../store/services'
import { showDownloadModal } from '../store/runtimes'
</script>
