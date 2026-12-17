# 12 — Dashboard & Business Intelligence
## Enterprise Digital Platform (EDP)

---

## Overview

BI layer EDP adalah **React SPA** (`frontend/web/`) yang mengkonsumsi semua service Go lewat `api-gateway`. Tidak ada Apache Superset, tidak ada embedded analytics tools, tidak ada Mobile BI terpisah.

---

## Teknologi Frontend

| Komponen | Teknologi |
|----------|-----------|
| Framework | React 18 |
| Build Tool | Vite |
| HTTP Client | Axios (via `apiClient` wrapper) |
| Styling | CSS Modules / inline styles |
| Routing | React Router v6 |
| State | React Context (CompanyContext untuk multi-tenant) |
| Port dev | 3000 (auto-naik kalau occupied) |

---

## Daftar Halaman

### Platform
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/login` | LoginPage | Auth dengan JWT |
| `/` | DashboardPage | Overview + navigasi (tidak ada `/dashboard`) |
| `/admin/roles` | RoleListPage, RoleCreatePage | Manajemen role |
| `/admin/roles/:id/permissions` | RolePermissionMatrixPage | Matrix permission per role |
| `/admin/users` | UserRoleAssignmentPage | Assign role ke user |
| `/admin/roles/new` | RoleCreatePage | Buat role baru |
| `/admin/menus` | MenuManagementPage | Ubah nama, ikon, urutan, dan status aktif menu serta nama dan urutan module (khusus Super Admin; berlaku untuk semua company). Kode dan rute tidak bisa diubah; menu administrasi tidak bisa dinonaktifkan |
| `/admin/companies` | CompanyListPage | CRUD company |
| `/admin/branches` | BranchListPage | CRUD cabang (per company) |
| `/admin/departments` | DepartmentListPage | CRUD departemen (per company) |
| `/admin/audit-logs` | AuditLogPage | Jejak audit dari audit-service |
| `/profile` | ProfilePage | Profil sendiri dan ganti password |

### Finance
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/finance/accounts` | ChartOfAccountsPage | CoA CRUD |
| `/finance/journal` | JournalPage | Journal Entry (DRAFT → POST) |
| `/finance/invoices` | InvoicesPage | Invoice AR/AP |
| `/finance/ar-ap` | ArApPage | Summary AR/AP |

### HR
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/hr/employees` | EmployeesPage | CRUD karyawan |
| `/hr/attendance` | AttendancePage | Log absensi |
| `/hr/payroll` | PayrollPage | Payroll run + posting ke GL |
| `/hr/leave` | LeavePage | Pengajuan cuti (submit → approve/reject); cuti berbayar yang disetujui dihitung sebagai hadir pada payroll, cuti tanpa gaji tidak |
| `/hr/overtime` | OvertimePage | Pengajuan lembur (approve/reject); lembur APPROVED menambah gross payroll |
| `/hr/holidays` | HolidaysPage | Kalender hari libur: tanggal di sini bukan hari kerja dan tidak dihitung sebagai hari cuti |
| `/hr/leave-quota` | LeaveQuotaPage | Jatah cuti tahunan per karyawan; hari terpakai dihitung dari cuti tahunan |
| `/hr/kpi-indicators` | KpiIndicatorsPage | Master indikator penilaian kinerja; penilaian baru menyalin indikator aktif beserta targetnya |
| `/hr/kpi-reviews` | KpiReviewsPage | Penilaian KPI (submit → approve/reject); nilai = pencapaian (realisasi/target, maksimal 150%) x bobot indikator |

### Sales
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/sales/customers` | CustomersPage | CRUD customer |
| `/sales/quotations` | QuotationsPage | Quotation lifecycle; quotation DRAFT bisa diedit |
| `/sales/orders` | SalesOrdersPage | SO lifecycle (Confirm→Fulfill→Invoice); SO DRAFT bisa diedit |

### Purchasing
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/purchasing/suppliers` | SuppliersPage | CRUD supplier |
| `/purchasing/requisitions` | RequisitionsPage | PR lifecycle; PR DRAFT bisa diedit |
| `/purchasing/orders` | PurchaseOrdersPage | PO lifecycle (Confirm→Receive→Invoice); PO DRAFT bisa diedit |

### Warehouse
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/warehouse/products` | ProductsPage | CRUD produk (company-wide) |
| `/warehouse/warehouses` | WarehousesPage | CRUD gudang (company-wide) |
| `/warehouse/stock` | StockPage | Saldo stok + mutasi stok |
| `/warehouse/transfers` | StockTransfersPage | Transfer antar gudang |
| `/warehouse/opname` | StockOpnamePage | Stock opname + posting |

