import { reactive } from 'vue'
import { Events } from '@wailsio/runtime'

import { UpdateService } from '../../bindings/github.com/caiknife/misty-camp/backend/services'
import type { UpdateInfo } from '../../bindings/github.com/caiknife/misty-camp/backend/types/models'
import { t } from '@/i18n'
import { errorText } from '@/lib/errors'
import { toast } from '@/lib/toast'

export type UpdatePhase =
  | 'idle'
  | 'checking'
  | 'uptodate'
  | 'available'
  | 'downloading'
  | 'verifying'
  | 'installing'
  | 'ready'
  | 'error'

interface UpdateState {
  phase: UpdatePhase
  currentVersion: string
  info: UpdateInfo | null
  progress: number
  error: string
  dialogOpen: boolean
  restarting: boolean
}

export const updateState = reactive<UpdateState>({
  phase: 'idle',
  currentVersion: '',
  info: null,
  progress: 0,
  error: '',
  dialogOpen: false,
  restarting: false,
})

interface DownloadProgress {
  written?: number
  total?: number
}

let initialized = false

function eventPayload<T>(event: unknown): T | null {
  if (!event || typeof event !== 'object') return null
  const wrapped = event as { data?: T }
  return (wrapped.data ?? event) as T
}

export function isUpdateBusy() {
  return (
    updateState.restarting ||
    ['checking', 'downloading', 'verifying', 'installing'].includes(updateState.phase)
  )
}

/** Localized one-line status used by the settings card and update dialog. */
export function updateStatusText() {
  switch (updateState.phase) {
    case 'checking':
      return t('update.checking')
    case 'downloading':
      return `${t('update.downloading')} ${Math.round(updateState.progress)}%`
    case 'verifying':
      return t('update.verifying')
    case 'installing':
      return t('update.installing')
    case 'available':
      return t('update.available', { version: updateState.info?.version ?? '' })
    case 'uptodate':
      return t('update.upToDate')
    case 'ready':
      return t('update.ready')
    case 'error':
      return updateState.error || t('update.failed')
    default:
      return ''
  }
}

/**
 * Subscribe to updater progress and run a quiet check after launch. The
 * dialog opens only when a newer release is available.
 */
export function initUpdates() {
  if (initialized) return
  initialized = true

  Events.On('wails:updater:download-started', () => {
    if (!updateState.info) return
    updateState.phase = 'downloading'
    updateState.progress = 0
  })
  Events.On('wails:updater:download-progress', (event) => {
    const progress = eventPayload<DownloadProgress>(event)
    if (!progress || !progress.total || progress.total <= 0) return
    const percent = ((progress.written ?? 0) / progress.total) * 100
    updateState.progress = Math.min(100, Math.max(0, percent))
  })
  Events.On('wails:updater:verifying', () => {
    if (updateState.info) updateState.phase = 'verifying'
  })
  Events.On('wails:updater:installing', () => {
    if (updateState.info) updateState.phase = 'installing'
  })

  void UpdateService.GetVersion()
    .then((version) => {
      updateState.currentVersion = version
      window.setTimeout(() => {
        if (updateState.phase === 'idle') void checkForUpdate(true)
      }, 800)
    })
    .catch(() => {
      /* The settings page can still retry the check manually. */
    })
}

/**
 * Check GitHub Releases for a newer version. `silent` suppresses the
 * "up to date" toast and error toast used for automatic startup checks.
 */
export async function checkForUpdate(silent = false) {
  if (isUpdateBusy() || updateState.phase === 'available' || updateState.phase === 'ready') {
    if (!silent) updateState.dialogOpen = true
    return
  }

  updateState.phase = 'checking'
  updateState.error = ''
  try {
    const info = await UpdateService.CheckForUpdate()
    if (info?.available) {
      updateState.info = info
      updateState.phase = 'available'
      updateState.dialogOpen = true
      return
    }
    updateState.info = null
    updateState.progress = 0
    updateState.phase = 'uptodate'
    if (!silent) toast(t('update.upToDate'), 'success')
  } catch (error) {
    updateState.phase = 'error'
    updateState.error = errorText(error)
    if (!silent) toast(updateState.error, 'error')
  }
}

/** The settings button reuses a found update instead of hitting GitHub again. */
export function requestUpdateCheck() {
  if (isUpdateBusy() || updateState.phase === 'available' || updateState.phase === 'ready') {
    updateState.dialogOpen = true
    return
  }
  void checkForUpdate(false)
}

export function openUpdateDialog() {
  if (updateState.info) updateState.dialogOpen = true
}

export function closeUpdateDialog() {
  updateState.dialogOpen = false
}

/** Download the pending release, verify it, and stage it for restart. */
export async function installUpdate() {
  if (!updateState.info || isUpdateBusy()) return
  updateState.dialogOpen = true
  updateState.phase = 'downloading'
  updateState.progress = 0
  updateState.error = ''
  try {
    await UpdateService.DownloadAndInstallUpdate()
    updateState.phase = 'ready'
    updateState.progress = 100
  } catch (error) {
    updateState.phase = 'error'
    updateState.error = errorText(error)
    toast(errorText(error), 'error')
  }
}

/** Hand off to the updater helper; the app quits and restarts automatically. */
export async function restartForUpdate() {
  if (updateState.phase !== 'ready' || updateState.restarting) return
  updateState.restarting = true
  updateState.error = ''
  try {
    await UpdateService.RestartToUpdate()
  } catch (error) {
    updateState.restarting = false
    updateState.phase = 'error'
    updateState.error = errorText(error)
    toast(errorText(error), 'error')
  }
}
