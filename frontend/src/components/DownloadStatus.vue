<script lang="ts">
export interface DownloadState {
  stage: string
  percent?: number
  received?: number
  total?: number
  error?: string
}
</script>

<script setup lang="ts">
defineProps<DownloadState & { t: (key: string) => string }>()

const megabytes = (bytes = 0) => (bytes / 1048576).toFixed(1)
</script>

<template>
  <div class="space-y-1">
    <div class="flex items-center justify-between gap-2 text-[11px] font-semibold">
      <span
        role="status"
        :class="stage === 'error' ? 'text-rose-700 dark:text-rose-300' : stage === 'done' || stage === 'restart' ? 'text-emerald-700 dark:text-emerald-300' : 'text-slate-600 dark:text-slate-300'"
      >{{ t(`stage_${stage}`) }}</span>
      <bdi v-if="stage === 'downloading'" dir="ltr" class="font-mono text-slate-500 dark:text-slate-400">
        <template v-if="total && total > 0">{{ megabytes(received) }} / {{ megabytes(total) }} MB · {{ percent }}%</template>
        <template v-else>{{ megabytes(received) }} MB</template>
      </bdi>
    </div>

    <p v-if="error" class="text-[11px] text-rose-700 dark:text-rose-300 break-words"><bdi>{{ error }}</bdi></p>

    <div
      v-else-if="stage !== 'done' && stage !== 'restart'"
      class="w-full bg-slate-200 dark:bg-slate-700 rounded-full h-1.5 overflow-hidden"
      role="progressbar"
      :aria-label="t(`stage_${stage}`)"
      :aria-valuenow="stage === 'downloading' && total && total > 0 ? percent : undefined"
      aria-valuemin="0"
      aria-valuemax="100"
    >
      <!-- full pulsing bar while the step has no measurable progress -->
      <div
        class="bg-blue-600 h-1.5 rounded-full transition-[width] duration-200"
        :class="stage === 'downloading' && total && total > 0 ? '' : 'motion-safe:animate-pulse opacity-60'"
        :style="{ width: stage === 'downloading' && total && total > 0 ? `${percent}%` : '100%' }"
      ></div>
    </div>
  </div>
</template>
