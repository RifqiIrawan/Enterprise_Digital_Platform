# 17 — API Documentation
## Enterprise Digital Platform (EDP)

---

## Overview

Semua endpoint diakses lewat **api-gateway** (`http://localhost:28079`) dengan prefix `/api/{service}/`. JWT token wajib di header `Authorization: Bearer <token>` untuk semua endpoint kecuali `/api/auth/login` dan health checks.

**Base URL dev**: `http://localhost:28079`  
**Auth**: JWT custom (bukan Keycloak)

---

## Authentication

### Login
```http
POST /api/auth/login
Content-Type: application/json

{"email": "admin@edp.local", "password": "Admin@12345"}
```
Response: `{"token": "eyJ..."}` — simpan dan kirim di header `Authorization: Bearer <token>`.

### Endpoints Auth
| Method | Path | Fungsi |
|--------|------|--------|
| POST | `/api/auth/login` | Login, return JWT |
| POST | `/api/auth/refresh` | Tukar refresh token dengan JWT baru (publik, sama seperti login) |
| POST | `/api/auth/logout` | Logout |
| POST | `/api/auth/change-password` | Ganti password sendiri |
| POST | `/api/auth/users` | Buat user baru |
| GET | `/api/auth/users` | List users |

**Keamanan login/token.** Login dibatasi 10 percobaan gagal per 15 menit per email (setelah itu `429`); hitungannya di memori satu proses auth-service. Email tidak dikenal, password salah, dan akun nonaktif dijawab seragam (`401`) sebelum password terbukti benar, dan waktu jawabnya disamakan. Gateway hanya menerima token **HS256**. Origin `localhost` hanya diizinkan CORS saat `APP_ENV=development`.

---

## Company & Branch

| Method | Path | Fungsi |
|--------|------|--------|
| GET | `/api/company/companies` | List companies |
| POST | `/api/company/companies` | Buat company |
| GET/PUT | `/api/company/companies/{id}` | Detail / ubah company |
| GET/POST | `/api/company/companies/{id}/branches` | List / buat branch |
| PUT/DELETE | `/api/company/companies/{id}/branches/{branchId}` | Ubah / hapus branch |
| GET/POST | `/api/company/companies/{id}/departments` | List / buat departemen |
| PUT/DELETE | `/api/company/companies/{id}/departments/{departmentId}` | Ubah / hapus departemen |

---

## RBAC

| Method | Path | Fungsi |
|--------|------|--------|
| GET | `/api/rbac/menu-tree` | Tree menu sesuai role user (dipakai sidebar frontend) |
| GET | `/api/rbac/roles` | List roles |
| POST | `/api/rbac/roles` | Buat role |
| GET | `/api/rbac/roles/{id}/permissions` | Permission matrix role |
| PUT | `/api/rbac/roles/{id}/permissions` | Update permission |
| GET/POST | `/api/rbac/user-roles` | List / assign role ke user |
| DELETE | `/api/rbac/user-roles/{id}` | Cabut role dari user |
| GET | `/api/rbac/access?user_id=&company_id=` | Keanggotaan dan peta hak akses satu user di satu company (dipakai gateway untuk menegakkan izin) |

---

## Finance

Query param `company_id` wajib. `branch_id` opsional (NULL-inclusive filter).

| Method | Path | Fungsi |
|--------|------|--------|
| GET | `/api/finance/accounts` | List CoA |
| POST | `/api/finance/accounts` | Buat akun |
| GET | `/api/finance/journal-entries` | List journal entries |
| POST | `/api/finance/journal-entries` | Buat journal entry (DRAFT) |
| POST | `/api/finance/journal-entries/{id}/post` | Post journal entry ke GL |
| GET | `/api/finance/invoices` | List invoices |
| POST | `/api/finance/invoices` | Buat invoice |
| POST | `/api/finance/invoices/{id}/post` | Post invoice + buat journal |
| GET | `/api/finance/ar-ap-summary` | Summary AR/AP per company |

---

## HR

| Method | Path | Fungsi |
|--------|------|--------|
| GET | `/api/hr/employees` | List karyawan |
| POST | `/api/hr/employees` | Buat karyawan |
| PUT | `/api/hr/employees/{id}` | Update karyawan |
| GET | `/api/hr/attendance` | List absensi |
| POST | `/api/hr/attendance` | Catat absensi |
| GET | `/api/hr/payroll-runs` | List payroll run |
| POST | `/api/hr/payroll-runs` | Buat payroll run (DRAFT) |
| POST | `/api/hr/payroll-runs/{id}/post` | Post payroll → buat journal GL |

---

## Sales

