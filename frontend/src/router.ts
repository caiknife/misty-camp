import { createRouter, createWebHashHistory } from "vue-router";
import Layout from "@/layout.vue";
import Home from "@/pages/home.vue";
import Setting from "@/pages/setting.vue";

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    {
      path: "/",
      component: Layout,
      children: [
        { path: "", name: "download", component: Home },
        { path: "setting", name: "settings", component: Setting },
      ],
    },
  ],
});

export default router;
