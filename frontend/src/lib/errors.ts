import { t } from '@/i18n'

// The Go backend returns these messages for the common validation failures.
// Unknown errors are shown as returned so technical details are never hidden.
const KNOWN_ERROR_KEYS: Record<string, string> = {
  '请输入下载链接': 'error.emptyLink',
  '请输入正确的BandCamp链接': 'error.invalidLink',
  '请输入正确的 BandCamp 链接': 'error.invalidLink',
  '该链接不能下载歌曲': 'error.unsupportedLink',
  '下载链接为空': 'error.downloadLinkEmpty',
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
  const key = KNOWN_ERROR_KEYS[raw]
  return key ? t(key) : raw
}
