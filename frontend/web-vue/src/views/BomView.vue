<script setup>
import { onMounted } from "vue";
import { useBomStore } from "../stores/bom";

const bomStore = useBomStore();
const productTypes = ["", "tower pnl", "tower seluler", "nesteble"];

onMounted(() => {
  bomStore.fetchBoms();
});
</script>

<template><section><h2>Engineering BOM</h2>
<div><select v-model="bomStore.selectedProductType" @change="bomStore.fetchBoms()">
<option v-for="x in productTypes" :key="x" :value="x">{{x?x:"Semua"}}</option></select>
<button @click="bomStore.fetchBoms()">Muat Ulang</button></div>
<p v-if="bomStore.loading">Memuat...</p><p v-else-if="bomStore.error">{{bomStore.error}}</p>
<table v-else border="1"><tbody>
<tr v-if="!bomStore.items.length"><td>Kosong</td></tr>
<tr v-for="r in bomStore.items" :key="r.id"><td>{{r.code||r.id}}</td><td>{{r.name||"-"}}</td><td>{{r.product_type||"-"}}</td></tr>
</tbody></table></section></template>