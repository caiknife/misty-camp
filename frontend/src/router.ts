import Layout from "@/layout.vue";
import Home from "@/pages/home.vue";
import Setting from "@/pages/setting.vue";
import Backup from "@/backup.vue";
import { createRouter, createWebHashHistory } from "vue-router";
import type { RouteRecordRaw } from "vue-router";

declare module "vue-router" {
  interface RouteMeta {
    title?: string;
  }
}

const routes: RouteRecordRaw[] = [
  {
    path: "/",
    component: Layout,
    meta: {
      title: "首页",
    },
    children: [
      { path: "", component: Home, meta: { title: "首页" } },
      { path: "setting", component: Setting, meta: { title: "设置" } },
    ],
  },
  {
    path: "/test",
    component: Backup,
    meta: {
      title: "测试",
    },
  },
];

const router = createRouter({
  history: createWebHashHistory(),
  routes: routes,
});

router.beforeEach((to, from, next) => {
  next();
});

export default router;
