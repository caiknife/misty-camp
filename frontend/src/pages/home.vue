<script setup lang="ts">
import { computed, ref } from "vue";
import AppIcon from "@/components/AppIcon.vue";
import { localeTag, t } from "@/i18n";
import {
  clearDownloadLogs,
  downloadLogs,
  downloading,
  localizeDownloadLog,
  openDownloadDirectory,
  startDownload,
} from "@/lib/downloads";
import { formatLogTime } from "@/lib/format";
import { preference } from "@/lib/preferences";

const downloadUrl = ref("");

const visibleLogs = computed(() =>
  [...downloadLogs.value].reverse().map(localizeDownloadLog)
);

function submitDownload() {
  void startDownload(downloadUrl.value.trim());
}

function formatTime(value: string): string {
  return formatLogTime(value, localeTag.value);
}
</script>

<template>
  <div class="view">
    <div class="view-bar">
      <div class="view-title">
        <h1 class="view-heading">{{ t("download.title") }}</h1>
        <span class="view-count">{{ t("download.logCount", { n: downloadLogs.length }) }}</span>
      </div>
      <div class="view-tools">
        <span class="view-path" :title="preference.currentDownloadPath">
          {{ preference.currentDownloadPath }}
        </span>
      </div>
    </div>

    <div class="view-body download-body">
      <p class="view-lede">{{ t("download.subtitle") }}</p>

      <section class="panel url-panel">
        <div class="panel-head">
          <span class="panel-icon"><AppIcon name="link" :size="17" /></span>
          <div class="panel-titles">
            <h2 class="panel-title">{{ t("download.urlTitle") }}</h2>
            <p class="panel-desc">{{ t("download.urlDescription") }}</p>
          </div>
        </div>

        <form class="url-form" @submit.prevent="submitDownload">
          <div class="url-field">
            <span class="url-prefix">URL</span>
            <input
              v-model="downloadUrl"
              class="url-input"
              type="text"
              inputmode="url"
              autocomplete="off"
              autocapitalize="off"
              spellcheck="false"
              :placeholder="t('download.urlPlaceholder')"
              :aria-label="t('download.urlLabel')"
              :disabled="downloading"
            />
            <button
              v-if="downloadUrl"
              class="url-clear"
              type="button"
              :aria-label="t('download.logClear')"
              :disabled="downloading"
              @click="downloadUrl = ''"
            >
              <AppIcon name="x" :size="13" />
            </button>
          </div>

          <button class="primary-btn url-submit" type="submit" :disabled="downloading">
            <span v-if="downloading" class="spinner btn-spinner" aria-hidden="true"></span>
            <AppIcon v-else name="download" :size="16" />
            <span>{{ downloading ? t("download.starting") : t("download.start") }}</span>
          </button>
        </form>

        <div class="panel-foot url-hint">
          <AppIcon name="info" :size="13" />
          <span>{{ t("download.urlHint") }}</span>
        </div>
      </section>

      <section class="path-card">
        <span class="path-icon"><AppIcon name="folder" :size="16" /></span>
        <div class="path-copy">
          <span class="path-label">{{ t("download.pathLabel") }}</span>
          <span class="path-value" :title="preference.currentDownloadPath">
            {{ preference.currentDownloadPath || "—" }}
          </span>
        </div>
        <div class="path-actions">
          <button class="ghost-btn" type="button" @click="openDownloadDirectory">
            <AppIcon name="folder" :size="13" />
            <span>{{ t("download.openDirectory") }}</span>
          </button>
          <router-link class="ghost-btn" to="/setting">
            <span>{{ t("download.openSettings") }}</span>
            <AppIcon name="arrow-right" :size="12" />
          </router-link>
        </div>
      </section>

      <section class="panel log-panel">
        <div class="log-head">
          <div class="panel-head log-title-row">
            <span class="panel-icon"><AppIcon name="list" :size="17" /></span>
            <div class="panel-titles">
              <h2 class="panel-title">{{ t("download.logTitle") }}</h2>
            </div>
          </div>
          <button
            class="ghost-btn"
            type="button"
            :disabled="downloadLogs.length === 0"
            @click="clearDownloadLogs()"
          >
            <AppIcon name="trash" :size="13" />
            <span>{{ t("download.logClear") }}</span>
          </button>
        </div>

        <div v-if="downloadLogs.length === 0" class="log-empty">
          <div class="log-empty-art" aria-hidden="true">
            <span class="log-empty-aura"></span>
            <img class="log-empty-icon" src="/misty-camp-icon.png" alt="" draggable="false" />
            <AppIcon name="sparkle" :size="16" class="log-empty-spark" />
          </div>
          <div class="log-empty-title">{{ t("download.logEmptyTitle") }}</div>
          <div class="log-empty-sub">{{ t("download.logEmptySub") }}</div>
        </div>

        <ol v-else class="log-list">
          <li v-for="(entry, index) in visibleLogs" :key="`${entry.time}-${index}`" class="log-row">
            <span class="log-bullet" aria-hidden="true"></span>
            <div class="log-main">
              <div class="log-text">
                <span class="log-entry-title">{{ entry.title }}</span>
                <span class="log-entry-message">{{ entry.message }}</span>
              </div>
              <time class="log-time">{{ formatTime(entry.time) }}</time>
            </div>
          </li>
        </ol>
      </section>
    </div>
  </div>
