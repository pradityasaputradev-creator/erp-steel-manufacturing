import { defineStore } from "pinia";
import { bomService } from "../services/erp";

export const useBomStore = defineStore("bom", {
  state() {
    return {
      items: [],
      selectedProductType: "",
      loading: false,
      error: null,
    };
  },
  actions: {
    async fetchBoms(params = {}) {
      this.loading = true;
      this.error = null;
      try {
        const query = { ...params };
        if (this.selectedProductType && !query.product_type) {
          query.product_type = this.selectedProductType;
        }
        const { data } = await bomService.list(query);
        this.items = Array.isArray(data?.data) ? data.data : (Array.isArray(data) ? data : []);
      } catch (err) {
        this.error = err?.response?.data?.message || err.message || "Gagal memuat data BOM";
      } finally {
        this.loading = false;
      }
    },
  },
});
