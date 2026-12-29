import { ref } from 'vue'
import { t } from '../store/i18n'
import { notification } from '../store/ui'
import { type SiteItem, mapSiteItem, sites, getDocRootRelative, extractPhpVersionNumber, phpPort, loadSites } from '../store/sites'
import { projectsDirectory } from '../store/directories'
import { newProject } from '../store/services'

export const showNewModal = ref(false)

export const projectError = ref('')

export const showSettingsModal = ref(false)

export const selectedSiteForConfig = ref<SiteItem | null>(null)

export const settingsForm = ref({
  type: '',
  doc_root: '',
  proxy_port: 0,
  php_version: '',
  is_ignored: false,
})

export const showDiagModal = ref(false)

export const selectedSiteForDiag = ref<SiteItem | null>(null)

export const diagResult = ref<any | null>(null)

export const isDiagnosing = ref(false)

export const isFixingEnv = ref(false)

export const discoveredDatabases = ref<any[]>([])

export const isImportingDB = ref(false)

export const dbImportSuccess = ref(false)

export function openSettingsModal(site: SiteItem) {
  selectedSiteForConfig.value = site
  const relDoc = getDocRootRelative(site).replace(/^\//, '')
  settingsForm.value = {
    type: site.project_type || '',
    doc_root: relDoc,
    proxy_port: site.proxy_port || 0,
    php_version: site.php_version ? `PHP ${extractPhpVersionNumber(site.php_version)}` : '',
    is_ignored: false,
  }
  showSettingsModal.value = true
}

export async function applyProjectSettings() {
  if (!selectedSiteForConfig.value) return
  const site = selectedSiteForConfig.value
  const targetPath = site.path || site.root_path || site.domain

  const payload = {
    type: settingsForm.value.type,
    doc_root: settingsForm.value.doc_root.trim(),
    proxy_port: Number(settingsForm.value.proxy_port) || 0,
    php_version: settingsForm.value.php_version,
    is_ignored: settingsForm.value.is_ignored,
  }

  if ((window as any).go?.main?.App?.SaveProjectSettings) {
    try {
      const updated = await (window as any).go.main.App.SaveProjectSettings(targetPath, payload)
      if (Array.isArray(updated)) {
        sites.value = updated.map(mapSiteItem)
      }
      notification.value = t('settings_saved')
    } catch (e: any) {
      notification.value = `خطأ أثناء حفظ الإعدادات: ${e?.message || e}`
    }
  } else {
    notification.value = t('settings_saved')
  }

  showSettingsModal.value = false
}

export async function runDiagnostics(site: SiteItem) {
  const targetPath = site.path || site.root_path || site.domain
  isDiagnosing.value = true
  discoveredDatabases.value = []
  dbImportSuccess.value = false
  if ((window as any).go?.main?.App?.DiagnoseProject) {
    try {
      const res = await (window as any).go.main.App.DiagnoseProject(targetPath)
      diagResult.value = res
      // Scan for legacy schemas / databases
      if ((window as any).go?.main?.App?.ScanProjectDatabases) {
        const dbs = await (window as any).go.main.App.ScanProjectDatabases(targetPath)
        discoveredDatabases.value = dbs || []
      }
    } catch (e: any) {
      console.warn("Diagnostics error:", e)
    }
  } else {
    diagResult.value = {
      project_path: targetPath,
      domain: site.domain,
      project_type: site.project_type || 'php',
      php_version: site.php_version || 'PHP 8.3',
      php_port: site.php_port || 9083,
      proxy_port: site.proxy_port || 0,
      doc_root: site.root_path,
      doc_root_exists: true,
      has_index_file: true,
      index_file: 'index.php',
      has_env_file: true,
      has_vendor_dir: true,
      is_port_active: true,
      status: 'healthy',
      issues: [],
      suggestions: [],
    }
  }
  isDiagnosing.value = false
}

export async function openDiagnosticsModal(site: SiteItem) {
  selectedSiteForDiag.value = site
  showDiagModal.value = true
  await runDiagnostics(site)
}

export async function triggerFixEnv() {
  if (!selectedSiteForDiag.value) return
  const targetPath = selectedSiteForDiag.value.path || selectedSiteForDiag.value.root_path || selectedSiteForDiag.value.domain
  isFixingEnv.value = true
  if ((window as any).go?.main?.App?.FixProjectEnv) {
    try {
      const ok = await (window as any).go.main.App.FixProjectEnv(targetPath)
      if (ok) {
        notification.value = t('env_fixed_success')
        await runDiagnostics(selectedSiteForDiag.value)
      } else {
        notification.value = t('env_fix_failed')
      }
    } catch (e: any) {
      notification.value = `تعذر إنشاء .env: ${e?.message || e}`
    }
  }
  isFixingEnv.value = false
}

export async function importDiscoveredDatabase(candidate: any) {
  if (!selectedSiteForDiag.value) return
  const targetPath = selectedSiteForDiag.value.path || selectedSiteForDiag.value.root_path || selectedSiteForDiag.value.domain
  isImportingDB.value = true
  try {
    if ((window as any).go?.main?.App?.ImportProjectDatabase) {
      const ok = await (window as any).go.main.App.ImportProjectDatabase(targetPath, candidate)
      if (ok) {
        dbImportSuccess.value = true
        notification.value = t('db_import_success')
        await runDiagnostics(selectedSiteForDiag.value)
      }
    }
  } catch (err: any) {
    console.error("Import database error:", err)
    notification.value = `تعذر استيراد قاعدة البيانات: ${err?.message || err}`
  } finally {
    isImportingDB.value = false
  }
}

export function openNewModal() {
  projectError.value = ''
  newProject.value.name = ''
  showNewModal.value = true
}

// Instant custom field validation
export function validateProjectName(): boolean {
  const val = newProject.value.name.trim()
  if (!val) {
    projectError.value = t('val_name_required')
    return false
  }
  if (!/^[a-z0-9-]+$/.test(val)) {
    projectError.value = t('val_name_invalid')
    return false
  }
  const domain = `${val.toLowerCase()}.test`
  if (sites.value.some(s => s.domain.toLowerCase() === domain)) {
    projectError.value = t('val_name_exists')
    return false
  }
  projectError.value = ''
  return true
}

export async function handleCreateProject() {
  // Validate custom rules before proceeding
  if (!validateProjectName()) return

  const projectName = newProject.value.name.trim().toLowerCase()
  const domain = `${projectName}.test`
  const port = phpPort(newProject.value.php)
  const rootPath = `${projectsDirectory.value.replace(/\\/g, '/')}/${projectName}/public`

  if ((window as any).go?.main?.App?.CreateProject) {
    try {
      await (window as any).go.main.App.CreateProject(projectName, newProject.value.type, newProject.value.php)
      await loadSites()
    } catch (e: any) {
      projectError.value = String(e?.message || e)
      return
    }
  } else {
    sites.value.push(mapSiteItem({
      name: projectName,
      domain,
      root_path: rootPath,
      php_version: `PHP ${newProject.value.php}`,
      php_port: port,
      project_type: newProject.value.type,
      type_label: newProject.value.type === 'laravel' ? 'Laravel' : 'PHP',
      is_web: true,
    }))
  }

  notification.value = `تم إنشاء المشروع «${projectName}» بنجاح وضبط رابط https://${domain} الموثوق بـ SSL.`
  showNewModal.value = false
  newProject.value.name = ''
  projectError.value = ''
}
