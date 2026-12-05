import { defineStore } from "pinia";

export const useAuthStore = defineStore("auth", {
  state() {
    return {
      user: null,
      token: localStorage.getItem("token") || null,
    };
  },
  actions: {
    setAuth(user, token) {
      this.user = user;
      this.token = token;
      if (token) {
        localStorage.setItem("token", token);
      } else {
        localStorage.removeItem("token");
      }
    },
    logout() {
      this.user = null;
      this.token = null;
      localStorage.removeItem("token");
    },
  },
});
