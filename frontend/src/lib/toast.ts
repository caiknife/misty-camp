import { reactive } from 'vue'

export type ToastTone = 'neutral' | 'success' | 'error'

export interface ToastAction {
  label: string
  run: () => void | Promise<void>
}

export interface ToastOptions {
  /** How long the toast remains visible, in milliseconds. */
  duration?: number
  action?: ToastAction
  /** Show a second-by-second "closes in" countdown. */
  showCountdown?: boolean
}

interface ToastState {
  text: string
  tone: ToastTone
  seq: number
  action: ToastAction | null
  countdown: number
  showCountdown: boolean
}

export const toastState = reactive<ToastState>({
  text: '',
  tone: 'neutral',
  seq: 0,
  action: null,
  countdown: 0,
  showCountdown: false,
})

let closeTimer: number | undefined
let countdownTimer: number | undefined

function clearTimers() {
  if (closeTimer !== undefined) {
    window.clearTimeout(closeTimer)
    closeTimer = undefined
  }
  if (countdownTimer !== undefined) {
    window.clearInterval(countdownTimer)
    countdownTimer = undefined
  }
}

export function dismissToast() {
  clearTimers()
  toastState.text = ''
  toastState.action = null
  toastState.countdown = 0
  toastState.showCountdown = false
}

/** Show a self-dismissing message at the bottom of the window. */
export function toast(text: string, tone: ToastTone = 'neutral', options: ToastOptions = {}) {
  clearTimers()
  const duration = options.duration ?? 3200

  toastState.text = text
  toastState.tone = tone
  toastState.seq += 1
  toastState.action = options.action ?? null
  toastState.showCountdown = options.showCountdown === true
  toastState.countdown = Math.ceil(duration / 1000)

  closeTimer = window.setTimeout(dismissToast, duration)
  if (toastState.showCountdown) {
    countdownTimer = window.setInterval(() => {
      if (toastState.countdown > 0) toastState.countdown -= 1
    }, 1000)
  }
}
