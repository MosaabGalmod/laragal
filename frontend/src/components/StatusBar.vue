<template>
  <!-- ================= 4. FIXED STATUS BAR ================= -->
  <footer class="flex-shrink-0 border-t border-slate-200 dark:border-slate-800 bg-white/90 dark:bg-slate-900/90 backdrop-blur py-2.5 px-6 lg:px-8 text-xs text-slate-500 dark:text-slate-400">
    <div class="w-full flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-4">
        <div class="flex items-center gap-1.5">
          <span class="w-2 h-2 rounded-full bg-emerald-500 animate-pulse"></span>
          <span class="font-bold text-slate-700 dark:text-slate-300">{{ t('all_services_healthy') }}</span>
        </div>
        <span class="text-slate-300 dark:text-slate-700">|</span>
        <div class="flex items-center gap-2 font-mono">
          <span>{{ t('root_directory') }}:</span>
          <button @click="openExplorer(normalizedProjectsDir)" class="text-blue-600 dark:text-blue-400 font-bold hover:underline truncate max-w-[220px]" :title="normalizedProjectsDir">
            {{ normalizedProjectsDir }}
          </button>
          <button
            @click="changeProjectsDirectory"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-sans font-bold bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 transition-colors"
            :title="t('change_dir_hint')"
          >
            <FolderOpen class="w-3 h-3 text-amber-500" />
            <span>{{ t('change_btn') }}</span>
          </button>
          <select
            v-if="normalizedRecentDirs.length > 1"
            @change="switchRecentDirectory($event)"
            :value="normalizedProjectsDir"
            dir="ltr"
            class="text-[11px] font-sans font-semibold px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border border-slate-200 dark:border-slate-700 focus:outline-none cursor-pointer max-w-[160px] truncate"
            :title="t('recent_directories')"
          >
            <option v-for="dir in normalizedRecentDirs" :key="dir" :value="dir">{{ dir }}</option>
          </select>
        </div>
      </div>

      <div class="flex items-center gap-3 font-mono text-[11px]">
        <span class="px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">TLD: *.test</span>
        <span class="px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300 border border-slate-200 dark:border-slate-700">SSL: Auto-TLS</span>
        <button
          @click="promptQuitApp"
          class="inline-flex items-center gap-1 px-2 py-0.5 rounded font-sans font-bold text-slate-500 hover:text-rose-600 dark:text-slate-400 dark:hover:text-rose-400 transition-colors"
          :title="t('quit_app_hint')"
        >
          <Power class="w-3 h-3 text-rose-500" />
          <span>{{ t('quit_app_btn') }}</span>
        </button>
        <span class="text-slate-400 dark:text-slate-500 font-bold">LaraGal {{ appVersion }}</span>
      </div>
    </div>
  </footer>
</template>

<script setup lang="ts">
import { FolderOpen, Power } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { promptQuitApp, openExplorer, appVersion } from '../store/ui'
import { normalizedProjectsDir, normalizedRecentDirs, switchRecentDirectory, changeProjectsDirectory } from '../store/directories'
</script>
