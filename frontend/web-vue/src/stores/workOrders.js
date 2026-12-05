import { defineStore } from "pinia";
import { workOrderService } from "../services/erp";

export const useWorkOrderStore = defineStore("workOrders", {
  state() {
    return {
      items: [],
      selectedStage: "",
      loading: false,
      error: null,
    };
  },
  actions: {
    async fetchWorkOrders(params = {}) {
      this.loading = true;
      this.error = null;
      try {
        const query = { ...params };
        if (this.selectedStage && !query.stage) {
          query.stage = this.selectedStage;
        }
        const { data } = await workOrderService.list(query);
        this.items = Array.isArray(data?.data) ? data.data : (Array.isArray(data) ? data : []);
      } catch (err) {
        this.error = err?.response?.data?.message || err.message || "Gagal memuat data Work Orders";
      } finally {
        this.loading = false;
      }
    },
    async advanceStage(id, payload) {
      this.loading = true;
      this.error = null;
      try {
        await workOrderService.updateStage(id, payload);
        await this.fetchWorkOrders();
      } catch (err) {
        this.error = err?.response?.data?.message || err.message || "Gagal memperbarui tahap Work Order";
        throw err;
      } finally {
        this.loading = false;
      }
    },
  },
});
