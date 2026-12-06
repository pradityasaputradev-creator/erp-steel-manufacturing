<script setup>
import { computed, onMounted, ref, watch } from "vue";
import { useBomStore } from "../stores/bom";

const bomStore = useBomStore();
const productTypes = ["", "tower pnl", "tower seluler", "nesteble"];

const towerSelulerTypes = ["72m 3-Leg", "62m 3-Leg", "52m 3-Leg", "42m 3-Leg"];
const towerPlnTypes = ["AA", "BB", "CC", "DD", "DDR", "EE", "EER"];
const legExtensions = ["Std (+0m)", "+3m", "+6m", "+9m", "+12m"];
const selulerReinforcements = [
  "Standar",
  "Reinforced Bracing",
  "Leg + Bracing Reinforce",
];

const selectedTowerType = ref("");
const selectedLegExt = ref("Std (+0m)");
const selectedReinforce = ref("Standar");
const selectedBomId = ref(null);
const forceDemoMode = ref(false);

const mockBomItems = [
  {
    id: "BOM-SEL-72-3L",
    code: "BOM-SEL-72-3L",
    name: "SST 72m 3-Leg Heavy Wind",
    tower_type: "72m 3-Leg",
    product_type: "tower seluler",
    status: "Approved",
    revision: "Rev. 03",
    total_weight_kg: 18450,
    galvanize_spec: "HDG ASTM A123 (Min. 85 µm)",
    materials: [
      { part: "Main Leg (L 150x150x15)", qty: 36, unit: "btg" },
      { part: "Horizontal & Diagonal Bracing (L 75x75x6)", qty: 148, unit: "btg" },
      { part: "Gusset & Splice Plate (PL 12mm)", qty: 92, unit: "pcs" },
      { part: "HDG Bolt & Nut M20 Grade 8.8", qty: 1120, unit: "set" },
    ],
  },
  {
    id: "BOM-SEL-62-3L",
    code: "BOM-SEL-62-3L",
    name: "SST 62m 3-Leg Standard",
    tower_type: "62m 3-Leg",
    product_type: "tower seluler",
    status: "Approved",
    revision: "Rev. 02",
    total_weight_kg: 14200,
    galvanize_spec: "HDG ASTM A123 (Min. 85 µm)",
    materials: [
      { part: "Main Leg (L 130x130x12)", qty: 30, unit: "btg" },
      { part: "Bracing Member (L 65x65x6)", qty: 124, unit: "btg" },
      { part: "Gusset Plate (PL 10mm)", qty: 76, unit: "pcs" },
      { part: "HDG Bolt & Nut M16 Grade 8.8", qty: 890, unit: "set" },
    ],
  },
  {
    id: "BOM-SEL-52-3L",
    code: "BOM-SEL-52-3L",
    name: "SST 52m 3-Leg Urban",
    tower_type: "52m 3-Leg",
    product_type: "tower seluler",
    status: "Approved",
    revision: "Rev. 01",
    total_weight_kg: 10850,
    galvanize_spec: "HDG ASTM A123",
    materials: [
      { part: "Main Leg (L 120x120x10)", qty: 24, unit: "btg" },
      { part: "Bracing Member (L 60x60x5)", qty: 98, unit: "btg" },
      { part: "Base & Gusset Plate (PL 10mm)", qty: 60, unit: "pcs" },
      { part: "HDG Bolt & Nut M16 Grade 8.8", qty: 710, unit: "set" },
    ],
  },
  {
    id: "BOM-SEL-42-3L",
    code: "BOM-SEL-42-3L",
    name: "SST 42m 3-Leg Compact",
    tower_type: "42m 3-Leg",
    product_type: "tower seluler",
    status: "Draft",
    revision: "Rev. 01",
    total_weight_kg: 8120,
    galvanize_spec: "HDG ASTM A123",
    materials: [
      { part: "Main Leg (L 100x100x10)", qty: 21, unit: "btg" },
      { part: "Bracing Member (L 50x50x5)", qty: 84, unit: "btg" },
      { part: "Gusset Plate (PL 8mm)", qty: 48, unit: "pcs" },
      { part: "HDG Bolt & Nut M16 Grade 8.8", qty: 560, unit: "set" },
    ],
  },
  {
    id: "BOM-PLN-AA-150KV",
    code: "BOM-PLN-AA-150KV",
    name: "Tower Transmisi PLN Tipe AA (Suspension)",
    tower_type: "AA",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 04",
    total_weight_kg: 9640,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 130x130x12)", qty: 32, unit: "btg" },
      { part: "Cross Arm & Peak (L 80x80x8)", qty: 44, unit: "btg" },
      { part: "Web Bracing (L 60x60x6)", qty: 136, unit: "btg" },
      { part: "Step Bolt & Anti-Climbing Device", qty: 1, unit: "lot" },
    ],
  },
  {
    id: "BOM-PLN-BB-150KV",
    code: "BOM-PLN-BB-150KV",
    name: "Tower Transmisi PLN Tipe BB (Light Angle)",
    tower_type: "BB",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 02",
    total_weight_kg: 11380,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 150x150x12)", qty: 32, unit: "btg" },
      { part: "Cross Arm Heavy (L 90x90x9)", qty: 48, unit: "btg" },
      { part: "Web Bracing (L 65x65x6)", qty: 142, unit: "btg" },
      { part: "Joint Plate & Gusset (PL 12mm)", qty: 88, unit: "pcs" },
    ],
  },
  {
    id: "BOM-PLN-CC-150KV",
    code: "BOM-PLN-CC-150KV",
    name: "Tower Transmisi PLN Tipe CC (Medium Angle)",
    tower_type: "CC",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 03",
    total_weight_kg: 13750,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 150x150x15)", qty: 36, unit: "btg" },
      { part: "Cross Arm Tension (L 100x100x10)", qty: 52, unit: "btg" },
      { part: "Web Bracing (L 75x75x6)", qty: 158, unit: "btg" },
      { part: "Joint Plate & Gusset (PL 14mm)", qty: 96, unit: "pcs" },
    ],
  },
  {
    id: "BOM-PLN-DD-150KV",
    code: "BOM-PLN-DD-150KV",
    name: "Tower Transmisi PLN Tipe DD (Heavy Angle Std)",
    tower_type: "DD",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 02",
    total_weight_kg: 15850,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 180x180x15)", qty: 38, unit: "btg" },
      { part: "Cross Arm Heavy Tension (L 110x110x10)", qty: 54, unit: "btg" },
      { part: "Web Bracing (L 80x80x8)", qty: 164, unit: "btg" },
      { part: "Stub & Base Plate Assembly", qty: 4, unit: "set" },
    ],
  },
  {
    id: "BOM-PLN-DDR-150KV",
    code: "BOM-PLN-DDR-150KV",
    name: "Tower Transmisi PLN Tipe DDR (Reinforced / Special)",
    tower_type: "DDR",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 03",
    total_weight_kg: 16920,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 180x180x16)", qty: 40, unit: "btg" },
      { part: "Cross Arm Heavy Tension (L 120x120x12)", qty: 56, unit: "btg" },
      { part: "Web Bracing (L 80x80x8)", qty: 170, unit: "btg" },
      { part: "Stub & Base Plate Assembly", qty: 4, unit: "set" },
    ],
  },
  {
    id: "BOM-PLN-EE-150KV",
    code: "BOM-PLN-EE-150KV",
    name: "Tower Transmisi PLN Tipe EE (Dead End Std)",
    tower_type: "EE",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 02",
    total_weight_kg: 18300,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 200x200x16)", qty: 42, unit: "btg" },
      { part: "Cross Arm Dead-End (L 120x120x12)", qty: 60, unit: "btg" },
      { part: "Web Bracing (L 85x85x8)", qty: 178, unit: "btg" },
      { part: "Heavy Stub & Anchor Bolt Set", qty: 4, unit: "set" },
    ],
  },
  {
    id: "BOM-PLN-EER-150KV",
    code: "BOM-PLN-EER-150KV",
    name: "Tower Transmisi PLN Tipe EER (Dead End Reinforced)",
    tower_type: "EER",
    product_type: "tower pnl",
    status: "Approved",
    revision: "Rev. 01",
    total_weight_kg: 19400,
    galvanize_spec: "HDG PLN Standard",
    materials: [
      { part: "Main Leg Angle (L 200x200x18)", qty: 44, unit: "btg" },
      { part: "Cross Arm Dead-End (L 130x130x12)", qty: 64, unit: "btg" },
      { part: "Web Bracing (L 90x90x8)", qty: 184, unit: "btg" },
      { part: "Heavy Stub & Anchor Bolt Set", qty: 4, unit: "set" },
    ],
  },
  {
    id: "BOM-NST-MOD-01",
    code: "BOM-NST-MOD-01",
    name: "Nesteble Pole & Modular Section 30m",
    tower_type: "Nesteble 30m",
    product_type: "nesteble",
    status: "Approved",
    revision: "Rev. 01",
    total_weight_kg: 4350,
    galvanize_spec: "HDG ASTM A123",
    materials: [
      { part: "Tapered Steel Plate Section (6mm)", qty: 6, unit: "segmen" },
      { part: "Flange & Ring Stiffener (PL 12mm)", qty: 12, unit: "pcs" },
      { part: "Ladder & Bracket Mounting", qty: 1, unit: "set" },
    ],
  },
];

