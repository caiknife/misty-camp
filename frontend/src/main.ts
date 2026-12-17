import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "./App.vue";
import "virtual:windi.css";
import ElementPlus, { dayjs } from "element-plus";
import "element-plus/dist/index.css";
import * as ElementPlusIconsVue from "@element-plus/icons-vue";
import "nprogress/nprogress.css";
import piniaPluginPersistedstate from "pinia-plugin-persistedstate";
import zhCn from "element-plus/es/locale/lang/zh-cn";
// 引入中文包
import "dayjs/locale/zh-cn";
import "./style.css";
import router from "@/router";

const pinia = createPinia();
pinia.use(piniaPluginPersistedstate);

const app = createApp(App);
app.use(pinia);
app.use(router);
app.use(ElementPlus, { locale: zhCn });
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component);
}

dayjs.locale("zh-cn");

app.mount("#app");
