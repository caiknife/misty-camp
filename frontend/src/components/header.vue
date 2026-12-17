<script setup lang="ts">
import { computed } from "vue";
import AppIcon from "@/components/AppIcon.vue";
import {
  cycleLanguage,
  languageButtonTitle,
  languageGlyph,
  languageMode,
  languageName,
  t,
} from "@/i18n";
import { cycleTheme, nextThemeMode, themeIconName, themeMode } from "@/lib/theme";
import { toast } from "@/lib/toast";

const themeButtonTitle = computed(() =>
  t("theme.toggleTitle", {
    current: t(`theme.${themeMode.value}`),
    next: t(`theme.${nextThemeMode(themeMode.value)}`),
  })
);

const languageTitle = computed(() => languageButtonTitle(languageMode.value));

function onCycleLanguage() {
  const mode = cycleLanguage();
  toast(t("toast.languageChanged", { language: languageName(mode) }));
}

function onCycleTheme() {
  const mode = cycleTheme();
  toast(t("toast.themeChanged", { theme: t(`theme.${mode}`) }));
}
</script>

<template>
  <header class="titlebar">
    <div class="brand">
      <img class="brand-icon" src="/misty-camp-icon.png" alt="" draggable="false" />
      <span class="brand-name">Misty Camp</span>
      <span class="spike-badge">{{ t("app.badge") }}</span>
    </div>

    <span class="titlebar-spacer" />

    <button
      class="titlebar-btn"
      type="button"
      :title="languageTitle"
      :aria-label="languageTitle"
      @click="onCycleLanguage"
    >
      <span v-if="languageGlyph(languageMode)" class="lang-glyph">{{ languageGlyph(languageMode) }}</span>
      <AppIcon v-else name="globe" :size="17" />
    </button>
    <button
      class="titlebar-btn"
      type="button"
      :title="themeButtonTitle"
      :aria-label="themeButtonTitle"
      @click="onCycleTheme"
    >
      <AppIcon :name="themeIconName(themeMode)" :size="17" />
    </button>
  </header>
</template>

<style scoped>
.titlebar {
  flex: 0 0 52px;
  height: 52px;
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 0 16px 0 82px;
  border-bottom: 1px solid var(--line);
  background: var(--titlebar-bg);
  backdrop-filter: blur(24px) saturate(140%);
  box-shadow: inset 0 1px 0 var(--titlebar-highlight);
  --wails-draggable: drag;
  position: relative;
  z-index: 20;
}

.titlebar button {
  --wails-draggable: no-drag;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.brand-icon {
  display: block;
  flex: 0 0 30px;
  width: 30px;
  height: 30px;
  object-fit: contain;
}

.brand-name {
  font-size: 13.5px;
  font-weight: 650;
  letter-spacing: 0.01em;
  color: var(--text-strong);
  white-space: nowrap;
}

.spike-badge {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 7px;
  border: 1px solid var(--accent-border);
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--accent-text);
  font-size: 9.5px;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.spike-badge::before {
  content: "";
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: currentColor;
  opacity: 0.75;
}

.titlebar-spacer {
  flex: 1;
}

.titlebar-btn {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  flex: 0 0 30px;
  border: 1px solid var(--line);
  border-radius: 8px;
  background: var(--surface-input);
  color: var(--text-dim);
  transition: background 0.15s, border-color 0.15s, color 0.15s;
}

.titlebar-btn:hover {
  background: var(--surface-hover-strong);
  border-color: var(--line-strong);
  color: var(--text);
}
</style>
