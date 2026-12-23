<template>
  <!-- ================= 10. PROJECT SETTINGS & OVERRIDES MODAL ================= -->
  <div v-if="showSettingsModal && selectedSiteForConfig" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-xs">
    <div class="w-full max-w-lg rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-6 space-y-5 animate-scale-in">
      <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
        <h3 class="font-bold text-base text-slate-900 dark:text-white flex items-center gap-2">
          <Settings class="w-4 h-4 text-blue-500" />
          {{ t('modal_settings_title') }}
        </h3>
        <button @click="showSettingsModal = false" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 text-lg leading-none cursor-pointer">&times;</button>
      </div>

      <div class="p-2.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700/60 space-y-1">
        <div class="flex items-center justify-between text-xs">
          <span class="font-bold text-slate-700 dark:text-slate-200">{{ selectedSiteForConfig.name || selectedSiteForConfig.domain }}</span>
          <span dir="ltr" class="font-mono text-[11px] text-blue-600 dark:text-blue-400">{{ selectedSiteForConfig.domain }}</span>
        </div>
        <p dir="ltr" class="text-[11px] font-mono text-slate-500 dark:text-slate-400 truncate">
          {{ selectedSiteForConfig.path || selectedSiteForConfig.root_path }}
        </p>
      </div>

      <p class="text-xs text-slate-500 dark:text-slate-400 leading-relaxed">
        {{ t('modal_settings_desc') }}
      </p>

      <form novalidate @submit.prevent="applyProjectSettings" class="space-y-4">
        <!-- Project Type Selector -->
        <div>
          <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
            {{ t('setting_project_type') }}
          </label>
          <select
            v-model="settingsForm.type"
            class="w-full px-3 py-2 rounded-xl text-xs border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <option value="">كشف تلقائي (Auto-Detect)</option>
            <option value="laravel">Laravel (PHP FastCGI)</option>
            <option value="wordpress">WordPress (PHP FastCGI)</option>
            <option value="php">PHP عادي / Custom</option>
            <option value="node">Node.js (Next, Nuxt, Vite, Express)</option>
            <option value="go">Go Application (Proxy)</option>
            <option value="rust">Rust Application (Proxy)</option>
            <option value="dotnet">.NET / C# Application (Proxy)</option>
            <option value="python">Python (FastAPI, Flask, Django)</option>
            <option value="flutter">Flutter Web</option>
            <option value="static">صفحات ثابتة (HTML / CSS / JS)</option>
            <option value="non_web">غير ويب / مجلد محلي فقط</option>
          </select>
        </div>

        <!-- Document Root Subfolder -->
        <div>
          <div class="flex items-center justify-between mb-1">
            <label class="text-xs font-bold text-slate-700 dark:text-slate-300">
              {{ t('setting_docroot') }}
            </label>
            <div class="flex items-center gap-1">
              <span class="text-[10px] text-slate-400">سريع:</span>
              <button
                type="button"
                @click="settingsForm.doc_root = 'public'"
                class="px-1.5 py-0.5 rounded text-[10px] font-mono bg-slate-100 dark:bg-slate-800 hover:bg-blue-100 dark:hover:bg-blue-900/40 text-slate-600 dark:text-slate-300 cursor-pointer"
              >
                public
              </button>
              <button
                type="button"
                @click="settingsForm.doc_root = 'dist'"
                class="px-1.5 py-0.5 rounded text-[10px] font-mono bg-slate-100 dark:bg-slate-800 hover:bg-blue-100 dark:hover:bg-blue-900/40 text-slate-600 dark:text-slate-300 cursor-pointer"
              >
                dist
              </button>
              <button
                type="button"
                @click="settingsForm.doc_root = ''"
                class="px-1.5 py-0.5 rounded text-[10px] font-mono bg-slate-100 dark:bg-slate-800 hover:bg-blue-100 dark:hover:bg-blue-900/40 text-slate-600 dark:text-slate-300 cursor-pointer"
              >
                الجذر (.)
              </button>
            </div>
          </div>
          <input
            v-model="settingsForm.doc_root"
            type="text"
            dir="ltr"
            class="w-full px-3 py-2 rounded-xl text-xs font-mono border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="مثال: public أو dist أو اتركه فارغاً"
          />
          <p class="text-[10px] text-slate-400 mt-1">
            {{ t('setting_docroot_hint') }}
          </p>
        </div>

        <!-- Proxy Port (if applicable) -->
        <div v-if="settingsForm.type !== 'non_web' && settingsForm.type !== 'static'">
          <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
            {{ t('setting_proxy_port') }}
          </label>
          <input
            v-model.number="settingsForm.proxy_port"
            type="number"
            dir="ltr"
            class="w-full px-3 py-2 rounded-xl text-xs font-mono border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
            placeholder="0 (افتراضي للتطبيقات الخلفية، مثل: 8080 أو 3000)"
          />
        </div>

        <!-- PHP Version Selector (if PHP type) -->
        <div v-if="settingsForm.type === 'laravel' || settingsForm.type === 'wordpress' || settingsForm.type === 'php' || (!settingsForm.type && isPhpProject(selectedSiteForConfig))">
          <label class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
            إصدار PHP المخصص
          </label>
          <select
            v-model="settingsForm.php_version"
            dir="ltr"
            class="w-full px-3 py-2 rounded-xl text-xs border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-slate-900 dark:text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
          >
            <option value="">الافتراضي العام للبرنامج</option>
            <option v-for="v in phpVersions" :key="v" :value="`PHP ${v}`">PHP {{ v }}</option>
          </select>
        </div>

        <!-- Ignore toggle -->
        <div class="pt-2">
          <label class="inline-flex items-center gap-2 cursor-pointer">
            <input
              type="checkbox"
              v-model="settingsForm.is_ignored"
              class="w-4 h-4 rounded text-blue-600 focus:ring-blue-500"
            />
            <span class="text-xs text-slate-600 dark:text-slate-400">إخفاء هذا المجلد من قائمة المشاريع كلياً</span>
          </label>
        </div>

        <div class="pt-3 border-t border-slate-100 dark:border-slate-800 flex items-center justify-end gap-2">
          <button
            type="button"
            @click="showSettingsModal = false"
            class="px-4 py-2 text-xs font-semibold rounded-xl text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800 transition-colors cursor-pointer"
          >
            {{ t('cancel_btn') }}
          </button>
          <button
            type="submit"
            class="px-5 py-2 text-xs font-bold rounded-xl bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors cursor-pointer"
          >
            {{ t('save_settings_btn') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Settings } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { isPhpProject } from '../store/sites'
import { showSettingsModal, selectedSiteForConfig, settingsForm, applyProjectSettings } from '../store/projectDialogs'
import { phpVersions } from '../store/services'
</script>