const isDemoActive = computed(() => {
  return forceDemoMode.value || (Boolean(bomStore.error) && !bomStore.items.length);
});

const sourceItems = computed(() => {
  if (!isDemoActive.value) {
    return bomStore.items;
  }
  if (!bomStore.selectedProductType) {
    return mockBomItems;
  }
  return mockBomItems.filter((item) => item.product_type === bomStore.selectedProductType);
});

const typePresets = computed(() => {
  if (bomStore.selectedProductType === "tower seluler") {
    return towerSelulerTypes;
  }
  if (bomStore.selectedProductType === "tower pnl") {
    return towerPlnTypes;
  }
  return [...towerSelulerTypes, ...towerPlnTypes];
});

const showLegExtSelector = computed(() => {
  if (bomStore.selectedProductType === "tower pnl") return true;
  if (towerPlnTypes.includes(selectedTowerType.value)) return true;
  if (selectedBom.value?.product_type === "tower pnl") return true;
  return false;
});

const showSelulerReinforceSelector = computed(() => {
  if (bomStore.selectedProductType === "tower seluler") return true;
  if (towerSelulerTypes.includes(selectedTowerType.value)) return true;
  if (selectedBom.value?.product_type === "tower seluler") return true;
  return false;
});

const filteredItems = computed(() => {
  if (!selectedTowerType.value) return sourceItems.value;
  const key = selectedTowerType.value.toLowerCase();
  const matched = sourceItems.value.filter((r) => {
    const typeVal = (r.tower_type || r.type || "").toLowerCase();
    if (typeVal) {
      return typeVal === key;
    }
    const text = `${r.code || ""} ${r.name || ""}`.toLowerCase();
    return text.includes(key);
  });
  return matched.length ? matched : sourceItems.value;
});