</template>

<style scoped>
.download-body {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.download-body .view-lede {
  margin-bottom: 2px;
}

.url-panel {
  padding: 18px 18px 14px;
  background:
    radial-gradient(520px 220px at 88% -50%, var(--accent-soft), transparent 72%),
    var(--surface-input);
}

.url-panel .panel-head {
  margin-bottom: 14px;
}

.url-form {
  display: flex;
  align-items: stretch;
  gap: 9px;
}

.url-field {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: center;
  height: 40px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--surface-input);
  transition: border-color 0.15s, box-shadow 0.15s;
}

.url-field:focus-within {
  border-color: var(--accent-border-strong);
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.url-prefix {
  padding: 0 6px 0 12px;
  color: var(--text-faint);
  font-size: 10px;
  font-weight: 650;
  letter-spacing: 0.08em;
}

.url-input {
  flex: 1;
  min-width: 0;
  height: 100%;
  padding: 0 6px;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text);
  font-size: 12.5px;
}

.url-input::placeholder {
  color: var(--text-faint);
}

.url-input:disabled {
  opacity: 0.55;
}

.url-clear {
  display: grid;
  place-items: center;
  width: 24px;
  height: 24px;
  margin-right: 6px;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: var(--text-faint);
}

.url-clear:hover:not(:disabled) {
  background: var(--surface-hover);
  color: var(--text);
}

.url-submit {
  flex: 0 0 auto;
  height: 40px;
  padding: 0 18px;
  border-radius: 10px;
}

.url-hint {
  margin-top: 11px;
}

.path-card {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 14px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--surface-input);
}

.path-icon {
  display: grid;
  place-items: center;
  flex: 0 0 30px;
  width: 30px;
  height: 30px;
  border-radius: 8px;
  background: var(--surface-hover);
  color: var(--text-dim);
}

.path-copy {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.path-label {
  color: var(--text-faint);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
}

.path-value {
  overflow: hidden;
  color: var(--text);
  font-size: 12px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.path-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  flex-wrap: wrap;
  gap: 6px;
}

.path-card .ghost-btn {
  flex: 0 0 auto;
  text-decoration: none;
}

.log-panel {
  overflow: hidden;
}

.log-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 13px 15px;
  border-bottom: 1px solid var(--line-soft);
}

.log-title-row {
  align-items: center;
}

.log-list {
  margin: 0;
  padding: 0;
  list-style: none;
}

.log-row {
  display: flex;
  gap: 10px;
  padding: 10px 15px;
  border-top: 1px solid var(--line-soft);
}

.log-row:first-child {
  border-top: 0;
}

.log-bullet {
  flex: 0 0 5px;
  width: 5px;
  height: 5px;
  margin-top: 6px;
  border-radius: 50%;
  background: var(--accent);
  opacity: 0.82;
  box-shadow: 0 0 0 3px var(--accent-soft);
}

.log-main {
  flex: 1;
  min-width: 0;
  display: flex;
  align-items: baseline;
  gap: 12px;
}

.log-text {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  column-gap: 10px;
  row-gap: 2px;
  font-size: 12px;
}

.log-entry-title {
  color: var(--text-strong);
  font-weight: 600;
  white-space: nowrap;
}

.log-entry-message {
  color: var(--text-dim);
  overflow-wrap: anywhere;
}

.log-time {
  flex: 0 0 auto;
  color: var(--text-faint);
  font-size: 10.5px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.log-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  min-height: 230px;
  padding: 20px 20px 32px;
  text-align: center;
}

.log-empty-art {
  position: relative;
  display: grid;
  place-items: center;
  width: 132px;
  height: 104px;
  margin-bottom: 2px;
  isolation: isolate;
}

.log-empty-aura {
  position: absolute;
  z-index: 0;
  width: 200px;
  height: 160px;
  border-radius: 50%;
  background: radial-gradient(closest-side, var(--accent-soft), transparent 76%);
  filter: blur(10px);
}

.log-empty-icon {
  position: relative;
  z-index: 2;
  width: 82px;
  height: 82px;
  object-fit: contain;
  filter: drop-shadow(0 12px 22px rgba(0, 0, 0, 0.28));
  animation: misty-camp-float 7s ease-in-out infinite;
}

.log-empty-spark {
  position: absolute;
  top: 4px;
  right: 18px;
  z-index: 3;
  color: var(--accent);
  opacity: 0.8;
}

@keyframes misty-camp-float {
  0%,
  100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-5px);
  }
}

@media (prefers-reduced-motion: reduce) {
  .log-empty-icon {
    animation: none;
  }
}

.log-empty-title {
  color: var(--text);
  font-size: 13px;
  font-weight: 600;
}

.log-empty-sub {
  max-width: 360px;
  color: var(--text-faint);
  font-size: 11.5px;
  line-height: 1.6;
}
</style>
