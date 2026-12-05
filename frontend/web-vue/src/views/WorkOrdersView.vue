<script setup>
import { onMounted, ref } from "vue";
import { useWorkOrderStore } from "../stores/workOrders";

const woStore = useWorkOrderStore();
const stages = ["", "cutting", "drilling", "fitting", "welding", "galvanizing", "qc"];
const nextStageById = ref({});

onMounted(() => { woStore.fetchWorkOrders(); });

async function onUpdateStage(wo) {
  const target = nextStageById.value[wo.id] || wo.stage || "cutting";
  await woStore.advanceStage(wo.id, { stage: target });
}
</script>

<template><section><h2>Work Orders</h2>
<div><select v-model="woStore.selectedStage" @change="woStore.fetchWorkOrders()">
<option v-for="s in stages" :key="s" :value="s">{{s?s:"Semua"}}</option></select>
<button @click="woStore.fetchWorkOrders()">Muat Ulang</button></div>
<p v-if="woStore.loading">Memuat...</p><p v-else-if="woStore.error">{{woStore.error}}</p>
<table v-else border="1"><tbody>
<tr v-if="!woStore.items.length"><td>Kosong</td></tr>
<tr v-for="w in woStore.items" :key="w.id"><td>{{w.code||w.id}}</td><td>{{w.stage||"-"}}</td><td><select v-model="nextStageById[w.id]"><option v-for="s in stages.slice(1)" :key="s" :value="s">{{s}}</option></select><button @click="onUpdateStage(w)">Update</button></td></tr>
</tbody></table></section></template>