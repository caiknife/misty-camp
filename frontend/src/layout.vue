<script setup lang="ts">
import { onMounted } from "vue";
import Header from "@/components/header.vue";
import Menu from "@/components/menu.vue";
import UpdateDialog from "@/components/update-dialog.vue";
import { t } from "@/i18n";
import { downloading, initDownloadEvents } from "@/lib/downloads";
import { errorText } from "@/lib/errors";
import { loadPreference, preference } from "@/lib/preferences";
import { dismissToast, toast, toastState } from "@/lib/toast";
import { initUpdates, updateState } from "@/lib/updates";

onMounted(async () => {
  initDownloadEvents();
  initUpdates();
  try {
    await loadPreference();
  } catch (error) {
    toast(errorText(error), "error");
  }
});

function runToastAction() {
  const action = toastState.action;
  if (!action) return;
  dismissToast();
  void action.run();
}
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
      <span v-if="updateState.currentVersion">v{{ updateState.currentVersion }}</span>
    </footer>

    <transition name="toast">
      <div
        v-if="toastState.text"
        class="toast"
        :class="toastState.tone"
        role="status"
        aria-live="polite"
      >
        <span class="toast-text">{{ toastState.text }}</span>
        <button
          v-if="toastState.action"
          class="toast-action"
          type="button"
          @click="runToastAction"
        >
          {{ toastState.action.label }}
        </button>
        <span v-if="toastState.showCountdown" class="toast-countdown">
          {{ t("toast.closesIn", { seconds: toastState.countdown }) }}
        </span>
      </div>
    </transition>

    <UpdateDialog />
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
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 8px 10px;
  max-width: min(70vw, 560px);
  padding: 9px 14px;
  border: 1px solid var(--line-strong);
  border-radius: 10px;
  background: var(--toast-bg);
  box-shadow: var(--toast-shadow);
  color: var(--text);
  font-size: 12px;
  transform: translateX(-50%);
}

.toast-text {
  min-width: 0;
}

.toast.error {
  border-color: var(--danger-bg);
  color: var(--danger-text);
}

.toast.success {
  border-color: var(--accent-border);
}

.toast-action {
  display: inline-flex;
  align-items: center;
  height: 24px;
  padding: 0 10px;
  border: 1px solid var(--accent-border);
  border-radius: 7px;
  background: var(--accent-soft);
  color: var(--accent-text);
  font-size: 11.5px;
  font-weight: 600;
  white-space: nowrap;
  cursor: pointer;
  transition: border-color 0.15s, background 0.15s, color 0.15s;
}

.toast-action:hover {
  border-color: var(--accent-border-strong);
  background: var(--accent-soft-hover);
  color: var(--accent-text-hover);
}

.toast-countdown {
  color: var(--text-faint);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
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
