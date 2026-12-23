<template>
  <!-- ================= 11. PROJECT DIAGNOSTICS & TROUBLESHOOTING MODAL ================= -->
  <div v-if="showDiagModal && selectedSiteForDiag" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-xs">
    <div class="w-full max-w-lg rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-6 space-y-5 animate-scale-in max-h-[90vh] overflow-y-auto">
      <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
        <h3 class="font-bold text-base text-slate-900 dark:text-white flex items-center gap-2">
          <Wrench class="w-4 h-4 text-amber-500" />
          {{ t('modal_diag_title') }}
        </h3>
        <button @click="showDiagModal = false" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 text-lg leading-none cursor-pointer">&times;</button>
      </div>

      <!-- Project Badge & Retest button -->
      <div class="flex items-center justify-between p-3 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700/60">
        <div>
          <div class="font-bold text-xs text-slate-900 dark:text-white flex items-center gap-2">
            <span>{{ selectedSiteForDiag.name || selectedSiteForDiag.domain }}</span>
            <span dir="ltr" class="text-[11px] font-mono text-blue-600 dark:text-blue-400">({{ selectedSiteForDiag.domain }})</span>
          </div>
          <p dir="ltr" class="text-[10px] font-mono text-slate-500 dark:text-slate-400 truncate max-w-xs mt-0.5">
            {{ selectedSiteForDiag.path || selectedSiteForDiag.root_path }}
          </p>
        </div>
        <button
          type="button"
          @click="runDiagnostics(selectedSiteForDiag)"
          :disabled="isDiagnosing"
          class="px-2.5 py-1.5 rounded-lg text-xs font-semibold bg-white dark:bg-slate-700 border border-slate-200 dark:border-slate-600 text-slate-700 dark:text-slate-200 hover:bg-slate-50 flex items-center gap-1.5 cursor-pointer"
          :title="'إعادة الفحص'"
        >
          <RefreshCw class="w-3.5 h-3.5 text-blue-600 dark:text-blue-400" :class="{ 'animate-spin': isDiagnosing }" />
          <span>إعادة الفحص</span>
        </button>
      </div>

      <div v-if="isDiagnosing" class="py-12 text-center">
        <RefreshCw class="w-8 h-8 text-blue-600 animate-spin mx-auto mb-2" />
        <p class="text-xs text-slate-500">جاري فحص ملفات ومنافذ المشروع...</p>
      </div>

      <div v-else-if="diagResult" class="space-y-4">
        <!-- Overall Status Banner -->
        <div
          class="p-3.5 rounded-xl border flex items-center gap-3"
          :class="diagResult.status === 'healthy'
            ? 'bg-emerald-50 dark:bg-emerald-950/40 border-emerald-200 dark:border-emerald-800 text-emerald-800 dark:text-emerald-200'
            : (diagResult.status === 'warning'
              ? 'bg-amber-50 dark:bg-amber-950/40 border-amber-200 dark:border-amber-800 text-amber-800 dark:text-amber-200'
              : 'bg-rose-50 dark:bg-rose-950/40 border-rose-200 dark:border-rose-800 text-rose-800 dark:text-rose-200')"
        >
          <CheckCircle2 v-if="diagResult.status === 'healthy'" class="w-5 h-5 flex-shrink-0 text-emerald-600 dark:text-emerald-400" />
          <AlertTriangle v-else-if="diagResult.status === 'warning'" class="w-5 h-5 flex-shrink-0 text-amber-600 dark:text-amber-400" />
          <AlertCircle v-else class="w-5 h-5 flex-shrink-0 text-rose-600 dark:text-rose-400" />
          <div class="text-xs">
            <span class="font-bold block">
              {{ diagResult.status === 'healthy' ? t('diag_status_healthy') : (diagResult.status === 'warning' ? t('diag_status_warning') : t('diag_status_error')) }}
            </span>
            <span class="text-[11px] opacity-80">
              النوع: {{ diagResult.project_type }} • {{ diagResult.php_version || 'FastCGI/Proxy' }}
            </span>
          </div>
        </div>

        <!-- Checks Checklist -->
        <div class="rounded-xl border border-slate-200 dark:border-slate-800 divide-y divide-slate-100 dark:divide-slate-800 text-xs">
          <!-- 1. DocRoot check -->
          <div class="p-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Check v-if="diagResult.doc_root_exists" class="w-4 h-4 text-emerald-500" />
              <X v-else class="w-4 h-4 text-rose-500" />
              <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('diag_docroot_check') }}</span>
            </div>
            <span dir="ltr" class="font-mono text-[11px] text-slate-500 max-w-[200px] truncate" :title="diagResult.doc_root">
              {{ diagResult.doc_root }}
            </span>
          </div>

          <!-- 2. Index file check -->
          <div class="p-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Check v-if="diagResult.has_index_file" class="w-4 h-4 text-emerald-500" />
              <AlertTriangle v-else class="w-4 h-4 text-amber-500" />
              <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('diag_index_check') }}</span>
            </div>
            <span dir="ltr" class="font-mono text-[11px]" :class="diagResult.has_index_file ? 'text-emerald-600 dark:text-emerald-400' : 'text-amber-600 dark:text-amber-400'">
              {{ diagResult.index_file || 'مفقود' }}
            </span>
          </div>

          <!-- 3. .env file check (PHP / Laravel) -->
          <div v-if="diagResult.project_type === 'laravel' || diagResult.project_type === 'php' || diagResult.project_type === 'wordpress'" class="p-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Check v-if="diagResult.has_env_file" class="w-4 h-4 text-emerald-500" />
              <AlertCircle v-else class="w-4 h-4 text-amber-500" />
              <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('diag_env_check') }}</span>
            </div>
            <div class="flex items-center gap-2">
              <span v-if="diagResult.has_env_file" class="text-emerald-600 dark:text-emerald-400 font-bold">موجود</span>
              <button
                v-else
                type="button"
                @click="triggerFixEnv"
                :disabled="isFixingEnv"
                class="px-2 py-1 rounded bg-amber-100 hover:bg-amber-200 text-amber-800 dark:bg-amber-950 dark:hover:bg-amber-900 dark:text-amber-200 font-bold text-[11px] transition-colors cursor-pointer"
              >
                <span v-if="isFixingEnv">جاري الإنشاء...</span>
                <span v-else>{{ t('fix_env_btn') }}</span>
              </button>
            </div>
          </div>

          <!-- 4. Dependencies check -->
          <div v-if="diagResult.project_type === 'laravel' || diagResult.project_type === 'php' || diagResult.project_type === 'node'" class="p-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Check v-if="diagResult.has_vendor_dir || diagResult.has_node_modules" class="w-4 h-4 text-emerald-500" />
              <AlertTriangle v-else class="w-4 h-4 text-amber-500" />
              <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('diag_deps_check') }}</span>
            </div>
            <span class="font-mono text-[11px]" :class="(diagResult.has_vendor_dir || diagResult.has_node_modules) ? 'text-emerald-600 dark:text-emerald-400' : 'text-amber-600 dark:text-amber-400'">
              {{ (diagResult.has_vendor_dir ? 'vendor/ مثبت' : (diagResult.has_node_modules ? 'node_modules مثبت' : 'غير مثبتة')) }}
            </span>
          </div>

          <!-- 5. Port Connection check -->
          <div class="p-3 flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Check v-if="diagResult.is_port_active" class="w-4 h-4 text-emerald-500" />
              <X v-else class="w-4 h-4 text-rose-500" />
              <span class="font-semibold text-slate-800 dark:text-slate-200">{{ t('diag_port_check') }}</span>
            </div>
            <span dir="ltr" class="font-mono text-[11px]" :class="diagResult.is_port_active ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'">
              {{ diagResult.php_port > 0 ? `PHP FastCGI :${diagResult.php_port}` : `Proxy :${diagResult.proxy_port}` }}
              ({{ diagResult.is_port_active ? 'متصل ومتاح' : 'غير متصل' }})
            </span>
          </div>
        </div>

        <!-- Discovered Databases & Schemas -->
        <div v-if="discoveredDatabases && discoveredDatabases.length > 0" class="p-3.5 rounded-xl bg-indigo-50/70 dark:bg-indigo-950/40 border border-indigo-200 dark:border-indigo-800/60 space-y-3">
          <div class="flex items-center justify-between">
            <div class="flex items-center gap-2">
              <Database class="w-4 h-4 text-indigo-600 dark:text-indigo-400 flex-shrink-0" />
              <span class="text-xs font-bold text-indigo-900 dark:text-indigo-200">{{ t('db_discovery_title') }}</span>
            </div>
            <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-indigo-100 dark:bg-indigo-900/60 text-indigo-700 dark:text-indigo-300">
              {{ discoveredDatabases.length }} مُكتشف
            </span>
          </div>

          <p class="text-xs text-indigo-700 dark:text-indigo-300 leading-relaxed">
            {{ t('db_discovery_prompt') }}
          </p>

          <div v-if="dbImportSuccess" class="p-2.5 rounded-lg bg-emerald-100 dark:bg-emerald-950/60 border border-emerald-300 dark:border-emerald-800 text-xs text-emerald-800 dark:text-emerald-200 flex items-center gap-2 font-medium">
            <CheckCircle2 class="w-4 h-4 text-emerald-600 dark:text-emerald-400 flex-shrink-0" />
            <span>{{ t('db_import_success') }}</span>
          </div>

          <div v-for="(dbItem, idx) in discoveredDatabases" :key="idx" class="p-3 rounded-xl bg-white dark:bg-slate-900 border border-indigo-100 dark:border-indigo-900/50 shadow-xs space-y-2">
            <div class="flex items-start justify-between gap-2">
              <div>
                <div class="flex items-center gap-1.5">
                  <span class="font-mono text-xs font-bold text-slate-800 dark:text-slate-100">{{ dbItem.file_name || dbItem.target_db }}</span>
                  <span class="text-[10px] px-1.5 py-0.5 rounded font-mono uppercase" :class="dbItem.type === 'schema_file' ? 'bg-amber-100 dark:bg-amber-950 text-amber-700 dark:text-amber-300' : 'bg-blue-100 dark:bg-blue-950 text-blue-700 dark:text-blue-300'">
                    {{ dbItem.type === 'schema_file' ? 'مخطط SQL' : 'مجلد بيانات سابق' }}
                  </span>
                </div>
                <span class="text-[11px] text-slate-500 block mt-0.5">{{ dbItem.description }}</span>
              </div>
              <button
                type="button"
                @click="importDiscoveredDatabase(dbItem)"
                :disabled="isImportingDB"
                class="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-700 text-white font-bold text-xs transition-colors shadow-xs flex items-center gap-1.5 flex-shrink-0 cursor-pointer disabled:opacity-50"
              >
                <RefreshCw v-if="isImportingDB" class="w-3.5 h-3.5 animate-spin" />
                <Database v-else class="w-3.5 h-3.5" />
                <span>{{ isImportingDB ? 'جاري الاستيراد...' : t('db_import_btn') }}</span>
              </button>
            </div>

            <!-- Detected tables chips -->
            <div v-if="dbItem.found_tables && dbItem.found_tables.length > 0" class="pt-1.5 border-t border-slate-100 dark:border-slate-800/80">
              <span class="text-[10px] text-slate-400 font-semibold block mb-1">{{ t('db_found_tables') }} ({{ dbItem.found_tables.length }}):</span>
              <div class="flex flex-wrap gap-1">
                <span
                  v-for="tbl in dbItem.found_tables.slice(0, 6)"
                  :key="tbl"
                  class="px-1.5 py-0.5 rounded text-[10px] font-mono bg-slate-100 dark:bg-slate-800 text-slate-600 dark:text-slate-300"
                >
                  {{ tbl }}
                </span>
                <span v-if="dbItem.found_tables.length > 6" class="text-[10px] text-slate-400 self-center">
                  +{{ dbItem.found_tables.length - 6 }} أخرى
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- Issues & Suggestions -->
        <div v-if="diagResult.issues && diagResult.issues.length > 0" class="p-3.5 rounded-xl bg-rose-50 dark:bg-rose-950/30 border border-rose-200 dark:border-rose-900/50 space-y-1.5">
          <span class="text-xs font-bold text-rose-700 dark:text-rose-300 block">{{ t('issues_found_title') }}</span>
          <ul class="text-xs text-rose-600 dark:text-rose-400 space-y-1 list-disc list-inside">
            <li v-for="(issue, idx) in diagResult.issues" :key="idx">{{ issue }}</li>
          </ul>
        </div>

        <div v-if="diagResult.suggestions && diagResult.suggestions.length > 0" class="p-3.5 rounded-xl bg-blue-50 dark:bg-blue-950/30 border border-blue-200 dark:border-blue-900/50 space-y-1.5">
          <span class="text-xs font-bold text-blue-700 dark:text-blue-300 block">{{ t('suggestions_title') }}</span>
          <ul class="text-xs text-blue-600 dark:text-blue-400 space-y-1 list-disc list-inside">
            <li v-for="(sug, idx) in diagResult.suggestions" :key="idx">{{ sug }}</li>
          </ul>
        </div>
      </div>

      <div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between">
        <button
          type="button"
          @click="showDiagModal = false; openSettingsModal(selectedSiteForDiag)"
          class="px-3.5 py-2 text-xs font-semibold rounded-xl bg-slate-100 hover:bg-slate-200 dark:bg-slate-800 dark:hover:bg-slate-700 text-slate-700 dark:text-slate-200 transition-colors flex items-center gap-1.5 cursor-pointer"
        >
          <Settings class="w-3.5 h-3.5" />
          <span>تعديل إعدادات المشروع</span>
        </button>
        <button
          type="button"
          @click="showDiagModal = false"
          class="px-5 py-2 text-xs font-bold rounded-xl bg-blue-600 text-white hover:bg-blue-700 transition-colors cursor-pointer"
        >
          {{ t('close_btn') }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { CheckCircle2, Check, X, AlertCircle, AlertTriangle, RefreshCw, Settings, Wrench, Database } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { openSettingsModal, showDiagModal, selectedSiteForDiag, diagResult, isDiagnosing, isFixingEnv, discoveredDatabases, isImportingDB, dbImportSuccess, runDiagnostics, triggerFixEnv, importDiscoveredDatabase } from '../store/projectDialogs'
</script>
