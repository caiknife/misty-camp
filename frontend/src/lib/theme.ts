import { computed, ref } from 'vue'

export type ThemeMode = 'system' | 'light' | 'dark'
export type ResolvedTheme = 'light' | 'dark'

export const THEME_ORDER: ThemeMode[] = ['system', 'light', 'dark']

const STORAGE_KEY = 'misty.themeMode'

function readStoredMode(): ThemeMode {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value === 'system' || value === 'light' || value === 'dark') return value
  } catch {
    /* ignore storage errors */
  }
  return 'system'
}

function systemPrefersDark(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-color-scheme: dark)').matches
}

/** The user-selected mode. Persisted in localStorage. */
export const themeMode = ref<ThemeMode>(readStoredMode())
const systemDark = ref(systemPrefersDark())

/** Which palette is actually shown after resolving "system". */
export const resolvedTheme = computed<ResolvedTheme>(() =>
  themeMode.value === 'system' ? (systemDark.value ? 'dark' : 'light') : themeMode.value,
)

let mediaQuery: MediaQueryList | null = null
let started = false

function applyTheme() {
  const root = document.documentElement
  const theme = resolvedTheme.value
  root.dataset.theme = theme
  const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')
  if (meta) meta.content = theme === 'dark' ? '#0e0f12' : '#f4f5f8'
}

export function initTheme() {
  applyTheme()
  if (started) return
  started = true
  mediaQuery = window.matchMedia('(prefers-color-scheme: dark)')
  const onChange = (event: MediaQueryListEvent) => {
    systemDark.value = event.matches
    applyTheme()
  }
  mediaQuery.addEventListener('change', onChange)
}

export function nextThemeMode(mode: ThemeMode): ThemeMode {
  const index = THEME_ORDER.indexOf(mode)
  return THEME_ORDER[(index + 1) % THEME_ORDER.length] ?? 'system'
}

/** Cycle: 跟随系统 → 亮色 → 暗色 → 跟随系统. Returns the new mode. */
export function cycleTheme(): ThemeMode {
  themeMode.value = nextThemeMode(themeMode.value)
  try {
    localStorage.setItem(STORAGE_KEY, themeMode.value)
  } catch {
    /* ignore storage errors */
  }
  applyTheme()
  return themeMode.value
}

export function themeIconName(mode: ThemeMode): string {
  if (mode === 'light') return 'sun'
  if (mode === 'dark') return 'moon'
  return 'theme-system'
}
