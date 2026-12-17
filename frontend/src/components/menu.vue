<script setup lang="ts">
import { useRoute } from "vue-router";
import AppIcon from "@/components/AppIcon.vue";
import { t } from "@/i18n";
import { preference } from "@/lib/preferences";

const route = useRoute();

function isActive(path: string): boolean {
  return path === "/" ? route.path === "/" : route.path.startsWith(path);
}
</script>

<template>
  <aside class="sidebar">
    <div class="side-head">
      <span class="side-title">{{ t("nav.workspace") }}</span>
    </div>

    <nav class="side-nav">
      <router-link
        to="/"
        class="side-link"
        :class="{ active: isActive('/') }"
        :aria-current="isActive('/') ? 'page' : undefined"
      >
        <AppIcon name="download" :size="16" />
        <span>{{ t("nav.download") }}</span>
      </router-link>
      <router-link
        to="/setting"
        class="side-link"
        :class="{ active: isActive('/setting') }"
        :aria-current="isActive('/setting') ? 'page' : undefined"
      >
        <AppIcon name="sliders" :size="16" />
        <span>{{ t("nav.settings") }}</span>
      </router-link>
    </nav>

    <div class="side-destination">
      <span class="side-title">{{ t("nav.destination") }}</span>
      <div class="side-path" :title="preference.currentDownloadPath">
        {{ preference.currentDownloadPath || "—" }}
      </div>
    </div>

    <div class="sidebar-foot">
      <span>{{ t("nav.footer") }}</span>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  width: 228px;
  flex: 0 0 228px;
  display: flex;
  flex-direction: column;
  padding: 14px 10px 14px;
  overflow-y: auto;
  border-right: 1px solid var(--line);
  background: var(--sidebar-bg);
}

.side-head {
  display: flex;
  align-items: center;
  padding: 0 2px 8px 8px;
}

.side-title {
  color: var(--text-faint);
  font-size: 10px;
  font-weight: 600;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  white-space: nowrap;
}

.side-nav {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.side-link {
  display: flex;
  align-items: center;
  gap: 9px;
  height: 34px;
  padding: 0 10px;
  border-radius: 8px;
  color: var(--text-dim);
  font-size: 12px;
  font-weight: 550;
  text-decoration: none;
  transition: background 0.16s, color 0.16s, box-shadow 0.16s;
}

.side-link :deep(svg) {
  flex: 0 0 auto;
  opacity: 0.78;
}

.side-link:hover {
  background: var(--row-hover);
  color: var(--text);
}

.side-link.active {
  background: var(--accent-soft);
  box-shadow: inset 2px 0 0 var(--accent);
  color: var(--active-text);
}

.side-link.active :deep(svg) {
  opacity: 1;
}

.side-destination {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin-top: 20px;
  padding: 0 4px;
}

.side-path {
  padding: 8px 9px;
  border: 1px solid var(--line-soft);
  border-radius: 8px;
  background: var(--chip-bg);
  color: var(--text-dim);
  font-size: 10.5px;
  line-height: 1.55;
  word-break: break-all;
}

.sidebar-foot {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin-top: auto;
  padding: 14px 8px 0;
  color: var(--text-faint);
  font-size: 10.5px;
  line-height: 1.6;
}
</style>
