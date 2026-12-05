import { createRouter, createWebHistory } from "vue-router";
import { useAuthStore } from "../stores/auth";
import MainLayout from "../layouts/MainLayout.vue";
import LoginView from "../views/LoginView.vue";
import DashboardView from "../views/DashboardView.vue";
import BomView from "../views/BomView.vue";
import WorkOrdersView from "../views/WorkOrdersView.vue";

const routes = [
  {
    path: "/login",
    name: "login",
    component: LoginView,
    meta: { public: true },
  },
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

router.beforeEach((to) => {
  const auth = useAuthStore();
  const isLoggedIn = Boolean(auth.token);

  if (!to.meta.public && !isLoggedIn) {
    return { name: "login" };
  }
  if (to.name === "login" && isLoggedIn) {
    return { name: "dashboard" };
  }
});

export default router;