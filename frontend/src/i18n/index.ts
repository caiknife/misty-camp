import { computed, ref } from 'vue'
import rawMessages from './locales.json'

/**
 * Lightweight, dependency-free i18n layer.
 *
 * - The catalog lives in locales.json: one flat dictionary per supported locale.
 * - `t(key, params)` reads `resolvedLocale` so Vue templates and computed
 *   properties update immediately when the language changes.
 * - "system" resolves navigator.languages to one of the supported locales and
 *   is re-evaluated on the browser's `languagechange` event.
 */

export const SUPPORTED_LOCALES = ['zh-Hans', 'zh-Hant', 'en', 'ja', 'fr', 'de', 'es', 'it', 'ko'] as const
export type SupportedLocale = (typeof SUPPORTED_LOCALES)[number]

export const LANGUAGE_ORDER = [
  'system',
  'zh-Hans',
  'zh-Hant',
  'en',
  'ja',
  'fr',
  'de',
  'es',
  'it',
  'ko',
] as const
export type LanguageMode = (typeof LANGUAGE_ORDER)[number]

export const LANGUAGE_NATIVE_NAMES: Record<SupportedLocale, string> = {
  'zh-Hans': '简体中文',
  'zh-Hant': '繁體中文',
  en: 'English',
  ja: '日本語',
  fr: 'Français',
  de: 'Deutsch',
  es: 'Español',
  it: 'Italiano',
  ko: '한국어',
}

// A compact language badge shown in the picker button. System mode uses the
// globe AppIcon instead of a glyph.
export const LANGUAGE_GLYPHS: Record<LanguageMode, string> = {
  system: '',
  'zh-Hans': '中',
  'zh-Hant': '繁',
  en: 'EN',
  ja: 'あ',
  fr: 'FR',
  de: 'DE',
  es: 'ES',
  it: 'IT',
  ko: '한',
}

const HTML_LANGUAGE: Record<SupportedLocale, string> = {
  'zh-Hans': 'zh-CN',
  'zh-Hant': 'zh-TW',
  en: 'en',
  ja: 'ja',
  fr: 'fr',
  de: 'de',
  es: 'es',
  it: 'it',
  ko: 'ko',
}

export function languageGlyph(mode: LanguageMode): string {
  return LANGUAGE_GLYPHS[mode]
}

const messages = rawMessages as Record<SupportedLocale, Record<string, string>>
const STORAGE_KEY = 'misty.languageMode'

function readStoredMode(): LanguageMode {
  try {
    const value = localStorage.getItem(STORAGE_KEY)
    if (value && (LANGUAGE_ORDER as readonly string[]).includes(value)) return value as LanguageMode
  } catch {
    /* ignore storage errors */
  }
  return 'system'
}

function matchLocale(tag: string): SupportedLocale | null {
  const lower = tag.toLowerCase()
  if (lower.startsWith('zh')) return /(hant|tw|hk|mo)/.test(lower) ? 'zh-Hant' : 'zh-Hans'
  if (lower.startsWith('ja')) return 'ja'
  if (lower.startsWith('ko')) return 'ko'
  if (lower.startsWith('fr')) return 'fr'
  if (lower.startsWith('de')) return 'de'
  if (lower.startsWith('es')) return 'es'
  if (lower.startsWith('it')) return 'it'
  if (lower.startsWith('en')) return 'en'
  return null
}

export function detectSystemLocale(): SupportedLocale {
  if (typeof navigator === 'undefined') return 'en'
  const tags = navigator.languages?.length ? navigator.languages : [navigator.language]
  for (const tag of tags) {
    const locale = matchLocale(tag)
    if (locale) return locale
  }
  return 'en'
}

export const languageMode = ref<LanguageMode>(readStoredMode())
export const systemLocale = ref<SupportedLocale>(detectSystemLocale())

export const resolvedLocale = computed<SupportedLocale>(() =>
  languageMode.value === 'system' ? systemLocale.value : languageMode.value,
)

/** BCP 47 tag for Intl formatting in the active interface language. */
export const localeTag = computed(() => HTML_LANGUAGE[resolvedLocale.value])

function message(locale: SupportedLocale, key: string): string | undefined {
  return messages[locale]?.[key]
}

/** Translate a flat dictionary key, interpolating `{name}` placeholders. */
export function t(key: string, params?: Record<string, string | number>): string {
  const locale = resolvedLocale.value
  const template = message(locale, key) ?? message('en', key) ?? key
  if (!params) return template
  return template.replace(/\{(\w+)\}/g, (match, name: string) => {
    const value = params[name]
    return value === undefined ? match : String(value)
  })
}

export function nextLanguageMode(mode: LanguageMode): LanguageMode {
  const index = LANGUAGE_ORDER.indexOf(mode)
  return LANGUAGE_ORDER[(index + 1) % LANGUAGE_ORDER.length] ?? 'system'
}

/** The current mode's name in the active interface language (native names for explicit locales). */
export function languageName(mode: LanguageMode): string {
  return mode === 'system' ? t('language.system') : LANGUAGE_NATIVE_NAMES[mode]
}

export function languageButtonTitle(mode: LanguageMode): string {
  const current = languageName(mode)
  const next = languageName(nextLanguageMode(mode))
  return t('language.toggleTitle', { current, next })
}

function applyDocumentLanguage() {
  if (typeof document === 'undefined') return
  document.documentElement.lang = HTML_LANGUAGE[resolvedLocale.value]
}

let started = false

function onSystemLanguageChange() {
  systemLocale.value = detectSystemLocale()
  applyDocumentLanguage()
}

export function initI18n() {
  applyDocumentLanguage()
  if (started) return
  started = true
  window.addEventListener('languagechange', onSystemLanguageChange)
}

/** Cycle: system → 简体中文 → 繁體中文 → English → 日本語 → Français → Deutsch → Español → Italiano → 한국어. */
export function cycleLanguage(): LanguageMode {
  languageMode.value = nextLanguageMode(languageMode.value)
  try {
    localStorage.setItem(STORAGE_KEY, languageMode.value)
  } catch {
    /* ignore storage errors */
  }
  applyDocumentLanguage()
  return languageMode.value
}
