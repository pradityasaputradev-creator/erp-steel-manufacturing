<p align="center">
  <img src="docs/logo.svg" alt="SteelCore ERP" width="420">
</p>

<p align="center">
  <b>Dari BOM sampai tower terkirim.</b><br>
  ERP untuk fabrikasi baja dan tower, dibangun dengan Go, Vue, dan PostgreSQL.
</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-dalam%20pengerjaan-orange" alt="Status">
  <img src="https://img.shields.io/badge/Go-API-00ADD8?logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Vue-Frontend-4FC08D?logo=vuedotjs&logoColor=white" alt="Vue">
  <img src="https://img.shields.io/badge/PostgreSQL-Database-4169E1?logo=postgresql&logoColor=white" alt="PostgreSQL">
</p>

> Proyek portofolio yang masih dikembangkan. Belum siap dipakai produksi.

## Alur pabrik (target)

```mermaid
flowchart TD
  A[Kontrak proyek] --> B[Engineering: BOM]
  B --> C[PPIC: work order]
  C --> D{Stok cukup?}
  D -- Tidak --> E[Purchasing]
  E --> F[Gudang]
  D -- Ya --> F
  F --> G["Produksi<br>potong, bor, rakit, las"]
  G --> H{QC fabrikasi}
  H -- Gagal --> G
  H -- Lolos --> I[Galvanis]
  I --> J{QC galvanis}
  J -- Gagal --> I
  J -- Lolos --> K[Packing]
  K --> N[Loading]
  N --> L[Pengiriman]
  L --> O[Pemasangan / erection]
  O --> M[Invoice]
```

## Status

| Fitur | Status |
|---|---|
| Login, sesi, dan role di API | Tahap dasar |
| Daftar BOM | Tahap dasar |
| Work order dan riwayat tahap (sampai QC) | Tahap dasar |
| Stok material | Dalam pengerjaan |
| QC, galvanis, packing lengkap | Belum |
| Proyek, purchasing, pengiriman, finance | Belum |

## Menjalankan (PowerShell)

Database dan API:

```powershell
docker compose up -d
cd backend/api-go
$db = docker ps --filter "publish=5433" --format "{{.Names}}"
Get-ChildItem migrations/*.sql | Sort-Object Name | ForEach-Object {
  Get-Content $_ -Raw | docker exec -i $db psql -U steelcore_user -d steelcore_db
}
$env:DATABASE_URL = "postgres://steelcore_user:<password>@localhost:5433/steelcore_db"
go run ./cmd/api
```

Frontend, di terminal lain:

```powershell
cd frontend/web-vue
npm install
npm run dev
```

Akun pertama dibuat manual di tabel `users`, dengan password di-hash lewat `crypt()`.

## Keterbatasan

- Mode Demo di halaman login masih ada.
- Belum ada batas percobaan login.
- Migrasi database masih dijalankan manual.


