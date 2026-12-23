import { ref, computed, watch } from 'vue'

export const appUpdate = ref<{ current: string; latest: string; url: string }>({ current: '', latest: '', url: '' })

export const appVersion = computed(() => (appUpdate.value.current ? `v${appUpdate.value.current}` : ''))

export async function checkAppUpdate() {
  const info = await (window as any).go?.main?.App?.CheckAppUpdate?.()
  if (info) appUpdate.value = info
}

// Dark theme preference persistence
export const isDark = ref(localStorage.getItem('laragal_theme') !== 'light')

export const notification = ref('')

export const copiedItem = ref('')

export const showQuitConfirm = ref(false)

// Synchronize dark class to html document element
watch(isDark, (val) => {
  if (val) {
    document.documentElement.classList.add('dark')
    localStorage.setItem('laragal_theme', 'dark')
  } else {
    document.documentElement.classList.remove('dark')
    localStorage.setItem('laragal_theme', 'light')
  }
}, { immediate: true })

export function toggleTheme() {
  isDark.value = !isDark.value
}

// Window control functions connected to Wails backend
export function closeWindow() {
  const w = window as any
  if (w.go?.main?.App?.CloseWindow) {
    w.go.main.App.CloseWindow()
  } else if (w.runtime?.WindowHide) {
    w.runtime.WindowHide()
  } else if (w.runtime?.Quit) {
    w.runtime.Quit()
  }
}

export function toggleMaximize() {
  const w = window as any
  if (w.go?.main?.App?.ToggleMaximizeWindow) {
    w.go.main.App.ToggleMaximizeWindow()
  } else if (w.runtime?.WindowToggleMaximise) {
    w.runtime.WindowToggleMaximise()
  }
}

export function minimizeWindow() {
  const w = window as any
  if (w.go?.main?.App?.MinimizeWindow) {
    w.go.main.App.MinimizeWindow()
  } else if (w.runtime?.WindowMinimise) {
    w.runtime.WindowMinimise()
  }
}

export function promptQuitApp() {
  showQuitConfirm.value = true
}

export function executeQuitApp() {
  showQuitConfirm.value = false
  const w = window as any
  if (w.go?.main?.App?.QuitApp) {
    w.go.main.App.QuitApp()
  } else if (w.runtime?.Quit) {
    w.runtime.Quit()
  }
}

export let toastTimer: any = null

watch(notification, (val) => {
  if (toastTimer) clearTimeout(toastTimer)
  if (val) {
    toastTimer = setTimeout(() => {
      notification.value = ''
    }, 4000)
  }
})

export function copyText(txt: string) {
  navigator.clipboard.writeText(txt)
  copiedItem.value = txt
  setTimeout(() => { copiedItem.value = '' }, 2000)
}

export function openExplorer(path: string) {
  const app = (window as any).go?.main?.App
  if (app?.OpenFolder) {
    app.OpenFolder(path)
  }
}

export function openAdminer(dbName?: string) {
  const app = (window as any).go?.main?.App
  if (app?.OpenAdminer) {
    app.OpenAdminer(dbName || '').catch((err: any) => {
      notification.value = err?.message || String(err)
    })
  } else {
    const dbParam = dbName ? `&db=${encodeURIComponent(dbName)}` : ''
    openBrowser(`http://localhost:3307/?server=127.0.0.1&username=root${dbParam}`)
  }
}

export function openPhpMyAdmin(dbName?: string) {
  const app = (window as any).go?.main?.App
  if (app?.OpenPhpMyAdmin) {
    app.OpenPhpMyAdmin(dbName || '').catch((err: any) => {
      notification.value = err?.message || String(err)
    })
  } else {
    const dbParam = dbName ? `index.php?route=/database/structure&db=${encodeURIComponent(dbName)}` : ''
    openBrowser(`http://localhost:3308/${dbParam}`)
  }
}

export function openBrowser(url: string) {
  const app = (window as any).go?.main?.App
  if (app?.OpenBrowser) {
    app.OpenBrowser(url)
  } else {
    window.open(url, '_blank')
  }
}

export function openVSCode(path: string) {
  const app = (window as any).go?.main?.App
  if (app?.OpenVSCode) {
    app.OpenVSCode(path)
  }
}
