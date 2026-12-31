<script setup>
import { computed, onMounted, ref, watch } from "vue";
import { useWorkOrderStore } from "../stores/workOrders";

const woStore = useWorkOrderStore();
const stages = ["", "cutting", "drilling", "fitting", "welding", "qc_fabrikasi", "galvanizing", "qc_galvanis", "packing", "shipped"];
const orderedStages = ["cutting", "drilling", "fitting", "welding", "qc_fabrikasi", "galvanizing", "qc_galvanis", "packing", "shipped"];

const nextStageById = ref({});
const selectedWoId = ref(null);
const forceDemoMode = ref(false);
const localDemoItems = ref([
  {
    id: "WO-2026-101",
    code: "WO-2026-101",
    tower_type: "DDR+3m",
    site_name: "Site SUTT 150kV Karawang #14",
    qty: 1,
    stage: "cutting",
    progress_pct: 17,
    updated_at: "Hari ini, 06:45",
  },
  {
    id: "WO-2026-102",
    code: "WO-2026-102",
    tower_type: "72m 3-Leg (Reinforced Bracing)",
    site_name: "Site Seluler Bogor Selatan",
    qty: 2,
    stage: "drilling",
    progress_pct: 33,
    updated_at: "Hari ini, 07:05",
  },
  {
    id: "WO-2026-103",
    code: "WO-2026-103",
    tower_type: "EER",
    site_name: "Site SUTT 150kV Cikampek #08",
    qty: 1,
    stage: "welding",
    progress_pct: 67,
    updated_at: "Kemarin, 16:20",
  },
  {
    id: "WO-2026-104",
    code: "WO-2026-104",
    tower_type: "62m 3-Leg",
    site_name: "Site Seluler Bekasi Timur",
    qty: 1,
    stage: "galvanizing",
    progress_pct: 83,
    updated_at: "Kemarin, 14:10",
  },
]);

const isDemoActive = computed(() => {
  return forceDemoMode.value || (Boolean(woStore.error) && !woStore.items.length);
});

const sourceItems = computed(() => {
  if (!isDemoActive.value) {
    return woStore.items;
  }
  if (!woStore.selectedStage) {
    return localDemoItems.value;
  }
  return localDemoItems.value.filter((item) => item.stage === woStore.selectedStage);
});

const selectedWo = computed(() => {
  return sourceItems.value.find((row, idx) => (row.id ?? idx) === selectedWoId.value) || null;
});

function stageIndex(stageName) {
  const idx = orderedStages.indexOf((stageName || "").toLowerCase());
  return idx >= 0 ? idx : 0;
}

function stageProgress(stageName) {
  const idx = stageIndex(stageName);
  return Math.round(((idx + 1) / orderedStages.length) * 100);
}

watch(
  sourceItems,
  (list) => {
    for (const w of list) {
      if (!nextStageById.value[w.id] || stageIndex(nextStageById.value[w.id]) <= stageIndex(w.stage)) {
        const currentIdx = stageIndex(w.stage);
        const nextIdx = Math.min(currentIdx + 1, orderedStages.length - 1);
        nextStageById.value[w.id] = orderedStages[nextIdx];
      }
    }
    if (!list.length) {
      selectedWoId.value = null;
      return;
    }
    const stillExists = list.some((row, idx) => (row.id ?? idx) === selectedWoId.value);
    if (!stillExists) {
      selectedWoId.value = list[0].id ?? 0;
    }
  },
  { immediate: true }
);

function selectStageChip(stageVal) {
  woStore.selectedStage = woStore.selectedStage === stageVal ? "" : stageVal;
  if (!forceDemoMode.value) {
    woStore.fetchWorkOrders();
  }
}

function toggleDemoMode() {
  forceDemoMode.value = !forceDemoMode.value;
  if (!forceDemoMode.value) {
    woStore.fetchWorkOrders();
  }
}

function reloadData() {
  forceDemoMode.value = false;
  woStore.fetchWorkOrders();
}

