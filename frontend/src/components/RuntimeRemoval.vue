<script setup lang="ts">
import { ref } from 'vue'

defineProps<{
  name: string
  support?: string
  supportEnd?: string
  removable: boolean
  external: boolean
  t: (key: string, params?: Record<string, string | number>) => string
}>()
defineEmits<{ remove: [] }>()

const confirming = ref(false)
</script>

<template>
  <div class="flex flex-wrap items-center justify-between gap-2 text-[11px]">
    <span
      v-if="support"
      class="font-bold"
      :class="support === 'ended' ? 'text-rose-700 dark:text-rose-300' : 'text-amber-700 dark:text-amber-300'"
    >{{ t(`support_${support}`) }} <bdi dir="ltr" class="font-mono">{{ supportEnd }}</bdi></span>
    <span v-else></span>

    <template v-if="removable">
      <div v-if="confirming" class="flex flex-wrap items-center gap-2">
        <span class="text-slate-700 dark:text-slate-200"><bdi>{{ t('remove_confirm_question', { name }) }}</bdi></span>
        <button type="button" class="min-h-[32px] px-2.5 rounded-lg bg-rose-600 hover:bg-rose-700 text-white font-bold cursor-pointer" @click="confirming = false; $emit('remove')">{{ t('remove_confirm') }}</button>
        <button type="button" class="min-h-[32px] px-2.5 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-200 dark:hover:bg-slate-700 cursor-pointer" @click="confirming = false">{{ t('cancel_btn') }}</button>
      </div>
      <button v-else type="button" class="min-h-[32px] px-2.5 rounded-lg border border-slate-300 dark:border-slate-700 text-rose-700 dark:text-rose-300 font-bold hover:bg-rose-50 dark:hover:bg-rose-950/40 cursor-pointer" @click="confirming = true">{{ t('remove_runtime') }}</button>
    </template>
    <span v-else-if="external" class="text-slate-500 dark:text-slate-400">{{ t('installed_outside') }}</span>
  </div>
</template>
