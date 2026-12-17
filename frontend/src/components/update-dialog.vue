<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import AppIcon from "@/components/AppIcon.vue";
import { t } from "@/i18n";
import {
  closeUpdateDialog,
  installUpdate,
  restartForUpdate,
  updateState,
  updateStatusText,
} from "@/lib/updates";

const dialogRef = ref<HTMLElement | null>(null);

const busy = computed(() =>
  ["checking", "downloading", "verifying", "installing"].includes(updateState.phase)
);
const showLater = computed(() =>
  ["available", "ready", "error"].includes(updateState.phase)
);
const progressWidth = computed(() => {
  if (updateState.phase === "downloading") return `${Math.min(100, updateState.progress)}%`;
  if (updateState.phase === "verifying" || updateState.phase === "installing") return "100%";
  return "0%";
});

function onKeydown(event: KeyboardEvent) {
  if (event.key === "Escape" && updateState.dialogOpen) {
    closeUpdateDialog();
  }
}

onMounted(() => window.addEventListener("keydown", onKeydown));
onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown));

watch(
  () => updateState.dialogOpen,
  async (open) => {
    if (open) {
      await nextTick();
      dialogRef.value?.focus();
    }
  }
);
</script>

<template>
  <transition name="update-fade">
    <div
      v-if="updateState.dialogOpen"
      class="update-overlay"
      @click.self="closeUpdateDialog"
    >
      <section
        ref="dialogRef"
        class="update-dialog"
        role="dialog"
        aria-modal="true"
        :aria-label="t('update.title')"
        tabindex="-1"
      >
        <header class="update-header">
          <span class="update-glyph" aria-hidden="true">
            <AppIcon name="arrow-up" :size="19" />
          </span>
          <div class="update-heading">
            <h2>{{ t("update.title") }}</h2>
            <p v-if="updateState.currentVersion">
              {{ t("update.currentVersion", { version: updateState.currentVersion }) }}
            </p>
          </div>
          <button
            class="update-close"
            type="button"
            :aria-label="t('update.close')"
            @click="closeUpdateDialog"
          >
            <AppIcon name="x" :size="16" />
          </button>
        </header>

        <div class="update-content">
          <template v-if="updateState.phase === 'available'">
            <h3 class="update-version">
              {{ t("update.available", { version: updateState.info?.version ?? "" }) }}
            </h3>
            <div v-if="updateState.info?.notes" class="update-notes-wrap">
              <span class="update-notes-label">{{ t("update.releaseNotes") }}</span>
              <pre class="update-notes">{{ updateState.info.notes }}</pre>
            </div>
          </template>

          <template
            v-else-if="
              updateState.phase === 'downloading' ||
              updateState.phase === 'verifying' ||
              updateState.phase === 'installing'
            "
          >
            <div class="update-progress-row">
              <span class="spinner" aria-hidden="true"></span>
              <span>{{ updateStatusText() }}</span>
              <span v-if="updateState.phase === 'downloading'" class="update-percent">
                {{ Math.round(updateState.progress) }}%
              </span>
            </div>
            <div
              class="update-progress-track"
              role="progressbar"
              :aria-label="t('update.title')"
              :aria-valuemin="0"
              :aria-valuemax="100"
              :aria-valuenow="Math.round(updateState.phase === 'downloading' ? updateState.progress : 100)"
            >
              <div class="update-progress-fill" :style="{ width: progressWidth }"></div>
            </div>
          </template>

          <template v-else-if="updateState.phase === 'ready'">
            <p class="update-message">{{ t("update.ready") }}</p>
            <p v-if="updateState.info?.version" class="update-ready-version">
              {{ updateState.info.version }}
            </p>
          </template>

          <template v-else-if="updateState.phase === 'error'">
            <p class="update-message">{{ t("update.failed") }}</p>
            <p class="update-error-detail">{{ updateState.error }}</p>
          </template>

          <template v-else>
            <p class="update-message">{{ updateStatusText() }}</p>
          </template>
        </div>

        <footer v-if="!busy || showLater" class="update-actions">
          <button
            v-if="showLater"
            class="secondary-btn"
            type="button"
            @click="closeUpdateDialog"
          >
            {{ t("update.later") }}
          </button>
          <button
            v-if="updateState.phase === 'available'"
            class="primary-btn"
            type="button"
            @click="installUpdate"
          >
            <AppIcon name="download" :size="15" />
            <span>{{ t("update.install") }}</span>
          </button>
          <button
            v-else-if="updateState.phase === 'error'"
            class="primary-btn"
            type="button"
            @click="installUpdate"
          >
            {{ t("update.retry") }}
          </button>
          <button
            v-else-if="updateState.phase === 'ready'"
            class="primary-btn"
            type="button"
            :disabled="updateState.restarting"
            @click="restartForUpdate"
          >
            <span
              v-if="updateState.restarting"
              class="spinner btn-spinner"
              aria-hidden="true"
            ></span>
            <span>{{ t("update.restart") }}</span>
          </button>
        </footer>
      </section>
    </div>
  </transition>
