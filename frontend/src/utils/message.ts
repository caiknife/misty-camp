import { ElMessage, ElNotification } from "element-plus";

export type FeedbackType = "primary" | "success" | "info" | "warning" | "error";

function toMessageText(text: unknown): string {
  if (typeof text === "string") {
    return text;
  }
  if (text instanceof Error) {
    return text.message;
  }
  return String(text);
}

export function message(text: unknown, type: FeedbackType = "error") {
  ElMessage({
    message: toMessageText(text),
    type: type,
    duration: 3000,
  });
}

export function notification(text: unknown, type: FeedbackType = "success") {
  ElNotification({
    message: toMessageText(text),
    type: type,
    duration: 3000,
  });
}