| Method | Path | Fungsi |
|--------|------|--------|
| GET/POST | `/api/sales/customers` | List/buat customer |
| GET/POST | `/api/sales/quotations` | List/buat quotation |
| POST | `/api/sales/quotations/{id}/send` | Kirim quotation |
| POST | `/api/sales/quotations/{id}/accept` | Terima → buat SO |
| GET/POST | `/api/sales/sales-orders` | List/buat SO |
| POST | `/api/sales/sales-orders/{id}/confirm` | Konfirmasi SO |
| POST | `/api/sales/sales-orders/{id}/fulfill` | Fulfill → stock out (`409` jika stok tidak cukup) |
| POST | `/api/sales/sales-orders/{id}/invoice` | Invoice → buat AR |

---

## Purchasing

| Method | Path | Fungsi |
|--------|------|--------|
| GET/POST | `/api/purchasing/suppliers` | List/buat supplier |
| GET/POST | `/api/purchasing/requisitions` | List/buat PR |
| POST | `/api/purchasing/requisitions/{id}/submit` | Submit PR |
| POST | `/api/purchasing/requisitions/{id}/approve` | Approve → buat PO |
| GET/POST | `/api/purchasing/purchase-orders` | List/buat PO |
| POST | `/api/purchasing/purchase-orders/{id}/confirm` | Konfirmasi PO |
| POST | `/api/purchasing/purchase-orders/{id}/receive` | Terima barang → stock in |
| POST | `/api/purchasing/purchase-orders/{id}/invoice` | Invoice → buat AP |

---

## Warehouse

| Method | Path | Fungsi |
|--------|------|--------|
| GET/POST | `/api/warehouse/products` | List/buat produk |
| GET/POST | `/api/warehouse/warehouses` | List/buat gudang |
| GET | `/api/warehouse/stock-movements` | List mutasi stok |
| POST | `/api/warehouse/stock-movements/batch` | Batch stock movement. Hanya service-to-service (`internalOnly` di gateway, tidak bisa dipanggil dari luar). OUT yang melebihi saldo → `409` (`code: INSUFFICIENT_STOCK`), batch dibatalkan seluruhnya |
| GET | `/api/warehouse/stock` | Saldo stok per warehouse |
| GET/POST | `/api/warehouse/stock-transfers` | List/buat transfer |
| POST | `/api/warehouse/stock-transfers/{id}/confirm` | Konfirmasi transfer → pindah stok (`409` jika gudang asal kurang) |
| GET/POST | `/api/warehouse/stock-opnames` | List/buat opname |
| POST | `/api/warehouse/stock-opnames/{id}/post` | Post opname → adjust saldo (`409` jika penyesuaian turun melampaui saldo saat ini) |

---

## Production, QC, Asset

```
GET/POST /api/production/boms              # Bill of Material
GET/PUT  /api/production/boms/{id}         # PUT: name/is_active + opsional lines (ganti seluruh komponen) & batch_size
GET      /api/production/oee               # OEE per mesin + downtime_by_reason (minutes, share, cumulative_share)
GET/POST /api/production/work-orders       # Work Order
POST /api/production/work-orders/{id}/start     # Mulai WO
POST /api/production/work-orders/{id}/complete  # Selesai → konsumsi + produksi

GET/POST /api/qc/standards                 # Standar mutu
GET/POST /api/qc/inspections               # Inspeksi (result otomatis PASS/FAIL/PARTIAL)

GET/POST /api/asset/assets                 # Aset
GET/POST /api/asset/maintenance-schedules  # Jadwal maintenance
POST /api/asset/maintenance-schedules/{id}/complete  # Selesaikan
POST /api/asset/maintenance-schedules/{id}/cancel    # Batalkan
```

---

## IoT & AI-BI & DW

```
GET/POST /api/iot/devices          # Device management
GET      /api/iot/readings         # Sensor readings
GET/PUT  /api/iot/alerts           # Alert management + acknowledge/resolve

GET /api/ai-bi/dashboards/summary   # Aggregated KPIs dari beberapa service
GET /api/ai-bi/forecasting/summary # Proyeksi tren linear
GET /api/ai-bi/anomaly-detection/scan  # Z-score outlier detection

GET  /api/dw/sync/status  # Status per fact table (row count + watermark)
POST /api/dw/sync         # Trigger manual batch ETL
GET  /api/dw/analytics/production-downtime-pareto?company_id=&from=&to=  # Pareto alasan downtime (from/to opsional, YYYY-MM-DD)
POST /api/dw/lake/build[?full=true]  # Bangun Silver (inkremental) + Gold
GET  /api/dw/lake/reconcile          # Silver vs ClickHouse per fact (hitungan baris)
POST /api/dw/lake/backfill           # Tulis seluruh tabel sumber ke Bronze
GET  /api/dw/lake/gold/{finance-monthly|sales-monthly|inventory-monthly|downtime-monthly|oee-monthly|qc-monthly|production-monthly|ecommerce-monthly|ticketing-monthly|fleet-monthly|hr-leave-monthly|payroll-period|purchasing-supplier|crm-pipeline|project-cost}?company_id=  # Dataset Gold per company
POST /api/dw/streaming/replay?topic=&limit=  # Putar ulang event dari dead-letter topic
```