### Production, QC, Asset
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/production/bom` | BomPage | Bill of Material: buat dan sunting komponen / formula (persen per batch) |
| `/production/oee` | OeePage | OEE per mesin (Availability × Performance × Quality) dan penyebab downtime dengan kumulatif Pareto |
| `/production/work-orders` | WorkOrdersPage | WO lifecycle; WO DRAFT bisa diedit (kebutuhan komponen dihitung ulang dari BOM) |
| `/production/machines` | MachinesPage | Master mesin dan cycle time ideal (menit per unit), penyebut faktor Performance di OEE |
| `/production/shifts` | ShiftsPage | Master shift dan menit istirahat; waktu produktif (jam kerja dikurangi istirahat) menjadi penyebut faktor Availability di OEE |
| `/production/runs` | ProductionRunsPage | Eksekusi produksi (MES): satu mesin, satu shift, satu hari; catat output dan downtime, lalu tutup run. Tidak memutasi stok (itu terjadi saat Work Order diselesaikan) |
| `/production/schedule` | ProductionSchedulePage | View WO by date |
| `/qc/standards` | QualityStandardsPage | Standar mutu per produk |
| `/qc/inspections` | QualityInspectionsPage | Inspeksi (PASS/FAIL/PARTIAL otomatis) |
| `/asset/register` | AssetRegisterPage | CRUD aset. Tombol **Lepas** (hak `approve`, hanya aset yang belum dilepas) memposting satu jurnal pelepasan ke GL: debit akumulasi penyusutan, debit kas/piutang bila ada hasil, rugi (debit) atau laba (kredit) bila hasil berbeda dari nilai buku, kredit aset sebesar harga perolehan; lalu status menjadi `DISPOSED`. Akun yang wajib dipilih mengikuti angkanya. Status `DISPOSED` tidak lagi bisa dipilih lewat Edit, supaya pelepasan selalu berjurnal |
| `/asset/maintenance` | MaintenanceSchedulePage | Jadwal maintenance |
| `/asset/calibration` | CalibrationPage | Kalibrasi alat ukur (selesai/batal); hasil lolos otomatis menjadwalkan kalibrasi berikutnya sesuai interval. Kalibrasi yang sudah selesai bisa diberi lampiran sertifikat (PDF/PNG/JPEG, maks. 5 MB; tombol Unggah/Ganti untuk hak update, Sertifikat untuk mengunduh). Isi berkas dikenali dari byte-nya, bukan dari nama/header klien |
| `/asset/depreciation` | DepreciationPage | Penyusutan dihitung per bulan untuk seluruh aset company lalu diposting ke GL sebagai satu jurnal; periode harus urut (yang sudah diposting tidak bisa dihitung mundur) |

### IoT
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/iot/devices` | DevicesPage | CRUD device + threshold config |
| `/iot/readings` | ReadingsPage | History sensor readings |
| `/iot/alerts` | AlertsPage | Alert management (OPEN→ACK→RESOLVED) |

### AI/BI
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/ai-bi/dashboards` | BIDashboardsPage | Metrik agregat dari beberapa service dan grafik dari dw-service |
| `/ai-bi/forecasting` | ForecastingPage | Proyeksi tren (linear) dengan chart |
| `/ai-bi/anomaly-detection` | AnomalyDetectionPage | Deteksi outlier (z-score) |
| `/ai-bi/predictive-maintenance` | PredictiveMaintenancePage | Pindai aset yang perlu perawatan |
| `/ai-bi/recommendations` | ReorderRecommendationsPage | Rekomendasi pemesanan ulang stok |
| `/ai-bi/chatbot` | ChatbotPage | Chatbot dokumentasi (rag-service): kutipan dan jawaban |
| `/ai-bi/chatbot-queries` | ChatbotQueriesPage | Riwayat pertanyaan chatbot |

### Dashboard per Peran (BI)
Setiap dashboard menampilkan kartu ringkasan dari ai-bi-service dan grafik bulanan dari dw-service. Akses dicek per menu; satu grafik yang gagal dimuat tidak menjatuhkan grafik lain.

Kartu **Nilai Penjualan** (dashboard Sales dan Eksekutif) menambahkan perbandingan bulan terbaru: `MoM` (terhadap bulan sebelumnya) dan `YoY` (terhadap bulan yang sama tahun lalu), dihitung di frontend dari deret bulanan `sales-monthly-summary` yang sudah dimuat untuk grafik. Pembanding dicari menurut bulan kalender; bulan yang kosong atau bernilai nol menampilkan `—`. Bulan berjalan biasanya belum penuh, jadi MoM-nya cenderung terlihat turun di awal bulan. Kartu snapshot (piutang, stok menipis, dll.) tidak punya riwayat sehingga tidak dibandingkan. Penyaring periode dan tombol export dashboard belum ada.

| Path | Komponen | Isi |
|------|----------|-----|
| `/bi/executive` | ExecutiveDashboardPage | Revenue vs expense, nilai penjualan, rencana vs realisasi produksi, sebaran nilai KPI |
| `/bi/sales` | SalesDashboardPage | Nilai penjualan, pipeline CRM per stage, penjualan e-commerce, pengiriman selesai vs dibatalkan |
| `/bi/finance` | FinanceDashboardPage | Revenue vs expense, beban gaji per periode, biaya proyek (timesheet yang sudah diposting) |
| `/bi/warehouse` | WarehouseDashboardPage | Stock in vs stock out, belanja per pemasok |
| `/bi/manufacturing` | ManufacturingDashboardPage | Rencana vs realisasi produksi, OEE, Pareto penyebab downtime, mutu, maintenance |
| `/bi/hr` | HrDashboardPage | Hari cuti per jenis, sebaran dan rata-rata nilai KPI per departemen, gaji bersih vs potongan |

### CRM
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/crm/leads` | LeadsPage | Lead; konversi lead yang QUALIFIED menjadi Account + Contact + Opportunity |
| `/crm/accounts` | AccountsPage | Akun pelanggan |
| `/crm/contacts` | ContactsPage | Kontak per akun |
| `/crm/opportunities` | OpportunitiesPage | Pipeline per stage; menang/kalah lewat aksi khusus |
| `/crm/activities` | ActivitiesPage | Aktivitas yang menempel ke entitas CRM lain (referensi polimorfik) |