</template>

<style scoped>
.update-overlay {
  position: fixed;
  inset: 0;
  z-index: 200;
  display: grid;
  place-items: center;
  padding: 24px;
  background: var(--backdrop);
  backdrop-filter: blur(4px);
}

.update-dialog {
  width: min(540px, 100%);
  max-height: min(84vh, 640px);
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 1px solid var(--line-strong);
  border-radius: 16px;
  background: var(--dialog-bg);
  box-shadow: var(--dialog-shadow);
  outline: none;
}

.update-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 18px 20px 14px;
  border-bottom: 1px solid var(--line-soft);
}

.update-glyph {
  display: grid;
  place-items: center;
  flex: 0 0 36px;
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: var(--accent-soft);
  color: var(--accent);
}

.update-heading {
  flex: 1;
  min-width: 0;
}

.update-heading h2 {
  margin: 0;
  color: var(--text-strong);
  font-size: 16px;
  font-weight: 650;
  line-height: 1.3;
}

.update-heading p {
  margin: 3px 0 0;
  color: var(--text-dim);
  font-size: 11px;
}

.update-close {
  display: grid;
  place-items: center;
  flex: 0 0 30px;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 1px solid transparent;
  border-radius: 8px;
  background: transparent;
  color: var(--text-dim);
}

.update-close:hover {
  border-color: var(--line);
  background: var(--surface-hover);
  color: var(--text);
}

.update-content {
  min-height: 60px;
  padding: 18px 20px;
  overflow-y: auto;
}

.update-version {
  margin: 0 0 14px;
  color: var(--text-strong);
  font-size: 17px;
  font-weight: 650;
  line-height: 1.4;
}

.update-notes-label {
  display: block;
  margin-bottom: 6px;
  color: var(--text-faint);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.update-notes {
  max-height: 250px;
  margin: 0;
  padding: 12px 13px;
  overflow: auto;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--surface-input);
  color: var(--text-dim);
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  line-height: 1.65;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.update-progress-row {
  display: flex;
  align-items: center;
  gap: 9px;
  color: var(--text);
  font-size: 12px;
}

.update-percent {
  margin-left: auto;
  color: var(--text-faint);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

.update-progress-track {
  height: 4px;
  margin-top: 10px;
  overflow: hidden;
  border-radius: 999px;
  background: var(--line);
}

.update-progress-fill {
  height: 100%;
  border-radius: inherit;
  background: var(--accent);
  transition: width 0.25s ease;
}

.update-message {
  margin: 0;
  color: var(--text);
  font-size: 13px;
  line-height: 1.6;
}

.update-ready-version {
  display: inline-flex;
  margin: 12px 0 0;
  padding: 5px 9px;
  border-radius: 7px;
  background: var(--accent-soft);
  color: var(--accent-text);
  font-size: 11.5px;
  font-weight: 600;
}

.update-error-detail {
  margin: 10px 0 0;
  padding: 10px 12px;
  border-radius: 8px;
  background: var(--danger-bg);
  color: var(--danger-text);
  font-size: 11.5px;
  line-height: 1.55;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.update-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 14px 20px 16px;
  border-top: 1px solid var(--line-soft);
}

.update-fade-enter-active,
.update-fade-leave-active {
  transition: opacity 0.18s ease;
}

.update-fade-enter-from,
.update-fade-leave-to {
  opacity: 0;
}
</style>
