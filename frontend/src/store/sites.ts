import { ref, computed } from 'vue'
import { t } from '../store/i18n'
import { notification } from '../store/ui'

export const runningProjects = ref<Record<string, boolean>>({})

export async function toggleProjectApp(site: SiteItem) {
  const isRunning = runningProjects.value[site.domain] || false
  const pName = site.name || site.domain
  if (isRunning) {
    if ((window as any).go?.main?.App?.StopProjectApp) {
      await (window as any).go.main.App.StopProjectApp(pName)
    }
    runningProjects.value[site.domain] = false
    notification.value = `تم إيقاف تطبيق ${pName}.`
  } else {
    notification.value = `جاري تشغيل تطبيق ${pName}...`
    if ((window as any).go?.main?.App?.StartProjectApp) {
      try {
        const ok = await (window as any).go.main.App.StartProjectApp(site.path || site.root_path, site.proxy_port || 8080)
        if (ok) {
          runningProjects.value[site.domain] = true
          notification.value = `تم تشغيل خادم تطبيق ${pName} بنجاح على المنفذ :${site.proxy_port || 8080}.`
          return
        }
      } catch (err: any) {
        notification.value = `تعذر تشغيل تطبيق ${pName}: ${err?.message || err}`
        return
      }
    }
    runningProjects.value[site.domain] = true
  }
}

export interface SiteItem {
  name?: string
  domain: string
  path?: string
  root_path: string
  php_version?: string
  php_port?: number
  proxy_port?: number
  project_type?: string
  type_label?: string
  is_web?: boolean
  requested_php?: string
}

export function mapSiteItem(item: any): SiteItem {
  const isWeb = item.is_web !== undefined ? Boolean(item.is_web) : (item.IsWeb !== undefined ? Boolean(item.IsWeb) : true)
  const projectType = item.project_type || item.ProjectType || (isWeb ? 'php' : 'non_web')
  let typeLabel = item.type_label || item.TypeLabel || ''
  if (!typeLabel) {
    if (projectType === 'laravel') typeLabel = 'Laravel'
    else if (projectType === 'wordpress') typeLabel = 'WordPress'
    else if (projectType === 'php') typeLabel = 'PHP'
    else if (projectType === 'go') typeLabel = 'Go'
    else if (projectType === 'rust') typeLabel = 'Rust'
    else if (projectType === 'dotnet') typeLabel = '.NET / C#'
    else if (projectType === 'python') typeLabel = 'Python'
    else if (projectType === 'ruby') typeLabel = 'Ruby'
    else if (projectType === 'java') typeLabel = 'Java'
    else if (projectType === 'flutter') typeLabel = 'Flutter Web'
    else if (projectType === 'static') typeLabel = 'HTML / ثابت'
    else if (projectType === 'node') typeLabel = 'Node.js'
    else typeLabel = 'غير ويب / ملفات'
  }
  const rawPhp = item.php_version || item.PHPVersion || ''
  const isPhpType = projectType === 'laravel' || projectType === 'wordpress' || projectType === 'php'
  const phpVersion = rawPhp ? (rawPhp.startsWith('PHP') ? rawPhp : `PHP ${rawPhp}`) : (isWeb && isPhpType ? 'PHP 8.3' : '')

  return {
    name: item.name || item.Name || item.domain || item.Domain || '',
    domain: item.domain || item.Domain || '',
    path: item.path || item.Path || '',
    root_path: item.root_path || item.RootPath || '',
    php_version: phpVersion,
    php_port: item.php_port !== undefined ? item.php_port : (item.PHPPort !== undefined ? item.PHPPort : (isWeb && isPhpType ? 9083 : 0)),
    proxy_port: item.proxy_port || item.ProxyPort || (projectType === 'go' ? 8080 : 0),
    project_type: projectType,
    type_label: typeLabel,
    is_web: isWeb,
    requested_php: item.requested_php || '',
  }
}

export const sites = ref<SiteItem[]>([])

export const activeFilter = ref<'web' | 'all' | 'laravel' | 'php' | 'go' | 'rust' | 'dotnet' | 'python' | 'node' | 'flutter' | 'non_web'>('web')

export const searchQuery = ref('')

export const isSyncingHosts = ref(false)

export const webSites = computed(() => sites.value.filter(s => s.is_web))

export const webSitesCount = computed(() => webSites.value.length)

export const laravelSitesCount = computed(() => sites.value.filter(s => s.project_type === 'laravel').length)

export const phpSitesCount = computed(() => sites.value.filter(s => s.project_type === 'php').length)

export const goSitesCount = computed(() => sites.value.filter(s => s.project_type === 'go' || s.project_type === 'proxy').length)

export const rustSitesCount = computed(() => sites.value.filter(s => s.project_type === 'rust').length)

export const dotnetSitesCount = computed(() => sites.value.filter(s => s.project_type === 'dotnet').length)

export const pythonSitesCount = computed(() => sites.value.filter(s => s.project_type === 'python').length)

export const nodeSitesCount = computed(() => sites.value.filter(s => s.project_type === 'node').length)