---

## Audit Trail

```
GET /api/audit/audit-logs?company_id=<uuid>&entity_type=sales_order&limit=50
```

Response:
```json
[{
  "id": "uuid",
  "event_type": "sales.order.fulfilled",
  "source_service": "sales-service",
  "actor_user_id": "uuid",
  "entity_type": "sales_order",
  "entity_id": "uuid",
  "payload": {...},
  "occurred_at": "2026-07-21T10:00:00Z"
}]
```

---

## Error Response Format

Semua service mengembalikan format yang sama:
```json
{"error": "pesan error yang jelas"}
```

HTTP status codes yang dipakai: 200, 201, 400 (validation), 401 (unauthenticated), 403 (unauthorized), 404 (not found), 409 (conflict — misal double-post), 500 (server error).

---

<!-- BEGIN GENERATED: gateway policy (jangan edit tangan; lihat api_reference_test.go) -->

## Referensi Lengkap Endpoint (dari kebijakan gateway)

Setiap endpoint yang dilewatkan gateway beserta izin yang dituntutnya, dihasilkan dari tabel kebijakan `api-gateway/internal/authz/policy.go`. `*` adalah satu segmen path (biasanya id). "Salah satu" berarti hak pada salah satu menu itu sudah cukup. Endpoint di luar tabel ini ditolak (403), kecuali rute publik `POST /api/auth/login` dan `POST /api/auth/refresh` (ditangani sebelum tabel kebijakan).

### ai-bi

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/ai-bi/anomaly-detection/scan` | View `/ai-bi/anomaly-detection` |
| GET | `/api/ai-bi/dashboards/summary` | Salah satu: View `/ai-bi/dashboards`, View `/bi/executive`, View `/bi/sales`, View `/bi/finance`, View `/bi/warehouse`, View `/bi/manufacturing`, View `/bi/hr` |
| GET | `/api/ai-bi/forecasting/summary` | View `/ai-bi/forecasting` |
| GET | `/api/ai-bi/predictive-maintenance/scan` | View `/ai-bi/predictive-maintenance` |
| GET | `/api/ai-bi/recommendations/reorder` | View `/ai-bi/recommendations` |

### asset

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/asset/assets` | Salah satu: View `/asset/register`, View `/asset/maintenance`, View `/asset/calibration`, View `/asset/depreciation` |
| POST | `/api/asset/assets` | Create `/asset/register` |
| PUT | `/api/asset/assets/*` | Update `/asset/register` |
| POST | `/api/asset/assets/*/dispose` | Approve `/asset/register` |
| GET | `/api/asset/calibrations` | View `/asset/calibration` |
| POST | `/api/asset/calibrations` | Create `/asset/calibration` |
| POST | `/api/asset/calibrations/*/cancel` | Update `/asset/calibration` |
| GET | `/api/asset/calibrations/*/certificate` | View `/asset/calibration` |
| PUT | `/api/asset/calibrations/*/certificate` | Update `/asset/calibration` |
| POST | `/api/asset/calibrations/*/complete` | Update `/asset/calibration` |
| GET | `/api/asset/depreciation-runs` | View `/asset/depreciation` |
| POST | `/api/asset/depreciation-runs` | Create `/asset/depreciation` |
| DELETE | `/api/asset/depreciation-runs/*` | Delete `/asset/depreciation` |
| GET | `/api/asset/depreciation-runs/*` | View `/asset/depreciation` |
| POST | `/api/asset/depreciation-runs/*/post` | Approve `/asset/depreciation` |
| GET | `/api/asset/maintenance-schedules` | View `/asset/maintenance` |
| POST | `/api/asset/maintenance-schedules` | Create `/asset/maintenance` |
| POST | `/api/asset/maintenance-schedules/*/cancel` | Update `/asset/maintenance` |
| POST | `/api/asset/maintenance-schedules/*/complete` | Update `/asset/maintenance` |

