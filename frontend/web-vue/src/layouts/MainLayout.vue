<script setup>
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";

const router = useRouter();
const auth = useAuthStore();

function handleLogout() {
  auth.logout();
  router.push({ name: "login" });
}
</script>

<template>
  <div class="erp-shell">
    <aside class="erp-sidebar">
      <div class="erp-brand">STEELCORE ERP</div>
      <nav class="erp-nav">
        <RouterLink to="/">Dashboard</RouterLink>
        <RouterLink to="/bom">Engineering BOM</RouterLink>
        <RouterLink to="/work-orders">Work Orders</RouterLink>
      </nav>
    </aside>
    <div class="erp-main">
      <header class="erp-topbar">
        <span>Fabrikasi Baja dan Tower</span>
        <div class="erp-user-bar">
          <span class="erp-user-info">
            {{ auth.user?.name || "Pengguna Aktif" }}
            <small v-if="auth.user?.role">({{ auth.user.role }})</small>
          </span>
          <button type="button" class="btn-logout" @click="handleLogout">Keluar</button>
        </div>
      </header>
      <main class="erp-content">
        <RouterView />
      </main>
    </div>
  </div>
</template>

<style scoped>
.erp-shell { display: flex; min-height: 100vh; }
.erp-sidebar { width: 220px; padding: 16px; background: #111827; color: #f9fafb; }
.erp-brand { font-weight: 700; margin-bottom: 16px; }
.erp-nav { display: flex; flex-direction: column; gap: 8px; }
.erp-nav a { color: #d1d5db; text-decoration: none; }
.erp-nav a.router-link-active { color: #38bdf8; font-weight: 600; }
.erp-main { flex: 1; display: flex; flex-direction: column; }
.erp-topbar {
  padding: 12px 20px;
  border-bottom: 1px solid #e5e7eb;
  font-weight: 600;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}
.erp-user-bar { display: flex; align-items: center; gap: 12px; }
.erp-user-info { font-size: 0.875rem; font-weight: 500; color: #374151; }
.erp-user-info small { color: #6b7280; }
.btn-logout {
  padding: 6px 12px;
  font-size: 0.82rem;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #fff;
  color: #111827;
  cursor: pointer;
}
.btn-logout:hover { background: #f3f4f6; }
.erp-content { padding: 20px; flex: 1; }
</style>