const selectedBom = computed(() => {
  return filteredItems.value.find((row, idx) => (row.id ?? idx) === selectedBomId.value) || null;
});

const extensionMultiplier = computed(() => {
  const map = {
    "Std (+0m)": 0,
    "+3m": 1,
    "+6m": 2,
    "+9m": 3,
    "+12m": 4,
  };
  return map[selectedLegExt.value] ?? 0;
});

const reinforceWeightAdd = computed(() => {
  if (!showSelulerReinforceSelector.value) return 0;
  if (selectedReinforce.value === "Reinforced Bracing") return 950;
  if (selectedReinforce.value === "Leg + Bracing Reinforce") return 1850;
  return 0;
});

const computedWeightKg = computed(() => {
  if (!selectedBom.value?.total_weight_kg) return 0;
  const extraExt = showLegExtSelector.value ? 1150 * extensionMultiplier.value : 0;
  return selectedBom.value.total_weight_kg + extraExt + reinforceWeightAdd.value;
});

const computedMaterials = computed(() => {
  if (!selectedBom.value?.materials?.length) return [];
  const base = [...selectedBom.value.materials];
  const mult = showLegExtSelector.value ? extensionMultiplier.value : 0;
  if (mult > 0) {
    base.push({
      part: `Modul Leg Extension ${selectedLegExt.value} (Leg + Bracing + Splice)`,
      qty: 4 * mult,
      unit: "panel",
    });
  }
  if (showSelulerReinforceSelector.value && selectedReinforce.value !== "Standar") {
    base.push({
      part:
        selectedReinforce.value === "Leg + Bracing Reinforce"
          ? "Perkuatan Main Leg + Bracing & Gusset Extra"
          : "Perkuatan Bracing Tambahan & Bolt Extra",
      qty: selectedReinforce.value === "Leg + Bracing Reinforce" ? 2 : 1,
      unit: "set",
    });
  }
  return base;
});

