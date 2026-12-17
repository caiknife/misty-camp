<script setup lang="ts">
import { computed, ref } from "vue";
import AppIcon from "@/components/AppIcon.vue";
import { t } from "@/i18n";
import { errorText } from "@/lib/errors";
import {
  chooseDownloadFolder,
  preference,
  restoreDefaultPreference,
  savePreference,
} from "@/lib/preferences";
import { toast } from "@/lib/toast";
import {
  isUpdateBusy,
  requestUpdateCheck,
  restartForUpdate,
  updateState,
  updateStatusText,
} from "@/lib/updates";

const busy = ref(false);

const updating = computed(() => isUpdateBusy());
const updateStatus = computed(() => updateStatusText());
const updateButtonLabel = computed(() => {
  switch (updateState.phase) {
    case "checking":
      return t("update.checking");
    case "downloading":
      return t("update.downloading");
    case "verifying":
      return t("update.verifying");
    case "installing":
      return t("update.installing");
    case "available":
      return t("update.viewUpdate");
    case "ready":
      return t("update.restart");
    default:
      return t("settings.updateCheck");
  }
});

function runUpdateAction() {
  if (updateState.phase === "ready") {
    void restartForUpdate();
    return;
  }
  void requestUpdateCheck();
}

async function run(action: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true;
  try {
    await action();
  } catch (error) {
    toast(errorText(error), "error");
  } finally {
    busy.value = false;
  }
}

function pickFolder() {
  void run(async () => {
    await chooseDownloadFolder();
  });
}

function restoreDefaults() {
  void run(async () => {
    await restoreDefaultPreference();
    toast(t("settings.restored"), "success");
  });
}

function save() {
  void run(async () => {
    await savePreference();
    toast(t("settings.saved"), "success");
  });
}

function onMaxInput(event: Event) {
  const input = event.target as HTMLInputElement;
  const value = Number(input.value);
  if (Number.isFinite(value)) {
    preference.maxDownloads = Math.min(10, Math.max(1, Math.round(value)));
  }
  input.value = String(preference.maxDownloads);
}

function stepMax(delta: number) {
  preference.maxDownloads = Math.min(10, Math.max(1, preference.maxDownloads + delta));
}
</script>

