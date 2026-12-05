import { createRouter, createWebHistory } from "vue-router";
import MainLayout from "../layouts/MainLayout.vue";
import DashboardView from "../views/DashboardView.vue";
import BomView from "../views/BomView.vue";
import WorkOrdersView from "../views/WorkOrdersView.vue";

const routes = [
  {
    path: "/",
    component: MainLayout,
    children: [
      { path: "", name: "dashboard", component: DashboardView },
      { path: "bom", name: "bom", component: BomView },
      { path: "work-orders", name: "work-orders", component: WorkOrdersView },
    ],
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

export default router;