async function onUpdateStage(wo) {
  const target = nextStageById.value[wo.id] || wo.stage || "cutting";
  if (isDemoActive.value) {
    const found = localDemoItems.value.find((item) => item.id === wo.id);
    if (found) {
      found.stage = target;
      found.progress_pct = stageProgress(target);
      found.updated_at = "Baru saja (Simulasi)";
    }
    return;
  }
  await woStore.advanceStage(wo.id, { stage: target });
}

onMounted(() => {
  woStore.fetchWorkOrders();
});
</script>

<template>
  <section class="wo-page">
    <div class="wo-header">
      <div>
        <div class="title-row">
          <h2>Work Orders Fabrikasi</h2>
          <span v-if="isDemoActive" class="demo-badge">Mode Simulasi Lokal</span>
        </div>
        <p class="wo-subtitle">Pantau dan perbarui tahapan proses workshop (cutting s/d pengiriman)</p>
      </div>
      <div class="header-actions">
        <button type="button" class="btn-secondary" @click="toggleDemoMode">
          {{ forceDemoMode ? "Coba Mode API" : "Gunakan Data Contoh" }}
        </button>
        <button type="button" class="btn-primary" @click="reloadData">Muat Ulang</button>
      </div>
    </div>

    <div v-if="woStore.error && isDemoActive" class="info-banner">
      Backend API belum terhubung ({{ woStore.error }}). Menampilkan data simulasi lokal agar alur tahap fabrikasi tetap dapat diuji.
    </div>

    <div class="step-grid">
      <div class="step-card step-filter">
        <div class="step-badge">Langkah 1</div>
        <h3>Filter Tahap Workshop</h3>
        <label class="field-label" for="stageSelect">Tahap Proses</label>
        <select
          id="stageSelect"
          v-model="woStore.selectedStage"
          class="field-select"
          @change="!forceDemoMode && woStore.fetchWorkOrders()"
        >
          <option v-for="s in stages" :key="s" :value="s">
            {{ s ? s : "Semua Tahap" }}
          </option>
        </select>

        <div class="preset-group">
          <span class="preset-label">Urutan Tahap Fabrikasi:</span>
          <div class="preset-chips">
            <button
              v-for="s in orderedStages"
              :key="s"
              type="button"
              class="chip-btn"
              :class="{ active: woStore.selectedStage === s }"
              @click="selectStageChip(s)"
            >
              {{ s }}
            </button>
          </div>
        </div>
      </div>

      <div class="step-card step-table">
        <div class="step-badge">Langkah 2</div>
        <h3>Daftar Work Order</h3>
        <p class="step-desc">
          Menampilkan <strong>{{ sourceItems.length }}</strong> work order
          <span v-if="woStore.selectedStage"> (tahap: <strong>{{ woStore.selectedStage }}</strong>)</span>.
        </p>

        <p v-if="woStore.loading && !forceDemoMode" class="state-msg">Memuat data work order...</p>
        <div v-else-if="!sourceItems.length" class="state-empty">
          Belum ada work order untuk tahap ini. Klik <strong>Gunakan Data Contoh</strong> atau <strong>Muat Ulang</strong>.
        </div>

        <div v-else class="table-wrap">
          <table class="wo-table">
            <thead>
              <tr>
                <th>Kode WO</th>
                <th>Tipe / Site</th>
                <th>Tahap</th>
                <th>Aksi</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(w, idx) in sourceItems"
                :key="w.id ?? idx"
                class="clickable-row"
                :class="{ selected: (w.id ?? idx) === selectedWoId }"
                @click="selectedWoId = w.id ?? idx"
              >
                <td class="mono nowrap">{{ w.code || w.id }}</td>
                <td>
                  <div class="wo-type">{{ w.tower_type || "-" }}</div>
                  <div class="sub-cell">{{ w.site_name || "-" }}</div>
                </td>
                <td class="nowrap"><span class="stage-pill">{{ w.stage || "-" }}</span></td>
                <td class="nowrap" @click.stop>
                  <div class="inline-action">
                    <select v-model="nextStageById[w.id]" class="mini-select">
                      <option v-for="s in orderedStages" :key="s" :value="s">{{ s }}</option>
                    </select>
                    <button type="button" class="btn-mini" @click="onUpdateStage(w)" :disabled="w.stage === 'shipped'">Update</button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="step-card step-detail">
        <div class="step-badge">Langkah 3</div>
        <h3>Detail & Progres Tahap</h3>
        <div v-if="selectedWo" class="detail-box">
          <div class="detail-row"><span>Kode WO:</span><strong class="mono">{{ selectedWo.code || selectedWo.id }}</strong></div>
          <div class="detail-row"><span>Tipe Tower:</span><strong>{{ selectedWo.tower_type || "-" }}</strong></div>
          <div class="detail-row"><span>Lokasi / Site:</span><strong>{{ selectedWo.site_name || "-" }}</strong></div>
          <div class="detail-row"><span>Tahap Aktif:</span><strong>{{ selectedWo.stage || "-" }}</strong></div>
          <div class="detail-row">
            <span>Progres:</span>
            <strong>{{ selectedWo.progress_pct ?? stageProgress(selectedWo.stage) }}%</strong>
          </div>

          <div class="progress-track" aria-hidden="true">
            <div
              class="progress-fill"
              :style="{ width: `${selectedWo.progress_pct ?? stageProgress(selectedWo.stage)}%` }"
            ></div>
          </div>

          <div class="pipeline-list">
            <span class="pipeline-title">Alur 9 Tahap Fabrikasi:</span>
            <div class="pipeline-steps">
              <span
                v-for="(st, i) in orderedStages"
                :key="st"
                class="pipe-item"
                :class="{
                  done: i < stageIndex(selectedWo.stage),
                  current: st === (selectedWo.stage || '').toLowerCase(),
                }"
              >
                {{ i + 1 }}. {{ st }}
              </span>
            </div>
          </div>
        </div>
        <p v-else class="state-msg">
          Klik salah satu baris work order pada <strong>Langkah 2</strong> untuk melihat detail progres tahap.
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.wo-page { display: flex; flex-direction: column; gap: 16px; }
.wo-header { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
.title-row { display: flex; align-items: center; gap: 10px; }
.wo-header h2 { margin: 0; font-size: 1.35rem; color: #111827; letter-spacing: -0.01em; }
.wo-subtitle { margin: 4px 0 0; font-size: 0.875rem; color: #6b7280; }

.demo-badge {
  font-size: 0.72rem;
  font-weight: 700;
  padding: 3px 9px;
  border-radius: 999px;
  background: #fef3c7;
  color: #92400e;
  border: 1px solid #fcd34d;
}

.info-banner {
  padding: 10px 14px;
  border-radius: 8px;
  background: #fffbeb;
  border: 1px solid #fde68a;
  color: #92400e;
  font-size: 0.82rem;
}

.header-actions { display: flex; gap: 8px; }

.step-grid {
  display: grid;
  grid-template-columns: 0.9fr 1.45fr 1fr;
  gap: 16px;
  align-items: start;
}

@media (max-width: 1180px) {
  .step-grid {
    grid-template-columns: 1fr;
  }
}

.step-card {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 12px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
  box-shadow: 0 1px 2px rgba(15, 23, 42, 0.04);
}
.step-card h3 { margin: 0; font-size: 1rem; color: #111827; }
.step-badge {
  align-self: flex-start;
  font-size: 0.75rem;
  font-weight: 700;
  padding: 3px 8px;
  border-radius: 999px;
  background: #fff7ed;
  color: #c2410c;
  border: 1px solid #fed7aa;
}
.step-desc { margin: 0; font-size: 0.85rem; color: #4b5563; }

.field-label { font-size: 0.8rem; font-weight: 600; color: #374151; }
.field-select {
  padding: 8px 10px;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #fff;
  color: #111827;
}

.preset-group { margin-top: 4px; display: flex; flex-direction: column; gap: 6px; }
.preset-label { font-size: 0.78rem; font-weight: 600; color: #4b5563; }
.preset-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip-btn {
  padding: 5px 10px;
  font-size: 0.78rem;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #f9fafb;
  color: #1f2937;
  cursor: pointer;
  transition: all 0.15s ease;
}
.chip-btn:hover { border-color: #9ca3af; background: #f3f4f6; }
.chip-btn.active {
  background: #ea580c;
  border-color: #ea580c;
  color: #ffffff;
  font-weight: 600;
}

.btn-primary {
  padding: 8px 14px;
  font-size: 0.85rem;
  font-weight: 600;
  border-radius: 6px;
  border: 1px solid #ea580c;
  background: #ea580c;
  color: #ffffff;
  cursor: pointer;
}
.btn-primary:hover { background: #c2410c; }

.btn-secondary {
  padding: 8px 14px;
  font-size: 0.85rem;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #ffffff;
  color: #111827;
  cursor: pointer;
}
.btn-secondary:hover { background: #f3f4f6; }

.table-wrap { overflow-x: auto; max-height: 380px; }
.wo-table { width: 100%; border-collapse: collapse; font-size: 0.83rem; }
.wo-table th, .wo-table td { padding: 9px 10px; border-bottom: 1px solid #e5e7eb; text-align: left; vertical-align: middle; }
.wo-table th { background: #f9fafb; color: #374151; font-weight: 600; position: sticky; top: 0; z-index: 1; }
.clickable-row { cursor: pointer; transition: background-color 0.12s ease; }
.clickable-row:hover { background: #fff7ed; }
.clickable-row.selected { background: #ffedd5; }

.wo-type { font-weight: 600; color: #111827; }
.sub-cell { font-size: 0.75rem; color: #6b7280; margin-top: 2px; }
.mono { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; font-size: 0.78rem; }
.nowrap { white-space: nowrap; }

.stage-pill {
  display: inline-block;
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 0.73rem;
  font-weight: 600;
  background: #eff6ff;
  color: #1d4ed8;
  border: 1px solid #bfdbfe;
}

.inline-action { display: flex; gap: 6px; align-items: center; }
.mini-select {
  padding: 5px 7px;
  font-size: 0.76rem;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #fff;
  color: #111827;
}
.btn-mini {
  padding: 5px 10px;
  font-size: 0.76rem;
  font-weight: 600;
  border-radius: 6px;
  border: 1px solid #ea580c;
  background: #ea580c;
  color: #fff;
  cursor: pointer;
}
.btn-mini:hover { background: #c2410c; }

.detail-box { display: flex; flex-direction: column; gap: 8px; font-size: 0.85rem; }
.detail-row { display: flex; justify-content: space-between; gap: 8px; padding-bottom: 6px; border-bottom: 1px dashed #e5e7eb; }
.detail-row span { color: #6b7280; }

.progress-track {
  width: 100%;
  height: 8px;
  border-radius: 999px;
  background: #f3f4f6;
  overflow: hidden;
  border: 1px solid #e5e7eb;
}
.progress-fill {
  height: 100%;
  background: #ea580c;
  transition: width 0.2s ease;
}

.pipeline-list { margin-top: 6px; display: flex; flex-direction: column; gap: 6px; }
.pipeline-title { font-size: 0.8rem; font-weight: 600; color: #374151; }
.pipeline-steps { display: flex; flex-wrap: wrap; gap: 6px; }
.pipe-item {
  font-size: 0.75rem;
  padding: 4px 8px;
  border-radius: 6px;
  border: 1px solid #e5e7eb;
  background: #f9fafb;
  color: #4b5563;
}
.pipe-item.done { background: #dcfce7; border-color: #86efac; color: #166534; }
.pipe-item.current { background: #ea580c; border-color: #ea580c; color: #ffffff; font-weight: 600; }

.state-msg { margin: 0; font-size: 0.85rem; color: #6b7280; }
.state-empty {
  padding: 12px;
  border-radius: 8px;
  background: #f9fafb;
  border: 1px dashed #d1d5db;
  font-size: 0.85rem;
  color: #4b5563;
}
</style>

