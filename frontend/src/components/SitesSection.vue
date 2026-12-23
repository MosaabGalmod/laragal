<template>

  <!-- Sites & Projects Section -->
  <section>
    <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3 mb-3">
      <div class="flex flex-wrap items-center gap-2.5">
        <h2 class="text-base font-bold flex items-center gap-2 text-slate-900 dark:text-white">
          <Globe class="w-4 h-4 text-blue-600" />
          {{ t('sites_title') }}
        </h2>
        <div class="flex items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400 font-mono">
          <span class="px-2 py-0.5 rounded-md bg-blue-50 dark:bg-blue-950/60 text-blue-700 dark:text-blue-300 font-bold border border-blue-200 dark:border-blue-900">
            <bdi>{{ webSitesCount }}</bdi> {{ t('web_count') }}
          </span>
          <span v-if="nonWebCount > 0" class="px-2 py-0.5 rounded-md bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-400 border border-slate-200 dark:border-slate-700">
            <bdi>{{ nonWebCount }}</bdi> {{ t('non_web_count') }}
          </span>
        </div>

        <!-- Single SSL trusted note in section header -->
        <span class="inline-flex items-center gap-1 text-[11px] font-medium text-emerald-700 dark:text-emerald-400 px-2 py-0.5 rounded-md bg-emerald-50/80 dark:bg-emerald-950/40 border border-emerald-200/60 dark:border-emerald-800/60">
          <Lock class="w-3 h-3 text-emerald-600 dark:text-emerald-400 shrink-0" />
          <span>{{ t('ssl_trusted') }}</span>
        </span>
      </div>

      <!-- Search Input -->
      <div class="relative w-full lg:w-72">
        <Search class="w-4 h-4 text-slate-400 absolute start-2.5 top-1/2 -translate-y-1/2 pointer-events-none" />
        <input
          v-model="searchQuery"
          type="search"
          :placeholder="t('search_placeholder')"
          :aria-label="t('search_aria_label')"
          class="w-full ps-8 pe-8 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800/90 text-xs text-slate-900 dark:text-white placeholder:text-slate-400 focus:outline-none focus:ring-2 focus:ring-blue-500/50 transition-colors"
        />
        <button
          v-if="searchQuery"
          type="button"
          @click="searchQuery = ''"
          class="absolute end-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 p-0.5 rounded focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-blue-500"
          :title="t('clear_search_btn')"
          :aria-label="t('clear_search_btn')"
        >
          <X class="w-3.5 h-3.5" />
        </button>
      </div>
    </div>

    <!-- Filter Chips Row -->
    <div class="flex items-center gap-1.5 pb-2 mb-3 overflow-x-auto text-xs font-semibold">
      <button
        type="button"
        :aria-pressed="activeFilter === 'web'"
        @click="activeFilter = 'web'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'web' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <span>{{ t('filter_web') }}</span>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'web' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ webSitesCount }}
        </bdi>
      </button>

      <button
        v-if="laravelSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'laravel'"
        @click="activeFilter = 'laravel'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'laravel' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Laravel</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'laravel' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ laravelSitesCount }}
        </bdi>
      </button>

      <button
        v-if="phpSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'php'"
        @click="activeFilter = 'php'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'php' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>PHP</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'php' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ phpSitesCount }}
        </bdi>
      </button>

      <button
        v-if="goSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'go'"
        @click="activeFilter = 'go'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'go' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Go</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'go' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ goSitesCount }}
        </bdi>
      </button>

      <button
        v-if="rustSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'rust'"
        @click="activeFilter = 'rust'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'rust' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Rust</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'rust' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ rustSitesCount }}
        </bdi>
      </button>

      <button
        v-if="dotnetSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'dotnet'"
        @click="activeFilter = 'dotnet'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'dotnet' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>.NET</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'dotnet' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ dotnetSitesCount }}
        </bdi>
      </button>

      <button
        v-if="pythonSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'python'"
        @click="activeFilter = 'python'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'python' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Python</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'python' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ pythonSitesCount }}
        </bdi>
      </button>

      <button
        v-if="nodeSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'node'"
        @click="activeFilter = 'node'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'node' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Node.js</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'node' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ nodeSitesCount }}
        </bdi>
      </button>

      <button
        v-if="flutterSitesCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'flutter'"
        @click="activeFilter = 'flutter'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'flutter' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <bdi>Flutter</bdi>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'flutter' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ flutterSitesCount }}
        </bdi>
      </button>

      <button
        v-if="nonWebCount > 0"
        type="button"
        :aria-pressed="activeFilter === 'non_web'"
        @click="activeFilter = 'non_web'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'non_web' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <span>{{ t('filter_non_web') }}</span>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'non_web' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ nonWebCount }}
        </bdi>
      </button>

      <button
        type="button"
        :aria-pressed="activeFilter === 'all'"
        @click="activeFilter = 'all'"
        class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg transition-all shrink-0 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        :class="activeFilter === 'all' ? 'bg-white dark:bg-slate-700 text-blue-700 dark:text-blue-300 shadow-xs border border-slate-300 dark:border-slate-600 font-bold' : 'text-slate-600 dark:text-slate-400 hover:text-slate-900 dark:hover:text-slate-200 bg-slate-100/80 dark:bg-slate-800/60 border border-slate-200/80 dark:border-slate-700/60'"
      >
        <span>{{ t('filter_all') }}</span>
        <bdi class="px-1.5 py-0.2 rounded-full text-[10px] font-mono leading-tight" :class="activeFilter === 'all' ? 'bg-blue-100 dark:bg-blue-900/60 text-blue-800 dark:text-blue-200' : 'bg-slate-200 dark:bg-slate-700 text-slate-600 dark:text-slate-300'">
          {{ sites.length }}
        </bdi>
      </button>
    </div>

    <!-- Empty State -->
    <div v-if="filteredSites.length === 0" class="p-12 text-center rounded-2xl border border-dashed border-slate-300 dark:border-slate-800 bg-white dark:bg-slate-900/60">
      <Globe class="w-10 h-10 text-slate-400 mx-auto mb-3 opacity-60" />
      <p class="text-sm text-slate-500 dark:text-slate-400 max-w-sm mx-auto">
        <span v-if="searchQuery.trim()">
          {{ t('no_search_results', { query: searchQuery.trim() }) }}
        </span>
        <span v-else-if="activeFilter === 'web' && sites.length > 0">
          {{ t('no_web_sites_in_dir') }}
        </span>
        <span v-else>{{ t('empty_sites') }}</span>
      </p>
      <div class="mt-4 flex items-center justify-center gap-2">
        <button
          v-if="searchQuery.trim()"
          type="button"
          @click="searchQuery = ''"
          class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-semibold bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
        >
          <X class="w-3.5 h-3.5" />
          <span>{{ t('clear_search_btn') }}</span>
        </button>
        <template v-else>
          <button
            v-if="activeFilter === 'web' && sites.length > 0"
            type="button"
            @click="activeFilter = 'all'"
            class="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-lg text-xs font-semibold bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
          >
            <Folder class="w-3.5 h-3.5" />
            <span>{{ t('show_all_folders') }} (<bdi>{{ sites.length }}</bdi>)</span>
          </button>
          <button
            type="button"
            @click="openNewModal"
            class="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-xs font-bold bg-blue-600 text-white hover:bg-blue-700 shadow-xs transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-blue-500/50"
          >
            <Plus class="w-4 h-4" />
            {{ t('new_project_btn') }}
          </button>
        </template>
      </div>
    </div>

    <!-- Project Row List Container -->
    <div v-else class="rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 divide-y divide-slate-100 dark:divide-slate-800/80 shadow-2xs overflow-hidden">
      <ProjectRow
        v-for="site in filteredSites"
        :key="site.domain || site.root_path"
        :site="site"
        :php-versions="phpVersions"
        :t="t"
        :copied-item="copiedItem"
        :is-running="Boolean(runningProjects[site.domain])"
        :doc-root-relative="getDocRootRelative(site)"
        :is-php="isPhpProject(site)"
        @open-browser="openBrowser('https://' + site.domain)"
        @open-folder="openExplorer(site.path || site.root_path)"
        @open-vscode="openVSCode(site.path || site.root_path)"
        @open-adminer="openAdminer(site.name ? site.name.replace(/-/g, '_') : '')"
        @copy="copyText"
        @settings="openSettingsModal(site)"
        @diagnostics="openDiagnosticsModal(site)"
        @toggle-app="toggleProjectApp(site)"
        @change-php="updateSitePHPVersion(site, $event)"
      />
    </div>
  </section>
</template>

<script setup lang="ts">
import ProjectRow from '../components/ProjectRow.vue'
import { Globe, Plus, Lock, Folder, X, Search } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { copiedItem, copyText, openExplorer, openAdminer, openBrowser, openVSCode } from '../store/ui'
import { sites, activeFilter, searchQuery, runningProjects, webSitesCount, laravelSitesCount, phpSitesCount, goSitesCount, rustSitesCount, dotnetSitesCount, pythonSitesCount, nodeSitesCount, flutterSitesCount, nonWebCount, filteredSites, getDocRootRelative, isPhpProject, updateSitePHPVersion, toggleProjectApp } from '../store/sites'
import { openSettingsModal, openDiagnosticsModal, openNewModal } from '../store/projectDialogs'
import { phpVersions } from '../store/services'
</script>