### audit

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/audit/audit-logs` | View `/admin/audit-logs` |

### auth

| Method | Path | Izin |
|--------|------|------|
| POST | `/api/auth/change-password` | Login saja |
| POST | `/api/auth/logout` | Login saja |
| GET | `/api/auth/users` | View `/admin/users` |
| POST | `/api/auth/users` | Create `/admin/users` |
| PUT | `/api/auth/users/*` | Update `/admin/users` |
| POST | `/api/auth/users/*/reset-password` | Update `/admin/users` |

### company

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/company/companies` | Login saja |
| POST | `/api/company/companies` | Create `/admin/companies` |
| GET | `/api/company/companies/*` | Login saja |
| PUT | `/api/company/companies/*` | Update `/admin/companies` |
| GET | `/api/company/companies/*/branches` | Login saja |
| POST | `/api/company/companies/*/branches` | Create `/admin/branches` |
| DELETE | `/api/company/companies/*/branches/*` | Delete `/admin/branches` |
| PUT | `/api/company/companies/*/branches/*` | Update `/admin/branches` |
| GET | `/api/company/companies/*/departments` | Login saja |
| POST | `/api/company/companies/*/departments` | Create `/admin/departments` |
| DELETE | `/api/company/companies/*/departments/*` | Delete `/admin/departments` |
| PUT | `/api/company/companies/*/departments/*` | Update `/admin/departments` |

### crm

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/crm/accounts` | Salah satu: View `/crm/accounts`, View `/crm/contacts`, View `/crm/opportunities`, View `/crm/activities` |
| POST | `/api/crm/accounts` | Create `/crm/accounts` |
| PUT | `/api/crm/accounts/*` | Update `/crm/accounts` |
| GET | `/api/crm/activities` | View `/crm/activities` |
| POST | `/api/crm/activities` | Create `/crm/activities` |
| PUT | `/api/crm/activities/*` | Update `/crm/activities` |
| GET | `/api/crm/contacts` | Salah satu: View `/crm/contacts`, View `/crm/opportunities`, View `/crm/activities` |
| POST | `/api/crm/contacts` | Create `/crm/contacts` |
| PUT | `/api/crm/contacts/*` | Update `/crm/contacts` |
| GET | `/api/crm/leads` | Salah satu: View `/crm/leads`, View `/crm/activities` |
| POST | `/api/crm/leads` | Create `/crm/leads` |
| PUT | `/api/crm/leads/*` | Update `/crm/leads` |
| POST | `/api/crm/leads/*/convert` | Update `/crm/leads` |
| GET | `/api/crm/opportunities` | Salah satu: View `/crm/opportunities`, View `/crm/activities` |
| POST | `/api/crm/opportunities` | Create `/crm/opportunities` |
| PUT | `/api/crm/opportunities/*` | Update `/crm/opportunities` |
| POST | `/api/crm/opportunities/*/lose` | Update `/crm/opportunities` |
| POST | `/api/crm/opportunities/*/win` | Update `/crm/opportunities` |

### dw

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/dw/analytics/*` | Salah satu: View `/ai-bi/dashboards`, View `/bi/executive`, View `/bi/sales`, View `/bi/finance`, View `/bi/warehouse`, View `/bi/manufacturing`, View `/bi/hr` |
| GET | `/api/dw/analytics/hr-kpi-department-summary` | Salah satu: View `/ai-bi/dashboards`, View `/bi/hr` |
| GET | `/api/dw/analytics/hr-kpi-summary` | Salah satu: View `/ai-bi/dashboards`, View `/bi/executive`, View `/bi/hr` |
| GET | `/api/dw/analytics/hr-leave-monthly-summary` | Salah satu: View `/ai-bi/dashboards`, View `/bi/hr` |
| GET | `/api/dw/analytics/payroll-period-summary` | Salah satu: View `/ai-bi/dashboards`, View `/bi/finance`, View `/bi/hr` |
| POST | `/api/dw/lake/backfill` | Create `/dw/sync-status` |
| POST | `/api/dw/lake/build` | Create `/dw/sync-status` |
| GET | `/api/dw/lake/gold/*` | Salah satu: View `/ai-bi/dashboards`, View `/bi/executive`, View `/bi/finance`, View `/bi/sales` |
| GET | `/api/dw/lake/gold/hr-kpi-period` | Salah satu: View `/ai-bi/dashboards`, View `/bi/executive`, View `/bi/hr` |
| GET | `/api/dw/lake/gold/hr-leave-monthly` | Salah satu: View `/ai-bi/dashboards`, View `/bi/hr` |
| GET | `/api/dw/lake/gold/payroll-period` | Salah satu: View `/ai-bi/dashboards`, View `/bi/finance`, View `/bi/hr` |
| GET | `/api/dw/lake/reconcile` | View `/dw/sync-status` |
| POST | `/api/dw/streaming/replay` | Create `/dw/sync-status` |
| GET | `/api/dw/streaming/topics` | View `/dw/sync-status` |
| POST | `/api/dw/sync` | Create `/dw/sync-status` |
| GET | `/api/dw/sync/status` | View `/dw/sync-status` |

### ecommerce

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/ecommerce/orders` | View `/ecommerce/orders` |
| POST | `/api/ecommerce/orders` | Create `/ecommerce/orders` |
| GET | `/api/ecommerce/orders/*` | View `/ecommerce/orders` |
| PUT | `/api/ecommerce/orders/*` | Update `/ecommerce/orders` |
| POST | `/api/ecommerce/orders/*/cancel` | Update `/ecommerce/orders` |
| POST | `/api/ecommerce/orders/*/deliver` | Update `/ecommerce/orders` |
| POST | `/api/ecommerce/orders/*/pay` | Update `/ecommerce/orders` |
| POST | `/api/ecommerce/orders/*/ship` | Approve `/ecommerce/orders` |

### finance

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/finance/accounts` | Salah satu: View `/finance/accounts`, View `/finance/journal`, View `/finance/invoices`, View `/hr/payroll`, View `/purchasing/orders`, View `/sales/orders`, View `/project/projects` |
| POST | `/api/finance/accounts` | Create `/finance/accounts` |
| PUT | `/api/finance/accounts/*` | Update `/finance/accounts` |
| GET | `/api/finance/ar-ap-summary` | View `/finance/ar-ap` |
| GET | `/api/finance/invoices` | View `/finance/invoices` |
| POST | `/api/finance/invoices` | Create `/finance/invoices` |
| GET | `/api/finance/invoices/*` | View `/finance/invoices` |
| POST | `/api/finance/invoices/*/post` | Approve `/finance/invoices` |
| GET | `/api/finance/journal-entries` | View `/finance/journal` |
| POST | `/api/finance/journal-entries` | Create `/finance/journal` |
| GET | `/api/finance/journal-entries/*` | View `/finance/journal` |
| POST | `/api/finance/journal-entries/*/post` | Approve `/finance/journal` |

### fleet

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/fleet/delivery-orders` | View `/fleet/delivery-orders` |
| POST | `/api/fleet/delivery-orders` | Create `/fleet/delivery-orders` |
| GET | `/api/fleet/delivery-orders/*` | View `/fleet/delivery-orders` |
| PUT | `/api/fleet/delivery-orders/*` | Update `/fleet/delivery-orders` |
| POST | `/api/fleet/delivery-orders/*/cancel` | Update `/fleet/delivery-orders` |
| POST | `/api/fleet/delivery-orders/*/deliver` | Update `/fleet/delivery-orders` |
| POST | `/api/fleet/delivery-orders/*/dispatch` | Update `/fleet/delivery-orders` |
| GET | `/api/fleet/drivers` | Salah satu: View `/fleet/drivers`, View `/fleet/delivery-orders` |
| POST | `/api/fleet/drivers` | Create `/fleet/drivers` |
| PUT | `/api/fleet/drivers/*` | Update `/fleet/drivers` |
| GET | `/api/fleet/vehicles` | Salah satu: View `/fleet/vehicles`, View `/fleet/delivery-orders` |
| POST | `/api/fleet/vehicles` | Create `/fleet/vehicles` |
| PUT | `/api/fleet/vehicles/*` | Update `/fleet/vehicles` |

