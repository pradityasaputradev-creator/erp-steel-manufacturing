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
      <header class="erp-topbar">Fabrikasi Baja dan Tower</header>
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
.erp-main { flex: 1; display: flex; flex-direction: column; }
.erp-topbar { padding: 12px 20px; border-bottom: 1px solid #e5e7eb; font-weight: 600; }
.erp-content { padding: 20px; flex: 1; }
</style>
