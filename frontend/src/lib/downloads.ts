import { ref } from 'vue'
import { Events } from '@wailsio/runtime'

import { Download, Errors } from '../../bindings/events'
import { DownloadService } from '../../bindings/github.com/caiknife/misty-camp/backend/services'
import { t } from '@/i18n'
import { errorText } from '@/lib/errors'
import { toast } from '@/lib/toast'

export interface DownloadLog {
  title: string
  message: string
  time: string
}

/** Download log entries survive route changes for the lifetime of the app. */
export const downloadLogs = ref<DownloadLog[]>([])
export const downloading = ref(false)

let started = false

/** Subscribe to backend download events. Safe to call more than once. */
export function initDownloadEvents() {
  if (started) return
  started = true

  Events.On(Download, (event) => {
    try {
      downloadLogs.value.push(JSON.parse(event.data) as DownloadLog)
    } catch {
      /* ignore malformed log payloads */
    }
  })
  Events.On(Errors, (event) => {
    try {
      const result = JSON.parse(event.data) as DownloadLog
      toast(result.message, 'error')
    } catch {
      /* ignore malformed error payloads */
    }
  })
}


const LOG_TITLE_KEYS: Record<string, string> = {
  '解析': 'log.parsing',
  '开始下载': 'log.downloadStarted',
  '文件已存在': 'log.fileExists',
  '写入标签': 'log.writingTags',
}

const LOG_MESSAGE_PATTERNS: Array<[RegExp, string]> = [
  [/^正在解析专辑 (.+)$/, 'log.parsingAlbum'],
  [/^正在解析单曲 (.+)$/, 'log.parsingTrack'],
  [/^开始下载文件 (.+)$/, 'log.downloadFile'],
  [/^(.+) 文件已经存在$/, 'log.fileExistsDetail'],
  [/^正在写入标签 (.+)$/, 'log.writingTagsDetail'],
]

/** The Go backend emits Chinese log text; translate the known messages for display. */
export function localizeDownloadLog(entry: DownloadLog): DownloadLog {
  const titleKey = LOG_TITLE_KEYS[entry.title]
  let message = entry.message
  for (const [pattern, key] of LOG_MESSAGE_PATTERNS) {
    const match = message.match(pattern)
    if (match) {
      message = t(key, { url: match[1], file: match[1] })
      break
    }
  }
  return {
    ...entry,
    title: titleKey ? t(titleKey) : entry.title,
    message,
  }
}

export async function openDownloadDirectory() {
  try {
    await DownloadService.OpenDownloadDirectory()
  } catch (error) {
    toast(errorText(error), 'error')
  }
}

export async function startDownload(url: string) {
  if (downloading.value) return
  downloading.value = true
  try {
    await DownloadService.StartDownload(url)
    toast(t('download.success'), 'success', {
      duration: 10_000,
      showCountdown: true,
      action: {
        label: t('download.openDirectory'),
        run: openDownloadDirectory,
      },
    })
  } catch (error) {
    toast(errorText(error), 'error')
  } finally {
    downloading.value = false
  }
}

export function clearDownloadLogs() {
  downloadLogs.value = []
}