### hr

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/hr/attendance` | View `/hr/attendance` |
| POST | `/api/hr/attendance` | Create `/hr/attendance` |
| PUT | `/api/hr/attendance/*` | Update `/hr/attendance` |
| GET | `/api/hr/employees` | Salah satu: View `/hr/employees`, View `/hr/attendance`, View `/hr/leave`, View `/hr/overtime`, View `/hr/kpi-reviews`, View `/project/projects`, View `/project/tasks`, View `/project/timesheets` |
| POST | `/api/hr/employees` | Create `/hr/employees` |
| GET | `/api/hr/employees/*` | View `/hr/employees` |
| PUT | `/api/hr/employees/*` | Update `/hr/employees` |
| GET | `/api/hr/holidays` | View `/hr/holidays` |
| POST | `/api/hr/holidays` | Create `/hr/holidays` |
| DELETE | `/api/hr/holidays/*` | Delete `/hr/holidays` |
| GET | `/api/hr/kpi-indicators` | View `/hr/kpi-indicators` |
| POST | `/api/hr/kpi-indicators` | Create `/hr/kpi-indicators` |
| DELETE | `/api/hr/kpi-indicators/*` | Delete `/hr/kpi-indicators` |
| PUT | `/api/hr/kpi-indicators/*` | Update `/hr/kpi-indicators` |
| GET | `/api/hr/kpi-reviews` | View `/hr/kpi-reviews` |
| POST | `/api/hr/kpi-reviews` | Create `/hr/kpi-reviews` |
| GET | `/api/hr/kpi-reviews/*` | View `/hr/kpi-reviews` |
| POST | `/api/hr/kpi-reviews/*/approve` | Approve `/hr/kpi-reviews` |
| POST | `/api/hr/kpi-reviews/*/reject` | Approve `/hr/kpi-reviews` |
| PUT | `/api/hr/kpi-reviews/*/scores` | Update `/hr/kpi-reviews` |
| POST | `/api/hr/kpi-reviews/*/submit` | Update `/hr/kpi-reviews` |
| GET | `/api/hr/leave-quotas` | View `/hr/leave-quota` |
| PUT | `/api/hr/leave-quotas` | Update `/hr/leave-quota` |
| GET | `/api/hr/leave-requests` | View `/hr/leave` |
| POST | `/api/hr/leave-requests` | Create `/hr/leave` |
| PUT | `/api/hr/leave-requests/*` | Update `/hr/leave` |
| POST | `/api/hr/leave-requests/*/approve` | Approve `/hr/leave` |
| POST | `/api/hr/leave-requests/*/cancel` | Update `/hr/leave` |
| POST | `/api/hr/leave-requests/*/reject` | Approve `/hr/leave` |
| POST | `/api/hr/leave-requests/*/submit` | Update `/hr/leave` |
| GET | `/api/hr/overtime` | View `/hr/overtime` |
| POST | `/api/hr/overtime` | Create `/hr/overtime` |
| PUT | `/api/hr/overtime/*` | Update `/hr/overtime` |
| POST | `/api/hr/overtime/*/approve` | Approve `/hr/overtime` |
| POST | `/api/hr/overtime/*/reject` | Approve `/hr/overtime` |
| GET | `/api/hr/payroll-runs` | View `/hr/payroll` |
| POST | `/api/hr/payroll-runs` | Create `/hr/payroll` |
| GET | `/api/hr/payroll-runs/*` | View `/hr/payroll` |
| POST | `/api/hr/payroll-runs/*/post` | Approve `/hr/payroll` |

### iot

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/iot/alerts` | View `/iot/alerts` |
| POST | `/api/iot/alerts/*/acknowledge` | Update `/iot/alerts` |
| POST | `/api/iot/alerts/*/resolve` | Update `/iot/alerts` |
| GET | `/api/iot/devices` | Salah satu: View `/iot/devices`, View `/iot/readings` |
| POST | `/api/iot/devices` | Create `/iot/devices` |
| GET | `/api/iot/devices/*` | View `/iot/devices` |
| PUT | `/api/iot/devices/*` | Update `/iot/devices` |
| GET | `/api/iot/readings` | View `/iot/readings` |