watch(
  filteredItems,
  (list) => {
    if (!list.length) {
      selectedBomId.value = null;
      return;
    }
    const stillExists = list.some((row, idx) => (row.id ?? idx) === selectedBomId.value);
    if (!stillExists) {
      selectedBomId.value = list[0].id ?? 0;
    }
  },
  { immediate: true }
);

function handleCategoryChange() {
  selectedTowerType.value = "";
  selectedLegExt.value = "Std (+0m)";
  selectedReinforce.value = "Standar";
  if (!forceDemoMode.value) {
    bomStore.fetchBoms();
  }
}

function selectTowerPreset(preset) {
  const nextPreset = selectedTowerType.value === preset ? "" : preset;
  selectedTowerType.value = nextPreset;

  if (nextPreset && towerSelulerTypes.includes(nextPreset)) {
    selectedLegExt.value = "Std (+0m)";
    if (bomStore.selectedProductType !== "tower seluler") {
      bomStore.selectedProductType = "tower seluler";
      if (!forceDemoMode.value) bomStore.fetchBoms();
    }
  } else if (nextPreset && towerPlnTypes.includes(nextPreset)) {
    selectedReinforce.value = "Standar";
    if (bomStore.selectedProductType !== "tower pnl") {
      bomStore.selectedProductType = "tower pnl";
      if (!forceDemoMode.value) bomStore.fetchBoms();
    }
  }
}

function toggleDemoMode() {
  forceDemoMode.value = !forceDemoMode.value;
  if (!forceDemoMode.value) {
    bomStore.fetchBoms();
  }
}

function reloadData() {
  forceDemoMode.value = false;
  bomStore.fetchBoms();
}

onMounted(() => {
  bomStore.fetchBoms();
});
</script>

