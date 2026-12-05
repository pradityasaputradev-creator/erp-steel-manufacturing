<script setup>
import { ref } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";
import api from "../services/api";

const router = useRouter();
const auth = useAuthStore();

const email = ref("");
const password = ref("");
const loading = ref(false);
const error = ref("");

async function handleLogin() {
  loading.value = true;
  error.value = "";
  try {
    const { data } = await api.post("/login", {
      email: email.value,
      password: password.value,
    });
    auth.setAuth(
      data.user || { name: email.value, role: "Operator" },
      data.token || data.access_token
    );
    router.push("/");
  } catch (e) {
    error.value = e.response?.data?.message || e.message || "Gagal login ke server";
  } finally {
    loading.value = false;
  }
}

function demoLogin() {
  auth.setAuth(
    { name: "Admin Fabrikasi", role: "PPIC / Engineering" },
    "demo-token"
  );
  router.push("/");
}
</script>

<template>
  <div class="login-wrap">
    <div class="login-card">
      <div class="brand">STEELCORE ERP</div>
      <h1>Masuk ke Sistem</h1>
      <p class="sub">Fabrikasi Baja &amp; Tower</p>
      <form @submit.prevent="handleLogin">
        <label>
          Email
          <input v-model="email" type="email" placeholder="admin@steelcore.local" required />
        </label>
        <label>
          Password
          <input v-model="password" type="password" placeholder="••••••••" required />
        </label>
        <p v-if="error" class="err">{{ error }}</p>
        <button type="submit" class="btn-full" :disabled="loading">
          {{ loading ? "Memproses..." : "Masuk" }}
        </button>
      </form>
      <button type="button" class="btn-demo" @click="demoLogin">
        Masuk Mode Demo (Tanpa Backend)
      </button>
    </div>
  </div>
</template>

<style scoped>
.login-wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #0f172a;
  padding: 20px;
}
.login-card {
  width: 100%;
  max-width: 380px;
  background: #fff;
  padding: 32px;
  border-radius: 12px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.25);
}
.brand {
  font-size: 0.8rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: #0284c7;
  margin-bottom: 6px;
}
h1 {
  font-size: 1.5rem;
  color: #0f172a;
  margin-bottom: 4px;
}
.sub {
  font-size: 0.875rem;
  color: #64748b;
  margin-bottom: 20px;
}
form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}
label {
  display: flex;
  flex-direction: column;
  gap: 6px;
  font-size: 0.875rem;
  font-weight: 500;
  color: #334155;
}
input {
  margin-right: 0;
  width: 100%;
}
.err {
  color: #dc2626;
  font-size: 0.85rem;
  background: #fef2f2;
  padding: 8px 10px;
  border-radius: 6px;
}
.btn-full {
  width: 100%;
  padding: 10px;
}
.btn-demo {
  width: 100%;
  margin-top: 10px;
  background: #f1f5f9;
  color: #334155;
  border: 1px solid #cbd5e1;
}
.btn-demo:hover {
  background: #e2e8f0;
}
</style>