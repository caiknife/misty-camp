import { t } from '@/i18n'

// The Go backend returns these messages for the common validation failures.
// Unknown errors are shown as returned so technical details are never hidden.
const KNOWN_ERROR_KEYS: Record<string, string> = {
  '请输入下载链接': 'error.emptyLink',
  '请输入正确的BandCamp链接': 'error.invalidLink',
  '请输入正确的 BandCamp 链接': 'error.invalidLink',
  '该链接不能下载歌曲': 'error.unsupportedLink',
  '下载链接为空': 'error.downloadLinkEmpty',
  '未找到可下载的曲目': 'error.noTracksFound',
  '页面解析失败，请重试': 'error.parseFailed',
  '抓取页面失败，请重试': 'error.fetchPageFailed',
  '下载失败，请查看下载日志': 'error.downloadFailed',
  '部分文件下载失败，请查看下载日志': 'error.partialDownloadFailed',
  '已有下载任务正在进行中': 'error.downloadInProgress',
  '下载路径无效': 'error.invalidDownloadPath',
}

export function errorText(error: unknown): string {
  let raw = ''
  if (typeof error === 'string') {
    raw = error
  } else if (error instanceof Error) {
    raw = error.message
  } else if (error && typeof error === 'object' && 'message' in error) {
    raw = String((error as { message?: unknown }).message ?? '')
  } else if (error !== undefined && error !== null) {
    raw = String(error)
  }
  raw = raw.trim()
  if (!raw) return t('error.unknown')
  for (const [known, key] of Object.entries(KNOWN_ERROR_KEYS)) {
    if (raw === known) return t(key)
    // Go wraps errors such as "抓取页面失败，请重试: HTTP 500"; keep the
    // technical detail but translate the stable message prefix.
    if (raw.startsWith(`${known}: `)) {
      return `${t(key)}: ${raw.slice(known.length + 2)}`
    }
  }
  return raw
}