### production

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/production/boms` | Salah satu: View `/production/bom`, View `/production/work-orders`, View `/production/schedule` |
| POST | `/api/production/boms` | Create `/production/bom` |
| GET | `/api/production/boms/*` | View `/production/bom` |
| PUT | `/api/production/boms/*` | Update `/production/bom` |
| GET | `/api/production/machines` | Salah satu: View `/production/machines`, View `/production/runs`, View `/production/oee` |
| POST | `/api/production/machines` | Create `/production/machines` |
| GET | `/api/production/machines/*` | View `/production/machines` |
| PUT | `/api/production/machines/*` | Update `/production/machines` |
| GET | `/api/production/oee` | View `/production/oee` |
| GET | `/api/production/production-runs` | Salah satu: View `/production/runs`, View `/production/oee` |
| POST | `/api/production/production-runs` | Create `/production/runs` |
| GET | `/api/production/production-runs/*` | View `/production/runs` |
| POST | `/api/production/production-runs/*/close` | Update `/production/runs` |
| POST | `/api/production/production-runs/*/downtime` | Update `/production/runs` |
| DELETE | `/api/production/production-runs/*/downtime/*` | Delete `/production/runs` |
| GET | `/api/production/shifts` | Salah satu: View `/production/shifts`, View `/production/runs` |
| POST | `/api/production/shifts` | Create `/production/shifts` |
| PUT | `/api/production/shifts/*` | Update `/production/shifts` |
| GET | `/api/production/work-orders` | Salah satu: View `/production/work-orders`, View `/production/schedule`, View `/production/runs`, View `/qc/inspections` |
| POST | `/api/production/work-orders` | Create `/production/work-orders` |
| GET | `/api/production/work-orders/*` | View `/production/work-orders` |
| PUT | `/api/production/work-orders/*` | Update `/production/work-orders` |
| POST | `/api/production/work-orders/*/complete` | Approve `/production/work-orders` |
| POST | `/api/production/work-orders/*/start` | Update `/production/work-orders` |

### project

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/project/projects` | Salah satu: View `/project/projects`, View `/project/tasks`, View `/project/timesheets` |
| POST | `/api/project/projects` | Create `/project/projects` |
| GET | `/api/project/projects/*` | View `/project/projects` |
| PUT | `/api/project/projects/*` | Update `/project/projects` |
| POST | `/api/project/projects/*/activate` | Update `/project/projects` |
| POST | `/api/project/projects/*/cancel` | Update `/project/projects` |
| POST | `/api/project/projects/*/complete` | Update `/project/projects` |
| POST | `/api/project/projects/*/hold` | Update `/project/projects` |
| POST | `/api/project/projects/*/post-cost` | Approve `/project/projects` |
| GET | `/api/project/tasks` | Salah satu: View `/project/tasks`, View `/project/timesheets` |
| POST | `/api/project/tasks` | Create `/project/tasks` |
| PUT | `/api/project/tasks/*` | Update `/project/tasks` |
| GET | `/api/project/timesheets` | View `/project/timesheets` |
| POST | `/api/project/timesheets` | Create `/project/timesheets` |
| POST | `/api/project/timesheets/*/approve` | Approve `/project/timesheets` |
| POST | `/api/project/timesheets/*/reject` | Approve `/project/timesheets` |

### purchasing

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/purchasing/purchase-orders` | Salah satu: View `/purchasing/orders`, View `/qc/inspections` |
| POST | `/api/purchasing/purchase-orders` | Create `/purchasing/orders` |
| GET | `/api/purchasing/purchase-orders/*` | View `/purchasing/orders` |
| PUT | `/api/purchasing/purchase-orders/*` | Update `/purchasing/orders` |
| POST | `/api/purchasing/purchase-orders/*/confirm` | Update `/purchasing/orders` |
| POST | `/api/purchasing/purchase-orders/*/invoice` | Approve `/purchasing/orders` |
| POST | `/api/purchasing/purchase-orders/*/receive` | Approve `/purchasing/orders` |
| GET | `/api/purchasing/requisitions` | View `/purchasing/requisitions` |
| POST | `/api/purchasing/requisitions` | Create `/purchasing/requisitions` |
| GET | `/api/purchasing/requisitions/*` | View `/purchasing/requisitions` |
| PUT | `/api/purchasing/requisitions/*` | Update `/purchasing/requisitions` |
| POST | `/api/purchasing/requisitions/*/approve` | Approve `/purchasing/requisitions` |
| POST | `/api/purchasing/requisitions/*/convert` | Update `/purchasing/requisitions` |
| POST | `/api/purchasing/requisitions/*/reject` | Approve `/purchasing/requisitions` |
| POST | `/api/purchasing/requisitions/*/submit` | Update `/purchasing/requisitions` |
| GET | `/api/purchasing/suppliers` | Salah satu: View `/purchasing/suppliers`, View `/purchasing/requisitions`, View `/purchasing/orders` |
| POST | `/api/purchasing/suppliers` | Create `/purchasing/suppliers` |
| PUT | `/api/purchasing/suppliers/*` | Update `/purchasing/suppliers` |

### qc

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/qc/inspections` | View `/qc/inspections` |
| POST | `/api/qc/inspections` | Create `/qc/inspections` |
| GET | `/api/qc/inspections/*` | View `/qc/inspections` |
| GET | `/api/qc/standards` | Salah satu: View `/qc/standards`, View `/qc/inspections` |
| POST | `/api/qc/standards` | Create `/qc/standards` |
| PUT | `/api/qc/standards/*` | Update `/qc/standards` |

### rag

| Method | Path | Izin |
|--------|------|------|
| POST | `/api/rag/ask` | View `/ai-bi/chatbot` |
| GET | `/api/rag/documents` | View `/ai-bi/chatbot` |
| POST | `/api/rag/ingest` | Create `/ai-bi/chatbot` |
| GET | `/api/rag/queries` | View `/ai-bi/chatbot-queries` |

### rbac

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/rbac/access` | Internal (ditolak di gateway) |
| GET | `/api/rbac/menu-tree` | Login saja |
| GET | `/api/rbac/menus` | Salah satu: View `/admin/roles`, View `/admin/users`, View `/admin/menus` |
| PUT | `/api/rbac/menus/*` | Update `/admin/menus` |
| GET | `/api/rbac/modules` | Login saja |
| PUT | `/api/rbac/modules/*` | Update `/admin/menus` |
| GET | `/api/rbac/roles` | Salah satu: View `/admin/roles`, View `/admin/users` |
| POST | `/api/rbac/roles` | Create `/admin/roles` |
| DELETE | `/api/rbac/roles/*` | Delete `/admin/roles` |
| PUT | `/api/rbac/roles/*` | Update `/admin/roles` |
| GET | `/api/rbac/roles/*/permissions` | View `/admin/roles` |
| PUT | `/api/rbac/roles/*/permissions` | Salah satu: Update `/admin/roles`, Create `/admin/roles` |
| GET | `/api/rbac/user-overrides` | View `/admin/users` (atau diri sendiri lewat `user_id`) |
| PUT | `/api/rbac/user-overrides` | Update `/admin/users` |
| DELETE | `/api/rbac/user-overrides/*` | Update `/admin/users` |
| GET | `/api/rbac/user-permissions` | View `/admin/users` (atau diri sendiri lewat `user_id`) |
| GET | `/api/rbac/user-roles` | View `/admin/users` (atau diri sendiri lewat `user_id`) |
| POST | `/api/rbac/user-roles` | Create `/admin/users` |
| DELETE | `/api/rbac/user-roles/*` | Delete `/admin/users` |

### sales

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/sales/customers` | Salah satu: View `/sales/customers`, View `/sales/quotations`, View `/sales/orders` |
| POST | `/api/sales/customers` | Create `/sales/customers` |
| PUT | `/api/sales/customers/*` | Update `/sales/customers` |
| GET | `/api/sales/quotations` | View `/sales/quotations` |
| POST | `/api/sales/quotations` | Create `/sales/quotations` |
| GET | `/api/sales/quotations/*` | View `/sales/quotations` |
| PUT | `/api/sales/quotations/*` | Update `/sales/quotations` |
| POST | `/api/sales/quotations/*/accept` | Approve `/sales/quotations` |
| POST | `/api/sales/quotations/*/convert` | Update `/sales/quotations` |
| POST | `/api/sales/quotations/*/reject` | Approve `/sales/quotations` |
| POST | `/api/sales/quotations/*/send` | Update `/sales/quotations` |
| GET | `/api/sales/sales-orders` | View `/sales/orders` |
| POST | `/api/sales/sales-orders` | Create `/sales/orders` |
| GET | `/api/sales/sales-orders/*` | View `/sales/orders` |
| PUT | `/api/sales/sales-orders/*` | Update `/sales/orders` |
| POST | `/api/sales/sales-orders/*/confirm` | Update `/sales/orders` |
| POST | `/api/sales/sales-orders/*/fulfill` | Approve `/sales/orders` |
| POST | `/api/sales/sales-orders/*/invoice` | Approve `/sales/orders` |

### ticketing

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/ticketing/categories` | Salah satu: View `/ticketing/categories`, View `/ticketing/tickets` |
| POST | `/api/ticketing/categories` | Create `/ticketing/categories` |
| PUT | `/api/ticketing/categories/*` | Update `/ticketing/categories` |
| GET | `/api/ticketing/comments` | View `/ticketing/comments` |
| POST | `/api/ticketing/comments` | Create `/ticketing/comments` |
| GET | `/api/ticketing/tickets` | Salah satu: View `/ticketing/tickets`, View `/ticketing/comments` |
| POST | `/api/ticketing/tickets` | Create `/ticketing/tickets` |
| PUT | `/api/ticketing/tickets/*` | Update `/ticketing/tickets` |
| POST | `/api/ticketing/tickets/*/close` | Update `/ticketing/tickets` |
| POST | `/api/ticketing/tickets/*/reopen` | Update `/ticketing/tickets` |