### Ticketing
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/ticketing/categories` | TicketCategoriesPage | Kategori tiket per company |
| `/ticketing/tickets` | TicketsPage | Tiket; ditutup dan dibuka kembali lewat aksi khusus |
| `/ticketing/comments` | TicketCommentsPage | Komentar tiket |

### E-Commerce, Fleet, Project
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/ecommerce/orders` | OrdersPage | Pesanan online: bayar, kirim (memotong stok; `409` jika stok kurang), terima, batalkan |
| `/fleet/vehicles` | VehiclesPage | Kendaraan |
| `/fleet/drivers` | DriversPage | Pengemudi |
| `/fleet/delivery-orders` | DeliveryOrdersPage | Surat jalan |
| `/project/projects` | ProjectsPage | Proyek |
| `/project/tasks` | TasksPage | Tugas proyek |
| `/project/timesheets` | TimesheetsPage | Timesheet; biaya diposting ke GL |

### Data Warehouse
| Path | Komponen | Fungsi |
|------|----------|--------|
| `/dw/sync-status` | SyncStatusPage | Status ETL per fact table + tombol Sync Now |
| `/dw/data-lake` | DataLakePage | Dataset Gold (revenue vs expense, nilai penjualan per bulan), rekonsiliasi Silver vs ClickHouse, tombol Build Silver + Gold |

---

## Multi-Tenant Context

`CompanyContext.jsx` menyediakan company switcher dan branch selector yang persisten (localStorage). Setiap request API menyertakan `company_id` dan `branch_id` sebagai parameter atau field.

```jsx
// Setiap halaman list pakai hook ini
const { companyId, branchId } = useCompany()

useEffect(() => {
    fetchData({ company_id: companyId, branch_id: branchId })
}, [companyId, branchId])
```

---

## Dokumen DRAFT yang bisa diedit

Quotation, sales order, purchase order, requisition, dan work order bisa diedit (tombol **Edit** pada baris berstatus DRAFT; `PUT /{resource}/{id}` di service-nya). Begitu dikirim, di-confirm, atau diajukan, isinya terkunci dan server menjawab 409; perubahan sesudah itu lewat dokumen baru. Nomor dokumen tidak berubah. Kondisi DRAFT diperiksa di dalam `UPDATE` itu sendiri, jadi dokumen yang di-confirm di antara dua klik tetap ditolak.

## DataTable Component

`components/common/DataTable.jsx` dipakai di semua halaman list — built-in:
- **Search**: filter client-side pada semua kolom
- **Sort**: ascending/descending per kolom
- **Pagination**: configurable rows per page
- **TruncatedText**: kolom panjang dengan hover tooltip
- **Export CSV**: tombol muncul untuk user yang punya hak `can_export` pada menu halaman itu, dan hanya bila ada baris. Mengekspor SEMUA baris yang lolos pencarian (urutan sesuai sort), bukan hanya halaman yang tampil. Nilai sel diambil dari `exportValue` > `sortValue` > `searchValue` > `row[key]`; kolom `actions`, kolom tanpa judul, dan kolom `exportable: false` dilewati. Sel teks yang diawali `= + - @` diberi awalan apostrof agar tidak dibaca Excel sebagai rumus. Berkas diberi BOM UTF-8 + CRLF. Matikan per tabel dengan `exportable={false}`; nama berkas lewat `exportName`. Proses murni di klien (tidak ada endpoint baru), jadi data yang bisa diekspor persis data yang sudah boleh dilihat user di tabel.

---

## RBAC-Driven Sidebar

Sidebar menu didapat dari `GET /api/rbac/menu-tree` — service return tree menu sesuai permission user yang login. Tidak ada hardcoded menu di frontend. Modul baru otomatis muncul di sidebar begitu RBAC seed-nya ditambahkan.

---

## Koneksi ke Backend

```
VITE_API_BASE_URL=http://localhost:28079  (default, diteruskan ke Vite saat build)

apiClient.get('/api/finance/accounts', { params: { company_id, branch_id } })
    └── axios instance dengan base URL = VITE_API_BASE_URL
```

Semua panggilan lewat `api-gateway:28079` dengan prefix `/api/{service}/`.
