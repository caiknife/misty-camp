import { reactive } from 'vue'

export type ToastTone = 'neutral' | 'success' | 'error'

interface ToastState {
  text: string
  tone: ToastTone
  seq: number
}

export const toastState = reactive<ToastState>({
  text: '',
  tone: 'neutral',
  seq: 0,
})

let timer: number | undefined

/** Show a short, self-dismissing message at the bottom of the window. */
export function toast(text: string, tone: ToastTone = 'neutral') {
  toastState.text = text
  toastState.tone = tone
  toastState.seq += 1
  if (timer !== undefined) window.clearTimeout(timer)
  timer = window.setTimeout(() => {
    toastState.text = ''
  }, 3200)
}