### warehouse

| Method | Path | Izin |
|--------|------|------|
| GET | `/api/warehouse/products` | Salah satu: View `/warehouse/products`, View `/warehouse/stock`, View `/warehouse/opname`, View `/warehouse/transfers`, View `/production/bom`, View `/production/work-orders`, View `/production/schedule`, View `/qc/inspections`, View `/qc/standards`, View `/ecommerce/orders` |
| POST | `/api/warehouse/products` | Create `/warehouse/products` |
| PUT | `/api/warehouse/products/*` | Update `/warehouse/products` |
| GET | `/api/warehouse/stock` | View `/warehouse/stock` |
| GET | `/api/warehouse/stock-movements` | View `/warehouse/stock` |
| POST | `/api/warehouse/stock-movements` | Create `/warehouse/stock` |
| POST | `/api/warehouse/stock-movements/batch` | Internal (ditolak di gateway) |
| GET | `/api/warehouse/stock-opnames` | View `/warehouse/opname` |
| POST | `/api/warehouse/stock-opnames` | Create `/warehouse/opname` |
| GET | `/api/warehouse/stock-opnames/*` | View `/warehouse/opname` |
| POST | `/api/warehouse/stock-opnames/*/post` | Approve `/warehouse/opname` |
| GET | `/api/warehouse/stock-transfers` | View `/warehouse/transfers` |
| POST | `/api/warehouse/stock-transfers` | Create `/warehouse/transfers` |
| GET | `/api/warehouse/stock-transfers/*` | View `/warehouse/transfers` |
| POST | `/api/warehouse/stock-transfers/*/confirm` | Approve `/warehouse/transfers` |
| GET | `/api/warehouse/warehouses` | Salah satu: View `/warehouse/warehouses`, View `/warehouse/stock`, View `/warehouse/opname`, View `/warehouse/transfers`, View `/production/work-orders`, View `/purchasing/orders`, View `/sales/orders`, View `/asset/register`, View `/iot/devices`, View `/ecommerce/orders` |
| POST | `/api/warehouse/warehouses` | Create `/warehouse/warehouses` |
| PUT | `/api/warehouse/warehouses/*` | Update `/warehouse/warehouses` |

<!-- END GENERATED -->
