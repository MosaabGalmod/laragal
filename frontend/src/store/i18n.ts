import arLocale from '../locales/ar.json'
import enLocale from '../locales/en.json'
import { ref, watch } from 'vue'

export const currentLang = ref<'ar' | 'en'>('ar')

// Synchronize language and text direction to html document element
watch(currentLang, (lang) => {
  document.documentElement.dir = lang === 'ar' ? 'rtl' : 'ltr'
  document.documentElement.lang = lang
}, { immediate: true })

export const locales: Record<string, Record<string, string>> = {
  ar: arLocale,
  en: enLocale
}

export function t(key: string, params?: Record<string, string | number>): string {
  // "service_php:8.6" fills {version} in the "service_php" entry
  const [base, version] = key.split(':')
  if (version) params = { ...params, version }
  let str = locales[currentLang.value]?.[base] || base
  if (params) {
    for (const [k, v] of Object.entries(params)) {
      str = str.replace(new RegExp(`\\{${k}\\}`, 'g'), String(v))
    }
  }
  return str
}

export function toggleLang() {
  currentLang.value = currentLang.value === 'ar' ? 'en' : 'ar'
}
