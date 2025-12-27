import {ElMessage, ElNotification} from "element-plus";

export function message(text, type="error") {
  ElMessage({
    message: text,
    type: type,
    duration: 3000,
  })
}

export function notification(text, type="success") {
  ElNotification({
    message: text,
    type: type,
    duration: 3000,
  })
}
