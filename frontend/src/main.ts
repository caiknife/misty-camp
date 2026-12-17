import { createApp } from "vue";
import App from "./App.vue";
import router from "./router";
import { initI18n } from "./i18n";
import { initTheme } from "./lib/theme";
import "./styles.css";

initTheme();
initI18n();

createApp(App).use(router).mount("#app");