<template>
  <div class="view">
    <div class="view-bar">
      <div class="view-title">
        <h1 class="view-heading">{{ t("settings.title") }}</h1>
      </div>
      <div class="view-tools">
        <span class="view-path">{{ t("settings.subtitle") }}</span>
      </div>
    </div>

    <div class="view-body settings-body">
      <section class="panel settings-panel">
        <div class="panel-head">
          <span class="panel-icon"><AppIcon name="folder" :size="17" /></span>
          <div class="panel-titles">
            <h2 class="panel-title">{{ t("settings.pathTitle") }}</h2>
            <p class="panel-desc">{{ t("settings.pathDescription") }}</p>
          </div>
        </div>

        <div class="path-row">
          <div class="readonly-field" :title="preference.currentDownloadPath">
            <span class="readonly-value">{{ preference.currentDownloadPath || "—" }}</span>
          </div>
          <button class="secondary-btn" type="button" :disabled="busy" @click="pickFolder">
            <AppIcon name="folder" :size="15" />
            <span>{{ t("settings.chooseFolder") }}</span>
          </button>
        </div>
      </section>

      <section class="panel settings-panel">
        <div class="panel-head">
          <span class="panel-icon"><AppIcon name="download" :size="17" /></span>
          <div class="panel-titles">
            <h2 class="panel-title">{{ t("settings.concurrentTitle") }}</h2>
            <p class="panel-desc">{{ t("settings.concurrentDescription") }}</p>
          </div>
        </div>

        <div class="concurrency-row">
          <input
            v-model.number="preference.maxDownloads"
            class="range"
            type="range"
            min="1"
            max="10"
            step="1"
            :aria-label="t('settings.concurrentTitle')"
          />
          <div class="stepper">
            <button
              type="button"
              :disabled="preference.maxDownloads <= 1"
              :aria-label="t('settings.decrease')"
              @click="stepMax(-1)"
            >
              <AppIcon name="minus" :size="13" />
            </button>
            <input
              class="stepper-value"
              type="number"
              min="1"
              max="10"
              step="1"
              :value="preference.maxDownloads"
              :aria-label="t('settings.concurrentTitle')"
              @change="onMaxInput"
            />
            <button
              type="button"
              :disabled="preference.maxDownloads >= 10"
              :aria-label="t('settings.increase')"
              @click="stepMax(1)"
            >
              <AppIcon name="plus" :size="13" />
            </button>
          </div>
        </div>

        <p class="field-summary">
          {{ t("settings.concurrentSummary", { n: preference.maxDownloads }) }}
        </p>
      </section>

      <section class="panel settings-panel">
        <div class="panel-head proxy-head">
          <span class="panel-icon"><AppIcon name="globe" :size="17" /></span>
          <div class="panel-titles">
            <h2 class="panel-title">{{ t("settings.proxyTitle") }}</h2>
            <p class="panel-desc">{{ t("settings.proxyDescription") }}</p>
          </div>
          <div class="proxy-toggle">
            <span class="proxy-state">
              {{ preference.useProxy ? t("settings.proxyOn") : t("settings.proxyOff") }}
            </span>
            <button
              class="switch"
              :class="{ on: preference.useProxy }"
              type="button"
              role="switch"
              :aria-checked="preference.useProxy"
              :aria-label="t('settings.proxyTitle')"
              @click="preference.useProxy = !preference.useProxy"
            >
              <span class="switch-thumb"></span>
            </button>
          </div>
        </div>

        <div class="proxy-field" :class="{ disabled: !preference.useProxy }">
          <span class="proxy-label">{{ t("settings.proxyLabel") }}</span>
          <input
            v-model.trim="preference.proxyUrl"
            class="text-input"
            type="text"
            autocomplete="off"
            spellcheck="false"
            :disabled="!preference.useProxy"
            :placeholder="t('settings.proxyPlaceholder')"
            :aria-label="t('settings.proxyLabel')"
          />
        </div>

        <div class="panel-foot proxy-note">
          <AppIcon name="info" :size="13" />
          <span>{{ t("settings.proxyNote") }}</span>
        </div>
      </section>

      <section class="panel settings-panel update-panel">
        <div class="panel-head update-panel-head">
          <span class="panel-icon"><AppIcon name="rotate-ccw" :size="17" /></span>
          <div class="panel-titles">
            <h2 class="panel-title">{{ t("settings.updateTitle") }}</h2>
            <p class="panel-desc">{{ t("settings.updateDescription") }}</p>
          </div>
          <button
            class="secondary-btn update-check-btn"
            type="button"
            :disabled="updating"
            @click="runUpdateAction"
          >
            <span v-if="updating" class="spinner update-check-spinner" aria-hidden="true"></span>
            <AppIcon v-else name="rotate-ccw" :size="14" />
            <span>{{ updateButtonLabel }}</span>
          </button>
        </div>
        <div v-if="updateState.currentVersion || updateStatus" class="update-info">
          <span v-if="updateState.currentVersion" class="update-current">
            {{ t("update.currentVersion", { version: updateState.currentVersion }) }}
          </span>
          <span v-if="updateStatus" class="update-status">{{ updateStatus }}</span>
        </div>
      </section>

      <div class="settings-actions">
        <button class="secondary-btn" type="button" :disabled="busy" @click="restoreDefaults">
          <AppIcon name="rotate-ccw" :size="14" />
          <span>{{ t("settings.restore") }}</span>
        </button>
        <button class="primary-btn settings-save" type="button" :disabled="busy" @click="save">
          <span v-if="busy" class="spinner btn-spinner" aria-hidden="true"></span>
          <AppIcon v-else name="check" :size="15" />
          <span>{{ busy ? t("settings.saving") : t("settings.save") }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.settings-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.settings-panel {
  padding: 17px 18px 16px;
}

.settings-panel .panel-head {
  margin-bottom: 14px;
}

.path-row {
  display: flex;
  align-items: stretch;
  gap: 9px;
}

.readonly-field {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  height: 36px;
  padding: 0 12px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--surface-input);
  color: var(--text);
  font-size: 12px;
}

