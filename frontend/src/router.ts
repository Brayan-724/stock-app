import { createRouter, createWebHistory } from "vue-router";

import ChartPage from "./pages/chart.page.vue";
import IndexPage from "./pages/index.page.vue";
import NotFoundPage from "./pages/not-found.page.vue";

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: "/", name: "Index", component: IndexPage },
    { path: "/chart/:ticker", name: "Chart", component: ChartPage },
    { path: "/:pathMatch(.*)", name: "Not Found", component: NotFoundPage },
  ],
});
