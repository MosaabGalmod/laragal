import { ref } from 'vue'
import { t } from '../store/i18n'
import { notification } from '../store/ui'
import { phpPort } from '../store/sites'

export const confirmService = ref<ServiceItem | null>(null)

export const togglingServices = ref<Set<string>>(new Set())

export const startOnBoot = ref(false)

export interface ServiceItem {
  id: string
  name_key: string
  desc_key: string
  port: number
  running: boolean
  url?: string
  credentials?: {
    host?: string
    user?: string
    password?: string
    database?: string
    smtp_host?: string
    smtp_port?: number
    web_port?: number
    info?: string
  }
}

export const services = ref<ServiceItem[]>([
  {
    id: 'caddy',
    name_key: 'service_caddy',
    desc_key: 'service_caddy_desc',
    port: 443,
    running: true,
    url: 'http://localhost:2019',
    credentials: {
      host: 'localhost',
      info: 'Admin: :2019 / SSL Root'
    }
  },
  {
    id: 'php-8.5',
    name_key: 'service_php85',
    desc_key: 'service_php85_desc',
    port: 9085,
    running: false,
    credentials: {
      host: '127.0.0.1',
      info: 'FastCGI / 8 Workers'
    }
  },
  {
    id: 'php-8.4',
    name_key: 'service_php84',
    desc_key: 'service_php84_desc',
    port: 9084,
    running: true,
    credentials: {
      host: '127.0.0.1',
      info: 'FastCGI / 8 Workers'
    }
  },
  {
    id: 'php-8.3',
    name_key: 'service_php83',
    desc_key: 'service_php83_desc',
    port: 9083,
    running: true,
    credentials: {
      host: '127.0.0.1',
      info: 'FastCGI / 8 Workers'
    }
  },
  {
    id: 'mysql',
    name_key: 'service_mysql',
    desc_key: 'service_mysql_desc',
    port: 3306,
    running: true,
    credentials: {
      host: '127.0.0.1',
      user: 'root',
      password: '',
      database: 'laravel'
    }
  },
  {
    id: 'redis',
    name_key: 'service_redis',
    desc_key: 'service_redis_desc',
    port: 6379,
    running: false,
    credentials: {
      host: '127.0.0.1',
      password: ''
    }
  },
  {
    id: 'mailpit',
    name_key: 'service_mailpit',
    desc_key: 'service_mailpit_desc',
    port: 1025,
    running: true,
    url: 'http://127.0.0.1:8025',
    credentials: {
      smtp_host: '127.0.0.1',
      smtp_port: 1025,
      web_port: 8025
    }
  },
])

export const newProject = ref({
  name: '',
  type: 'laravel',
  php: '8.3'
})

export const phpVersions = ref<string[]>([])

// Only installed engines get a service card and a place in the version lists
export async function loadPHPVersions() {
  const list = await (window as any).go?.main?.App?.InstalledPHPVersions?.()
  if (!Array.isArray(list) || list.length === 0) return
  phpVersions.value = list
  if (!list.includes(newProject.value.php)) newProject.value.php = list[list.length - 1]

  const others = services.value.filter(s => !s.id.startsWith('php-'))
  const cards = list.map(v => ({
    id: `php-${v}`,
    name_key: `service_php:${v}`,
    desc_key: `service_php_desc:${v}`,
    port: phpPort(v),
    running: false,
    credentials: { host: '127.0.0.1', info: 'FastCGI / 8 Workers' }
  }))
  services.value = [others[0], ...cards, ...others.slice(1)]
  await loadServices()
}

export async function loadServices() {
  if ((window as any).go?.main?.App?.GetServices) {
    try {
      const live = await (window as any).go.main.App.GetServices()
      if (Array.isArray(live)) {
        for (const ls of live) {
          const match = services.value.find(s => s.id === ls.name)
          if (match) {
            match.running = Boolean(ls.running)
          }
        }
      }
    } catch (e) {
      console.warn("Could not load services:", e)
    }
  }
}

export async function checkPortConflicts() {
  if ((window as any).go?.main?.App?.CheckPortConflict) {
    try {
      const msg = await (window as any).go.main.App.CheckPortConflict(443)
      if (msg) {
        notification.value = msg
      }
    } catch (e) {
      console.warn("CheckPortConflict err:", e)
    }
  }
}

// Custom service toggle: immediate toggle without blocking modal
export async function promptToggleService(service: ServiceItem) {
  if (togglingServices.value.has(service.id)) return
  togglingServices.value.add(service.id)
  togglingServices.value = new Set(togglingServices.value)

  try {
    if ((window as any).go?.main?.App?.ToggleService) {
      const originalState = service.running
      try {
        const running = await (window as any).go.main.App.ToggleService(service.id)
        service.running = Boolean(running)
        if (running) {
          notification.value = t('service_started_msg', { service: t(service.name_key) })
        } else {
          notification.value = t('service_stopped_msg', { service: t(service.name_key) })
        }
        await loadServices()
      } catch (err: any) {
        service.running = originalState
        notification.value = t('service_toggle_error', { service: t(service.name_key), error: err?.message || err })
        await loadServices()
      }
    } else {
      service.running = !service.running
      if (service.running) {
        notification.value = t('service_started_msg', { service: t(service.name_key) })
      } else {
        notification.value = t('service_stopped_msg', { service: t(service.name_key) })
      }
    }
  } finally {
    togglingServices.value.delete(service.id)
    togglingServices.value = new Set(togglingServices.value)
  }
}

export async function executeStopService() {
  if (!confirmService.value) return
  const s = confirmService.value
  if ((window as any).go?.main?.App?.ToggleService) {
    try {
      const running = await (window as any).go.main.App.ToggleService(s.id)
      s.running = Boolean(running)
      if (!running) {
        notification.value = `تم إيقاف ${t(s.name_key)} بنجاح.`
      } else {
        notification.value = `تعذر إيقاف ${t(s.name_key)}.`
      }
      await loadServices()
    } catch (err: any) {
      notification.value = `تعذر إيقاف ${t(s.name_key)}: ${err?.message || err}`
      await loadServices()
    }
  } else {
    s.running = false
    notification.value = `تم إيقاف ${t(s.name_key)} بنجاح.`
  }
  confirmService.value = null
}

export async function installSSL() {
  if ((window as any).go?.main?.App?.InstallSSLTrust) {
    try {
      const res = await (window as any).go.main.App.InstallSSLTrust()
      notification.value = res || t('success_ssl')
      return
    } catch (err: any) {
      notification.value = `خطأ أثناء تثبيت الشهادة: ${err}`
      return
    }
  }
  notification.value = t('success_ssl')
}

export async function toggleStartOnBoot() {
  const target = !startOnBoot.value
  if ((window as any).go?.main?.App?.SetStartOnBoot) {
    try {
      await (window as any).go.main.App.SetStartOnBoot(target)
      startOnBoot.value = target
      notification.value = target ? t('start_on_boot_enabled') : t('start_on_boot_disabled')
      return
    } catch (err: any) {
      notification.value = `خطأ أثناء ضبط التشغيل مع ويندوز: ${err}`
      return
    }
  }
  startOnBoot.value = target
  notification.value = target ? t('start_on_boot_enabled') : t('start_on_boot_disabled')
}