<template>
  <section class="bom-page">
    <div class="bom-header">
      <div>
        <div class="title-row">
          <h2>Engineering BOM</h2>
          <span v-if="isDemoActive" class="demo-badge">Mode Simulasi Lokal</span>
        </div>
        <p class="bom-subtitle">Alur bertahap pemilihan kategori, tipe tower, varian/perkuatan, dan daftar BOM</p>
      </div>
      <div class="header-actions">
        <button type="button" class="btn-secondary" @click="toggleDemoMode">
          {{ forceDemoMode ? "Coba Mode API" : "Gunakan Data Contoh" }}
        </button>
        <button type="button" class="btn-primary" @click="reloadData">Muat Ulang</button>
      </div>
    </div>

    <div v-if="bomStore.error && isDemoActive" class="info-banner">
      Backend API belum terhubung ({{ bomStore.error }}). Menampilkan data simulasi lokal agar alur kerja tetap dapat diuji.
    </div>

    <div class="step-grid">
      <div class="step-card">
        <div class="step-badge">Langkah 1</div>
        <h3>Kategori & Tipe Tower</h3>
        <label class="field-label" for="categorySelect">Kategori Produk</label>
        <select
          id="categorySelect"
          v-model="bomStore.selectedProductType"
          class="field-select"
          @change="handleCategoryChange"
        >
          <option v-for="x in productTypes" :key="x" :value="x">
            {{ x ? x : "Semua Kategori" }}
          </option>
        </select>

        <div class="preset-group">
          <span class="preset-label">Tipe Tower (Seluler / PLN):</span>
          <div class="preset-chips">
            <button
              v-for="t in typePresets"
              :key="t"
              type="button"
              class="chip-btn"
              :class="{ active: selectedTowerType === t }"
              @click="selectTowerPreset(t)"
            >
              {{ t }}
            </button>
          </div>
        </div>

        <div v-if="showLegExtSelector" class="preset-group ext-box">
          <span class="preset-label">Leg Extension (Kontur Site PLN):</span>
          <div class="preset-chips">
            <button
              v-for="ext in legExtensions"
              :key="ext"
              type="button"
              class="chip-btn chip-ext"
              :class="{ active: selectedLegExt === ext }"
              @click="selectedLegExt = ext"
            >
              {{ ext }}
            </button>
          </div>
        </div>

        <div v-if="showSelulerReinforceSelector" class="preset-group ext-box">
          <span class="preset-label">Opsi Perkuatan Tower Seluler:</span>
          <div class="preset-chips">
            <button
              v-for="rf in selulerReinforcements"
              :key="rf"
              type="button"
              class="chip-btn chip-ext"
              :class="{ active: selectedReinforce === rf }"
              @click="selectedReinforce = rf"
            >
              {{ rf }}
            </button>
          </div>
        </div>
      </div>

      <div class="step-card">
        <div class="step-badge">Langkah 2</div>
        <h3>Daftar BOM Aktif</h3>
        <p class="step-desc">
          Menampilkan <strong>{{ filteredItems.length }}</strong> item
          <span v-if="selectedTowerType">
            (tipe: <strong>{{ selectedTowerType }}</strong>)
          </span>.
        </p>

        <p v-if="bomStore.loading && !forceDemoMode" class="state-msg">Memuat data BOM...</p>
        <div v-else-if="!filteredItems.length" class="state-empty">
          Belum ada data BOM untuk filter saat ini. Klik <strong>Gunakan Data Contoh</strong> atau <strong>Muat Ulang</strong>.
        </div>

        <div v-else class="table-wrap">
          <table class="bom-table">
            <thead>
              <tr>
                <th>Kode</th>
                <th>Nama / Tipe</th>
                <th>Kategori</th>
                <th>Status</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="(r, idx) in filteredItems"
                :key="r.id ?? idx"
                class="clickable-row"
                :class="{ selected: (r.id ?? idx) === selectedBomId }"
                @click="selectedBomId = r.id ?? idx"
              >
                <td class="mono">{{ r.code || r.id || "-" }}</td>
                <td>{{ r.name || r.tower_type || "-" }}</td>
                <td>{{ r.product_type || "-" }}</td>
                <td>
                  <span
                    class="status-pill"
                    :class="(r.status || '').toLowerCase() === 'approved' ? 'status-approved' : 'status-draft'"
                  >
                    {{ r.status || "Draft" }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <div class="step-card">
        <div class="step-badge">Langkah 3</div>
        <h3>Ringkasan Item Terpilih</h3>
        <div v-if="selectedBom" class="detail-box">
          <div class="detail-row">
            <span>Kode BOM:</span>
            <strong class="mono">
              {{ selectedBom.code || selectedBom.id }}<template v-if="showLegExtSelector && selectedLegExt !== 'Std (+0m)'">{{ selectedLegExt.toUpperCase() }}</template>
            </strong>
          </div>
          <div class="detail-row">
            <span>Nama / Tipe:</span>
            <strong>{{ selectedBom.name || "-" }}</strong>
          </div>
          <div class="detail-row"><span>Kategori:</span><strong>{{ selectedBom.product_type || "-" }}</strong></div>
          <div v-if="showLegExtSelector" class="detail-row">
            <span>Leg Extension:</span><strong>{{ selectedLegExt }}</strong>
          </div>
          <div v-if="showSelulerReinforceSelector" class="detail-row">
            <span>Perkuatan:</span><strong>{{ selectedReinforce }}</strong>
          </div>
          <div class="detail-row"><span>Revisi:</span><strong>{{ selectedBom.revision || "Rev. 01" }}</strong></div>
          <div v-if="computedWeightKg" class="detail-row">
            <span>Estimasi Berat:</span><strong>{{ computedWeightKg.toLocaleString("id-ID") }} kg</strong>
          </div>
          <div v-if="selectedBom.galvanize_spec" class="detail-row">
            <span>Spesifikasi HDG:</span><strong>{{ selectedBom.galvanize_spec }}</strong>
          </div>

          <div v-if="computedMaterials.length" class="material-section">
            <span class="material-title">Komponen Utama BOM:</span>
            <ul class="material-list">
              <li v-for="(m, i) in computedMaterials" :key="i">
                <span>{{ m.part }}</span>
                <strong>{{ m.qty }} {{ m.unit }}</strong>
              </li>
            </ul>
          </div>
        </div>
        <p v-else class="state-msg">
          Klik salah satu baris pada <strong>Langkah 2</strong> untuk melihat ringkasan item BOM.
        </p>
      </div>
    </div>
  </section>
</template>

<style scoped>
.bom-page { display: flex; flex-direction: column; gap: 16px; }
.bom-header { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 12px; }
.title-row { display: flex; align-items: center; gap: 10px; }
.bom-header h2 { margin: 0; font-size: 1.35rem; color: #111827; }
.bom-subtitle { margin: 4px 0 0; font-size: 0.875rem; color: #6b7280; }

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

.step-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(290px, 1fr)); gap: 16px; }
.step-card {
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 10px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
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
.ext-box {
  padding-top: 10px;
  border-top: 1px dashed #e5e7eb;
}
.preset-label { font-size: 0.78rem; font-weight: 600; color: #4b5563; }
.preset-chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip-btn {
  padding: 4px 10px;
  font-size: 0.78rem;
  border-radius: 6px;
  border: 1px solid #d1d5db;
  background: #f9fafb;
  color: #1f2937;
  cursor: pointer;
}
.chip-btn.active {
  background: #ea580c;
  border-color: #ea580c;
  color: #ffffff;
  font-weight: 600;
}
.chip-ext.active {
  background: #1f2937;
  border-color: #1f2937;
  color: #ffffff;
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

.table-wrap { overflow-x: auto; max-height: 360px; }
.bom-table { width: 100%; border-collapse: collapse; font-size: 0.83rem; }
.bom-table th, .bom-table td { padding: 8px 10px; border-bottom: 1px solid #e5e7eb; text-align: left; }
.bom-table th { background: #f9fafb; color: #374151; font-weight: 600; position: sticky; top: 0; }
.clickable-row { cursor: pointer; }
.clickable-row:hover { background: #fff7ed; }
.clickable-row.selected { background: #ffedd5; }

.mono { font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace; font-size: 0.8rem; }

.status-pill {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 0.73rem;
  font-weight: 600;
}
.status-approved { background: #dcfce7; color: #166534; }
.status-draft { background: #f3f4f6; color: #374151; }

.detail-box { display: flex; flex-direction: column; gap: 8px; font-size: 0.85rem; }
.detail-row { display: flex; justify-content: space-between; gap: 8px; padding-bottom: 6px; border-bottom: 1px dashed #e5e7eb; }
.detail-row span { color: #6b7280; }

.material-section { margin-top: 6px; display: flex; flex-direction: column; gap: 6px; }
.material-title { font-size: 0.8rem; font-weight: 600; color: #374151; }
.material-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 5px; }
.material-list li {
  display: flex;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 6px;
  background: #f9fafb;
  border: 1px solid #e5e7eb;
  font-size: 0.8rem;
}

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