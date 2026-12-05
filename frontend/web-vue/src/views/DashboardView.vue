<script setup>
import { onMounted } from "vue";
import { useBomStore } from "../stores/bom";
import { useWorkOrderStore } from "../stores/workOrders";
const bomStore = useBomStore();
const woStore = useWorkOrderStore();
function refreshSummary() { bomStore.fetchBoms(); woStore.fetchWorkOrders(); }
onMounted(() => { refreshSummary(); });
</script>
<template><section><div class="dash-head"><h2>Dashboard Fabrikasi Baja</h2><button @click="refreshSummary()">Muat Ulang Ringkasan</button></div><div class="kpi-grid"><div class="kpi-card"><span>Total Engineering BOM</span><strong>{{ bomStore.items.length }}</strong><router-link to="/bom">Kelola BOM →</router-link></div><div class="kpi-card"><span>Total Work Orders</span><strong>{{ woStore.items.length }}</strong><router-link to="/work-orders">Kelola Work Orders →</router-link></div></div></section></template>
<style scoped>.dash-head{display:flex;justify-content:space-between;align-items:center;margin-bottom:20px;gap:12px}.dash-head h2{margin:0}.kpi-grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:16px}.kpi-card{border:1px solid #e2e8f0;border-radius:10px;padding:18px;background:#f8fafc;display:flex;flex-direction:column;gap:8px}.kpi-card span{font-size:.875rem;color:#64748b;font-weight:500}.kpi-card strong{font-size:2rem;color:#0f172a;line-height:1.1}.kpi-card a{color:#0284c7;text-decoration:none;font-weight:600;font-size:.9rem;margin-top:4px}.kpi-card a:hover{text-decoration:underline}</style>