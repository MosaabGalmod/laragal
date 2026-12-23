<template>
  <div :dir="currentLang === 'ar' ? 'rtl' : 'ltr'" class="h-screen w-screen flex flex-col overflow-hidden bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100 transition-colors duration-150 select-none">
    <AppHeader />
    <AppToast />

    <!-- ================= MAIN SCROLLABLE CONTENT ================= -->
    <main class="flex-1 overflow-y-auto px-6 lg:px-8 py-5 space-y-6">
      <AlertBanners />
      <ProjectsOverview />
      <SitesSection />
    </main>

    <StatusBar />
    <NewProjectModal />
    <StopServiceModal />
    <QuitModal />
    <DownloadsModal />
    <DirectoryModal />
    <SettingsModal />
    <DiagnosticsModal />
  </div>
</template>

<script setup lang="ts">
import { onMounted } from 'vue'
import { currentLang } from './store/i18n'
import { checkAppUpdate } from './store/ui'
import { mapSiteItem, sites, activeFilter, webSitesCount, loadSites } from './store/sites'
import { projectsDirectory, loadRecentDirectories } from './store/directories'
import { services, loadPHPVersions, loadServices, checkPortConflicts, startOnBoot } from './store/services'
import { type RuntimeUpdateInfo, runtimeUpdates, downloads, isDownloading } from './store/runtimes'
import AppHeader from './components/AppHeader.vue'
import AppToast from './components/AppToast.vue'
import AlertBanners from './components/AlertBanners.vue'
import ProjectsOverview from './components/ProjectsOverview.vue'
import SitesSection from './components/SitesSection.vue'
import StatusBar from './components/StatusBar.vue'
import NewProjectModal from './components/NewProjectModal.vue'
import StopServiceModal from './components/StopServiceModal.vue'
import QuitModal from './components/QuitModal.vue'
import DownloadsModal from './components/DownloadsModal.vue'
import DirectoryModal from './components/DirectoryModal.vue'
import SettingsModal from './components/SettingsModal.vue'
import DiagnosticsModal from './components/DiagnosticsModal.vue'

onMounted(async () => {
  // Listen for backend asynchronous updates so the UI reflects live status without freezing
  const rt = (window as any).runtime
  if (rt?.EventsOn) {
    rt.EventsOn('sites-updated', (s: any) => {
      if (Array.isArray(s)) {
        sites.value = s.map(mapSiteItem)
        if (webSitesCount.value === 0 && sites.value.length > 0 && activeFilter.value === 'web') {
          activeFilter.value = 'all'
        } else if (webSitesCount.value > 0 && activeFilter.value === 'all') {
          activeFilter.value = 'web'
        }
      }
    })
    rt.EventsOn('services-updated', (live: any) => {
      if (Array.isArray(live)) {
        for (const ls of live) {
          const match = services.value.find(s => s.id === ls.name)
          if (match) match.running = Boolean(ls.running)
        }
      }
    })
    rt.EventsOn('download-progress', (data: any) => {
      if (data && isDownloading(data.name)) {
        downloads.value[data.name] = {
          stage: 'downloading',
          percent: Number(data.percent) || 0,
          received: Number(data.downloaded) || 0,
          total: Number(data.total) || 0
        }
      }
    })
    rt.EventsOn('download-stage', (data: any) => {
      if (data && isDownloading(data.name)) downloads.value[data.name] = { stage: data.stage }
    })
    rt.EventsOn('runtime-updates', (list: any) => {
      if (Array.isArray(list)) {
        const map: Record<string, RuntimeUpdateInfo> = {}
        for (const item of list) {
          if (item && item.name) {
            map[item.name] = item
          }
        }
        runtimeUpdates.value = map
        loadPHPVersions()
        checkAppUpdate()
      }
    })
    rt.EventsOn('start-on-boot-updated', (val: any) => {
      startOnBoot.value = Boolean(val)
    })
  }

  if ((window as any).go?.main?.App?.GetStartOnBoot) {
    try {
      startOnBoot.value = await (window as any).go.main.App.GetStartOnBoot()
    } catch (e) {
      console.warn("Could not load start-on-boot setting:", e)
    }
  }

  if ((window as any).go?.main?.App?.GetProjectsDirectory) {
    try {
      const p = await (window as any).go.main.App.GetProjectsDirectory()
      if (p) projectsDirectory.value = p.replace(/\\/g, '/')
    } catch (e) {
      console.warn("Could not load projects directory:", e)
    }
  }
  Promise.all([
    loadRecentDirectories(),
    loadSites(),
    loadPHPVersions().then(loadServices),
    checkAppUpdate(),
    checkPortConflicts()
  ])
})
</script>
