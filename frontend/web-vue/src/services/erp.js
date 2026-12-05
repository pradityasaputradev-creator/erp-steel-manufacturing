import api from "./api";

export const bomService = {
  list(params = {}) {
    return api.get("/bom", { params });
  },
  get(id) {
    return api.get("/bom/" + id);
  },
  create(payload) {
    return api.post("/bom", payload);
  },
  update(id, payload) {
    return api.put("/bom/" + id, payload);
  },
};

export const workOrderService = {
  list(params = {}) {
    return api.get("/work-orders", { params });
  },
  get(id) {
    return api.get("/work-orders/" + id);
  },
  updateStage(id, payload) {
    return api.patch("/work-orders/" + id + "/stage", payload);
  },
};