export const flutterSitesCount = computed(() => sites.value.filter(s => s.project_type === 'flutter').length)

export const nonWebCount = computed(() => sites.value.filter(s => !s.is_web).length)

export const filteredSites = computed(() => {
  let list = sites.value

  if (activeFilter.value === 'web') {
    list = list.filter(s => s.is_web)
  } else if (activeFilter.value === 'laravel') {
    list = list.filter(s => s.project_type === 'laravel')
  } else if (activeFilter.value === 'php') {
    list = list.filter(s => s.project_type === 'php')
  } else if (activeFilter.value === 'go') {
    list = list.filter(s => s.project_type === 'go' || s.project_type === 'proxy')
  } else if (activeFilter.value === 'rust') {
    list = list.filter(s => s.project_type === 'rust')
  } else if (activeFilter.value === 'dotnet') {
    list = list.filter(s => s.project_type === 'dotnet')
  } else if (activeFilter.value === 'python') {
    list = list.filter(s => s.project_type === 'python')
  } else if (activeFilter.value === 'node') {
    list = list.filter(s => s.project_type === 'node')
  } else if (activeFilter.value === 'flutter') {
    list = list.filter(s => s.project_type === 'flutter')
  } else if (activeFilter.value === 'non_web') {
    list = list.filter(s => !s.is_web)
  }

  const q = searchQuery.value.trim().toLowerCase()
  if (q) {
    list = list.filter(s => {
      const name = (s.name || '').toLowerCase()
      const domain = (s.domain || '').toLowerCase()
      const path = (s.path || s.root_path || '').toLowerCase()
      return name.includes(q) || domain.includes(q) || path.includes(q)
    })
  }

  return list
})

export function getDocRootRelative(site: SiteItem): string {
  if (!site.path || !site.root_path || site.path === site.root_path) {
    return ''
  }
  const normPath = site.path.replace(/\\/g, '/').replace(/\/$/, '')
  const normRoot = site.root_path.replace(/\\/g, '/').replace(/\/$/, '')
  if (normRoot.startsWith(normPath)) {
    const sub = normRoot.slice(normPath.length).replace(/^\//, '')
    return sub ? `/${sub}` : ''
  }
  return ''
}

export function isPhpProject(site: SiteItem): boolean {
  return Boolean(site.is_web && (site.project_type === 'laravel' || site.project_type === 'wordpress' || site.project_type === 'php' || (site.php_port || 0) > 0))
}

export function extractPhpVersionNumber(ver?: string): string {
  return ver?.replace(/PHP\s*/i, '').trim() || '8.3'
}

export const phpPort = (version: string) => {
  const [major, minor] = version.split('.').map(Number)
  return 9000 + major * 10 + minor
}

export async function updateSitePHPVersion(site: SiteItem, event: Event) {
  const target = event.target as HTMLSelectElement
  const newVer = target.value
  const targetPath = site.path || site.root_path || site.domain
  if (!targetPath || !newVer) return

  if ((window as any).go?.main?.App?.SetProjectPHPVersion) {
    try {
      const updated = await (window as any).go.main.App.SetProjectPHPVersion(targetPath, newVer)
      site.php_version = `PHP ${newVer}`
      site.php_port = phpPort(newVer)
      notification.value = `${t('php_version_changed')} ${site.domain} ➔ PHP ${newVer}`
      if (Array.isArray(updated)) {
        sites.value = updated.map(mapSiteItem)
      }
    } catch (e: any) {
      notification.value = `${t('error_changing_php')}: ${e?.message || e}`
    }
  } else {
    site.php_version = `PHP ${newVer}`
    site.php_port = phpPort(newVer)
    notification.value = `${t('php_version_changed')} ${site.domain} ➔ PHP ${newVer}`
  }
}

export async function loadSites() {
  if ((window as any).go?.main?.App?.GetSites) {
    try {
      let s = await (window as any).go.main.App.GetSites()
      if (Array.isArray(s) && s.length === 0 && (window as any).go?.main?.App?.ScanProjects) {
        s = await (window as any).go.main.App.ScanProjects()
      }
      if (Array.isArray(s)) {
        sites.value = s.map(mapSiteItem)
        if (webSitesCount.value === 0 && sites.value.length > 0 && activeFilter.value === 'web') {
          activeFilter.value = 'all'
        } else if (webSitesCount.value > 0 && activeFilter.value === 'all') {
          activeFilter.value = 'web'
        }
      }
    } catch (e) {
      console.warn("Could not load sites:", e)
    }
  }
}

export async function syncHostsNow() {
  isSyncingHosts.value = true
  try {
    if ((window as any).go?.main?.App?.SyncHosts) {
      const msg = await (window as any).go.main.App.SyncHosts()
      notification.value = msg
    } else {
      notification.value = 'تمت مزامنة النطاقات مع ملف hosts وتحديث DNS بنجاح.'
    }
  } catch (err: any) {
    notification.value = `حدث خطأ أثناء مزامنة النطاقات: ${err?.message || err}`
  } finally {
    isSyncingHosts.value = false
  }
}
