import { reactive, ref } from 'vue'

import { PreferenceService } from '../../bindings/github.com/caiknife/misty-camp/backend/services'
import type { Preference } from '../../bindings/github.com/caiknife/misty-camp/backend/types/models'

/** Shared, app-wide copy of the backend preference record. */
export const preference = reactive<Preference>({
  currentDownloadPath: '',
  maxDownloads: 10,
  useProxy: false,
  proxyUrl: '',
})

export const preferenceReady = ref(false)

export async function loadPreference() {
  const resp = await PreferenceService.GetPreference()
  if (resp) {
    Object.assign(preference, resp)
  }
  preferenceReady.value = true
}

export async function savePreference() {
  await PreferenceService.SavePreference(preference)
  // The backend normalizes values (for example clamps maxDownloads), so read
  // the persisted copy back to keep the form in sync.
  await loadPreference()
}

export async function restoreDefaultPreference() {
  await PreferenceService.DefaultPreference()
  await loadPreference()
}

/**
 * Opens the native directory picker. A cancelled picker leaves the current
 * path untouched; a picked folder is applied immediately (the settings page
 * still needs SavePreference to persist it).
 */
export async function chooseDownloadFolder(): Promise<string> {
  const path = await PreferenceService.SelectDownloadPath()
  if (path) {
    preference.currentDownloadPath = path
  }
  return path
}
