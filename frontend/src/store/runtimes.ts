import { ref, computed } from 'vue'
import { type DownloadState } from '../components/DownloadStatus.vue'
import { t } from '../store/i18n'
import { notification } from '../store/ui'
import { loadPHPVersions } from '../store/services'

export const showDownloadModal = ref(false)

export interface RuntimeUpdateInfo {
  name: string
  current_version: string
  latest_version: string
  has_update: boolean
  is_security_fix: boolean
  download_url: string
  support?: string
  support_end?: string
  removable?: boolean
}

export const runtimeUpdates = ref<Record<string, RuntimeUpdateInfo>>({})

export const isCheckingUpdates = ref(false)

export const downloads = ref<Record<string, DownloadState>>({})

export const runtimeTitle = (name: string) => name.startsWith('php-') ? `PHP ${name.slice(4)}` : name === 'mysql' ? 'MariaDB' : name

export function isInstalled(name: string) {
  const info = runtimeUpdates.value[name]
  return Boolean(info && (info.current_version || info.removable))
}

export const unsupportedRuntimes = computed(() =>
  Object.values(runtimeUpdates.value).filter(rt => rt.support && isInstalled(rt.name))
)

// Re-read what is installed after adding or removing a runtime
export async function refreshRuntimes() {
  const list = await (window as any).go?.main?.App?.CheckRuntimeUpdates?.()
  if (Array.isArray(list)) runtimeUpdates.value = Object.fromEntries(list.map((i: RuntimeUpdateInfo) => [i.name, i]))
  await loadPHPVersions()
}

export async function removeRuntime(name: string) {
  try {
    await (window as any).go.main.App.RemoveRuntime(name)
    delete downloads.value[name]
    notification.value = t('remove_done', { name: runtimeTitle(name) })
    await refreshRuntimes()
  } catch (err: any) {
    downloads.value[name] = { stage: 'error', error: String(err?.message || err) }
  }
}

export function isDownloading(name: string) {
  const stage = downloads.value[name]?.stage
  return Boolean(stage) && stage !== 'done' && stage !== 'restart' && stage !== 'error'
}

export const phpDescriptions: Record<string, string> = {
  'php-8.3': 'إصدار مستقر موصى به لـ Laravel 11/12',
  'php-8.2': 'إصدار مستقر متوافق مع المشاريع السابقة',
  'php-8.1': 'إصدار متوافق مع مشاريع PHP 8.1 القديمة'
}

// PHP branches come from the live release feed, so new ones appear without an app update
export const availableRuntimes = computed(() => {
  let php = Object.keys(runtimeUpdates.value).filter(n => n.startsWith('php-'))
  if (php.length === 0) php = ['php-8.5', 'php-8.4', 'php-8.3', 'php-8.2', 'php-8.1']
  php.sort((a, b) => b.localeCompare(a, 'en', { numeric: true }))
  return [
    { name: 'caddy', label: 'Caddy Server', desc: 'خادم الويب الرئيسي وإدارة شهادات SSL التلقائية' },
    ...php.map(name => ({ name, label: `PHP ${name.slice(4)} (NTS x64)`, desc: phpDescriptions[name] || 'إصدار رسمي من محرك PHP' })),
    { name: 'mysql', label: 'MariaDB / MySQL Server', desc: 'خادم قواعد البيانات المحمول مع التهيئة التلقائية' },
    { name: 'redis', label: 'Redis Server (Windows)', desc: 'خادم الكاش وتخزين الجلسات محلياً' },
    { name: 'mailpit', label: 'Mailpit Server', desc: 'صيد واختبار رسائل البريد الإلكتروني محلياً' }
  ]
})

export async function checkUpdatesNow() {
  isCheckingUpdates.value = true
  if ((window as any).go?.main?.App?.CheckRuntimeUpdates) {
    try {
      const list = await (window as any).go.main.App.CheckRuntimeUpdates()
      if (Array.isArray(list)) {
        const map: Record<string, RuntimeUpdateInfo> = {}
        let count = 0
        for (const item of list) {
          if (item && item.name) {
            map[item.name] = item
            if (item.has_update) count++
          }
        }
        runtimeUpdates.value = map
        if (count > 0) {
          notification.value = `تم العثور على ${count} تحديث متاح للحزم والمحركات.`
        } else {
          notification.value = 'جميع الحزم والمحركات محدثة إلى أحدث إصدار مستقر.'
        }
      }
    } catch (err: any) {
      console.warn("Check updates error:", err)
    }
  }
  isCheckingUpdates.value = false
}

export async function triggerDownloadRuntime(name: string) {
  const app = (window as any).go?.main?.App
  if (!app?.UpgradeRuntime || isDownloading(name)) return

  downloads.value[name] = { stage: 'preparing' }
  notification.value = t('download_started', { name })
  try {
    const result = await app.UpgradeRuntime(name)
    downloads.value[name] = { stage: result === 'restart_needed' ? 'restart' : 'done' }
    const update = runtimeUpdates.value[name]
    if (update) {
      update.has_update = false
      update.current_version = update.latest_version
    }
    notification.value = t('download_done', { name })
    await refreshRuntimes()
  } catch (err: any) {
    const error = String(err?.message || err)
    downloads.value[name] = { stage: 'error', error }
    notification.value = t('download_failed', { name, error })
  }
}
