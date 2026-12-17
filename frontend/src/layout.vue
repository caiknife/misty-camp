<script setup lang="ts">
import { onMounted } from "vue";
import Header from "@/components/header.vue";
import Menu from "@/components/menu.vue";
import { t } from "@/i18n";
import { downloading, initDownloadEvents } from "@/lib/downloads";
import { errorText } from "@/lib/errors";
import { loadPreference, preference } from "@/lib/preferences";
import { toast, toastState } from "@/lib/toast";

onMounted(async () => {
  initDownloadEvents();
  try {
    await loadPreference();
  } catch (error) {
    toast(errorText(error), "error");
  }
});
</script>

<template>
  <div class="app-shell">
    <Header />

    <div class="workspace">
      <Menu />
      <main class="main-pane">
        <router-view />
      </main>
    </div>

    <footer class="statusbar">
      <span class="status-led" :class="{ active: downloading }" aria-hidden="true"></span>
      <span>{{ downloading ? t("status.downloading") : t("status.ready") }}</span>
      <span class="dot-sep">·</span>
      <span>{{ t("status.local") }}</span>
      <span class="status-spacer"></span>
      <span
        v-if="preference.currentDownloadPath"
        class="status-path"
        :title="preference.currentDownloadPath"
      >
        {{ preference.currentDownloadPath }}
      </span>
      <span v-if="preference.currentDownloadPath" class="dot-sep">·</span>
      <span>v1.0.0</span>
    </footer>

    <transition name="toast">
      <div
        v-if="toastState.text"
        class="toast"
        :class="toastState.tone"
        role="status"
        aria-live="polite"
      >
        {{ toastState.text }}
      </div>
    </transition>
  </div>
</template>

<style scoped>
.app-shell {
  height: 100%;
  display: flex;
  flex-direction: column;
  background:
    radial-gradient(1100px 500px at 75% -10%, var(--app-glow), transparent 65%),
    radial-gradient(780px 420px at -5% 105%, var(--app-glow-2), transparent 72%),
    var(--bg);
}

.workspace {
  flex: 1;
  display: flex;
  min-height: 0;
}

.main-pane {
  flex: 1;
  min-width: 0;
  min-height: 0;
  display: flex;
}

.statusbar {
  flex: 0 0 28px;
  height: 28px;
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 0 16px;
  overflow: hidden;
  border-top: 1px solid var(--line);
  background: var(--statusbar-bg);
  color: var(--text-faint);
  font-size: 10.5px;
  white-space: nowrap;
}

.status-led {
  width: 5px;
  height: 5px;
  flex: 0 0 5px;
  border-radius: 50%;
  background: var(--text-faint);
}

.status-led.active {
  background: var(--accent);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.dot-sep {
  opacity: 0.45;
}

.status-spacer {
  flex: 1;
}

.status-path {
  min-width: 0;
  max-width: 42vw;
  overflow: hidden;
  text-overflow: ellipsis;
  color: var(--text-faint);
}

.toast {
  position: fixed;
  left: 50%;
  bottom: 44px;
  z-index: 100;
  max-width: 70vw;
  padding: 9px 14px;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  background: var(--toast-bg);
  box-shadow: var(--toast-shadow);
  color: var(--text);
  font-size: 12px;
  transform: translateX(-50%);
}

.toast.error {
  border-color: var(--danger-bg);
  color: var(--danger-text);
}

.toast.success {
  border-color: var(--accent-border);
}

.toast-enter-active,
.toast-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}

.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateX(-50%) translateY(6px);
}
</style>
