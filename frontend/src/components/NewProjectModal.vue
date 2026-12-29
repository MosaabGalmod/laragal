<template>
  <!-- ================= 5. NEW PROJECT MODAL (Strict novalidate & Custom Validation) ================= -->
  <div v-if="showNewModal" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/70 backdrop-blur-xs">
    <div class="w-full max-w-md rounded-2xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-2xl p-6 space-y-5 animate-scale-in">
      <div class="flex items-center justify-between border-b border-slate-100 dark:border-slate-800 pb-3">
        <h3 class="font-bold text-base text-slate-900 dark:text-white">{{ t('modal_new_title') }}</h3>
        <button @click="showNewModal = false" class="text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 font-bold">&times;</button>
      </div>

      <!-- Custom validated form with novalidate (Zero native browser tooltips) -->
      <form novalidate @submit.prevent="handleCreateProject" class="space-y-4">
        <div>
          <label for="projectNameInput" class="block text-xs font-bold text-slate-700 dark:text-slate-300 mb-1">
            <span>{{ t('project_name') }}</span>
            <span class="text-rose-500 ms-1">*</span>
          </label>
          <input
            id="projectNameInput"
            v-model="newProject.name"
            type="text"
            autocomplete="off"
            @input="validateProjectName"
            @blur="validateProjectName"
            :aria-invalid="!!projectError"
            aria-describedby="projectNameError"
            placeholder="my-laravel-app"
            class="w-full px-3.5 py-2.5 rounded-lg border text-sm text-slate-900 dark:text-white transition-colors focus:outline-none"
            :class="projectError ? 'border-rose-500 bg-rose-50/40 dark:bg-rose-950/20 focus:ring-2 focus:ring-rose-500' : 'border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 focus:ring-2 focus:ring-blue-500'"
          />
          <!-- Custom accessible validation message -->
          <p v-if="projectError" id="projectNameError" role="alert" aria-live="polite" class="text-xs text-rose-500 font-semibold mt-1.5 flex items-center gap-1">
            <AlertCircle class="w-3.5 h-3.5 flex-shrink-0" />
            <span>{{ projectError }}</span>
          </p>
          <p v-else class="text-[11px] text-slate-400 mt-1 font-mono">
            الرابط التلقائي: https://{{ newProject.name ? newProject.name.toLowerCase() : 'name' }}.test
          </p>
        </div>

        <div>
          <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('target_directory') }}</label>
          <div class="flex items-center gap-2">
            <input
              type="text"
              readonly
              :value="projectsDirectory + (newProject.name ? '/' + newProject.name.trim().toLowerCase() : '')"
              dir="ltr"
              class="w-full px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-slate-50 dark:bg-slate-800 text-xs font-mono text-slate-600 dark:text-slate-300 focus:outline-none"
            />
            <button
              type="button"
              @click="changeProjectsDirectory"
              class="flex-shrink-0 px-3 py-2 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-100 dark:hover:bg-slate-700 text-xs font-bold text-slate-700 dark:text-slate-200 flex items-center gap-1 transition-colors"
              :title="t('change_dir_hint')"
            >
              <FolderOpen class="w-3.5 h-3.5 text-amber-500" />
              <span>{{ t('change_btn') }}</span>
            </button>
          </div>
        </div>

        <div>
          <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('project_type') }}</label>
          <select
            v-model="newProject.type"
            class="w-full px-3 py-2 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm text-slate-900 dark:text-white focus:ring-2 focus:ring-blue-500 focus:outline-none"
          >
            <option value="laravel">{{ t('type_laravel') }}</option>
            <option value="wordpress">{{ t('type_wordpress') }}</option>
            <option value="generic">{{ t('type_generic') }}</option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-semibold text-slate-700 dark:text-slate-300 mb-1">{{ t('php_version') }}</label>
          <select
            v-model="newProject.php"
            class="w-full px-3 py-2 rounded-lg border border-slate-300 dark:border-slate-700 bg-white dark:bg-slate-800 text-sm text-slate-900 dark:text-white focus:ring-2 focus:ring-blue-500 focus:outline-none"
          >
            <option v-for="v in phpVersions" :key="v" :value="v">PHP {{ v }}</option>
          </select>
        </div>

        <div class="pt-4 flex items-center justify-end gap-2 border-t border-slate-100 dark:border-slate-800">
          <button
            type="button"
            @click="showNewModal = false"
            class="px-3.5 py-1.5 text-xs font-semibold rounded-lg text-slate-600 hover:bg-slate-100 dark:text-slate-300 dark:hover:bg-slate-800 transition-colors"
          >
            {{ t('cancel_btn') }}
          </button>
          <button
            type="submit"
            class="px-4 py-2 text-xs font-bold rounded-lg bg-blue-600 text-white hover:bg-blue-700 shadow-sm transition-colors"
          >
            {{ t('create_btn') }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { AlertCircle, FolderOpen } from 'lucide-vue-next'
import { t } from '../store/i18n'
import { projectsDirectory, changeProjectsDirectory } from '../store/directories'
import { showNewModal, projectError, validateProjectName, handleCreateProject } from '../store/projectDialogs'
import { phpVersions, newProject } from '../store/services'
</script>
