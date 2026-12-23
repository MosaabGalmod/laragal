import { ref, computed } from 'vue'
import { currentLang, t } from '../store/i18n'
import { notification } from '../store/ui'
import { mapSiteItem, sites, activeFilter, webSitesCount, loadSites } from '../store/sites'

export const projectsDirectory = ref('C:/laragal/sites')

export const recentDirectories = ref<string[]>([])

export const showDirModal = ref(false)

export const customDirInput = ref('')

export const normalizedProjectsDir = computed(() => {
  return (projectsDirectory.value || '').replace(/\\/g, '/')
})

export const normalizedRecentDirs = computed(() => {
  const current = normalizedProjectsDir.value
  const list = recentDirectories.value.map(d => (d || '').replace(/\\/g, '/')).filter(Boolean)
  if (current && !list.includes(current)) {
    list.unshift(current)
  }
  return Array.from(new Set(list))
})

export const suggestedPaths = computed(() => {
  const defaults = ['D:/projects', 'C:/laragal/sites', 'C:/projects']
  const set = new Set<string>()
  if (normalizedProjectsDir.value) set.add(normalizedProjectsDir.value)
  for (const p of normalizedRecentDirs.value) {
    if (p) set.add(p)
  }
  for (const d of defaults) {
    set.add(d)
  }
  return Array.from(set).slice(0, 5)
})

export async function loadRecentDirectories() {
  if ((window as any).go?.main?.App?.GetRecentDirectories) {
    try {
      const rec = await (window as any).go.main.App.GetRecentDirectories()
      if (Array.isArray(rec)) {
        recentDirectories.value = rec.map((p: string) => (p || '').replace(/\\/g, '/'))
      }
    } catch (e) {
      console.warn("Could not load recent directories:", e)
    }
  }
}

export async function switchRecentDirectory(event: Event) {
  const target = event.target as HTMLSelectElement
  const chosen = (target.value || '').replace(/\\/g, '/')
  if (!chosen || chosen === normalizedProjectsDir.value) return
  projectsDirectory.value = chosen
  if ((window as any).go?.main?.App?.SetProjectsDirectory) {
    try {
      const s = await (window as any).go.main.App.SetProjectsDirectory(chosen)
      notification.value = `${t('projects_dir_updated')} ${chosen}`
      if (Array.isArray(s)) {
        sites.value = s.map(mapSiteItem)
        if (webSitesCount.value === 0 && sites.value.length > 0) {
          activeFilter.value = 'all'
        } else {
          activeFilter.value = 'web'
        }
      }
      await loadRecentDirectories()
    } catch (e: any) {
      notification.value = `${t('error_changing_dir')}: ${e?.message || e}`
    }
  }
}

export function changeProjectsDirectory() {
  customDirInput.value = normalizedProjectsDir.value
  showDirModal.value = true
}

export async function applyCustomDirectory() {
  const p = customDirInput.value.trim()
  if (!p) return
  showDirModal.value = false
  const norm = p.replace(/\\/g, '/')
  projectsDirectory.value = norm
  if ((window as any).go?.main?.App?.SetProjectsDirectory) {
    try {
      const sitesList = await (window as any).go.main.App.SetProjectsDirectory(norm)
      notification.value = `${t('projects_dir_updated')} ${norm}`
      if (Array.isArray(sitesList)) {
        sites.value = sitesList.map(mapSiteItem)
        if (webSitesCount.value === 0 && sites.value.length > 0 && activeFilter.value === 'web') {
          activeFilter.value = 'all'
        } else if (webSitesCount.value > 0 && activeFilter.value === 'all') {
          activeFilter.value = 'web'
        }
      }
      await loadRecentDirectories()
    } catch (e: any) {
      notification.value = `${t('error_changing_dir')}: ${e?.message || e}`
    }
  } else {
    notification.value = `${t('projects_dir_updated')} ${norm}`
  }
}

export async function triggerWindowsPicker() {
  if ((window as any).go?.main?.App?.SelectProjectsDirectory) {
    try {
      const newPath = await (window as any).go.main.App.SelectProjectsDirectory(currentLang.value)
      if (newPath) {
        const norm = newPath.replace(/\\/g, '/')
        customDirInput.value = norm
        projectsDirectory.value = norm
        showDirModal.value = false
        notification.value = `${t('projects_dir_updated')} ${norm}`
        await loadSites()
        await loadRecentDirectories()
      }
    } catch (e: any) {
      console.warn("Picker error:", e)
    }
  }
}