.readonly-value {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.concurrency-row {
  display: flex;
  align-items: center;
  gap: 16px;
}

.range {
  flex: 1;
  min-width: 120px;
  height: 18px;
  margin: 0;
  appearance: none;
  -webkit-appearance: none;
  background: transparent;
  cursor: pointer;
}

.range::-webkit-slider-runnable-track {
  height: 4px;
  border-radius: 999px;
  background: var(--line-strong);
}

.range::-webkit-slider-thumb {
  -webkit-appearance: none;
  width: 17px;
  height: 17px;
  margin-top: -6.5px;
  border: 3px solid var(--bg);
  border-radius: 50%;
  background: var(--accent);
  box-shadow: 0 0 0 1px var(--accent-border-strong);
}

.range:focus-visible {
  outline: 2px solid var(--accent);
  outline-offset: 4px;
  border-radius: 6px;
}

.stepper {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  height: 34px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--surface-input);
}

.stepper button {
  display: grid;
  place-items: center;
  width: 30px;
  height: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--text-dim);
  transition: background 0.15s, color 0.15s;
}

.stepper button:hover:not(:disabled) {
  background: var(--surface-hover);
  color: var(--text);
}

.stepper button:disabled {
  opacity: 0.3;
}

.stepper-value {
  width: 38px;
  height: 100%;
  padding: 0;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text-strong);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  text-align: center;
  -moz-appearance: textfield;
  appearance: textfield;
}

.stepper-value::-webkit-inner-spin-button,
.stepper-value::-webkit-outer-spin-button {
  -webkit-appearance: none;
  margin: 0;
}

.field-summary {
  display: inline-flex;
  align-items: center;
  margin: 12px 0 0;
  padding: 6px 11px;
  border-radius: 8px;
  background: var(--accent-soft);
  color: var(--accent-text);
  font-size: 11.5px;
  line-height: 1.5;
}

.proxy-head {
  align-items: center;
}

.proxy-toggle {
  display: flex;
  align-items: center;
  flex: 0 0 auto;
  gap: 8px;
  margin-left: auto;
  padding-left: 12px;
}

.proxy-state {
  min-width: 30px;
  color: var(--text-dim);
  font-size: 11px;
  text-align: right;
}

.switch {
  position: relative;
  width: 40px;
  height: 23px;
  padding: 0;
  border: 1px solid var(--line-strong);
  border-radius: 999px;
  background: var(--surface-hover);
  transition: background 0.16s, border-color 0.16s;
}

.switch.on {
  border-color: transparent;
  background: var(--accent);
}

.switch-thumb {
  position: absolute;
  top: 50%;
  left: 3px;
  width: 15px;
  height: 15px;
  border-radius: 50%;
  background: #ffffff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.28);
  transform: translateY(-50%);
  transition: left 0.16s;
}

.switch.on .switch-thumb {
  left: 20px;
}

.proxy-field {
  display: flex;
  align-items: stretch;
  height: 36px;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--surface-input);
  transition: opacity 0.16s, border-color 0.16s;
}

.proxy-field:focus-within {
  border-color: var(--accent-border);
}

.proxy-field.disabled {
  opacity: 0.45;
}

.proxy-label {
  display: flex;
  align-items: center;
  padding: 0 11px;
  border-right: 1px solid var(--line);
  color: var(--text-faint);
  font-size: 11.5px;
  white-space: nowrap;
}

.text-input {
  flex: 1;
  min-width: 0;
  padding: 0 11px;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 12px;
}

.text-input::placeholder {
  color: var(--text-faint);
}

.text-input:disabled {
  cursor: not-allowed;
}

.proxy-note {
  margin-top: 10px;
}

.update-panel .panel-head {
  margin-bottom: 0;
}

.update-panel .panel-titles {
  flex: 1;
}

.update-check-btn {
  flex: 0 0 auto;
  margin-left: auto;
}

.update-check-spinner {
  width: 14px;
  height: 14px;
  border-width: 2px;
}

.update-info {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 10px;
  margin-top: 12px;
  padding-top: 12px;
  border-top: 1px solid var(--line-soft);
  color: var(--text-faint);
  font-size: 11.5px;
  line-height: 1.5;
}

.update-status {
  color: var(--text-dim);
}

.settings-actions {
  display: flex;
  justify-content: flex-end;
  gap: 9px;
  padding-top: 2px;
}

.settings-save {
  height: 36px;
  padding: 0 18px;
  border-radius: 10px;
}
</style>
