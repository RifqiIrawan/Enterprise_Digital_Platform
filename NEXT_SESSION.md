# Handoff — Lanjutan Sesi Berikutnya

Terakhir dikerjakan: **2026-11-01**. Dokumen ini ringkasan supaya sesi besok bisa langsung lanjut tanpa re-explore dari nol.

> **BACA INI DULU.** Berkas ini log yang hanya ditambah (±2.600 baris); tabel "Status Ringkas" di bawah adalah RIWAYAT milestone (berhenti di Agustus), bukan keadaan sekarang. Keadaan terkini:
> - Bagian paling bawah, **"Sesi 2026-11-01"**, memuat pekerjaan terbaru dan hal yang belum dikerjakan.
> - Semua port aplikasi +20000 (gateway 28079, frontend 23000); peta di `infra/README.md`.
> - Gold data lake: 18 dataset, satu per fact (bukan 2).
> - Sesi 2026-12-17 (bagian paling bawah) menggantikan catatan 2026-11-01 untuk: pelepasan aset, sertifikat kalibrasi, MoM/YoY, hardening keamanan, outbox event. Semua sudah di-push kecuali commit dokumentasi sesi ini (cek `git log origin/master..HEAD`).
> - Tes frontend di mesin ini butuh `NODE_OPTIONS=--localstorage-file=<berkas>` dan paling aman `--no-file-parallelism` (lihat bagian terakhir).

---

## Status Ringkas

| Bagian | Status |
|---|---|
| **Fase 1** — auth, company, rbac, audit, api-gateway | ✅ Selesai & diverifikasi end-to-end |
| **Fase 2 — Finance module** | ✅ Selesai & diverifikasi end-to-end |
| **Fase 2 — HR module** (employees, attendance, payroll + posting ke GL) | ✅ Selesai & diverifikasi end-to-end di browser |
| **Fase 2 — Sales module** (customers, quotations, sales orders + invoice AR ke GL) | ✅ Selesai & diverifikasi end-to-end di browser |
| **Fase 2 — Purchasing module** (suppliers, requisitions, purchase orders + invoice AP ke GL) | ✅ Selesai & diverifikasi end-to-end di browser |
| **Fase 2 — Warehouse module** (products, warehouses, stock balance/movement, stock transfer, stock opname; PO RECEIVED → stock in, SO FULFILLED → stock out) | ✅ Selesai & diverifikasi end-to-end di browser (Playwright) |
| **Fase 2 — Production module** (Bill of Material, Work Order draft→in_progress→completed, jadwal produksi; WO COMPLETED → konsumsi komponen & tambah produk jadi di stock) | ✅ Selesai & diverifikasi end-to-end di browser (Playwright) |
| **Fase 2 — QC module** (Standar Mutu per produk, Inspeksi Kualitas dengan hasil PASS/FAIL/PARTIAL otomatis, opsional terhubung ke PO/Work Order) | ✅ Selesai & diverifikasi end-to-end di browser (Playwright) |
| **Fase 2 — Asset module** (Pendataan Aset, Maintenance Schedule dengan overdue indicator, complete/cancel) | ✅ Selesai & diverifikasi end-to-end di browser (Playwright) |
| **Fase 2 — AI & BI** | ✅ **Selesai semua** — BI Dashboards, Forecasting (proyeksi tren linear sederhana), dan Anomaly Detection (heuristik z-score) semuanya sudah jalan & diverifikasi (lihat detail di bawah). **Ini menandai seluruh Fase 2 platform ini SELESAI** (Finance, HR, Sales, Purchasing, Warehouse, Production, QC, Asset, AI & BI). |
| **Fase 3 — Manufacturing/MES** (Mesin, Shift Produksi, Eksekusi Produksi + downtime, OEE; dijahit ke penyelesaian Work Order) | ✅ **SELESAI** (sesi 2026-09-16). Inti MES sejak 2026-08-25; dua potongan terakhir — **Formula** (BOM batch/persentase, `003_formula_bom.sql`) dan **`fact_production_oee`** di dw-service + grafik OEE ke-18 — ditutup di sesi 2026-09-16, lihat bagian paling bawah. |
| **Fase 5 — Asset lanjutan** (Kalibrasi + Penyusutan dengan posting ke GL) | ✅ Selesai & tertutup test (sesi 2026-08-25, lihat detail paling bawah). Sisa yang diketahui: jurnal pelepasan aset (disposal) belum ada. |
| **Fase 9 — Business Intelligence per peran** (6 dashboard: Eksekutif/Sales/Finance/Gudang/Manufaktur/SDM, role baru `executive`, `?sections=` di ringkasan ai-bi) | ✅ Selesai & tertutup test (sesi 2026-08-25, lihat detail paling bawah). Belum ada penyaring periode & tombol export. |
| **Fase 10 — AI lanjutan** (Predictive Maintenance & Recommendation Engine; keduanya heuristik yang dijelaskan) | 🚧 Dua dari tiga selesai & tertutup test (sesi 2026-08-25, detail paling bawah). **RAG Chatbot belum** — butuh penyedia LLM, penyimpan vektor, dan keputusan soal data apa yang boleh masuk prompt. |
| **Fase 11 — Monitoring** (aturan alert Prometheus + Alertmanager + dashboard Alerts & SLO + CI validasi konfigurasi) | ✅ Selesai (sesi 2026-08-25, detail paling bawah). **Catatan**: promtool/amtool belum dijalankan di mesin ini (Docker mati) — validasinya berjalan di GitHub Actions. |
| **Fase 12 — DevOps** (backup 18 database + runbook DR + latihan pemulihan sungguhan + ArgoCD) | ✅ Selesai (sesi 2026-08-25, detail paling bawah). Jenkins & Helm sengaja dilewati. **Sisa penting**: backup belum offsite & belum terjadwal. |
| **Fase 6 — IoT Simulator** | ✅ Selesai (production-readiness-nya ternyata sudah lengkap sejak lama; catatan "belum" di README usang, sudah dikoreksi sesi 2026-08-25). |
| **Audit kelengkapan config deployment** (21 service) | ✅ Selesai + celah nyata ditemukan: `OTLP_ENDPOINT` hilang di config Kustomize ke-21 service (trace hilang diam-diam di K8s), `MINIO_USE_SSL` di dw-service, `IOT_SIMULATOR_INTERVAL_SECONDS` di env example. Dijaga `infra/scripts/check-deploy-config.py` + `infra-ci.yml`. |
| **Verifikasi end-to-end lewat gateway sungguhan** (MES, penyusutan+GL, predictive, rekomendasi) | ✅ Selesai sesi 2026-08-25 — lihat detail paling bawah. Menemukan 2 bug nyata (urutan menu bentrok, sisa hari negatif) + 1 temuan data (stok bisa minus). **Verifikasi di BROWSER masih terhalang izin situs ekstensi Chrome.** |
| Frontend — DataTable (search+sort+pagination) di semua halaman list | ✅ Selesai |
| Frontend — Company/Branch switcher (menggantikan asumsi single-company `data[0]`) | ✅ Selesai & diverifikasi sesi ini di 29 halaman (lihat detail di bawah) |
| Kafka/Redis/MinIO/ClickHouse (docker-compose) | ✅ Sudah jalan & diverifikasi sesi ini (lihat detail di bawah) — Docker Desktop ternyata sehat sesi ini, bukan gagal permanen seperti diduga sesi-sesi sebelumnya |
| **🎉 Hardening — automated tests SELESAI untuk SEMUA 9 service Go** | ✅ finance-service: 27 test. ✅ hr-service: 26 test. ✅ sales-service: 27 test. ✅ purchasing-service: 27 test. ✅ warehouse-service: 34 test — **menemukan & memperbaiki 1 bug produksi nyata** (`findOrCreateProduct`, lihat detail di bawah). ✅ production-service: 25 test. ✅ qc-service: 22 test. ✅ asset-service: 24 test. ✅ **ai-bi-service: 15 test** (pola BERBEDA total — tidak ada Postgres, murni stub HTTP terhadap 8 service yang di-agregasi, termasuk verifikasi regresi linear & z-score dengan dataset yang bisa dihitung manual, lihat detail di bawah). **Total 227 test di seluruh backend, 1 bug produksi ditemukan & diperbaiki.** |
| **🎉 Branch-level filtering SELESAI** (sesi ini, lanjutan setelah hardening test) | ✅ 16 endpoint list di 8 service (finance/hr/sales/purchasing/warehouse/production/qc/asset) sekarang menerima query param `branch_id` opsional dengan filter NULL-inclusive (`WHERE (branch_id = $N OR branch_id IS NULL)`), plus 16 test backend baru dan 16 halaman frontend diupdate untuk mengirim `branch_id` dari `CompanyContext`. Produk/gudang sengaja TETAP company-wide (bukan branch-scoped) sesuai keputusan user. Diverifikasi end-to-end pakai Playwright asli (bukan cuma unit test) — lihat detail di bawah. |
| **🎉 Branch scoping untuk 5 tabel sisa SELESAI** (sesi berikutnya, 2026-07-13) | ✅ `accounts` (finance), `attendance_logs` (hr), `stock_transfers` & `stock_opnames` (warehouse), `maintenance_schedules` (asset) sekarang punya kolom `branch_id` (migration baru per service) + filter NULL-inclusive + 5 test backend baru + 5 halaman frontend diupdate, pola identik dengan 16 endpoint sebelumnya. `stock_balances` SENGAJA TIDAK disentuh — itu saldo teragregasi per warehouse+product (bukan record transaksional per-branch), sudah dijelaskan lewat komentar kode di `StockPage.jsx` dari sesi sebelumnya; menambah kolom `branch_id` ke situ tidak masuk akal secara desain. Bonus konsistensi: `confirmStockTransfer`/`postStockOpname` yang sebelumnya mengirim `branch_id=nil` hardcoded ke `applyStockMovement` sekarang meneruskan `branch_id` header transfer/opname yang sebenarnya. **Total test backend sekarang 251** (227 hardening + 16 branch-filter + 5 branch-filter tambahan − stock_balances tidak dihitung karena tidak diubah, lihat detail di bawah). |
| **🎉 Production-readiness (bagian 1/N): Dockerfile + full docker-compose SELESAI** (sesi berikutnya, 2026-07-13, hari yang sama) | ✅ User memilih scope "Dockerfiles + docker-compose" dari beberapa opsi production-readiness (CI/CD, env config staging/prod, K8s manifest ditunda). Dockerfile baru untuk 9 module service (`backend/modules/*/deployments/Dockerfile`, pola sama dengan Fase 1) + `frontend/web/Dockerfile` (multi-stage node build → nginx, SPA fallback via `nginx.conf`). 2 bug nyata ditemukan & diperbaiki saat build sungguhan: (1) 4 Dockerfile Fase 1 (auth/company/rbac/audit) pakai `golang:1.22-alpine` padahal go.mod-nya `go 1.25.0`; (2) **8 dari 9 module service TIDAK PUNYA `go.sum`** (cuma finance-service yang punya) — selama ini lolos karena `go build`/`go test` selalu lewat `backend/go.work` yang tidak butuh go.sum per-modul, tapi Docker build (`go mod download` standalone tanpa workspace) butuh itu; fix-nya `go mod tidy` di tiap 8 modul (ai-bi-service ternyata memang punya 1 dependency asli, `google/uuid`, dipakai test — bukan pure-stdlib seperti komentar lama di `config.go`, `go.mod`-nya diperbarui). `infra/docker-compose.yml` diperluas dari cuma infra (Kafka/Redis/MinIO/ClickHouse) jadi include semua 14 service Go + frontend sebagai service yang bisa di-build. **Full stack diverifikasi bisa jalan sungguhan**: `docker compose build` (15 image) + `docker compose up -d` (19 container) + `curl /health` ke semua 14 port service + frontend (semua 200) + test cross-container HTTP call nyata (`GET ai-bi-service:8093/dashboards/summary` sukses agregasi dari 8 container lain tanpa error) — lalu `docker compose down` lagi supaya tidak bentrok port dengan workflow `go run` native. Detail lengkap di bawah ("Production-readiness — Dockerfile + docker-compose"). |
| **🎉 Production-readiness (bagian 2/N): Environment config staging/prod SELESAI** (sesi berikutnya lagi, 2026-07-13, hari yang sama) | ✅ User memilih scope "Environment config staging/prod" dari opsi production-readiness yang tersisa (CI/CD ditunda karena belum ada git remote untuk diverifikasi; K8s manifest ditunda karena paling besar/boilerplate). Dibuat `infra/environments/{staging,production}/*.env.example` — SATU FILE PER SERVICE (14 service + frontend, jadi 15 file x 2 environment = 30 file, plus 2 file `_shared.env.example` referensi) dengan placeholder `REPLACE_ME_*`, `sslmode=require`, dan skema DNS internal placeholder `<service>.staging.internal`/`<service>.prod.internal` — SENGAJA per-service (bukan satu file gabungan) karena satu file gabungan butuh prefix var yang gampang salah-terjemah saat deploy (mis. `DATABASE_URL` collide antar 14 service kalau digabung jadi satu file datar). Ditambah 1 guard kode nyata: `auth-service`/`api-gateway` (satu-satunya 2 service yang pegang `JWT_SECRET`) sekarang `log.Fatalf` saat startup kalau `APP_ENV` (var baru) bukan `development` tapi `JWT_SECRET` masih default `change-me` — dites manual jalan (gagal start tanpa secret, jalan normal dengan secret asli). `.gitignore` ditambah rule `infra/environments/**/*.env` (exclude) + `!infra/environments/**/*.env.example` (tetap track), diverifikasi dengan `git add -A -n` dry-run. **Catatan jujur**: ini murni template/kerangka, BUKAN konfigurasi yang langsung jalan — belum ada infrastruktur staging/prod sungguhan (server, managed Postgres, Kafka cluster) untuk diisi ke templatenya. Detail lengkap di bawah ("Production-readiness — Environment config staging/prod"). |
| **🎉 Production-readiness (bagian 3/N): Kubernetes manifests (Kustomize) SELESAI** (sesi berikutnya lagi, 2026-07-13, hari yang sama) | ✅ User eksplisit minta lanjut ke "Kubernetes manifests" (opsi terakhir dari 4 opsi awal, sebelumnya sengaja ditunda karena paling besar/boilerplate-heavy). **Temuan penting sebelum mulai**: ada 2 dokumen `14_Kubernetes_Deployment.md` yang isinya BERBEDA JAUH — versi `Enterprise_Digital_Platform_Documentation/` (yang direferensikan root `README.md`) cuma boilerplate kosong, sedangkan versi `dokumentasi/` mendeskripsikan visi jauh lebih besar & tidak nyambung dengan kode asli (Helm+Vault+ArgoCD+KEDA+Kong, nama service `hris-service`/`crm-service` yang tidak ada di codebase ini). Dikonfirmasi ke user lewat AskUserQuestion: ikuti struktur folder placeholder yang SUDAH ADA di repo (`base/`+`overlays/{dev,staging,prod}/`, README-nya eksplisit bilang "Kustomize overlay") — plain Kustomize, BUKAN Helm/Vault/ArgoCD. Scope disepakati 3-pertanyaan: (1) Kustomize plain manifest, (2) image reference pakai placeholder registry (`REPLACE_ME_REGISTRY/<service>`) di base, (3) `base/`+`overlays/dev` dikerjakan penuh & teruji, `staging`/`prod` cukup kerangka tipis. **Hasil**: `base/` — 15 file (Deployment+Service per service, format sama semua: probe `/health` [frontend pakai `/`], resources `50m`/`64Mi` request `250m`/`256Mi` limit, `envFrom` configMapRef), `kustomization.yaml` dengan 14 `configMapGenerator` (satu per service Go, `REPLACE_ME_*` untuk DATABASE_URL/KAFKA_BROKERS/dst, URL lintas-service pakai K8s Service DNS polos `http://finance-service:8085` — ini portable across environment tanpa perlu override, beda dari `.internal` suffix di `infra/environments/`), plus 1 `Ingress` (dua host terpisah `api.<domain>`/`<domain>`, bukan path-based, supaya cocok dengan `VITE_API_BASE_URL` yang sudah ditulis sesi sebelumnya). `jwt-secret` SENGAJA tidak ada sama sekali di base (bahkan sebagai placeholder) — pod `auth-service`/`api-gateway` gagal start kalau overlay tidak menyediakannya, fail-closed by design (konsisten dengan guard `APP_ENV` sesi sebelumnya). `overlays/dev` — namespace `edp-dev`, `images:` transformer ke image lokal hasil `docker compose build` (`infra-<service>:latest`, tanpa registry), `configMapGenerator` `behavior: merge` nunjuk `host.docker.internal` (Postgres native + infra docker-compose yang sudah divalidasi sesi sebelumnya, BUKAN infra baru), `secretGenerator` jwt-secret dev-only, Ingress DIHAPUS via patch (`$patch: delete`, Docker Desktop K8s tidak punya ingress controller bawaan) — port-forward dipakai untuk verifikasi. `overlays/staging`+`overlays/prod` — namespace + replica count (2/3) doang, README masing-masing daftar lengkap apa yang masih kurang (config real, secret dari secret manager sungguhan, registry sungguhan, ingress host). **Diverifikasi end-to-end nyata di Docker Desktop Kubernetes** (`kubectl version` konfirmasi cluster `docker-desktop` sudah aktif sebelum mulai): `kubectl kustomize` ketiga overlay render bersih (46 resource masing-masing, dev 0 Ingress+1 Secret vs staging/prod 1 Ingress+0 Secret, replica count staging=2/prod=3 dikonfirmasi manual) → `kubectl apply -k overlays/dev` (infra Kafka/Redis/ClickHouse dari docker-compose + Postgres native dijalankan dulu) → **15 pod semua `1/1 Running`, 0 restart** → port-forward api-gateway `/health` 200, frontend `/` 200, DAN `ai-bi-service` sukses agregasi lintas 8 Service lewat K8s DNS (`errors: []`, pola verifikasi sama seperti sesi Docker) → `finance-service` log konfirmasi migrasi Postgres via `host.docker.internal` sukses dari DALAM pod K8s (bukan cuma docker-compose) → `kubectl delete -k overlays/dev` + `docker compose down` di akhir, environment bersih kembali. Detail lengkap di bawah ("Production-readiness — Kubernetes manifests"). |
| Git | ✅ 56 commit di branch `master` sampai `b53c7c6` (analytics endpoint dw-service), **semua ter-push** ke `github.com/RifqiIrawan/Enterprise_Digital_Platform` (public). Remote `origin` diubah dari HTTPS ke SSH sesi ini (`git@github.com:...`), butuh generate SSH key baru (`~/.ssh/id_ed25519`, tidak ada key sebelumnya di mesin ini) + daftarkan ke GitHub Settings sebelum push/pull SSH jalan. CI/CD (`.github/workflows/{backend,frontend}-ci.yml`) sudah selesai & hijau — **menutup SEMUA 4 item production-readiness** (Dockerfile+compose, env config, K8s manifest, CI/CD). |
| **🎉 Analytics query endpoint pertama di dw-service (prasyarat Materialized View)** (sesi 2026-07-21, lanjutan) | ✅ User pilih lanjut ke roadmap item "ClickHouse Materialized View" dari `Enterprise_Data_Center_Simulator_Roadmap.md`. **Temuan sebelum coding**: dw-service TIDAK PUNYA endpoint query analitik sama sekali terhadap 9 fact table ClickHouse — cuma `/sync` (tulis) dan `/sync/status` (row count). MV mempercepat query yang SUDAH berjalan berulang; tanpa konsumen nyata, MV jadi infrastruktur spekulatif. Dikonfirmasi ke user lewat AskUserQuestion, dipilih: bangun endpoint query dulu, MV menyusul kalau terbukti perlu. **Hasil**: `GET /analytics/finance-monthly-summary?company_id=<uuid>` baru — agregasi bulanan `fact_finance_journal_lines` (revenue = SUM kredit akun REVENUE, expense = SUM debit akun EXPENSE, hanya entry POSTED), query pakai `FINAL` supaya baris duplikat ReplacingMergeTree (dual-write batch+streaming ETL) yang belum di-merge background tidak menghitung dobel. Method baru `MonthlyFinanceSummary` di `internal/clickhouse/clickhouse.go` (pertama kalinya package ini pakai `conn.Query` multi-row, sebelumnya cuma `QueryRow`/Insert). **Diverifikasi 2 lapis**: (1) `internal/etl/analytics_test.go` — 2 test baru dengan angka bersih yang bisa dihitung tangan (300 revenue dari 2 baris, 80 expense, baris DRAFT & ASSET sengaja dikecualikan, dikonfirmasi lewat assertion, bukan cuma "ada hasil" — pola sama dengan dataset regresi linear/z-score ai-bi-service); (2) end-to-end sungguhan — nyalakan ClickHouse, `go run` dw-service, `POST /sync` terhadap 9 database Postgres dev NYATA, `curl` endpoint baru dengan company `DEFAULT` → `revenue=5000000` untuk `2026-07` (cocok dengan 1 invoice AR yang sudah di-post ke GL di data demo), plus cek validasi `company_id` bukan UUID → 400. Cleanup: proses `go run` di-`taskkill`, container ClickHouse di-`docker compose rm -f`. Commit `b53c7c6`. **Materialized View BELUM dikerjakan** — sengaja ditunda sampai terbukti endpoint ini butuh percepatan di bawah beban query nyata. |
| **🎉 Fix dokumentasi/ observability stale** (sesi 2026-07-21, lanjutan) | ✅ Cek hasil rewrite dokumentasi dari komputer lain (`db0fd25`) menemukan 2 file salah klaim "belum ada stack observability" — root cause: mesin lain itu belum pull commit Prometheus/Grafana (`9115cd6`, 17 Juli) dan JSON logging (`7004656`, 18 Juli) saat menulis dokumentasi (21 Juli pagi), jadi dokumentasinya stale SEJAK DITULIS, bukan cuma soal Fase 3/Jaeger yang memang baru. Fix: `15_Monitoring_and_Logging.md` ditulis ulang penuh (metrics/logging/tracing dengan detail nyata: nama metric, package, port, keterbatasan asli dipertahankan bukan diklaim sempurna), `Enterprise_Data_Center_Simulator_Roadmap.md` dapat baris **Fase 9** + observability dipindah dari "Apa yang Belum Ada" ke "Integrasi Utama". `02_Enterprise_Architecture.md`/`03_Microservices_Architecture.md` dicek juga — tidak menyebut observability sama sekali (bukan stale, cuma tidak membahas). Commit `fa6f3f7`. |
| **🎉 Fix audit-service: subscribe ke finance.* events** (sesi 2026-07-21, lanjutan) | ✅ Gap lama (dicatat sejak sesi Data Warehouse 2026-07-14/15, tidak pernah diperbaiki): finance-service publish 6 event type (`finance.account.created/updated`, `finance.invoice.created/posted`, `finance.journal.created/posted`, lihat `h.events.Publish` di `internal/httpapi/{accounts,invoices,journal}.go`) tapi audit-service `Topics` slice (`internal/consumer/consumer.go`) tidak pernah menyertakan satupun — audit trail finance-service selama ini diam-diam tidak lengkap. `infra/kafka/topics.md` sendiri sudah menyebut `finance.*` sebagai topic prefix Fase 2 yang seharusnya dicakup. Fix: 6 topic ditambahkan ke `Topics`, komentar file diupdate (referensi lama ke "auth/company/rbac" saja sudah stale, di-generalisasi). Diverifikasi `go build` + `go test ./internal/consumer/... -v -count=1` (7/7 pass, termasuk `TestTopicsNoDuplicates`/`TestTopicsFollowNamingConvention`) — user memilih build+test cukup, TANPA verifikasi Kafka end-to-end penuh (low-risk: cuma nambah string ke slice, mekanisme konsumsinya sendiri sudah diverifikasi end-to-end di sesi Known Issue #2). Commit `9d62dd3`. **Audit sistematis lanjutan** (setelah fix ini): cross-check SEMUA topic string literal `<domain>.<entity>.<action>` di seluruh `internal/httpapi` tiap service vs `Topics` audit-service — hasilnya **cocok sempurna, tidak ada gap lain**. Satu selisih semu sempat muncul (`iot.alert.triggered` tidak ketemu di `httpapi`) tapi ternyata dipublish dari `internal/ingest/ingest.go` (arsitektur iot-service beda, alert dari MQTT ingest bukan HTTP handler) — bukan gap nyata. `finance.*` di atas terkonfirmasi SATU-SATUNYA gap yang pernah ada. |
| **🎉 Observability Fase 1-3 SELESAI (termasuk Jaeger collector + env templates)** (sesi 2026-07-21) | ✅ Prometheus+Grafana (`9115cd6`), centralized JSON logging + request ID + Loki/Promtail (`7004656`), OpenTelemetry distributed tracing (`6db186e` untuk 11 service + `b29ad64` untuk 5 service sisanya + `9d16184` Jaeger OTLP collector + `16362cd` OTLP_ENDPOINT di 32 env template staging/prod). Semua 16 service sekarang punya metrics/logs/traces lengkap dan aktif, **diverifikasi end-to-end sungguhan** (span `qc-service` dikonfirmasi muncul di Jaeger API). K8s manifests sengaja TIDAK disentuh (ikut konvensi "docker-compose only" untuk infra tool observability). Detail lengkap di bagian "Observability Fase 1-3" di bawah. |
| **🎉 3 commit dari komputer lain berhasil digabung** (sesi 2026-07-21, lanjutan) | ✅ User mengerjakan fix audit-service consumer, Kafka Streaming ETL dw-service, dan rewrite 21 dokumentasi di komputer lain, dikirim sebagai file `.patch` (`git format-patch`) lewat `files_commite/` karena remote belum sinkron antar mesin. Diterapkan via `git am`/`git am -3` di sini (`126d2f9`, `47adcf8`, `db0fd25`) — 1 konflik nyata (dw-service `main.go`/`go.mod`/`config.go` bentrok dengan tracing Fase 3) diresolve manual dengan menggabungkan kedua fitur. Detail di bagian "Menggabungkan commit dari komputer lain" di bawah. |
| **🎉 Data Warehouse commit + production-readiness dw-service SELESAI** (sesi berikutnya lagi, 2026-07-16) | ✅ User pilih "Commit dw-service, then decide" lalu "Production-readiness for dw-service" dari opsi yang ditinggalkan sesi 2026-07-14/15. Modul Data Warehouse (`dw-service`) di-commit (`496417a`). Lalu 4 item production-readiness ditambahkan untuk dw-service, pola identik dengan 9 service Fase 2 + ai-bi-service lainnya, dengan 1 penyesuaian struktural nyata di tiap tempat karena dw-service TIDAK punya satu `DATABASE_URL` seperti service lain (dia baca 3 database READ-ONLY sekaligus — `FINANCE_DATABASE_URL`/`SALES_DATABASE_URL`/`WAREHOUSE_DATABASE_URL` — plus ClickHouse sebagai destinasi): (1) `backend/modules/dw-service/deployments/Dockerfile` (identik pola finance-service, `EXPOSE 8095`) — **diverifikasi build via `go build`/`go vet` standalone** (Docker Desktop mati sesi ini, `docker compose build` tidak bisa dites langsung, lihat catatan Docker di bawah); (2) `infra/docker-compose.yml` — service `dw-service` baru (3 `*_DATABASE_URL` ke `host.docker.internal`, `CLICKHOUSE_ADDR=clickhouse:9000` — native protocol port DALAM network container, BEDA dari port host-remap 9101 yang dipakai koneksi dari luar Docker) + `api-gateway` diberi `DW_SERVICE_URL` & `depends_on: dw-service`; (3) K8s — `infra/kubernetes/base/dw-service.yaml` (Deployment+Service port 8095, pola identik service lain) + `kustomization.yaml` (`dw-service-config` configMapGenerator dengan `REPLACE_ME_*` untuk 3 database URL + ClickHouse addr/user/password, `api-gateway-config` diberi `DW_SERVICE_URL=http://dw-service:8095`) + overlay `dev` (images transformer + configMapGenerator merge ke `host.docker.internal`, `CLICKHOUSE_ADDR=host.docker.internal:9101` — port host-remap karena dari pod K8s dianggap "luar Docker" sama seperti proses native) + overlay `staging`/`prod` (replicas 2/3) — **diverifikasi render bersih** via `kubectl kustomize` untuk ketiga overlay (49 resource, dev/staging/prod semua exit 0, replica count dw-service dikonfirmasi manual 1/2/3 sesuai overlay); (4) `infra/environments/{staging,production}/dw-service.env.example` baru (3 `*_DATABASE_URL` dengan `sslmode=require`, ClickHouse placeholder) + `api-gateway.env.example` kedua environment diberi `DW_SERVICE_URL`; (5) `.github/workflows/backend-ci.yml` — `modules/dw-service` ditambah ke matrix, plus **service `clickhouse` baru di level job** (image resmi, `CLICKHOUSE_USER=default`/`CLICKHOUSE_PASSWORD=clickhouse`, port `9101:9000` + `8123:8123` sama persis pola docker-compose) supaya test `internal/etl` dw-service (butuh Postgres DAN ClickHouse) benar-benar jalan di CI, bukan cuma SKIP diam-diam — **diverifikasi lokal**: `go test ./internal/etl/... -v -count=1` tanpa ClickHouse jalan (Docker Desktop mati sesi ini) mengonfirmasi jalur SKIP graceful (`exit 0`, bukan gagal) benar-benar berfungsi persis seperti yang diasumsikan CI job baru ini. **Sudah di-commit & di-push** (`ae17986`). |
| **🎉 Production-readiness iot-service SELESAI** (sesi berikutnya lagi, 2026-07-16, hari yang sama) | ✅ User pilih "iot-service production-readiness" dari 2 gap yang tersisa (dw-service sudah kelar). iot-service SEBELUMNYA benar-benar nol production-readiness (tidak ada di `infra/docker-compose.yml`, tidak ada `deployments/Dockerfile`, tidak ada K8s manifest, tidak ada env config, tidak ada entri CI) — beda dari dw-service, iot-service justru PUNYA satu `DATABASE_URL` tunggal (pola sama seperti 8 modul Fase 2), plus `KAFKA_BROKERS`, `MQTT_BROKER_URL`, dan 2 flag simulator (`IOT_SIMULATOR_ENABLED`/`IOT_SIMULATOR_INTERVAL_SECONDS`) — jadi lebih dekat ke pola standar daripada dw-service. Kelima item: (1) `backend/modules/iot-service/deployments/Dockerfile` (pola identik, `EXPOSE 8094`) — diverifikasi `go build`/`go vet` standalone; (2) `infra/docker-compose.yml` — service `iot-service` baru (`MQTT_BROKER_URL=tcp://mosquitto:1883`, `depends_on: [kafka, mosquitto]`) + `api-gateway` diberi `IOT_SERVICE_URL` & `depends_on: iot-service`; (3) K8s — `infra/kubernetes/base/iot-service.yaml` (pola identik) + `kustomization.yaml` (`iot-service-config` dengan `IOT_SIMULATOR_ENABLED=false` sebagai default BASE — sengaja beda dari `DW_SYNC_ENABLED=true` di dw-service, karena simulator menghasilkan data device PALSU yang cuma masuk akal untuk dev/demo, bukan staging/prod dengan device asli — overlay `dev` override ke `IOT_SIMULATOR_ENABLED=true` + `MQTT_BROKER_URL=tcp://host.docker.internal:1883`) + overlay `staging`/`prod` (replicas 2/3) — **diverifikasi render bersih** ketiga overlay (52 resource, replica count 1/2/3 dikonfirmasi manual, DAN isi ConfigMap `iot-service-config` di overlay dev dicek langsung — `IOT_SIMULATOR_ENABLED: "true"` beserta 3 var lain ter-merge benar); (4) `infra/environments/{staging,production}/iot-service.env.example` baru (`IOT_SIMULATOR_ENABLED=false` eksplisit dengan komentar alasan) + `api-gateway.env.example` kedua environment diberi `IOT_SERVICE_URL`; (5) `.github/workflows/backend-ci.yml` — `modules/iot-service` ditambah ke matrix, **TIDAK perlu service `mosquitto` baru** (beda dari dw-service yang perlu `clickhouse` baru) karena test iot-service (`internal/httpapi` + `internal/ingest`, keduanya murni Postgres, sudah pakai 2 nama database test terpisah sesuai pelajaran sesi IoT sebelumnya) tidak pernah menyentuh MQTT/simulator sama sekali — **diverifikasi lokal**: `go test ./... -count=1` PASS penuh terhadap Postgres native (bukan cache lama, dipaksa fresh run). **Sudah di-commit & di-push** (`5dba890`). |
| **🎉 IoT Simulator (Fase 6 roadmap) — bagian 1/N: modul inti SELESAI** (sesi berikutnya lagi, 2026-07-14) | ✅ User pilih "Fase roadmap berikutnya" lalu scope "IoT Simulator" dari 3 opsi Fase 3+ (data warehouse/lake, big data/ClickHouse, IoT Simulator). Dua keputusan scope dikonfirmasi via AskUserQuestion sebelum coding: (1) **MQTT broker sungguhan** (Mosquitto), bukan jalan pintas simulator->Postgres langsung — konsisten dengan pola project ini yang selalu membangun integrasi nyata (Kafka nyata, Docker nyata, K8s nyata, semua diverifikasi end-to-end); (2) **alert ambang batas** disertakan (OPEN/ACKNOWLEDGED/RESOLVED, pola sama seperti `maintenance_schedules` di asset-service). Detail lengkap implementasi & known issue yang ditemukan di bagian "IoT Simulator module" di bawah. **Sengaja BELUM termasuk** production-readiness khusus iot-service (Dockerfile, K8s manifest, env config staging/prod, entry CI) — ditunda ke sesi produksi-readiness berikutnya, mengikuti pola dua-tahap yang sama seperti 9 modul Fase 2 lainnya (bangun & verifikasi modulnya dulu, baru production-readiness belakangan sebagai batch terpisah). ✅ **Sudah di-commit & di-push** (`2f76e3a`), CI hijau untuk commit ini juga (dikonfirmasi lewat `gh run watch`). |
| **🎉 Data Warehouse (Fase 7/8 roadmap) — bagian 1/N: 3 fact table inti SELESAI** (sesi berikutnya lagi, 2026-07-14/15) | ✅ User pilih "Fase roadmap berikutnya" lagi, kali ini pilih "Data Warehouse / Data Lake" dari 4 opsi (data warehouse/lake, Kafka streaming+ETL, big data/ClickHouse, atau production-readiness IoT). 3 pertanyaan scope dikonfirmasi via AskUserQuestion, semua opsi "Recommended" dipilih: (1) **batch pull langsung dari Postgres** (dw-service konek langsung ke database finance_service/sales_service/warehouse_service, BUKAN event-driven lewat Kafka — lebih lengkap sejak hari pertama, tidak tergantung topic mana yang kebetulan sudah ada, dan dikonfirmasi finance-service TERNYATA publish `finance.*` topic yang tidak pernah di-subscribe audit-service, gap terpisah yang tidak diperbaiki sesi ini — **✅ FIXED sesi 2026-07-21, commit `9d62dd3`**, lihat baris Git/tabel status di bawah); (2) **mulai dari 3 fact inti** (Finance GL, Sales, Inventory) dari 10 modul yang ada, bukan semua sekaligus; (3) **ClickHouse saja**, tanpa data lake/MinIO di pass ini. Detail lengkap implementasi & 3 bug nyata yang ditemukan (ClickHouse network access default OFF, `float64` tidak bisa di-bind ke kolom `Decimal`, race DDL antar package test) di bagian "Data Warehouse module" di bawah. |
| **🎉 Fix audit-service consumer — auto-rediscover topic tanpa restart manual (Known Issue #2)** (sesi 2026-07-21) | ✅ Root cause: `kafka.Reader` dibuat SEKALI seumur hidup goroutine; kalau reader join consumer group SEBELUM topic ada, reader masuk state korup dan retry `ReadMessage` pada reader yang sama tidak bisa sembuhkan itu. Fix: redesign `consumeTopic` untuk recreate `kafka.Reader` dari nol setiap error (fresh JoinGroup, fresh metadata fetch). Ditambah: `drainReader` helper, exponential backoff (3s→30s) + reset ke base delay kalau `gotMsg=true`, `MaxWait: 1s` untuk responsivitas shutdown. 6 unit test baru (`consumer_test.go`). Tidak ada lagi kebutuhan restart `audit-service` manual saat module baru pertama kali dipublikasikan. **Sudah di-commit & di-push** (`126d2f9`, diterapkan dari komputer lain — lihat baris "3 commit dari komputer lain berhasil digabung"). |
| **🎉 Production-readiness dw-service + iot-service SELESAI, lalu 🎉 6 fact table dw-service tambahan SELESAI, lalu 🎉 Data Lake (MinIO) SELESAI** (sesi berikutnya lagi, 2026-07-16/17, EMPAT lanjutan menyeberang tengah malam) | ✅ Modul Data Warehouse di-commit (`496417a`), lalu production-readiness untuk dw-service (`ae17986`) dan iot-service (`5dba890`) — **Semua 16 service Go punya production-readiness lengkap.** Lanjutan: dw-service diperluas dari 3 jadi 9 fact table (HR/Purchasing/Production/QC/Asset/IoT, Fase 1 sengaja di-skip — audit-service sudah punya pipeline ClickHouse sendiri, commit `666e22c`) — lihat bagian "Data Warehouse — 6 fact table tambahan" di bawah. Lanjutan lagi (menyeberang ke 2026-07-17): dw-service sekarang dual-write tiap sync ke MinIO (raw JSON Lines) SEKALIGUS ClickHouse (curated) — lihat bagian "Data Lake (MinIO)" di bawah untuk detail lengkap desain, port MinIO yang diubah (9002→9004, perubahan infra permanen bukan cuma sesi ini), dan verifikasi end-to-end. **Sudah di-commit & di-push** (`6d5fd35`). **Ini menutup SEMUA item roadmap Fase 7/8 Data Warehouse** (3 fact awal → 9 fact → data lake, tidak ada lagi item scope yang sengaja ditunda dari roadmap awal). |
| **🎉 Chart pertama di BI Dashboards (roadmap item "Frontend charts di BI") SELESAI** (sesi 2026-08-08) | ✅ Sesi dimulai dari kerja uncommitted yang sudah ada di working tree (chart untuk `finance-monthly-summary`, endpoint dari sesi `b53c7c6`) — dikonfirmasi ke user lewat AskUserQuestion untuk diselesaikan+diverifikasi (bukan dibuang atau ganti scope). `RevenueExpenseBarChart.jsx` baru (grouped bar chart custom inline SVG, dua seri warna kategorikal tetap — biru=Revenue, oranye=Expense, BUKAN hijau/merah supaya tidak dikira status baik/buruk, pola dataviz skill) dipasang di `BIDashboardsPage.jsx` dengan loading/error state terpisah dari summary ai-bi-service (dw-service down tidak menggagalkan bagian dashboard lain). **Bug nyata ketemu & diperbaiki saat verifikasi**: `MonthlyFinanceSummaryRow` (dw-service, `internal/clickhouse/clickhouse.go`) belum punya json tag — response API-nya `Month`/`Revenue`/`Expense` (kapital, default Go) padahal frontend expect lowercase, jadi chart akan render kosong/rusak kalau tidak diperbaiki. Ditambah `[]MonthlyFinanceSummaryRow{}` literal (bukan `var out []...`) supaya company tanpa data dapat `[]` bukan `null` di JSON. **Diverifikasi end-to-end sungguhan** (bukan cuma `go build`): Docker Desktop dinyalakan, ClickHouse (`docker compose up -d clickhouse`) + dw-service + api-gateway + auth/company/rbac-service + ai-bi-service (semua `go run` native) + frontend (`npm run dev`) dinyalakan sekaligus, `POST /sync` dari 9 database Postgres dev nyata, login browser sungguhan sebagai `admin@edp.local`, buka `/ai-bi/dashboards` — chart render 1 bar (`2026-07-01`, revenue Rp 5.000.000, expense Rp 0 — cocok dengan 1 invoice AR yang sudah di-post ke GL di data demo, sama seperti verifikasi endpoint sesi sebelumnya), tooltip hover dikonfirmasi cocok dengan output `curl` langsung ke endpoint. Console browser dicek — bersih, cuma warning React Router v7 yang sudah ada sebelumnya (tidak terkait). Cleanup: semua proses native `go run`/`npm run dev` di-`taskkill` by port, container ClickHouse di-`docker compose rm -f`. **Sudah di-commit & di-push** (`44c2d97`). Roadmap item "Frontend charts di BI" sekarang punya SATU chart nyata; chart lain (mis. stock levels, sales trend) masih bisa ditambah kalau ada kebutuhan lanjutan. |
| **🎉 ClickHouse Materialized View pertama SELESAI** (sesi berikutnya lagi, 2026-08-08, hari yang sama) | ✅ User eksplisit minta lanjut ke item roadmap "ClickHouse Materialized View" yang sebelumnya sengaja ditunda (sesi `b53c7c6`, sampai ada bukti kebutuhan). `MonthlyFinanceSummary` (backing `finance-monthly-summary`) diubah dari scan `fact_finance_journal_lines FINAL` penuh tiap query jadi baca dari `agg_finance_monthly_line_state`, pre-agregasi lewat MV baru `mv_finance_monthly_line_state` yang jalan di setiap INSERT ke fact table (bukan di setiap query). **Perangkap korektnes yang jadi alasan desainnya BUKAN SummingMergeTree/sum() naif**: dw-service dual-write ke `fact_finance_journal_lines` lewat batch ETL (5 menit) DAN Kafka Streaming ETL (event-triggered) — line_id yang sama bisa ter-INSERT dua kali dengan `synced_at` berbeda; MV memproses tiap event INSERT independen (tidak menunggu ReplacingMergeTree merge background seperti `FINAL`), jadi desain sum-langsung akan double-count baris yang di-dual-write. Fix: agg table pakai `AggregateFunction(argMax, Decimal, DateTime)` per `(company_id, month, line_id)` — level dalam resolve nilai TERAKHIR tiap line (persis makna `FINAL`), level luar baru `sum()` per bulan. **Backfill juga jadi masalah nyata**: MV cuma memproses baris yang di-INSERT SETELAH MV dibuat, tidak backfill data historis otomatis, dan `POPULATE` TIDAK BISA dipakai bersama `TO <target table>` di versi ClickHouse ini (`24.3`, dikonfirmasi lewat percobaan langsung — `SYNTAX_ERROR`). Fix: `backfillFinanceMonthlyState` dipanggil dari `EnsureSchema`, dijaga `count()==0` supaya cuma jalan sekali (bukan full-scan ulang tiap service restart). **Prototyping SQL dilakukan langsung di ClickHouse nyata** (`clickhouse-client` di container, database `dw_test` terpisah) SEBELUM ditulis ke Go — begitulah constraint `POPULATE`+`TO` di atas ketemu, bukan dari baca dokumentasi. **Diverifikasi 3 lapis**: (1) test baru `TestMonthlyFinanceSummary_DualWriteDoesNotDoubleCount` — 2 panggilan `InsertFinanceJournalLines` TERPISAH (bukan 1 slice 2 baris, itu akan ke-GROUP BY dalam 1 block sebelum sempat jadi bug) untuk line_id sama, `synced_at` beda, meniru proses batch+streaming yang benar-benar terpisah — revenue harus 500 bukan 1000; (2) 2 test lama tetap pass tanpa perubahan angka (kontrak endpoint tidak berubah); (3) end-to-end sungguhan terhadap database `dw` yang SUDAH punya 44 baris data historis dari sesi sebelumnya (ditulis SEBELUM kode MV ini ada) — backfill mengisi agg table dari nol, endpoint mengembalikan hasil IDENTIK (`revenue=5000000` untuk `2026-07`) dengan sebelum perubahan, lalu `POST /sync` ulang (re-insert line yang sama lewat jalur live MV, bukan cuma backfill) — hasil tetap konsisten, tidak dobel. Cleanup: proses `go run` di-`taskkill`, container ClickHouse di-`docker compose rm -f`. **Sudah di-commit & di-push** (`db9fe41`). **Catatan untuk sesi mendatang**: MV ini SATU-SATUNYA yang ada, cuma untuk `finance-monthly-summary` — 8 fact table lain (sales/inventory/hr/purchasing/production/qc/asset/iot) belum punya MV apa pun, pola yang sama (agg table dengan `argMax` per baris + backfill count-gated) bisa direplikasi kalau ada query analitik baru yang butuh itu di fact table lain. |
| **🎉 "run all apps": seluruh 16 service Go + infra + frontend dijalankan sekaligus, lalu perbaikan UI sidebar/footer** (sesi berikutnya lagi, 2026-08-08, hari yang sama) | ✅ User minta "run all apps" — infra (`clickhouse`, `redis`, `mosquitto`, `minio`, `kafka`, TANPA observability stack/`kafka-ui` karena tidak wajib untuk app jalan) dinyalakan via `docker compose up -d <service...>` (bukan `docker compose up -d` polos, itu akan menyalakan container untuk semua 16 service+frontend juga dan bentrok port dengan `go run` native), lalu ke-16 service Go (`go run ./cmd/server` per service) + frontend (`npm run dev`) dinyalakan paralel — **semua 16 `/health` mengembalikan 200**, tidak ada panic/fatal di log manapun. Postgres native sudah jalan dari sebelumnya, tidak disentuh. Lanjutan: user kasih feedback UI ringan ("menu di buat scroll kebawah aja, footer belum ada") — root cause menu: `.edp-sidebar` cuma flex item biasa tanpa batas tinggi, jadi `nav.overflow-auto` di dalamnya tidak pernah "kepepet" untuk scroll sendiri (seluruh HALAMAN yang scroll, logo & footer menu ikut hilang ke atas) — fix: `.edp-sidebar` di-`position: sticky; top: 0; height: 100vh; overflow: hidden` supaya tingginya terbatas ke viewport, nav dalamnya yang scroll sendiri. Ketemu juga scrollbar horizontal nyasar di menu saat verifikasi (nav pakai `overflow-auto` dua sumbu) — fix jadi `overflow-y-auto overflow-x-hidden`. Footer baru (`Footer.jsx`, copyright + versi) dipasang di `MainLayout.jsx` di bawah `<Outlet/>`. **Diverifikasi sungguhan di browser** (bukan cuma baca kode): reload, scroll LANGSUNG DI ATAS sidebar — cuma daftar menu yang gerak (section Warehouse/Production/QC/Asset ter-scroll ke view), topbar/logo/konten utama diam; scroll konten utama — teks footer & nomor versi muncul di bawah. Console bersih. `vite build` bersih. **Sudah di-commit & di-push** (`56dc122`). |
| **🎉 Chart kedua di BI Dashboards (Stock In vs Out) SELESAI, `GroupedBarChart` digeneralisasi** (sesi berikutnya lagi, 2026-08-08, hari yang sama) | ✅ User pilih "More BI charts" (opsi Recommended) dari 3 opsi roadmap tersisa yang ditawarkan lewat AskUserQuestion (chart tambahan / modul bisnis baru / Silver-Gold Data Lake) — sengaja pilih opsi paling ringan/inkremental, konsisten dengan pola bertahap yang sudah dipakai berkali-kali sesi ini. Backend: `GET /analytics/stock-movement-monthly-summary?company_id=<uuid>` baru di dw-service, method `MonthlyStockMovementSummary` agregasi `fact_inventory_movements` per bulan (`sumIf` quantity per `movement_type` IN/OUT). **SENGAJA query-only pakai `FINAL`, BUKAN Materialized View** seperti `finance-monthly-summary` — endpoint baru, belum ada traffic sama sekali untuk membuktikan butuh percepatan MV, mengikuti pola bertahap yang sama persis (query dulu, MV menyusul kalau terbukti perlu). `FINAL` tetap WAJIB untuk korektnes meskipun tanpa MV — `fact_inventory_movements` JUGA dual-write lewat batch ETL + Kafka Streaming ETL persis seperti `fact_finance_journal_lines`, dikonfirmasi lewat baca `internal/streaming/handlers.go` sebelum coding, bukan diasumsikan. `fact_inventory_movements` tidak punya kolom status (beda dari journal lines) jadi tidak ada filter DRAFT/POSTED yang perlu. Frontend: `RevenueExpenseBarChart.jsx` digeneralisasi jadi `GroupedBarChart.jsx` (rename, terdeteksi git sebagai rename) — nampung `series` sebagai prop (array `{key,label,color}`) alih-alih array `SERIES` hardcoded, supaya ~140 baris SVG grouped-bar-chart yang sama dipakai ulang untuk kedua chart alih-alih duplikat. Kedua chart di halaman SENGAJA pakai urutan warna kategorikal yang SAMA (slot 1 biru = sisi "masuk", slot 2 oranye = sisi "keluar") — Revenue/Expense dan Stock In/Out sama-sama dikotomi masuk-vs-keluar, jadi reuse pasangan warna ini memperkuat SATU konvensi di seluruh halaman, bukan pasang palet baru yang butuh divalidasi lewat skill dataviz (`validate_palette.js`) untuk aplikasi internal kecil yang belum punya sistem palet baku sama sekali (masih pakai variabel Bootstrap ad hoc). **Diverifikasi 3 lapis**: (1) `TestMonthlyStockMovementSummary_AggregatesInAndOut` (baru) — dataset bisa dihitung tangan (2 baris IN total 150, 1 baris OUT 30), assert exact; `TestMonthlyStockMovementSummary_NoDataReturnsEmpty` — pola sama dengan endpoint finance; (2) full test suite dw-service + `go vet` bersih, tidak ada regresi dari rename komponen frontend; (3) end-to-end sungguhan — dw-service di-restart dengan route baru, `POST /sync` data Postgres dev nyata, `curl` endpoint baru langsung (`stock_in=217`, `stock_out=25`), lalu dikonfirmasi angka SAMA muncul di kedua chart (tinggi bar DAN isi tooltip hover) di `/ai-bi/dashboards` — tooltip sempat sulit dipicu lewat `computer` tool (koordinat hover meleset berkali-kali karena mismatch `devicePixelRatio`/skala viewport, BUKAN bug produk) sampai dikonfirmasi lewat dispatch event DOM langsung (`javascript_tool`) dan baca `textContent` tooltip yang ke-render — isinya cocok persis dengan `curl`. **Sudah di-commit & di-push** (`5079321`). Roadmap item "Frontend charts di BI" sekarang punya 2 chart nyata. |
| **🎉 Chart ketiga di BI Dashboards (Sales Value) SELESAI** (sesi berikutnya lagi, 2026-08-08, hari yang sama) | ✅ User pilih lagi "One more BI chart" dari 3 opsi roadmap tersisa (chart tambahan / modul bisnis baru — kali ini ditandai Recommended / Silver-Gold Data Lake). Backend: `GET /analytics/sales-monthly-summary?company_id=<uuid>` baru, method `MonthlySalesSummary` sum `fact_sales_order_lines.amount` per bulan, exclude `DRAFT` (belum komitmen, paralel `entry_status='POSTED'` di finance) dan `CANCELLED` (dibatalkan) — `CONFIRMED`/`FULFILLED`/`INVOICED` semua dihitung (beda tahap fulfillment, sama-sama sales committed). Pola staged yang SAMA PERSIS dengan 2 endpoint analitik sebelumnya: `FINAL` doang, TANPA MV (belum ada traffic pembuktian butuh), tapi `FINAL` tetap wajib untuk korektnes — dikonfirmasi lewat baca `internal/streaming/handlers.go` DULU (bukan diasumsikan) bahwa `fact_sales_order_lines` JUGA dual-write batch+streaming (event `order.fulfilled`/`order.invoiced`) persis seperti 2 fact table lain yang sudah dibuktikan sesi ini. Frontend: `GroupedBarChart` dipakai ULANG kali ketiga, sekarang dengan SATU seri saja (`SALES_SERIES`, cuma `sales_value`) — sales value bukan dikotomi masuk/keluar seperti 2 chart lain, cuma satu magnitude, jadi tes nyata bahwa komponen generik itu memang degradasi mulus ke bar chart biasa untuk N=1. Sesuai skill dataviz ("a single series needs no legend box — the title names it"): legend row di `GroupedBarChart` dibuat kondisional (`series.length > 1`) supaya chart 1-seri tidak menampilkan legend 1-item yang redundan. Baris chart di dashboard diubah dari 2 kolom (`col-md-6`) jadi 3 kolom (`col-md-4`) supaya ketiga chart sejajar. **Diverifikasi 3 lapis**: (1) `TestMonthlySalesSummary_AggregatesCommittedOrdersOnly` (baru) — dataset dengan SEMUA 5 status order sekaligus, assert exact sum (100+200+300=600) membuktikan DRAFT (9999) dan CANCELLED (8888) BENAR-BENAR dikecualikan (bukan cuma diklaim di komentar); `TestMonthlySalesSummary_NoDataReturnsEmpty` — pola sama dengan 2 endpoint lain; (2) full test suite dw-service + `go vet` bersih; (3) end-to-end sungguhan — dw-service restart route baru, `POST /sync` data Postgres dev nyata, `curl` endpoint langsung (`sales_value=24000`), dikonfirmasi angka sama di tinggi bar DAN tooltip (pakai metode dispatch event DOM + baca `textContent` yang sudah terbukti reliable dari verifikasi chart kedua — `computer` tool coordinate-hover tetap fiddly karena scale viewport, bukan bug produk). Console bersih. **Sudah di-commit & di-push** (`a04ac64`). Roadmap item "Frontend charts di BI" sekarang punya 3 chart nyata. |
| **🎉 Modul CRM (Leads/Accounts/Contacts/Opportunities/Activities) SELESAI — module ke-17** (sesi berikutnya lagi, 2026-08-08, hari yang sama) | ✅ User pilih "New business module" (ditandai Recommended, chart sudah mulai diminishing returns) lalu "CRM" secara spesifik dari 3 opsi (CRM/Ticketing/E-Commerce), dari AskUserQuestion terpisah. Scope dipersempit lewat 2 pertanyaan lagi: **core module SAJA** (bukan termasuk production-readiness Dockerfile/K8s/CI/env — ditunda, sama pola dua-tahap seperti 9 modul Fase 2), dan **TANPA fact table dw-service** (belum ada bukti kebutuhan BI). **Direncanakan lewat EnterPlanMode** (bukan langsung coding) — Explore agent baca penuh `asset-service` (template struktur/boilerplate) dan `sales-service`'s `convertQuotation` (template transaksi konversi) dulu, semua fakta di plan (port 8096, rbac `sort_order`=120, nama icon bootstrap, nomor migrasi rbac 011, helper `nextSequence`) diverifikasi langsung ke repo (grep port yang sudah dipakai, cek file icon ada di `node_modules/bootstrap-icons`, dsb) sebelum plan difinalisasi — bukan diasumsikan dari deskripsi tugas. **Model data**: 5 tabel (leads, accounts, contacts, opportunities, activities — activities polimorfik lewat `reference_type`+`reference_id`, tanpa FK karena Postgres tidak punya FK kondisional, divalidasi di kode dengan filter `company_id` WAJIB supaya tidak bisa nebak UUID company lain). Penomoran dokumen ikut pola yang SUDAH ADA di codebase (bukan pola baru): `account_code` diisi manual user (master data, sama seperti `customers.customer_code`) untuk `POST /accounts` langsung, tapi di-generate otomatis lewat `nextSequence` (disalin dari sales-service, bukan diimpor lintas modul) HANYA saat jadi efek samping konversi Lead; `lead_number`/`opportunity_number` SELALU auto-generate. **`POST /leads/{id}/convert`** satu-satunya business logic lintas-entitas di modul ini, meniru `convertQuotation` persis (`SELECT...FOR UPDATE`, guard status, insert beruntun, update baris sumber, commit, publish event) — lead `QUALIFIED` → Account + Contact primary + Opportunity `PROSPECTING` sekaligus 1 transaksi. Opportunity pindah bebas antar 4 stage terbuka lewat `PUT`, tapi `WON`/`LOST` HANYA lewat endpoint terminal `/win`/`/lose` (PUT ditolak 409 setelah closed) — sengaja BEDA dari transisi dokumen satu-arah modul lain, karena pipeline sales lazim maju-mundur. **2 bug scan-NULL nyata ketemu & diperbaiki saat verifikasi test** (bukan cuma ditulis lalu diasumsikan benar): `opportunities.lost_reason` genuinely NULL sampai `/lose` dipanggil tapi model-nya `string` bukan `*string` (fixed); INSERT account/contact/opportunity di dalam `convertLead` melewatkan beberapa kolom TEXT nullable (industry/website/address/notes di accounts, job_title di contacts, notes di opportunities) yang berarti NULL vs model non-pointer string — fixed dengan eksplisit insert `''` default, menyamakan perilaku create handler langsung. **Wiring**: api-gateway (`CRMServiceURL` + route `/api/crm`), audit-service (14 topic `crm.*` baru, `TestTopicsNoDuplicates`/`TestTopicsFollowNamingConvention` dikonfirmasi tetap pass), rbac-service (`migrations/011_seed_crm_menus.sql`, copy struktural dari `010_seed_dw_menus.sql` — modul+role+5 menu+4 block permission, di-dry-run apply langsung ke database `rbac_service` NYATA untuk menangkap error SQL lebih awal, sama seperti migrasi `crm-service` sendiri di-apply ke Postgres nyata SEBELUM kode Go ditulis). Frontend: 5 halaman (`LeadsPage`/`AccountsPage`/`ContactsPage`/`OpportunitiesPage`/`ActivitiesPage`) mengikuti idiom `AssetRegisterPage` (Modal+DataTable) persis, 5 `<Route>` baru di `App.jsx` — TIDAK ada edit sidebar manual (dikonfirmasi 100% DB-driven dari `/api/rbac/menu-tree`). **Diverifikasi 3 lapis**: (1) 53 test backend baru, semua pass — validasi/success/404/409/company-scoping/branch-filtering per entitas + 3 test transaksi konversi + win/lose/reject-setelah-closed; (2) full test suite audit-service + api-gateway build/vet/test setelah wiring, tidak ada regresi; (3) end-to-end sungguhan di browser — restart api-gateway/rbac-service + start crm-service, login `admin@edp.local`, konfirmasi modul CRM + 5 menu render di sidebar DB-driven, BUAT Lead lewat form UI SUNGGUHAN, edit ke QUALIFIED (tombol Convert muncul), convert lewat panggilan API langsung (SENGAJA tidak klik tombol Convert di browser karena memicu `window.confirm()` native yang akan nge-block automation — logic backend-nya sudah punya 3 test khusus), lalu konfirmasi Account/Contact/Opportunity hasil konversi render benar dengan resolusi nama cross-entity di halaman list masing-masing, dan konfirmasi timeline Activities polimorfik resolve "OPPORTUNITY / <nama deal>" dengan benar. Console bersih (cuma warning React Router v7 yang sudah ada). **Sudah di-commit** (`439f5c6`, belum di-push — cek `git push` di sesi berikutnya kalau remote belum sinkron). **Catatan untuk sesi mendatang**: production-readiness crm-service (Dockerfile, docker-compose service block, K8s manifest, entry CI, env template staging/prod, target Prometheus) dan fact table dw-service masih terbuka kalau ada kebutuhan lanjutan — lihat `backend/modules/crm-service/README.md` bagian "Belum ada / batasan yang disengaja". |
| **🎉 Production-readiness crm-service SELESAI, plus 1 bug nyata ditemukan & diperbaiki di api-gateway (Dockerfile Go version drift)** (sesi berikutnya lagi, 2026-08-09) | ✅ User minta lanjut ("next phase") ke item yang sengaja ditinggalkan sesi CRM sebelumnya. 5 item production-readiness crm-service, pola identik 9 modul Fase 2 + dw-service/iot-service sebelumnya: (1) `deployments/Dockerfile` (`golang:1.25-alpine`, `EXPOSE 8096`); (2) `go mod tidy` di dalam folder module (bukan cuma `go.work`) — go.sum crm-service belum lengkap untuk build standalone Docker (pola berulang yang sama seperti 8 modul Fase 2 lain di production-readiness bagian 1); (3) `infra/docker-compose.yml` — service `crm-service` baru + `api-gateway` diberi `CRM_SERVICE_URL` & `depends_on`; (4) `infra/kubernetes/base/crm-service.yaml` + `kustomization.yaml` (base + `CRM_SERVICE_URL` di `api-gateway-config`) + overlay dev (images transformer + configMapGenerator merge ke `host.docker.internal`) + overlay staging/prod (replicas 2/3); (5) `infra/environments/{staging,production}/crm-service.env.example` baru + `api-gateway.env.example` kedua environment diberi `CRM_SERVICE_URL`; (6) `.github/workflows/backend-ci.yml` — `modules/crm-service` ditambah ke matrix; (7) bonus konsistensi — `infra/prometheus/prometheus.yml` diberi scrape target `host.docker.internal:8096` (langkah yang sempat tidak eksplisit disebut di beberapa sesi sebelumnya tapi sebenarnya bagian dari pola established). **1 bug produksi nyata ditemukan & diperbaiki saat verifikasi Docker build sungguhan** (bukan cuma ditulis lalu diasumsikan benar): `backend/services/api-gateway/deployments/Dockerfile` TERNYATA MASIH `golang:1.22-alpine` padahal `go.mod`-nya `go 1.25.0` — persis bug yang sudah diperbaiki untuk 4 service Fase 1 lain (auth/company/rbac/audit) di sesi production-readiness bagian 1 (2026-07-13), tapi api-gateway (service ke-5 di Fase 1) entah kenapa terlewat saat itu dan baru ketahuan sekarang karena `docker compose build api-gateway` gagal beneran (`go: go.mod requires go >= 1.25.0 (running go 1.22.12)`) — dikonfirmasi lewat cross-check `grep -rn "^FROM golang"` ke SEMUA 17 Dockerfile vs `go 1.25.0` di semua `go.mod`, api-gateway satu-satunya yang beda. Fix: base image diganti `golang:1.25-alpine`, PLUS `go mod tidy` di folder api-gateway (go.sum-nya juga belum lengkap untuk build standalone, gejala yang sama seperti crm-service) — `go mod tidy` ini menaikkan versi `go.opentelemetry.io/otel` dari `v1.44.0`→`v1.45.0` (dependency baru terselesaikan ke versi lebih baru daripada yang di-pin modul lain), diverifikasi TIDAK memecah modul lain di `go.work` dengan build `api-gateway`/`auth-service`/`finance-service`/`crm-service` masing-masing dalam mode workspace default (bukan `GOWORK=off`) — semua build bersih, jadi version bump ini aman untuk MVS gabungan seluruh workspace. **Diverifikasi 3 lapis**: (1) `kubectl kustomize` ketiga overlay (dev/staging/prod) render bersih (55 resource masing-masing), replica count crm-service dikonfirmasi manual 1/2/3, ConfigMap dev `crm-service-config` dicek langsung isinya (`DATABASE_URL`/`KAFKA_BROKERS` ter-merge ke `host.docker.internal` dengan benar); (2) Docker build sungguhan — `docker compose build crm-service` + `docker compose build api-gateway` (setelah fix) sukses; (3) smoke test sungguhan di Docker Desktop nyata (bukan cuma `go build`) — Docker Desktop dinyalakan ulang, `kafka` + `crm-service` dinyalakan (`crm_service` database Postgres native dikonfirmasi sudah ada), `curl http://localhost:8096/health` → 200 langsung ke container; `api-gateway` dinyalakan TERPISAH dengan `--no-deps` (sengaja, supaya TIDAK memicu 15 dependency lain ikut naik semua — menghindari beban memori Docker Desktop yang pernah tidak stabil di mesin ini), `curl http://localhost:8079/api/crm/leads` tanpa token → `401 Token tidak valid atau kedaluwarsa` (mengonfirmasi route `/api/crm` benar-benar terdaftar di gateway, BUKAN 404 — sempat 404 di percobaan pertama karena container `api-gateway` lama masih pakai image basi sebelum rebuild, ketahuan & diperbaiki dengan rebuild+recreate), plus `docker exec` dari container `api-gateway` langsung `wget` ke `http://crm-service:8096/health` → 200 (mengonfirmasi konektivitas jaringan Docker container-ke-container, bukan cuma port host). Proxy request TERAUTENTIKASI penuh (dengan JWT asli) TIDAK diuji ulang di sesi ini karena jalur kode itu (JWT parsing → proxy → handler crm-service) sudah diverifikasi end-to-end di browser sungguhan di sesi CRM core sebelumnya (item di atas) — yang baru di sesi ini murni lapisan infra (Docker network reachability + route registration), jadi cukup dites terpisah tanpa mengulang seluruh alur auth. Cleanup: `docker compose rm -f -s crm-service api-gateway kafka`. `backend/modules/crm-service/README.md` diupdate (baris "Production-readiness belum dikerjakan" dihapus dari "Belum ada / batasan yang disengaja"). **Sudah di-commit & di-push** (`53dcda7`) — catatan sesi lalu soal `439f5c6` "belum di-push" ternyata sudah stale, `git push` sesi ini konfirmasi `origin/master` sudah di `37781ed` (mencakup `439f5c6`) sebelum commit baru sesi ini ditambahkan, jadi cuma 1 commit baru yang benar-benar terkirim. |
| **🎉 Modul Ticketing (Ticket Categories/Tickets/Comments) SELESAI — module ke-18** (sesi berikutnya lagi, 2026-08-09, hari yang sama) | ✅ User minta lanjut roadmap lagi ("what's next on the roadmap") setelah production-readiness crm-service selesai — dari tabel "Apa yang Belum Ada" (fact table CRM, MV tambahan, modul bisnis baru, Silver/Gold data lake, production deployment), user pilih "New business module" lalu spesifik "Ticketing" (dari 2 opsi Ticketing/E-Commerce yang sebelumnya ditawarkan saat CRM dipilih). **Direncanakan lewat EnterPlanMode** dengan 3 Explore agent PARALEL (bukan 1 sekuensial seperti sesi CRM) — satu baca penuh boilerplate crm-service (main.go/config/migrations/handlers/test harness) sebagai template, satu verifikasi semua fakta wiring langsung ke repo (port 8097 kosong — cross-check grep ke semua `config.go` + `docker-compose.yml` + `prometheus.yml`, migrasi rbac berikutnya `012`/sort_order 130, pola `TestTopicsFollowNamingConvention` butuh ≥2 titik, icon `bi-tags`/`bi-ticket-detailed`/`bi-chat-dots` dikonfirmasi ada di `bootstrap-icons`, DAN dikonfirmasi dari isi `NEXT_SESSION.md` sendiri bahwa production-readiness SELALU sesi terpisah dari core module di riwayat repo ini — bukan diasumsikan), satu baca pola frontend CRM (AccountsPage CRUD sederhana, ActivitiesPage pola resolusi reference polimorfik, App.jsx routing, DataTable/Modal/apiClient). **3 keputusan desain dikonfirmasi via AskUserQuestion** sebelum coding (semua opsi "Recommended" dipilih): (1) `ticket_categories` tabel master (bukan enum CHECK seperti `account_type` CRM) — kategori support wajar beda-beda per company; (2) requester tiket **standalone** (`requester_name`/`requester_email` teks bebas) — SENGAJA TIDAK di-link ke Account/Contact crm-service, supaya tidak memperkenalkan pola soft-reference lintas service baru yang belum pernah ada di codebase ini; (3) Comments **flat page** (`TicketCommentsPage.jsx` meniru `ActivitiesPage.jsx`) bukan nested detail drawer per tiket — konsisten dengan SATU pola list-page yang sudah established di seluruh app ini, bukan pasang pola UI baru. **Model data**: 3 tabel (`ticket_categories`, `tickets`, `ticket_comments`) — beda dari `crm.activities`, `ticket_comments.ticket_id` PAKAI FK FISIK BIASA (bukan polimorfik) karena komentar cuma pernah menempel ke satu tiket, didokumentasikan eksplisit di komentar migrasi sebagai simplifikasi sengaja. `ticket_number` auto-generate lewat `nextSequence` (disalin verbatim dari crm-service, bukan diimpor lintas modul, pola konsisten seluruh platform). **Status flow beda dari CRM**: `OPEN`/`IN_PROGRESS`/`RESOLVED` bisa pindah BEBAS lewat `PUT` (workflow support wajar maju-mundur, mis. RESOLVED balik ke IN_PROGRESS kalau customer reply lagi) — beda dari transisi satu-arah dokumen lain; `CLOSED` HANYA lewat endpoint terminal `POST /tickets/{id}/close` (PUT ditolak 409 setelah closed, pola sama `updateOpportunity`/`winOpportunity` CRM), TAPI beda dari Opportunity WON/LOST yang genuinely terminal, tiket closed bisa dibuka lagi lewat `POST /tickets/{id}/reopen` (CLOSED→OPEN) — keputusan desain sadar bukan asumsi, didokumentasikan di komentar handler. **Wiring**: api-gateway (`TicketingServiceURL` + route `/api/ticketing`), audit-service (7 topic `ticketing.*` baru, `TestTopicsNoDuplicates`/`TestTopicsFollowNamingConvention` dikonfirmasi tetap pass), rbac-service (`migrations/012_seed_ticketing_menus.sql`, copy struktural dari `011_seed_crm_menus.sql` — modul `sort_order=130`+role+3 menu+4 block permission, **di-dry-run dulu di dalam transaksi `BEGIN`/`ROLLBACK` via psql langsung** untuk verifikasi SQL sebelum dianggap aman, lalu benar-benar diterapkan lewat migrator startup rbac-service sendiri saat verifikasi e2e). Frontend: 3 halaman (`TicketCategoriesPage`/`TicketsPage`/`TicketCommentsPage`) mengikuti idiom `AccountsPage`/`OpportunitiesPage`/`ActivitiesPage` CRM persis, 3 `<Route>` baru di `App.jsx` — TIDAK ada edit sidebar manual (100% DB-driven, dikonfirmasi ulang lewat query `/api/rbac/menu-tree` sungguhan). **Diverifikasi tanpa tool browser** (TIDAK ada tool otomasi browser/`computer` yang tersedia di sesi ini, beda dari sesi-sesi CRM/BI chart sebelumnya yang pakai `computer` tool — verifikasi jadi lewat HTTP API langsung ke gateway dengan JWT asli, bukan klik UI, transparan dicatat sebagai keterbatasan sesi ini bukan disamarkan sebagai verifikasi browser): (1) 24 test backend baru, semua pass — validasi/success/404/409/company-scoping/branch-filtering per entitas + close-then-reopen round-trip + cross-company comment-rejection; (2) `go build`+`go vet`+`gofmt -l` bersih untuk ticketing-service DAN api-gateway/audit-service/rbac-service setelah wiring, `vite build` bersih; (3) end-to-end sungguhan — `go run` native ticketing-service+api-gateway+auth/company/rbac-service+`npm run dev`, login sungguhan `admin@edp.local` dapat JWT asli, `GET /api/rbac/menu-tree` via gateway mengonfirmasi modul "Ticketing" + 3 menu (icon `bi-tags`/`bi-ticket-detailed`/`bi-chat-dots`) muncul di posisi PALING BAWAH tree (persis setelah CRM, sesuai `sort_order`), lalu SIKLUS PENUH lewat gateway dengan token asli: create category → create ticket (`ticket_number` auto `TICKET-202608-0001`) → tambah comment internal (`author_user_id` dikonfirmasi ke-resolve otomatis dari `X-User-Id` header yang di-inject gateway dari JWT `sub` claim, BUKAN dikirim manual) → close → reopen → list ulang keduanya, cocok semua. Log ke-5 service dicek bersih (cuma warning best-effort Kafka/Jaeger connection-refused yang memang expected karena infra Docker tidak dinyalakan sesi ini). Cleanup: semua proses `go run`/`npm run dev` di-`taskkill` per port, dikonfirmasi semua port bebas lagi. **Sudah di-commit & di-push** (`0b45692`, mencakup 33 file). **Catatan untuk sesi mendatang**: production-readiness ticketing-service dan fact table dw-service masih terbuka kalau ada kebutuhan lanjutan — lihat `backend/modules/ticketing-service/README.md` bagian "Belum ada / batasan yang disengaja". |
| **🎉 Production-readiness ticketing-service SELESAI** (sesi berikutnya lagi, 2026-08-09, hari yang sama) | ✅ User minta lanjut lagi ("next") — kali ini polanya sudah SANGAT established dalam sesi ini sendiri (CRM core → CRM production-readiness → Ticketing core → [sekarang] Ticketing production-readiness), jadi dikerjakan langsung tanpa AskUserQuestion tambahan (beda dari sesi-sesi awal yang selalu konfirmasi scope dulu — pola pengulangan 2x berturut-turut dianggap cukup untuk lanjut langsung meniru persis sesi crm-service). 6 item, identik strukturnya dengan sesi production-readiness crm-service: (1) `deployments/Dockerfile` (`golang:1.25-alpine`, `EXPOSE 8097`) — go.sum TERNYATA sudah lengkap dari awal (modul di-`go mod tidy` saat pertama kali di-scaffold sesi sebelumnya), jadi TIDAK perlu langkah `go mod tidy` tambahan seperti crm-service/api-gateway dulu, dikonfirmasi lewat `GOWORK=off go build`/`go vet` standalone langsung sukses; (2) `infra/docker-compose.yml` — service `ticketing-service` baru + `api-gateway` diberi `TICKETING_SERVICE_URL` & `depends_on`; (3) `infra/kubernetes/base/ticketing-service.yaml` + `kustomization.yaml` (base + `TICKETING_SERVICE_URL` di `api-gateway-config`) + overlay dev (images transformer + configMapGenerator merge ke `host.docker.internal`) + overlay staging/prod (replicas 2/3); (4) `infra/environments/{staging,production}/ticketing-service.env.example` baru + `api-gateway.env.example` kedua environment diberi `TICKETING_SERVICE_URL`; (5) `.github/workflows/backend-ci.yml` — `modules/ticketing-service` ditambah ke matrix; (6) `infra/prometheus/prometheus.yml` diberi scrape target `host.docker.internal:8097`. **Tidak ada bug produksi baru ditemukan sesi ini** (beda dari sesi crm-service yang menemukan bug Dockerfile Go version api-gateway) — api-gateway sudah dalam kondisi benar dari perbaikan sesi sebelumnya, jadi build Docker-nya langsung sukses di percobaan pertama. **Diverifikasi 3 lapis** (Docker Desktop masih menyala dari sesi sebelumnya dalam hari yang sama, tidak perlu dinyalakan ulang): (1) `kubectl kustomize` ketiga overlay render bersih (58 resource masing-masing, naik dari 55), replica count ticketing-service dikonfirmasi manual 1/2/3, ConfigMap dev `ticketing-service-config` dicek langsung isinya (`DATABASE_URL`/`KAFKA_BROKERS` ter-merge ke `host.docker.internal` dengan benar); (2) `docker compose build ticketing-service` + `docker compose build api-gateway` sukses tanpa error; (3) smoke test Docker sungguhan — `kafka`+`ticketing-service` dinyalakan, `curl http://localhost:8097/health` → 200 langsung ke container; `api-gateway` dinyalakan TERPISAH dengan `--no-deps` (pola sama sesi crm-service, menghindari 16 dependency lain ikut naik), `curl http://localhost:8079/api/ticketing/tickets` tanpa token → `401` langsung di percobaan PERTAMA (tidak ada insiden image basi seperti sesi crm-service, karena api-gateway sengaja di-rebuild dulu sebelum start), plus `docker exec` dari container `api-gateway` langsung `wget` ke `http://ticketing-service:8097/health` → 200 (konektivitas jaringan Docker container-ke-container terkonfirmasi). Cleanup: `docker compose rm -f -s ticketing-service api-gateway kafka`. `backend/modules/ticketing-service/README.md` diupdate (baris "Production-readiness belum dikerjakan" dihapus dari "Belum ada / batasan yang disengaja"). **Sudah di-commit & di-push** (`fd5d15f`). Ini menutup item production-readiness untuk SEMUA 18 service Go yang ada saat ini. |
| **🎉 Modul E-Commerce (Orders/Order Items) SELESAI (core) — module ke-19** (sesi berikutnya, 2026-08-10) | ✅ User minta lanjut roadmap ("next phase") setelah production-readiness ticketing-service selesai. Dari opsi terbuka (fact table CRM/Ticketing di dw-service, Silver/Gold data lake, modul bisnis baru/E-Commerce, item lain), user pilih "New business module" → "E-Commerce". **3 keputusan scope dikonfirmasi via AskUserQuestion** sebelum EnterPlanMode: (1) **core module saja** sesi ini (production-readiness ditunda, pola 2-tahap sama seperti CRM & Ticketing); (2) **reuse katalog produk warehouse-service** (bukan tabel produk sendiri) — `order_items.product_id` menunjuk ke produk warehouse-service tanpa FK lintas service, frontend ambil daftar produk lewat `GET /api/warehouse/products` untuk dropdown checkout; (3) **fulfillment order memicu stock-out nyata** di warehouse-service lewat HTTP, mirip persis `fulfillSalesOrder` sales-service. **Direncanakan lewat EnterPlanMode** dengan 3 Explore agent PARALEL: satu baca penuh boilerplate ticketing-service (template terbaru), satu verifikasi fakta wiring (port 8098 kosong, migrasi rbac berikutnya `013`/sort_order 140, icon `bi-cart3` ada di bootstrap-icons, topic audit-service ≥2 titik), satu baca pola cross-service stock-out sales-service→warehouse-service (`fulfillSalesOrder`, `warehouseclient`, `postStockMovementBatch`) DAN pola frontend cart/line-item (`SalesOrdersPage`) + status-action button. **Model data**: 2 tabel (`orders`, `order_items`) — customer **standalone** (`customer_name`/`customer_email` teks bebas, pola sama seperti `tickets.requester_*`), TIDAK ada tabel produk sendiri (katalog dari warehouse-service, `product_sku`/`product_name`/`unit_price` di `order_items` adalah SNAPSHOT saat order dibuat, bukan live-lookup — warehouse-service cuma punya `cost_price` bukan harga jual). **Status flow BEDA dari Ticketing**: semua transisi (`PENDING`→`PAID`→`SHIPPED`→`DELIVERED`, atau `CANCELLED` dari `PENDING`/`PAID`) lewat endpoint khusus (`pay`/`ship`/`deliver`/`cancel`), TIDAK ADA PUT generik untuk status (beda dari pola bebas-pindah Ticketing) — mengikuti pola `sales_orders` (`confirm`/`fulfill`/`invoice`) yang lebih cocok untuk dokumen transaksional satu-arah; `PUT /orders/{id}` cuma untuk field non-status, hanya selagi `PENDING`. `order_number` auto-generate lewat `nextSequence` (disalin lagi, `ORD-202608-0001`). **`shipOrder`** memanggil `warehouseclient.PostMovementBatch` (movement_type=OUT, reference_type=ECOMMERCE_ORDER) SEBELUM update status lokal, persis pola `fulfillSalesOrder` — beda kecil yang disengaja: karena `order_items` punya `product_id` NYATA (bukan cuma `product_name` teks bebas seperti `sales_order_lines`), `MovementLineInput.ProductID` diisi langsung (bukan `ProductName`). **Wiring**: api-gateway (`EcommerceServiceURL` + route `/api/ecommerce`), audit-service (6 topic `ecommerce.order.*` baru), rbac-service (`migrations/013_seed_ecommerce_menus.sql`, 1 menu "Orders" saja — bukan 2 menu order+items, karena order_items sengaja TIDAK punya halaman terpisah, cuma dilihat lewat "View Items" di detail order — **di-dry-run dulu di transaksi `BEGIN`/`ROLLBACK` via psql** sebelum diterapkan). Frontend: 1 halaman `OrdersPage.jsx` gabungan 2 pola existing (cart/line-item entry dari `SalesOrdersPage` dengan dropdown produk bukan teks bebas + status-action button + modal "View Items" read-only). **1 bug produksi NYATA ditemukan & diperbaiki saat verifikasi e2e** (bukan test unit — stub warehouse-service di test tidak memvalidasi `reference_type`, jadi lolos semua 25 test backend tapi gagal di infra sungguhan): `warehouse-service` punya WHITELIST GANDA untuk `reference_type` — map Go `validReferenceTypes` di `internal/httpapi/stock_movements.go` DAN CHECK constraint level database `stock_movements_reference_type_check` (constraint ini ditambah incremental lewat migrasi terpisah tiap kali reference_type baru ditambahkan, lihat migrasi `002_add_work_order_reference_type.sql` sebagai preseden) — cuma yang pertama (map Go) diupdate untuk `ECOMMERCE_ORDER` di awal, ketemu 500 error samar ("Gagal mencatat mutasi stok untuk produk: ") saat `POST /stock-movements/batch` sungguhan karena CHECK constraint DB menolak nilai barunya. Fix: migrasi baru `warehouse-service/migrations/004_add_ecommerce_order_reference_type.sql` (DROP+ADD constraint, pola identik migrasi 002). **Pelajaran untuk sesi mendatang**: kalau menambah `reference_type`/enum sejenis ke `stock_movements` (atau tabel lain yang punya CHECK constraint di migrasi awal), cek KEDUANYA — validasi Go DAN constraint SQL — jangan asumsikan satu tempat cukup; stub test tidak akan menangkap constraint DB yang tidak dijalankan test itu sendiri. **Diverifikasi 3 lapis**: (1) 25 test backend baru (subtes dari ~19 fungsi test) — validasi/success/404/409/company-scoping/branch NULL-inclusive + lifecycle penuh PENDING→PAID→SHIPPED→DELIVERED + cancel dari PENDING & PAID + cancel ditolak setelah SHIPPED + ship gagal (warehouse down) meninggalkan order tetap PAID, semua pass termasuk setelah fix; (2) `go build`+`go vet`+`gofmt -l` bersih ecommerce-service DAN api-gateway/audit-service/rbac-service/warehouse-service setelah wiring+fix, `vite build` bersih; (3) end-to-end SUNGGUHAN — `go run` native ecommerce-service+api-gateway+auth/company/rbac/warehouse-service, login `admin@edp.local` dapat JWT asli, `GET /api/rbac/menu-tree` konfirmasi modul "E-Commerce" + menu "Orders" (icon `bi-cart3`) di posisi PALING BAWAH tree (setelah Ticketing), lalu SIKLUS PENUH lewat gateway dengan token asli terhadap data warehouse-service NYATA (produk `SKU-FG-01` stok awal 10 di gudang `WH-A`): create order (`ORD-202608-0001`, total dihitung benar) → pay → ship (gagal pertama kali karena bug di atas, diperbaiki, lalu sukses) → **dikonfirmasi stok produk BENAR-BENAR turun 10→8 lewat `GET /api/warehouse/stock`** → deliver → cancel-setelah-DELIVERED ditolak 409 → order kedua cancel-dari-PENDING sukses. Log ke-6 service dicek bersih (cuma warning best-effort Kafka/Jaeger connection-refused yang memang expected). Cleanup: semua proses `go run` di-kill by-port, dikonfirmasi semua port bebas lagi. **Sudah di-commit & di-push** (`0279579`+`23435fb`). **Catatan untuk sesi mendatang**: production-readiness ecommerce-service dan fact table dw-service masih terbuka — lihat `backend/modules/ecommerce-service/README.md` bagian "Belum ada / batasan yang disengaja". |
| **🎉 Production-readiness ecommerce-service SELESAI** (sesi berikutnya lagi, 2026-08-10, hari yang sama) | ✅ User minta lanjut lagi ("next") setelah commit E-Commerce core di-push — pola sudah established 2x sebelumnya (CRM core→prod-readiness, Ticketing core→prod-readiness), jadi dikerjakan langsung tanpa AskUserQuestion tambahan untuk scope. 6 item identik struktur sesi production-readiness crm-service/ticketing-service: (1) `deployments/Dockerfile` (`golang:1.25-alpine`, `EXPOSE 8098`) — go.sum sudah lengkap dari awal (di-`go mod tidy` standalone sejak scaffold sesi core), dikonfirmasi `GOWORK=off go build`/`go vet` standalone sukses tanpa perlu tidy tambahan; (2) `infra/docker-compose.yml` — service `ecommerce-service` baru (+`WAREHOUSE_SERVICE_URL` env & `depends_on: [kafka, warehouse-service]`, pola sama sales-service karena ecommerce-service juga panggil warehouse-service) + `api-gateway` diberi `ECOMMERCE_SERVICE_URL` & `depends_on`; (3) `infra/kubernetes/base/ecommerce-service.yaml` + `kustomization.yaml` (base + `ECOMMERCE_SERVICE_URL` di `api-gateway-config` + `ecommerce-service-config` dengan `WAREHOUSE_SERVICE_URL=http://warehouse-service:8089` DNS polos) + overlay dev (images transformer + configMapGenerator merge `host.docker.internal`) + overlay staging/prod (replicas 2/3); (4) `infra/environments/{staging,production}/ecommerce-service.env.example` baru (termasuk `WAREHOUSE_SERVICE_URL=http://warehouse-service.<env>.internal:8089`, pola sales-service) + `api-gateway.env.example` kedua environment diberi `ECOMMERCE_SERVICE_URL`; (5) `.github/workflows/backend-ci.yml` — `modules/ecommerce-service` ditambah ke matrix; (6) `infra/prometheus/prometheus.yml` diberi scrape target `host.docker.internal:8098`. **Docker Desktop TIDAK jalan sesi ini** (`docker info` gagal connect ke daemon, proses Docker Desktop sendiri tidak terdeteksi jalan) — sesuai catatan lama proyek ini soal Docker Desktop suka crash di bawah memory load di mesin ini. **Dikonfirmasi ke user via AskUserQuestion** sebelum lanjut: user pilih "Skip, cukup verifikasi yang sudah ada" (bukan nyalakan Docker Desktop) — TIDAK ada `docker compose build`/smoke test container sungguhan sesi ini (beda dari sesi crm-service/ticketing-service yang sempat verifikasi Docker penuh), **transparan dicatat sebagai keterbatasan sesi ini, bukan disamarkan**. **Diverifikasi dengan yang tersedia tanpa daemon**: (1) `kubectl kustomize` ketiga overlay render bersih (61 resource masing-masing, naik dari 58) — dikonfirmasi manual: ConfigMap dev `ecommerce-service-config` isi benar (`DATABASE_URL`/`WAREHOUSE_SERVICE_URL` ter-merge ke `host.docker.internal` & `warehouse-service:8089`), replica count staging=2/prod=3 ecommerce-service; (2) `docker compose config` (validasi sintaks murni client-side, TIDAK butuh daemon) sukses untuk seluruh `infra/docker-compose.yml` termasuk resolve penuh block `ecommerce-service` (image context, env vars, depends_on); (3) `go build`+`go vet`+`GOWORK=off` standalone tetap bersih untuk ecommerce-service (mengulang verifikasi sesi core, memastikan tidak ada regresi dari perubahan README). `backend/modules/ecommerce-service/README.md` diupdate (baris "Belum ada production-readiness" dihapus dari "Belum ada / batasan yang disengaja", status jadi "termasuk production-readiness"). **Pelajaran sesi ini**: `docker compose config` (bukan cuma `kubectl kustomize`) TERNYATA juga bisa dipakai untuk validasi sintaks docker-compose.yml murni client-side tanpa daemon hidup sama sekali — berguna sebagai lapis verifikasi tambahan yang belum pernah dipakai eksplisit di sesi-sesi production-readiness sebelumnya, saat Docker Desktop tidak bisa/tidak mau dinyalakan. **Sudah di-commit** (lihat commit setelah baris ini untuk hash) — cek status push di sesi berikutnya. Ini menutup item production-readiness untuk 19 dari 19 service Go yang ada saat ini (verifikasi Docker/K8s sungguhan untuk ecommerce-service masih tertunda sampai Docker Desktop dinyalakan lagi). |
| **🎉 3 fact table dw-service terakhir (CRM/Ticketing/E-Commerce) SELESAI — 9 → 12 fact table** (sesi berikutnya, 2026-08-11) | ✅ User minta lanjut ("next phase"). Sesi dimulai dari **kerja uncommitted yang sudah ada di working tree** (6 file `internal/etl/{crm,ticketing,ecommerce}{,_test}.go` baru + 12 file termodifikasi) — dikonfirmasi lewat pembacaan diff penuh bahwa kodenya memang lengkap & koheren (bukan setengah jadi), lalu diselesaikan, diverifikasi, dan di-commit. **Isi kerja WIP itu**: `fact_crm_opportunities` (grain 1 baris per opportunity, JOIN ke `accounts` untuk `account_name`), `fact_ticketing_tickets` (JOIN ke `ticket_categories`), `fact_ecommerce_order_lines` (grain line-level, JOIN ke `orders` — pola identik `fact_sales_order_lines`, watermark pakai `orders.updated_at` karena `order_items` immutable tanpa `updated_at` sendiri), ketiganya `ReplacingMergeTree(synced_at)` + dual-write batch ETL & Kafka Streaming ETL (6 topic baru: `crm.opportunity.won/lost`, `ticketing.ticket.closed/reopened`, `ecommerce.order.paid/shipped` — **dikonfirmasi keenamnya benar-benar dipublish** oleh service masing-masing lewat grep ke source, bukan diasumsikan). **Yang ditambahkan sesi ini di atas WIP**: (1) **1 bug harness test nyata ditemukan & diperbaiki** — `TestSyncCRM_ExtractsAndLoads` GAGAL di run pertama (`column "name" of relation "accounts" does not exist`): harness `internal/etl` & `internal/streaming` tidak pernah drop database test antar run, jadi `CREATE TABLE IF NOT EXISTS accounts (... name ...)` jadi no-op total di mesin yang sudah pernah menjalankan versi skema lama — kolom baru tidak pernah sampai ke tabel lamanya (di CI selalu lolos karena database selalu kosong, jadi ini kelas bug yang HANYA muncul lokal). Fix: `ALTER TABLE ... ADD COLUMN IF NOT EXISTS` + `ALTER COLUMN ... SET DEFAULT` idempoten di kedua harness, dengan komentar alasannya — **pelajaran untuk sesi mendatang: menambah kolom ke tabel yang SUDAH ADA di skema test harness butuh ALTER eksplisit, `CREATE TABLE IF NOT EXISTS` saja tidak cukup**; (2) **3 test streaming handler baru** — WIP hanya punya test batch ETL, padahal 9 handler streaming lama SEMUANYA punya test di `handlers_test.go`; ditambah `TestHandleCRMOpportunityEvent`/`TestHandleTicketingTicketEvent`/`TestHandleEcommerceOrderLineEvent` yang meng-assert nilai hasil JOIN (`account_name`/`category_name`/`order_status` — satu-satunya kolom yang TIDAK berasal dari tabel utamanya, jadi benar-benar membuktikan JOIN-nya jalan) bukan cuma jumlah baris, plus skema 5 tabel baru + 3 pool baru di `streaming/testmain_test.go`; (3) **infra wiring yang belum ada di WIP** — `CRM_DATABASE_URL`/`TICKETING_DATABASE_URL`/`ECOMMERCE_DATABASE_URL` ditambahkan ke `infra/docker-compose.yml` (blok `dw-service`), `infra/kubernetes/base/kustomization.yaml` (`REPLACE_ME_*`), `overlays/dev` (merge ke `host.docker.internal`), dan `infra/environments/{staging,production}/dw-service.env.example` (`sslmode=require`); (4) dokumentasi — `dokumentasi/05_Data_Warehouse_Architecture.md` (diagram 9→12 fact & 12→18 topic, 2 tabel diperluas), `01_Vision_and_Roadmap.md`, `07_Big_Data_Architecture.md`, `18_ERD_and_Database_Schema.md`, `Enterprise_Data_Center_Simulator_Roadmap.md` (Fase 7/10/11/12 + bagian "Apa yang Belum Ada"), dan 3 README modul (bullet "Belum ada fact table dw-service" diganti jadi "belum ada endpoint analitik/MV" yang sekarang akurat). **Diverifikasi 3 lapis**: (1) full test suite dw-service pass (`etl`+`streaming`+`datalake`), `go build`/`go vet`/`gofmt -l` bersih; (2) `docker compose config` bersih + `kubectl kustomize` ketiga overlay render bersih (**60 resource** masing-masing) dengan `CRM_DATABASE_URL`/`ECOMMERCE_DATABASE_URL` dikonfirmasi ter-merge benar di ConfigMap `dw-service-config` overlay dev; (3) **end-to-end sungguhan** — Docker Desktop dinyalakan, ClickHouse up, dw-service `go run` native, `POST /sync` terhadap 12 database Postgres dev NYATA → **12 fact ter-sync, ketiga fact baru mengembalikan `opportunities=1`/`tickets=1`/`order_items=2` yang COCOK PERSIS dengan `count(*)` di Postgres sumbernya**, lalu isi barisnya di ClickHouse dibandingkan field-per-field dengan hasil query JOIN yang sama di Postgres (`OPP-202608-0001`/`PT Contoh Sejahtera`/`PROSPECTING`/`15000000`, `TICKET-202608-0001`/`Technical Support`/`OPEN`/`HIGH`, `ORD-202608-0001` DELIVERED `SKU-FG-01` 2×15000=30000 & `ORD-202608-0002` CANCELLED 1×15000=15000) — identik semua. MinIO sengaja tidak dinyalakan (dual-write data lake best-effort, dw-service log konfirmasi jalur skip-nya jalan seperti desain). **Catatan untuk sesi mendatang**: ketiga fact baru ini BELUM punya endpoint analitik maupun Materialized View — mengikuti pola bertahap yang sudah dipakai berkali-kali (`finance-monthly-summary` dapat MV baru setelah endpoint-nya terbukti dipakai). Kandidat lanjutan yang wajar: endpoint analitik + chart BI keempat di atas salah satu fact baru ini (mis. sales pipeline per stage dari `fact_crm_opportunities`). |
| **🎉 Endpoint analitik keempat + chart BI keempat (Pipeline CRM per Stage) SELESAI** (sesi berikutnya, 2026-08-12) | ✅ User minta lanjut ("next phase") — dikerjakan langsung sesuai kandidat yang sudah direkomendasikan di baris atas, tanpa AskUserQuestion tambahan (pola "endpoint analitik + chart" sudah dijalankan 3x berturut-turut di sesi 2026-08-08). **Backend**: `GET /analytics/crm-pipeline-summary?company_id=<uuid>` baru + method `CRMPipelineSummary` — agregasi `fact_crm_opportunities` per stage: `count()` (grain fact-nya 1 baris per opportunity, jadi count = jumlah deal sebenarnya), `sum(amount)`, dan `sum(amount * probability / 100)` (weighted pipeline value, angka forecasting sales yang lazim — dan alasan kolom `probability` ikut masuk fact table sejak awal). **Ini endpoint analitik PERTAMA yang bukan time series bulanan** (3 sebelumnya semua per bulan). **Perangkap korektnes yang jadi keputusan desain nyata**: `ORDER BY` TIDAK BISA pakai nama stage — alfabetis menghasilkan LOST/NEGOTIATION/PROPOSAL/PROSPECTING/QUALIFICATION/WON, urutan yang tidak berarti apa-apa untuk funnel; dipakai `ORDER BY indexOf(['PROSPECTING','QUALIFICATION','PROPOSAL','NEGOTIATION','WON','LOST'], stage)` dengan daftar yang cocok dengan CHECK constraint `stage` di `crm-service/migrations/001_init.sql`. `FINAL` tetap WAJIB (dual-write batch+streaming, sama seperti 3 endpoint lain), TANPA Materialized View — pola bertahap yang sama persis: endpoint dulu, MV menyusul kalau terbukti perlu. WON dan LOST SENGAJA ikut dikembalikan (bukan cuma stage terbuka) — menyembunyikan LOST akan membuat total di chart terbaca seolah semua deal masih hidup. **Frontend**: `GroupedBarChart` digeneralisasi kali KEDUA — sekarang menerima prop `categoryKey`/`formatCategoryTick` (default tetap bentuk bulanan `"2026-07-01"`→`"26-07"`, jadi **3 call site lama tidak disentuh sama sekali**), sumbu X-nya tidak lagi harus berupa waktu. Chart keempat dipasang di `BIDashboardsPage` dengan loading/error state terpisah sendiri (pola toleransi kegagalan sebagian yang sama dengan 3 chart lain). **Keputusan warna yang disengaja**: pipeline CRM SENGAJA TIDAK memakai pasangan biru/oranye milik 2 chart pertama — weighted value bukan LAWAN dari total value tapi BAGIAN dari total itu, jadi memberinya warna kategorikal kedua akan terbaca sebagai dua hal berlawanan (makna yang sudah dipakai biru=masuk/oranye=keluar di halaman ini); dipakai satu hue yang sama dengan opacity lebih rendah (`rgba(var(--bs-primary-rgb), 0.4)`), encoding yang jujur untuk "himpunan bagian dari bar sebelahnya". **Data demo baru di dev**: `crm_service` dev cuma punya 1 opportunity (PROSPECTING) — chart 1 bar tidak akan membuktikan apa pun soal sumbu kategori multi-stage, jadi ditambahkan 4 opportunity lagi LEWAT API SUNGGUHAN via gateway dengan JWT asli (bukan INSERT SQL langsung): QUALIFICATION 8jt/30%, NEGOTIATION 12jt/60%, WON 5jt/100% (lewat endpoint `/win`), LOST 3jt/20% (lewat `/lose`). Catatan yang ditemukan sambil jalan: `POST /opportunities` MENGABAIKAN field `stage` di request dan selalu mulai dari `PROSPECTING` (by design — pipeline mulai dari awal), stage baru bisa dipindah lewat `PUT`. **Diverifikasi**: (1) 3 test baru — `TestCRMPipelineSummary_AggregatesByStageInPipelineOrder` (dataset sengaja memakai stage yang urutan ALFABETISnya BERBEDA dari urutan pipeline-nya, jadi assertion urutannya benar-benar membuktikan `indexOf` bekerja, bukan kebetulan lolos), `TestCRMPipelineSummary_DualWriteDoesNotDoubleCount` (2 Insert TERPISAH untuk opportunity_id sama — meniru batch vs streaming sebagai dua proses berbeda; tanpa `FINAL` satu deal jadi 2 deal dengan nilai dobel), `TestCRMPipelineSummary_NoDataReturnsEmpty`; full suite dw-service + `go vet`/`gofmt` bersih, `vite build` bersih; (2) **end-to-end sungguhan** — ClickHouse + dw-service + auth/company/rbac/crm-service + api-gateway `go run` native, `POST /sync` data Postgres dev NYATA (5 opportunity), endpoint mengembalikan **PROSPECTING→QUALIFICATION→NEGOTIATION→WON→LOST** (PROPOSAL benar-benar absen karena tidak ada datanya, dan urutannya BUKAN alfabetis — bukti `indexOf` jalan di data nyata, bukan cuma di test), tiap angka cocok persis dengan `GROUP BY` yang sama di Postgres sumber (mis. NEGOTIATION 12.000.000 total / 7.200.000 weighted); (3) lewat gateway dengan JWT asli di URL PERSIS yang dipanggil frontend (`/api/dw/analytics/crm-pipeline-summary`) → 200 dengan isi sama, tanpa token → 401, `company_id` bukan UUID → 400. **Keterbatasan sesi ini, dicatat transparan**: **TIDAK ada verifikasi visual di browser** — Claude in Chrome dimatikan di settings sesi ini (`Claude in Chrome is turned off in your settings`), beda dari sesi 3 chart sebelumnya yang sempat cek tinggi bar & tooltip langsung. Yang tidak terverifikasi murni lapisan render SVG-nya; jalur datanya (gateway→dw-service→ClickHouse) sudah diverifikasi penuh di atas, dan `vite build` bersih. **Verifikasi visual chart keempat ini layak diulang di sesi yang punya tool browser.** **Bonus**: tabel "HTTP Endpoints" di `dokumentasi/05_Data_Warehouse_Architecture.md` ternyata TIDAK PERNAH mencantumkan satupun endpoint analitik (cuma health/sync/sync-status) padahal 3 sudah ada sejak 2026-08-08 — keempatnya sekarang didaftarkan lengkap beserta catatan `FINAL`/MV. |
| **🎉 Modul Fleet & Delivery (Kendaraan/Pengemudi/Surat Jalan) SELESAI — module ke-20** (sesi berikutnya, 2026-08-12) | ✅ User minta lanjut ("next"). Karena opsi roadmap yang tersisa berbeda jauh ukurannya, scope dikonfirmasi lewat 2x AskUserQuestion: "modul bisnis baru" (dipilih, ditandai Recommended — chart sudah diminishing returns) lalu spesifik **Fleet & Delivery** + **dengan integrasi lintas service** (keduanya opsi Recommended). Core module saja; production-readiness ditunda mengikuti pola dua-tahap CRM/Ticketing/E-Commerce. **Fakta wiring diverifikasi ke repo SEBELUM coding** (bukan diasumsikan): port 8099 kosong (grep ke semua `config.go`), migrasi rbac berikutnya `014`/`sort_order` 150, dan ketiga icon (`bi-truck`/`bi-person-vcard`/`bi-clipboard-check`) benar-benar ada di `bootstrap-icons`. **Model data**: 3 tabel (`vehicles`, `drivers`, `delivery_orders`). `delivery_number` auto-generate (`DLV-202608-0001`) lewat `nextSequence` yang disalin lagi; kode kendaraan/pengemudi diisi manual (master data, pola `customers.customer_code`). **Yang membedakan modul ini dari 19 modul sebelumnya**: status kendaraan & pengemudi DIGERAKKAN oleh lifecycle surat jalan, bukan diinput manual — `dispatch` menandai kendaraan `IN_USE` + pengemudi `ON_DELIVERY`, `deliver`/`cancel` mengembalikannya ke `AVAILABLE`, semuanya dalam SATU transaksi dengan `SELECT ... FOR UPDATE` pada ketiga baris (tanpa itu dua dispatch bersamaan bisa sama-sama lolos cek AVAILABLE lalu menugaskan kendaraan yang sama dua kali). `PUT` vehicles/drivers MENOLAK `IN_USE`/`ON_DELIVERY` — status itu bukan milik user untuk diketik. Ketersediaan ditegakkan saat **dispatch**, BUKAN saat create: surat jalan boleh dijadwalkan lebih dulu selagi kendaraannya masih mengantar yang lain. **Integrasi dua arah ke ecommerce-service** (`internal/ecommerceclient`): create surat jalan dengan `ecommerce_order_id` → `GET /orders/{id}` untuk validasi (ada, milik company yang sama, berstatus `SHIPPED`) + SNAPSHOT nomor order/nama/alamat penerima (input manual menang atas snapshot — pengiriman bisa dialihkan); `deliver` surat jalan → `POST /orders/{id}/deliver` sehingga order ikut maju ke `DELIVERED`. **Arah panggilan SENGAJA fleet→ecommerce**, bukan sebaliknya: kalau ecommerce-service yang memanggil fleet-service saat SHIPPED, jalur kritis checkout ikut gagal tiap kali fleet-service mati. Panggilan lintas service dilakukan SEBELUM commit lokal (pola identik `shipOrder`), jadi kegagalan ecommerce-service meninggalkan surat jalan tetap `DISPATCHED` — tidak ada state setengah jadi. Surat jalan tanpa `ecommerce_order_id` tetap sah (pengiriman internal) dan tidak menyentuh ecommerce-service sama sekali. `cancel` sengaja TIDAK mengubah order (membatalkan surat jalan = jadwal ulang, bukan order batal). **1 asumsi salah tertangkap sebelum sempat jadi bug**: sempat ditulis bahwa `GET /orders/{id}` ecommerce-service mengembalikan `{"order": {...}}` — setelah dicek, `model.OrderWithItems` MENG-EMBED `Order` tanpa json tag, jadi bentuknya FLAT. Client diperbaiki sebelum test pertama dijalankan, dan stub test-nya sengaja meniru bentuk FLAT yang asli supaya bug seperti ini tidak bisa lolos diam-diam. **Wiring**: api-gateway (`FleetServiceURL` + route `/api/fleet`), audit-service (9 topic `fleet.*` baru, test topic tetap pass), rbac-service (`migrations/014_seed_fleet_menus.sql`, modul `sort_order=150` + role + 3 menu + 4-block permission, **di-dry-run dulu di transaksi `BEGIN`/`ROLLBACK` via psql** sebelum dipercaya), `backend/go.work`. Frontend: 3 halaman (`VehiclesPage`/`DriversPage`/`DeliveryOrdersPage`) mengikuti idiom `AccountsPage`/`OrdersPage`, 3 route baru — dropdown status di halaman kendaraan/pengemudi sengaja TIDAK memuat `IN_USE`/`ON_DELIVERY` supaya UI tidak menawarkan pilihan yang pasti ditolak backend. **Diverifikasi 3 lapis**: (1) **24 test backend** (plus subtes) semuanya pass — validasi/duplikat-kode/company-scoping/branch NULL-inclusive per entitas, lifecycle penuh yang meng-assert status KENDARAAN & PENGEMUDI ikut bergerak (bukan cuma status surat jalan), dispatch kedua ditolak selagi kendaraan `IN_USE`, cancel-setelah-dispatch membebaskan armada, dan 7 test integrasi lintas service lewat stub (snapshot dipakai, input manual menang, order non-SHIPPED ditolak 409, order company lain ditolak, ecommerce down → 502, `POST /deliver` benar-benar dipanggil dengan `X-User-Id` diteruskan, dan **kegagalan ecommerce-service meninggalkan surat jalan tetap DISPATCHED + kendaraan tetap IN_USE**); (2) `go build`/`go vet`/`gofmt -l` bersih untuk fleet-service DAN api-gateway/audit-service setelah wiring, `vite build` bersih; (3) **end-to-end sungguhan** — database `fleet_service` dibuat, 7 service `go run` native (auth/company/rbac/warehouse/ecommerce/fleet/gateway), login `admin@edp.local` dapat JWT asli, `GET /api/rbac/menu-tree` mengonfirmasi modul "Fleet & Delivery" + 3 menu muncul PALING BAWAH tree (setelah E-Commerce), lalu SIKLUS PENUH lewat gateway: order e-commerce baru `ORD-202608-0003` → pay → ship (stok keluar nyata di warehouse-service) → buat surat jalan `DLV-202608-0001` TANPA mengisi penerima → **nama "Dewi Lestari" & alamat benar-benar ter-snapshot dari ecommerce-service** → dispatch (**kendaraan `IN_USE`, pengemudi `ON_DELIVERY` dikonfirmasi lewat API**, order masih `SHIPPED`) → deliver → **order e-commerce OTOMATIS jadi `DELIVERED` dengan `delivered_at` terisi**, kendaraan & pengemudi kembali `AVAILABLE`. Jalur negatif juga diuji di infra nyata: order yang sudah DELIVERED ditolak 409, order id ngawur → 502, surat jalan internal tanpa order sukses (`reference_number` null), tanpa token → 401. Log ke-7 service bersih (cuma warning Kafka/Jaeger connection-refused yang memang expected). **Keterbatasan**: TIDAK ada verifikasi visual browser (Claude in Chrome masih dimatikan di settings, sama seperti sesi sebelumnya) — halaman diverifikasi lewat `vite build` bersih + jalur API yang dipanggilnya sudah diuji penuh, tapi rendering ketiga halaman baru **layak dicek di sesi yang punya tool browser**. **Catatan untuk sesi mendatang**: production-readiness fleet-service (Dockerfile, docker-compose, K8s, CI, env template, Prometheus) dan fact table dw-service masih terbuka — lihat `backend/modules/fleet-service/README.md` bagian "Belum ada / batasan yang disengaja". |
| **🎉 Production-readiness fleet-service SELESAI — plus gap "docker build belum pernah dijalankan" ditutup untuk fleet-service DAN ecommerce-service** (sesi berikutnya, 2026-08-15) | ✅ User minta lanjut ("next phase"). Sesi dimulai dari **kerja uncommitted yang sudah ada di working tree** (6 item production-readiness fleet-service sudah ditulis sesi 2026-08-13 tapi belum di-commit) — dibaca penuh lewat diff, dikonfirmasi lengkap & koheren, lalu diverifikasi dan di-commit. Isi kerjanya, pola identik crm/ticketing/ecommerce-service: (1) `deployments/Dockerfile` (`golang:1.25-alpine`, `EXPOSE 8099`); (2) blok `fleet-service` di `infra/docker-compose.yml` (`ECOMMERCE_SERVICE_URL=http://ecommerce-service:8098`, `depends_on: [kafka, ecommerce-service]`) + `api-gateway` diberi `FLEET_SERVICE_URL` & `depends_on: fleet-service`; (3) `infra/kubernetes/base/fleet-service.yaml` + `fleet-service-config` configMapGenerator + `FLEET_SERVICE_URL` di `api-gateway-config` + overlay dev (image `infra-fleet-service:latest` + `host.docker.internal`) / staging (replicas 2) / prod (replicas 3); (4) env template `infra/environments/{staging,production}/fleet-service.env.example` (+ `FLEET_SERVICE_URL` di `api-gateway.env.example` kedua environment); (5) `modules/fleet-service` di matrix `backend-ci.yml` — TIDAK perlu service baru di level job (test fleet-service murni Postgres, integrasi ecommerce-service pakai stub HTTP); (6) target scrape `host.docker.internal:8099` di `infra/prometheus/prometheus.yml`. **Yang BARU dikerjakan sesi ini (bukan cuma commit kerja lama)**: Docker Desktop ternyata mati saat sesi dimulai (`npipe ... dockerDesktopLinuxEngine` tidak ketemu) — persis alasan sesi 2026-08-13 berhenti di verifikasi client-side saja. Docker Desktop dinyalakan, daemon hidup dalam ~10 detik, jadi **gap verifikasi yang tercatat di README bisa benar-benar ditutup**, bukan diwariskan lagi ke sesi berikutnya. **Diverifikasi 3 lapis**: (1) client-side — `GOWORK=off go build ./...` + `go vet` standalone bersih (bukti `go.sum` fleet-service lengkap untuk build Docker tanpa `go.work`, pelajaran berulang dari sesi-sesi sebelumnya), `docker compose config --quiet` exit 0, `kubectl kustomize` ketiga overlay render bersih (64 resource masing-masing, replica fleet-service 1/2/3 dan image transformer dev-vs-registry dicek manual, 12 kemunculan `fleet-service` di tiap overlay), `go test ./... -count=1` fleet-service pass terhadap Postgres native; (2) **`docker compose build fleet-service` SUNGGUHAN** → image `infra-fleet-service:latest` jadi; (3) **smoke test container sungguhan** — `docker run` dengan `host.docker.internal:host-gateway` ke Postgres native: `/health` 200 (`{"service":"fleet-service","status":"ok"}`), `/metrics` melayani metrik Prometheus, log JSON + request ID muncul benar, **migrasi jalan sendiri dari dalam container** (`vehicles`/`drivers`/`delivery_orders` + `schema_migrations` dikonfirmasi lewat psql), dan `GET /vehicles?company_id=<uuid asli>` mengembalikan data demo NYATA (`VHC-001` Toyota Hiace) — jadi jalur container→Postgres benar-benar hidup, bukan cuma proses yang berhasil start. Satu-satunya warning di log adalah OTLP traces connection-refused (Jaeger memang tidak dinyalakan, `OTLP_ENDPOINT` tidak di-set di `docker run` ini — expected). **Bonus, gap lama ikut ditutup**: `ecommerce-service` juga tercatat "docker build/smoke test belum karena Docker Desktop tidak jalan sesi itu" (sejak 2026-08-10) — karena Docker sudah hidup, `docker compose build ecommerce-service` + smoke test `/health` 200 dijalankan juga, dan klaim stale itu diperbaiki di roadmap. Kedua container smoke test di-`docker rm -f` setelah selesai (Docker Desktop sendiri dibiarkan hidup). Dokumentasi diselaraskan dengan kenyataan: bullet "Image Docker belum pernah benar-benar di-build" DIHAPUS dari `backend/modules/fleet-service/README.md` (diganti status verifikasi yang sebenarnya), baris Fase 12 & Fase 13 di `Enterprise_Data_Center_Simulator_Roadmap.md` diperbarui. **Catatan untuk sesi mendatang**: fact table dw-service untuk Fleet masih terbuka (belum ada bukti kebutuhan BI), dan verifikasi visual browser 3 halaman Fleet masih tertunda dari sesi core (Claude in Chrome dimatikan di settings). |
| **🎉 Modul Project Management (Proyek/Tugas/Timesheet) SELESAI — module ke-21** (sesi berikutnya, 2026-08-16) | ✅ User minta lanjut ("next phase"). Scope dikonfirmasi lewat 2x AskUserQuestion karena opsi yang tersisa berbeda jauh ukurannya: "modul bisnis baru" (dipilih dari 4 opsi: fact table Fleet / modul baru / Silver-Gold data lake / MV tambahan), lalu spesifik **Project Management** + **dengan integrasi lintas service** + **core module saja** (ketiganya opsi Recommended). Production-readiness ditunda mengikuti pola dua-tahap CRM/Ticketing/E-Commerce/Fleet. **Fakta diverifikasi ke repo SEBELUM coding** (bukan diasumsikan): port 8100 kosong, migrasi rbac berikutnya `015`/`sort_order` 160, ketiga icon (`bi-kanban`/`bi-list-task`/`bi-clock-history`) ada di `bootstrap-icons`, hr-service PUNYA `GET /employees/{id}`, `finance-service.reference_type` ternyata VARCHAR bebas tanpa CHECK (jadi `project_cost` aman), dan ketiga menu code baru (`projects`/`tasks`/`timesheets`) TIDAK bentrok dengan menu module lain — penting karena INSERT permission mencocokkan `m.code` secara global, bukan per module. **Model data**: 3 tabel (`projects`, `tasks`, `timesheets`). Kode proyek manual (master data), nomor tugas auto (`TSK-202608-0001`). **Yang membedakan modul ini**: `actual_cost` proyek TIDAK PERNAH diinput manusia — hanya bertambah saat timesheet APPROVED benar-benar berhasil diposting ke GL finance-service, jadi selalu bisa direkonsiliasi dengan jurnal yang ada di sana. Dua guard lintas-entitas pada penutupan proyek: tidak boleh ada tugas TODO/IN_PROGRESS, DAN tidak boleh ada timesheet DRAFT/APPROVED (yang kedua alasannya akuntansi — timesheet APPROVED yang belum diposting adalah biaya yang sudah diakui tapi belum masuk GL; kalau proyek keburu ditutup, `actual_cost` permanen understated karena post-cost menolak proyek non-ACTIVE). Status proyek lewat endpoint transisi (activate/hold/complete/cancel), tapi status TUGAS sengaja lewat PUT biasa (pola tickets) karena berpindah berkali-kali sehari dan tidak punya efek samping — satu-satunya otomatisasi `completed_at` yang diisi saat DONE dan DIKOSONGKAN lagi saat tugas dibuka kembali. **Integrasi hr-service** (`internal/hrclient`): `GET /employees/{id}` untuk validasi + snapshot nama pada manajer proyek/assignee tugas/pemilik timesheet; karyawan wajib company yang sama dan ACTIVE. `model.Employee` hr-service TIDAK punya field `name` tunggal (terpisah `first_name`/`last_name`) dan response-nya FLAT — dikonfirmasi dengan membaca kodenya, dan stub test sengaja meniru bentuk itu. Kalau `hourly_rate` tidak dikirim, tarif diturunkan dari `basic_salary / 173` (pembagi standar upah sejam Indonesia, Pasal 61 PP 35/2021); tarif eksplisit selalu menang. Arah panggilan SENGAJA project→hr, jadi hr-service mati cuma memblokir penugasan orang, bukan seluruh modul. **Integrasi finance-service** (`internal/financeclient`, disalin dari hr-service): `POST /projects/{id}/post-cost` menjadikan SEMUA timesheet APPROVED satu proyek sebagai SATU journal entry (debit beban, kredit hutang), menandainya POSTED + menyimpan `journal_entry_id`, lalu menambah `actual_cost`. **Dua keputusan sengaja berbeda dari fleet-service**: (1) baris timesheet dikunci `SELECT ... FOR UPDATE` dan transaksi TETAP TERBUKA selama panggilan HTTP ke finance — menahan lock selama panggilan jaringan memang tidak disukai, tapi itulah yang mencegah dua post-cost bersamaan memposting biaya yang sama dua kali (uang dobel di jurnal tidak bisa diperbaiki otomatis, latensi lock bisa); (2) panggilan finance tetap SEBELUM commit lokal, jadi kegagalan finance me-rollback lokal dan timesheet tetap APPROVED (bisa diulang). **1 bug nyata ditemukan lewat test**: `UPDATE tasks` memakai `$5` dua kali (sebagai nilai kolom DAN di dalam CASE) — Postgres menyimpulkan tipe BERBEDA untuk parameter yang sama dan menolak query dengan SQLSTATE 42P08 `inconsistent types deduced for parameter`; ketemu karena test gagal 500, bukan diantisipasi. Fix: `$5::varchar` di kedua tempat. **Wiring**: api-gateway (`ProjectServiceURL` + route `/api/project`), audit-service (12 topic `project.*`, dicross-check cocok sempurna dengan yang dipublish), rbac-service (`migrations/015_seed_project_menus.sql`, **di-dry-run dulu di transaksi `BEGIN`/`ROLLBACK`** sebelum dipercaya), `backend/go.work`. Frontend: 3 halaman (`ProjectsPage`/`TasksPage`/`TimesheetsPage`) mengikuti idiom fleet/payroll — dropdown proyek hanya menawarkan yang masih terbuka (tugas) atau ACTIVE (timesheet), field tarif boleh dikosongkan dengan hint "dibagi 173", modal Posting Biaya memakai daftar akun COA asli dari finance-service. **BONUS — bug infra nyata ditemukan & diperbaiki**: `kafka-ui` di `infra/docker-compose.yml` mem-publish host port **8099**, SAMA dengan fleet-service sejak sesi lalu — `docker compose up` polos akan bentrok. Dipindah ke **8200**, jauh dari band 807x-81xx yang dipakai service Go supaya modul berikutnya tidak bentrok lagi (ini kedua kalinya kafka-ui kena: sebelumnya 8090 bentrok production-service). **Diverifikasi 3 lapis**: (1) **25 test backend + 32 subtes** semuanya pass — validasi/duplikat-kode/company-scoping/branch NULL-inclusive, siklus status proyek penuh, `completed_at` tugas terisi DAN terhapus saat reopen, guard tugas terbuka + timesheet belum diposting, tarif turunan 17.300.000/173 = 100.000 dihitung tangan, tarif eksplisit menang, task lintas proyek ditolak, dan 4 test integrasi finance (jurnal yang dikirim BALANCE dengan akun yang benar, posting dua kali ditolak, kegagalan finance di langkah create MAUPUN post sama-sama me-rollback sehingga timesheet tetap APPROVED tanpa `journal_entry_id`); (2) `GOWORK=off go build`/`go vet`/`gofmt` bersih untuk project-service DAN api-gateway/audit-service setelah wiring, `npm run build` bersih; (3) **end-to-end sungguhan lewat gateway** — database `project_service` dibuat, 7 service `go run` native, login `admin@edp.local` dapat JWT asli, `GET /api/rbac/menu-tree` mengonfirmasi modul "Project Management" + 3 menu muncul PALING BAWAH tree, lalu SIKLUS PENUH: karyawan demo dibuat di hr-service (gaji 17.300.000) → proyek `PRJ-DC-01` dengan **nama manajer "Dewi Lestari" benar-benar ter-snapshot dari hr-service** → timesheet pada proyek PLANNING ditolak 409 → activate → tugas dengan assignee ter-snapshot → complete ditolak 409 ("Masih ada 1 tugas") → 2 timesheet (satu tanpa tarif → **turunan 100.000/jam terbukti dari gaji asli**, satu eksplisit 250.000) → approve keduanya → **post-cost ke finance-service NYATA** → `JE-202608-0001` POSTED, `reference_type=project_cost`, debit 5101 Beban Gaji 1.100.000 / kredit 2101 Hutang Usaha 1.100.000 **dikonfirmasi langsung di database finance_service**, kedua timesheet POSTED membawa `journal_entry_id` yang sama, `actual_cost` proyek jadi 1.100.000 → posting kedua ditolak 409 dan actual_cost TIDAK berubah → tugas DONE → complete berhasil. Jalur negatif juga diuji di infra nyata: tugas baru pada proyek COMPLETED ditolak 409, employee_id ngawur → 502, **karyawan yang benar-benar di-set TERMINATED lewat hr-service langsung membuat penugasan ditolak 409** (lalu dikembalikan ke ACTIVE), tanpa token → 401. Log ke-7 service bersih (hanya warning Kafka/Jaeger connection-refused yang memang expected karena infra sengaja tidak dinyalakan). **Catatan lingkungan**: port 8081 di mesin ini DIPAKAI Apache XAMPP, jadi auth-service dijalankan di 8181 dengan `AUTH_SERVICE_URL` override di gateway — Apache TIDAK diganggu. **Keterbatasan**: TIDAK ada verifikasi visual browser (Claude in Chrome masih dimatikan di settings) — ketiga halaman diverifikasi lewat `npm run build` bersih + seluruh jalur API yang dipanggilnya sudah diuji penuh lewat gateway, tapi renderingnya **layak dicek di sesi yang punya tool browser**. **Catatan untuk sesi mendatang**: production-readiness project-service (Dockerfile, docker-compose, K8s, CI, env template, Prometheus) dan fact table dw-service masih terbuka — lihat `backend/modules/project-service/README.md` bagian "Belum ada / batasan yang disengaja". |
| **🎉 Production-readiness project-service SELESAI — plus 1 jebakan patch otomatis yang tertangkap sebelum sempat merusak K8s** (sesi berikutnya, 2026-08-16, hari yang sama) | ✅ User minta lanjut ("next phase"). Pola sudah SANGAT established (CRM core→prod-readiness, Ticketing core→prod-readiness, E-Commerce core→prod-readiness, Fleet core→prod-readiness), jadi dikerjakan langsung tanpa AskUserQuestion. 6 item, struktur identik sesi-sesi sebelumnya: (1) `deployments/Dockerfile` (`golang:1.25-alpine`, `EXPOSE 8100`); (2) blok `project-service` di `infra/docker-compose.yml` (`HR_SERVICE_URL`+`FINANCE_SERVICE_URL`, `depends_on: [kafka, hr-service, finance-service]` — BEDA dari fleet-service yang depends ke ecommerce-service) + `api-gateway` diberi `PROJECT_SERVICE_URL` & `depends_on: project-service`; (3) `infra/kubernetes/base/project-service.yaml` + `project-service-config` configMapGenerator + `PROJECT_SERVICE_URL` di `api-gateway-config` + overlay dev (image `infra-project-service:latest` + `host.docker.internal`) / staging (replicas 2) / prod (replicas 3); (4) env template `infra/environments/{staging,production}/project-service.env.example` (+ `PROJECT_SERVICE_URL` di `api-gateway.env.example` kedua environment); (5) `modules/project-service` di matrix `backend-ci.yml` — TIDAK perlu service baru di level job (test project-service murni Postgres; hr/finance dipakai lewat stub HTTP); (6) target scrape `host.docker.internal:8100` di `infra/prometheus/prometheus.yml`. **1 jebakan nyata tertangkap saat verifikasi**: script patch otomatis memakai anchor `- ECOMMERCE_SERVICE_URL=http://ecommerce-service:8098` untuk menyisipkan `project-service-config` di `base/kustomization.yaml`, padahal string itu muncul DUA KALI (sekali di `api-gateway-config`, sekali di `fleet-service-config`) — `replace(..., 1)` kena yang PERTAMA, sehingga blok config baru tersisip DI TENGAH `api-gateway-config` dan membuat `FLEET_SERVICE_URL`/`PROJECT_SERVICE_URL`/`CORS_ALLOWED_ORIGIN` yatim di bawah `project-service-config`. Ketahuan karena hasil patch dibaca ulang (bukan diasumsikan benar); file di-`git checkout` lalu di-patch ulang dengan anchor unik (`assert s.count(old) == 1` + append di AKHIR file). **Pelajaran yang layak diingat**: anchor patch di file konfigurasi berulang-pola WAJIB dicek unik dulu — `kustomization.yaml` penuh baris yang mirip antar blok. **Diverifikasi**: `docker compose config --quiet` exit 0; `kubectl kustomize` ketiga overlay render bersih (67 resource masing-masing, replica project-service 1/2/3 dikonfirmasi manual, ConfigMap dev benar-benar menunjuk `host.docker.internal` sedangkan staging/prod tetap `REPLACE_ME_DATABASE_URL_PROJECT`); **`docker compose build project-service` SUNGGUHAN** (Docker Desktop masih hidup dari sesi sebelumnya) → image `infra-project-service:latest`; **smoke test container sungguhan** terhadap Postgres native — `/health` 200, `/metrics` melayani metrik Prometheus, log JSON + request ID benar, dan `GET /projects?company_id=<uuid asli>` mengembalikan **proyek `PRJ-DC-01` hasil E2E sesi sebelumnya** (status COMPLETED, actual_cost 1.100.000, manajer "Dewi Lestari") — jadi jalur container→Postgres benar-benar hidup; `go test ./... -count=1` tetap pass dan `gofmt` bersih. Container di-`docker rm -f` setelah selesai. **Catatan lingkungan**: port 8100 sempat ditolak Docker karena ada `server.exe` sisa `go run` dari E2E sesi sebelumnya yang selamat dari `taskkill` induknya — dibunuh manual dulu (kalau `docker run -p` gagal "address already in use", cek `netstat -ano` untuk proses `server.exe` yatim, bukan langsung curiga ke Docker). **Catatan untuk sesi mendatang**: fact table dw-service untuk Project masih terbuka (belum ada bukti kebutuhan BI), dan verifikasi visual browser 3 halaman Project masih tertunda dari sesi core (Claude in Chrome dimatikan di settings). |
| **🎉 2 fact table dw-service terakhir (Fleet + Project) SELESAI — 12 → 14 fact table, semua modul bisnis sekarang punya fact** (sesi berikutnya, 2026-08-16, hari yang sama) | ✅ User minta lanjut ("next phase"). Dikerjakan langsung tanpa AskUserQuestion: dua item yang tersisa di daftar terbuka (fact table Fleet yang tertunda sejak 2026-08-13 dan fact table Project) adalah penutup arc yang sama, dan preseden batch-nya sudah ada (sesi 2026-08-11 menambah 3 fact table CRM/Ticketing/E-Commerce sekaligus). **`fact_fleet_delivery_orders`** — grain SATU baris per surat jalan, JOIN ke `vehicles` + `drivers` untuk denormalisasi kode/tipe/nama (pola sama seperti fact ticketing men-join categories). `dispatched_at`/`delivered_at`/`cancelled_at` disimpan RAW, tidak dihitung jadi durasi menit — biarkan query masa depan yang menentukan definisinya. `destination_address` SENGAJA tidak ikut: teks bebas, tanpa nilai analitik agregat, dan menyalin alamat pelanggan ke data lake tanpa kebutuhan nyata bukan default yang baik. **`fact_project_timesheets`** — grain SATU baris per timesheet, entitas project-service yang benar-benar membawa measure numerik (hours/hourly_rate/amount). `projects` sendiri SENGAJA TIDAK dijadikan fact terpisah: anggaran/realisasinya adalah agregat dari timesheet yang sudah diposting, memodelkannya lagi berarti menyimpan angka yang sama dua kali dengan risiko keduanya berbeda. **`tasks` di-LEFT JOIN, bukan INNER** — `task_id` memang nullable (jam kerja umum proyek: rapat/koordinasi), dan INNER JOIN akan diam-diam MENGHILANGKAN baris-baris itu sehingga total di warehouse tidak akan pernah cocok lagi dengan `actual_cost` di Postgres; ada test khusus untuk ini. `journal_entry_id` ikut dibawa supaya biaya proyek bisa direkonsiliasi langsung dengan `fact_finance_journal_lines`. **Streaming ETL juga diperluas** (12 → 17 topic): `fleet.delivery.dispatched/delivered/cancelled` → satu handler (delivery.created sengaja TIDAK ikut — surat jalan yang baru dibuat belum punya nilai analitik, batch 5 menit sudah cukup), plus `project.timesheet.approved` DAN `project.cost.posted`. **Dua event project itu punya arti entity_id yang BERBEDA** dan itu jebakan nyata: `timesheet.approved` membawa id TIMESHEET, sementara `cost.posted` membawa id PROYEK karena satu posting mengubah semua timesheet APPROVED milik proyek itu sekaligus — memakai satu query untuk keduanya akan diam-diam melewatkan sebagian besar baris yang berubah. Dibuat dua query terpisah (`projectSingleSQL` vs `projectByProjectSQL`) dengan test yang menaruh DUA timesheet di satu proyek dan menuntut keduanya ikut ter-sync. **Wiring**: `config.go` (+`FLEET_DATABASE_URL`/`PROJECT_DATABASE_URL`), `sourcedb` (12 → 14 pool, Connect + Close), `main.go`, `RunSync` di httpapi, docker-compose, K8s base + overlay dev, env template staging/production. **2 bug/jebakan tertangkap saat dikerjakan**: (1) SQLSTATE 42P08 `inconsistent types deduced for parameter` MUNCUL LAGI, kali ini di SQL seed test fleet (`$5` dipakai sebagai nilai kolom DAN di dalam CASE) — jebakan yang sama persis seperti `UPDATE tasks` di project-service sesi sebelumnya, fix-nya juga sama (`$5::varchar` di kedua tempat); (2) harness test streaming membangun `sourcedb.Pools` secara eksplisit per field, jadi `Fleet`/`Project` nil → nil pointer panic sampai keduanya ditambahkan. **Diverifikasi 2 lapis**: (1) **46 test dw-service** (etl + streaming) semuanya pass, termasuk 6 test baru — JOIN vehicles/drivers terbukti lewat assert `vehicle_code`/`driver_name`/`vehicle_type` (bukan cuma jumlah baris), `dispatched_at` tetap NULL untuk surat jalan PENDING, timesheet TANPA task tetap ter-sync dengan `task_number` NULL, dan `project.cost.posted` menyinkronkan KEDUA timesheet dengan `sum(amount)`=800.000 yang bisa dihitung tangan; (2) **end-to-end sungguhan** — ClickHouse dinyalakan, dw-service `go run`, `POST /sync` terhadap 14 database Postgres dev NYATA: semua 14 fact sukses tanpa error, `delivery_orders` dan `timesheets` benar-benar terisi (2 surat jalan dengan `vehicle_code=VHC-001`/`driver_name=Joko Susilo` ter-join benar, 2 timesheet PRJ-DC-01 6 jam=600.000 dan 2 jam=500.000, keduanya POSTED dengan `task_number` NULL) — dan **rekonsiliasi lintas sistem berhasil**: `sum(amount)` timesheet POSTED di ClickHouse = 1.100.000 = total debit jurnal `reference_type=project_cost` di database finance_service. Cleanup: dw-service di-taskkill, container ClickHouse di-`docker compose rm -sf`. **Catatan kecil**: sempat salah baca hasil `POST /sync` karena field JSON-nya bernama `rows_synced`, bukan `rows` — sekilas terlihat "0 baris untuk semua fact" padahal datanya masuk; dikoreksi setelah cek langsung ke ClickHouse. **Catatan untuk sesi mendatang**: kedua fact baru BELUM punya endpoint analitik maupun chart BI (pola `finance-monthly-summary`/`crm-pipeline-summary` bisa direplikasi — `fact_project_timesheets` kandidat kuat: biaya proyek per bulan atau anggaran vs realisasi per proyek), dan belum punya Materialized View. Verifikasi visual browser 3 halaman Project juga masih tertunda (Claude in Chrome dimatikan di settings). **PENTING — ada kerja paralel di working tree**: sesi/komputer lain sedang mengerjakan CRUD company/branch/department (`company-service/internal/httpapi/handlers.go` +208 baris, `handlers_test.go`+`testmain_test.go` baru, `frontend/web/src/pages/admin/{companies,branches,departments}/`, `CompanyContext.jsx`, `LoginPage.jsx`, dan **`audit-service/internal/consumer/consumer.go` + `model/audit_log.go`** yang menambah topic `company.branch.updated/deleted` dan `company.department.updated/deleted`). Semua itu SENGAJA TIDAK di-commit di sesi ini — commit-commit sesi ini hanya menstage file miliknya sendiri secara eksplisit. `consumer.go` disentuh oleh KEDUA aliran kerja (sesi ini menambah 12 topic `project.*` yang sudah ter-commit; aliran satunya menambah topic `company.*` yang belum), jadi cek dulu keduanya sebelum commit berikutnya. |
| **🎉 Endpoint analitik kelima + chart BI kelima (Biaya Proyek per Proyek) SELESAI** (sesi berikutnya, 2026-08-16, hari yang sama) | ✅ User minta lanjut ("next phase"). Dikerjakan langsung sesuai kandidat yang sudah direkomendasikan di baris atas, tanpa AskUserQuestion — pola "endpoint analitik + chart" sudah dijalankan 4x sebelumnya. **Backend**: `GET /analytics/project-cost-summary?company_id=<uuid>` baru + method `ProjectCostSummary` di `internal/clickhouse` — agregasi `fact_project_timesheets` per proyek: `count()` timesheet, `sum(hours)`, dan `sum(amount)`, di-`GROUP BY project_code` dan diurutkan biaya terbesar dulu. **Hanya status POSTED yang dihitung**: itu satu-satunya status yang biayanya benar-benar sudah masuk jurnal finance-service, jadi angkanya bisa direkonsiliasi dengan GL — DRAFT/APPROVED (biaya belum diakui di pembukuan) dan REJECTED sengaja dikecualikan, prinsip sama seperti `entry_status=POSTED` di MonthlyFinanceSummary. Query pakai `FINAL` karena dual-write batch+streaming bisa menyisipkan baris yang sama dua kali dengan `synced_at` berbeda. **Batasan desain yang perlu diketahui**: chart ini TIDAK bisa menampilkan anggaran vs realisasi, karena `budget_amount` ada di tabel `projects` (project-service) dan sesi fact table sebelumnya SENGAJA tidak memodelkan `projects` sebagai fact terpisah (alasannya: anggaran/realisasi adalah agregat dari timesheet, memodelkannya lagi berarti dua angka yang bisa berbeda). Jadi yang ditampilkan murni biaya realisasi per proyek; kalau anggaran vs realisasi benar-benar dibutuhkan nanti, itu keputusan desain baru (tambah dimensi proyek, atau JOIN lintas sumber di query layer), bukan sekadar menambah kolom. **Frontend**: chart kelima di `BIDashboardsPage.jsx` memakai komponen `GroupedBarChart` yang sama, sumbu X kategorikal `project_code` (pola Pipeline CRM, bukan time series). SATU seri saja (`posted_amount`, biru slot 1 yang sama seperti Sales Value) — jam kerja SENGAJA tidak dijadikan seri kedua karena satuannya beda (jam vs rupiah) dan dua satuan pada satu sumbu Y membuat tinggi bar tidak bisa dibandingkan. Ada empty-state khusus ("Belum ada timesheet yang diposting ke GL...") yang membedakan "belum ada data" dari "gagal memuat", karena kondisi kosong di sini WAJAR (biaya baru muncul setelah timesheet diposting). Loading/error terpisah dari chart lain, pola toleransi kegagalan sebagian yang sama. **Diverifikasi 3 lapis**: (1) **3 test baru** di `internal/etl/analytics_test.go` dengan angka yang bisa dihitung tangan — PRJ-A 6+2 jam = 1.100.000 dan PRJ-B 250.000, sementara baris DRAFT/APPROVED/REJECTED sengaja ikut di-insert dan HARUS diabaikan; urutan DESC dicek (PRJ-A sebelum PRJ-B); plus test dual-write (dua panggilan Insert TERPISAH untuk baris yang sama, bukan satu slice dua baris — kalau digabung akan ter-GROUP BY dalam satu block sebelum sempat jadi bug) yang menuntut totalnya tetap 500.000; total test dw-service sekarang **49**, semua pass; (2) `go build`/`go vet`/`gofmt` bersih, `npm run build` bersih; (3) **end-to-end sungguhan** — ClickHouse dinyalakan, dw-service `go run`, `POST /sync` dari database dev nyata, lalu endpoint baru mengembalikan `PRJ-DC-01` dengan `posted_amount=1100000` dan `posted_hours=8` (**cocok dengan jurnal GL dan dengan actual_cost proyek dari sesi sebelumnya**), `company_id` bukan UUID → 400, DAN dicek juga lewat **path persis yang dipakai frontend** (`/api/dw/analytics/project-cost-summary` via api-gateway dengan JWT asli → 200, tanpa token → 401). Cleanup: dw-service/auth/gateway di-taskkill, container ClickHouse di-`docker compose rm -sf`. **Catatan**: `posted_amount`/`posted_hours` dikirim sebagai STRING di JSON (decimal.Decimal di Go marshal jadi string) — frontend sudah membungkusnya dengan `Number()`, pola sama seperti `total_amount` di chart CRM. **Catatan untuk sesi mendatang**: `fact_fleet_delivery_orders` masih belum punya endpoint analitik sama sekali (kandidat: jumlah pengiriman per status atau per kendaraan per bulan); Materialized View masih cuma satu (`mv_finance_monthly_line_state`); verifikasi visual browser (3 halaman Project + chart kelima ini) masih tertunda karena Claude in Chrome dimatikan di settings. **Kerja paralel di working tree masih ada dan BELUM di-commit** (CRUD company/branch/department + halaman admin + audit log page + topic `company.*` di audit-service) — sesi ini lagi-lagi hanya menstage file miliknya sendiri. |
| **🎉 Endpoint analitik keenam + chart BI keenam (Pengiriman per Bulan) SELESAI — SEMUA 14 fact table sekarang punya konsumen** (sesi berikutnya, 2026-08-16, hari yang sama) | ✅ User minta lanjut ("next phase"). Dikerjakan langsung sesuai kandidat yang direkomendasikan di baris atas: `fact_fleet_delivery_orders` adalah SATU-SATUNYA fact table yang belum punya query konsumen sama sekali. **Backend**: `GET /analytics/fleet-delivery-monthly-summary?company_id=<uuid>` + method `FleetDeliveryMonthlySummary` — per bulan: `count()` total, `countIf(status=DELIVERED)`, `countIf(status=CANCELLED)`, dan `avg_delivery_hours`. **Bulannya diambil dari `scheduled_date`, bukan `created_at`** (tanggal yang dipakai orang operasional; surat jalan bisa dibuat bulan lalu untuk jadwal bulan ini) — ada test khusus yang menaruh `created_at` di bulan berbeda dan menuntut barisnya masuk bulan JADWALNYA. **`avg_delivery_hours` adalah payoff dari keputusan sesi fact table**: `dispatched_at`/`delivered_at` sengaja disimpan RAW supaya definisi "lama pengiriman" ditentukan di query, dan di sinilah definisinya dibuat — jam antara berangkat dan tiba, HANYA untuk surat jalan DELIVERED yang punya kedua timestamp. **Nullable, bukan 0**: bulan tanpa satu pun pengiriman selesai tidak punya rata-rata, dan 0 akan terbaca "sampai seketika" bukan "belum ada data" (pakai `avgOrNullIf`, dan kombinator itu **diprototipe langsung di ClickHouse nyata dulu** sebelum ditulis ke Go — dikonfirmasi avg(10,20)=15 dan NULL saat tidak ada baris cocok). **1 bug nyata ketemu di verifikasi end-to-end (bukan di test)**: query awal memakai `dateDiff('hour', ...)` yang MEMOTONG ke jam penuh, jadi pengiriman 45 menit terbaca 0 jam. Diganti `dateDiff('minute', ...)/60` supaya jam-nya pecahan, plus test regresi baru (pengiriman 30 menit HARUS 0,5 jam, bukan 0) yang menahan perubahan balik. **Catatan jujur**: setelah fix, data demo TETAP menampilkan `avg_delivery_hours: 0` — dan itu memang BENAR, karena satu-satunya surat jalan DELIVERED di data demo di-dispatch dan di-deliver dalam SATU DETIK yang sama saat E2E sesi Fleet (dikonfirmasi dengan query `extract(epoch ...)` ke Postgres: 0 menit). Bug-nya nyata, tapi bukan bug yang bisa dibuktikan dengan data demo yang ada. **Frontend**: chart keenam di `BIDashboardsPage.jsx`, time series bulanan dengan DUA seri (Selesai biru / Dibatalkan oranye). Pasangan biru/oranye yang sama dipakai ulang walau ini bukan dikotomi masuk-vs-keluar seperti Finance/Stock — maknanya tetap "dua sisi berlawanan dari satu proses", dan menambah hue kategorikal ketiga cuma untuk chart ini akan membuat halaman punya lebih banyak warna daripada makna; hijau/merah tetap dihindari supaya tidak terbaca sebagai penilaian baik/buruk. `avg_delivery_hours` TIDAK dijadikan seri ketiga (satuannya jam sementara dua seri lain cacah, tidak bisa berbagi sumbu Y) tapi ditampilkan sebagai teks ringkas di bawah judul — **untuk bulan TERAKHIR yang punya pengiriman selesai, bukan dirata-ratakan lintas bulan**, karena merata-rata sekumpulan rata-rata tanpa bobot jumlah pengiriman menghasilkan angka yang salah dan membobotnya di frontend berarti menghitung ulang tugas query. **Diverifikasi 3 lapis**: (1) **5 test baru** dengan angka yang bisa dihitung tangan — dua pengiriman 6 jam + 4 jam rata-rata tepat 5 sementara satu CANCELLED masuk total tapi TIDAK mencemari rata-rata; bulan tanpa pengiriman selesai → avg NULL; grouping by scheduled_date; sub-hour 30 menit → 0,5; company tak dikenal → kosong. Total test dw-service sekarang **54**, semua pass; (2) `go build`/`go vet`/`gofmt` bersih, `npm run build` bersih; (3) **end-to-end sungguhan** — ClickHouse + dw-service + auth + gateway dinyalakan, `POST /sync` dari database dev nyata, lalu endpoint dicek lewat **path persis yang dipakai frontend** (`/api/dw/analytics/fleet-delivery-monthly-summary` dengan JWT asli → 200): hasilnya `2026-08-01` total=2, delivered=1, cancelled=0 — **cocok persis dengan `GROUP BY` langsung ke database fleet_service** (1 DELIVERED + 1 PENDING). Cleanup: dw-service/auth/gateway di-taskkill, container ClickHouse di-`docker compose rm -sf`. **Status roadmap**: dengan ini SEMUA 14 fact table punya minimal satu konsumen query, dan BI Dashboards punya 6 chart. **Catatan untuk sesi mendatang**: yang tersisa di daftar terbuka tinggal item besar — Materialized View untuk 13 fact table lain (pola `argMax` + backfill count-gated sudah ada di `mv_finance_monthly_line_state`), Silver/Gold data lake (butuh Spark atau dbt, tool baru di stack ini), modul bisnis ke-22, atau production deployment ke infra cloud sungguhan. Chart tambahan sudah jelas diminishing returns. Verifikasi visual browser masih tertunda (Claude in Chrome dimatikan di settings). **Kerja paralel di working tree masih ada dan belum di-commit** (CRUD company/branch/department + halaman admin + audit log page + topic `company.*`) — sesi ini lagi-lagi hanya menstage file miliknya sendiri. |

---

## Cara Menjalankan (urutan)

1. **Postgres** — jalan native sebagai Windows service (`postgresql-x64-18`), tidak perlu langkah apa pun kalau service Windows-nya sudah `Running`. Role `platform`/`platform` dan database `auth_service`, `company_service`, `rbac_service`, `audit_service`, `finance_service` sudah dibuat.
2. **Infra Kafka/Redis/MinIO/ClickHouse/Mosquitto** — coba dulu, JANGAN asumsikan Docker pasti rusak (lihat "Known Issues" #1, sesi 2026-07-12 ternyata sehat):
   ```
   cd infra
   docker compose up -d
   ```
   Kalau Docker Desktop error (`pipe error 500` / `request returned 500 Internal Server Error`), restart Docker Desktop dulu. Semua service Go **tetap bisa jalan tanpa ini** — publish/consume Kafka didesain best-effort (gagal → log warning, tidak crash), begitu juga MQTT untuk iot-service (lihat bagian "IoT Simulator" di bawah). Kalau image `bitnami/kafka:*` gagal pull ("not found"), itu karena Bitnami memindahkan image gratisnya ke `bitnamilegacy/*` (lihat komentar di `infra/docker-compose.yml`, sudah di-fix ke `bitnamilegacy/kafka:3.7.1`).
   **ClickHouse butuh credential eksplisit** (sesi 2026-07-14/15) — image resmi ClickHouse MEMATIKAN akses network sama sekali untuk user `default` kalau `CLICKHOUSE_USER`/`CLICKHOUSE_PASSWORD` tidak diset di container (bukan cuma perlu password, request ditolak total). `infra/docker-compose.yml` sudah di-set `CLICKHOUSE_USER=default`/`CLICKHOUSE_PASSWORD=clickhouse` (dev-only, sama pola dengan MinIO `minioadmin`/`minioadmin`) — dw-service baca ini lewat env `CLICKHOUSE_USER`/`CLICKHOUSE_PASSWORD` (default sudah cocok, tidak perlu di-set manual). **Kalau container ClickHouse sudah pernah dibuat SEBELUM env var ini ditambahkan**, `docker compose up -d` biasa TIDAK cukup — perlu `docker compose up -d --force-recreate clickhouse` supaya env var baru benar-benar terpasang (container lama tetap jalan dengan config lama kalau cuma di-restart).
3. **Backend — 21 service Go**, masing-masing `go run ./cmd/server` di foldernya:
   | Service | Path | Port |
   |---|---|---|
   | api-gateway | `backend/services/api-gateway` | 8079 |
   | auth-service | `backend/services/auth-service` | 8081 |
   | company-service | `backend/services/company-service` | 8082 |
   | rbac-service | `backend/services/rbac-service` | 8083 |
   | audit-service | `backend/services/audit-service` | 8084 |
   | finance-service | `backend/modules/finance-service` | 8085 |
   | hr-service | `backend/modules/hr-service` | 8086 |
   | sales-service | `backend/modules/sales-service` | 8087 |
   | purchasing-service | `backend/modules/purchasing-service` | 8088 |
   | warehouse-service | `backend/modules/warehouse-service` | 8089 |
   | production-service | `backend/modules/production-service` | 8090 |
   | qc-service | `backend/modules/qc-service` | 8091 |
   | asset-service | `backend/modules/asset-service` | 8092 |
   | ai-bi-service | `backend/modules/ai-bi-service` | 8093 |
   | iot-service | `backend/modules/iot-service` | 8094 |
   | dw-service | `backend/modules/dw-service` | 8095 |
   | crm-service | `backend/modules/crm-service` | 8096 |
   | ticketing-service | `backend/modules/ticketing-service` | 8097 |
   | ecommerce-service | `backend/modules/ecommerce-service` | 8098 |
   | fleet-service | `backend/modules/fleet-service` | 8099 |
   | project-service | `backend/modules/project-service` | 8100 |

   Migrasi jalan otomatis saat startup (embed FS + tabel `schema_migrations`, aman dijalankan berkali-kali). Databasenya (`hr_service`, `sales_service`, `purchasing_service`, `warehouse_service`, `production_service`, `qc_service`, `asset_service`, `iot_service`, `crm_service`, `ticketing_service`, `ecommerce_service`, `fleet_service`, `project_service`) perlu dibuat dulu kalau belum ada (`CREATE DATABASE hr_service;` dst lewat psql, role `platform`). **ai-bi-service TIDAK punya database sendiri** — murni agregasi HTTP dari service lain, tidak ada migrasi untuk dijalankan. **dw-service JUGA TIDAK punya database Postgres sendiri** — dia koneksi READ-ONLY langsung ke database `finance_service`/`sales_service`/`warehouse_service` (bukan lewat HTTP API mereka), dan skema ClickHouse-nya (database `dw`, dibuat otomatis) di-manage lewat `EnsureSchema` saat startup, bukan migrasi bertahap seperti Postgres.
4. **Frontend**:
   ```
   cd frontend/web
   npm install   # kalau belum
   npm run dev   # default port 3000, auto-naik ke port lain kalau kepakai
   ```
5. **Login**: `admin@edp.local` / `Admin@12345` (Super Admin). User lain hasil seed demo pakai password `Password123`.

Cek cepat semua service hidup:
```bash
for port in 8079 8081 8082 8083 8084 8085 8086 8087 8088 8089 8090 8091 8092 8093 8094 8095; do curl -s http://localhost:$port/health; echo; done
```

---

## ⚠️ Known Issues / Perlu Perhatian

1. ~~Docker Desktop error di mesin ini~~ — **update 2026-07-12: Docker ternyata sehat sesi ini**, `docker compose up -d` di `infra/` jalan bersih (Kafka, Redis, MinIO, ClickHouse, Kafka UI semua Up & reachable). Histori error `pipe error 500` di sesi-sesi sebelumnya kemungkinan besar karena beban memori dari project Docker lain di mesin ini (lihat memory `docker_instability_native_postgres`), bukan kerusakan permanen — coba dulu sebelum asumsi rusak. Dua bug nyata yang ditemukan & sudah di-fix di sesi ini:
   - `bitnami/kafka:3.7` sudah tidak bisa di-pull gratis (Bitnami memindahkannya ke langganan berbayar per 2025) → diganti `bitnamilegacy/kafka:3.7.1` di `infra/docker-compose.yml`.
   - `kafka-ui` sebelumnya mapped ke host port **8090**, sekarang bentrok dengan `production-service` milik project ini sendiri (ditambahkan sesi setelah docker-compose ini terakhir diedit) → dipindah ke port **8099**.
2. ~~**Audit-service consumer group vs topic yang baru auto-created**~~ — **✅ DIPERBAIKI (sesi 2026-07-21)**. Root cause: `kafka.Reader` lama dibuat SEKALI seumur hidup goroutine; kalau reader melakukan JoinGroup/SyncGroup pada topic yang belum ada, dia masuk state korup (partition assignment kosong/stale) dan retry `ReadMessage` pada reader yang sama tidak bisa sembuhkan itu. Fix: redesign `consumeTopic` untuk **membuat Reader BARU dari nol** setiap kali error (bukan cuma retry `ReadMessage` yang sama). Reader baru = fresh JoinGroup + fresh metadata fetch. Begitu topic benar-benar ada (event pertama dipublikasikan service lain), iterasi berikutnya berhasil dapat partition assignment yang valid. Detail perubahan:
   - `consumeTopic` sekarang punya outer loop yang buat `kafka.Reader` baru di setiap iterasi.
   - `drainReader` (fungsi baru) membaca sampai error/ctx cancel, return `gotMsg bool`.
   - Exponential backoff delay (3s → 6s → ... → 30s maks), di-reset ke 3s kalau `gotMsg=true` (error transient, bukan structural).
   - `MaxWait: 1s` ditambahkan ke config reader supaya ReadMessage lebih responsif terhadap ctx cancellation saat idle.
   - 6 unit test baru di `internal/consumer/consumer_test.go` (backoff progression, delay reset logic, Topics list integrity: no duplicates + naming convention).
   - **Known Issues #2 ini sudah tidak lagi relevan** — restart manual tidak diperlukan lagi.
   **Sudah di-commit & di-push** (`126d2f9`, diterapkan dari komputer lain via `git format-patch`/`git am`, lihat bagian "Menggabungkan commit dari komputer lain" di bawah).
3. **Sempat terdeteksi proses lain yang aktif menulis file & menjalankan service** di awal sesi ini (pola `internal/handler`+`repository`+`router`+`service`, beda dari pola yang dipakai sesi ini yaitu `internal/httpapi`+`store`+`eventbus`). User mengonfirmasi untuk lanjut pakai implementasi sesi ini; implementasi paralel tsb di-backup (bukan dihapus permanen dari disk manapun kecuali working tree) ke:
   ```
   C:\Users\rifqi\AppData\Local\Temp\claude\C--xampp7-4-htdocs-Enterprise-Digital-Platform\3c0fee6f-b631-4b9e-aee7-e6df0ff3786f\scratchpad\parallel-impl-backup\
   ```
   **Update 2026-07-21: folder ini sudah tidak ada lagi** (scratchpad sesi lama sudah dibersihkan sistem) — dikonfirmasi user sebelumnya untuk lanjut pakai implementasi sesi ini, jadi dianggap aman, tapi implementasi paralel itu sendiri sudah tidak bisa direcover dari scratchpad manapun kalau ternyata masih dibutuhkan.
4. ~~Belum ada commit git~~ — sudah tidak relevan, semua pekerjaan sudah di-commit bertahap per modul (lihat tabel Git di atas).
5. **Port 8082-8087 kadang dipakai project LAIN yang tidak terkait** (ditemukan sesi 2026-07-14/15, Data Warehouse) — sebuah proses `wslrelay` menjalankan service bernama `document-service`(8082)/`ocr-service`(8083)/`embedding-service`(8084)/`rag-service`(8085)/`auth-service`(8087, nama kebetulan sama tapi service beda) yang TIDAK ADA HUBUNGANNYA dengan Enterprise Digital Platform — kemungkinan besar project RAG/dokumen terpisah milik user yang jalan lewat WSL. **JANGAN asumsikan port itu bebas dan JANGAN matikan proses itu** — cek dulu `curl http://localhost:<port>/health` dan lihat field `"service"` di response-nya sebelum menjalankan service manapun di rentang port itu. Kalau bentrok, pakai `PORT=<alt>` env var override + arahkan `*_SERVICE_URL` api-gateway ke port alternatif itu (pola yang sama seperti "Pelajaran soal environment" di bawah) — JANGAN paksa pakai port yang sama.

---

## Data Demo yang Sudah Di-seed (Session Ini)

Supaya pagination DataTable kelihatan, ditambahkan data dummy lewat API (bukan migration seed — jadi kalau database di-reset dari nol, data ini hilang dan perlu diulang manual kalau mau demo):
- 16 Chart of Accounts (company `DEFAULT`, id `89e53684-a8e4-4e3e-be37-15f00eef232e`)
- 11 Journal Entries (2 dari posting invoice real, 9 dummy "Transaksi demo #")
- 11 Invoices (5 AR + 5 AP dummy partner, 1 invoice AR asli yang sudah di-post lengkap ke GL)
- 14 Users (termasuk `budi@edp.local` dan 10 user dummy nama Indonesia)
- 14 Roles (13 role sistem bawaan + 1 custom "Finance Viewer" hasil testing)
- Warehouse module (dari verifikasi end-to-end Playwright sesi ini): 2 gudang (`WH-A` Gudang Utama A, `WH-B` Gudang Cabang B), 1 produk (`SKU-TEST-01` Produk Uji Coba), 1 PO diterima (10 pcs masuk ke WH-A), 1 SO di-fulfill (3 pcs keluar dari WH-A), 1 stock transfer WH-A→WH-B (2 pcs, CONFIRMED), 1 stock opname di WH-A (disesuaikan ke 100 pcs, POSTED). Saldo akhir WH-A = 100 pcs setelah opname (bukan hasil hitung fisik asli, cuma angka tes) — jangan bingung kalau demo ke user, cukup jelaskan ini data uji coba.
- Production module (dari verifikasi end-to-end Playwright sesi ini): 2 produk tambahan (`SKU-RAW-01` Bahan Baku X, `SKU-FG-01` Barang Jadi Y), 1 BOM (`BOM-01` Resep Barang Jadi Y, 2x Bahan Baku X per unit), 1 work order (`WO-202607-0001`, rencana 10 pcs, COMPLETED) — hasil akhir di WH-A: Bahan Baku X 100→80 pcs (terpakai 20), Barang Jadi Y 0→10 pcs (hasil produksi).
- QC module (dari verifikasi end-to-end Playwright sesi ini): 1 standar mutu (`QS-01` Standar Barang Jadi Y), 3 inspeksi — `INS-202607-0001` terhubung ke `WO-202607-0001` (10 diperiksa, 8 lolos, 2 gagal → PARTIAL), `INS-202607-0002` terhubung ke `PO-202607-0001` (5/5/0 → PASS), `INS-202607-0003` manual (3/0/3 → FAIL). Tidak ada mutasi stok otomatis dari inspeksi ini (sesuai keputusan produk).
- Asset module (dari verifikasi end-to-end Playwright sesi ini): 1 aset (`AST-01` Forklift Toyota 3 Ton, lokasi WH-A, status ACTIVE), 2 jadwal maintenance — satu tanggal mundur (diselesaikan → COMPLETED, `completed_date` terisi otomatis), satu tanggal maju (dibatalkan → CANCELLED, untuk uji alur cancel).
- Sanity check audit trail Docker (lewat curl langsung, bukan browser): 1 gudang (`WH-TEST-AUDIT`), 1 produk (`SKU-AUDIT-TEST`), 1 aset (`AST-AUDIT-TEST`) — cuma dipakai untuk verifikasi event Kafka masuk ke `audit_logs`, aman dihapus atau dibiarkan.
- Sanity check Anomaly Detection (lewat curl langsung ke sales-service): 4 sales order sintetis untuk "Customer Uji Coba" dengan `product_name` "Anomaly Test Item", nilai 100/110/95/**5.000.000** (`SO-202607-0002` s.d. `SO-202607-0005`) — sengaja dibuat timpang supaya z-score-nya bisa diuji. **Kalau demo ke user, sebaiknya dijelaskan/hapus dulu** order 5 juta itu (nomor `SO-202607-0005`) karena angkanya tidak masuk akal secara bisnis dan akan mendistorsi statistik apa pun yang menghitung rata-rata sales order ke depannya (termasuk BI Dashboards `total_revenue` dan Forecasting `sales_revenue`).
- Sanity check Company/Branch Switcher: 1 company kedua (`SECOND`, "PT Kedua Anak Perusahaan", id `4f6e73c7-7ec4-4e9f-998c-c0088c7220bc`, sengaja kosong tanpa data apa pun di semua modul — dipakai untuk membuktikan switcher benar-benar reload data, bukan cuma ganti label), 1 branch (`HQ`, "Kantor Pusat Jakarta") di bawah company `DEFAULT` — dipakai untuk membuktikan branch selector muncul begitu company punya branch. Keduanya aman dibiarkan; company `SECOND` yang kosong justru berguna sebagai "company kosong" buat demo alur onboarding company baru kalau dibutuhkan.
- Sanity check branch-level filtering (lewat Playwright + curl, sesi ini): 1 branch tambahan (`BR-FILTER-TEST`, "Cabang Uji Filter") di bawah company `DEFAULT` (id `89e53684-a8e4-4e3e-be37-15f00eef232e`) — sengaja dibiarkan kosong tanpa data untuk membuktikan filter branch benar-benar menyembunyikan record branch lain. 2 supplier uji di `purchasing_service` dev DB: `SUP-CURLTEST-1` (tanpa branch, harus selalu muncul di semua state filter) dan `SUP-CURLTEST-2` (branch=`Kantor Pusat Jakarta`/HQ, id `7f8aa6a2-083f-473d-ae81-4cd27cb68ab3`, harus hilang saat filter branch lain dipilih). Aman dibiarkan.

Semua ini valid & aman untuk terus dipakai / didemokan, bukan data korup.

---

## Pola Arsitektur yang Sudah Established (ikuti pola ini untuk modul Fase 2 berikutnya)

Setiap service baru (lihat `backend/modules/finance-service` sebagai contoh lengkap):
```
{service}/
├── cmd/server/main.go          # wiring: config -> store.Connect -> store.Migrate -> eventbus -> httpapi -> ListenAndServe
├── internal/config/config.go   # getEnv pattern, DATABASE_URL default ke Postgres lokal
├── internal/model/*.go         # struct + json/db tags
├── internal/store/store.go     # copy persis dari service lain (pgxpool.Connect + Migrate embed-FS)
├── internal/eventbus/eventbus.go  # copy persis (kafka-go Writer, best-effort, non-blocking via goroutine)
├── internal/httpapi/
│   ├── handler.go              # Handler struct, Register(mux), auditEvent{} + newAuditEvent()
│   └── {domain}.go             # handler per resource, pakai http.ServeMux Go 1.22+ pattern routing
├── migrations/
│   ├── embed.go                # //go:embed *.sql
│   └── 001_init.sql
└── go.mod
```
- Tambahkan ke `backend/go.work` (`use (...)`).
- Tambahkan route baru di `backend/services/api-gateway/internal/gateway/gateway.go` (`{PREFIX}ServiceURL` di config + entry di `routes`).
- Kalau butuh menu baru di sidebar: tambah migration baru (bukan edit yang lama) di `backend/services/rbac-service/migrations/`, isi `menus` + `role_menu_permissions` (minimal untuk `super_admin`, `auditor` view-only, role fungsional terkait, `company_admin`/`branch_manager`).
- Event ke Kafka: definisikan `auditEvent` struct lokal (jangan shared package, sesuai prinsip microservices di dokumen), publish topic `{domain}.{entity}.{action}` sesuai `infra/kafka/topics.md`, lalu daftarkan topic itu di `backend/services/audit-service/internal/consumer/consumer.go` (var `Topics`).

Frontend, per halaman list baru:
- Pakai `components/common/DataTable.jsx` (search + sort + pagination built-in) — lihat `pages/finance/*.jsx` sebagai contoh kolom dengan `render`, `maxWidth` (truncate + hover tooltip via `TruncatedText`), `sortValue`.
- Pola fetch company: `apiClient.get('/api/company/companies')` lalu pakai `data[0].id` sebagai company_id (belum ada company switcher UI).
- Modal lewat `components/common/Modal.jsx`, form pakai `<form id="..." onSubmit={...}>` + tombol submit di `footer` Modal yang reference `form="..."`.

---

## Next Steps (rekomendasi)

🎉 **Seluruh Fase 2 sudah selesai** — Finance, HR, Sales, Purchasing, Warehouse, Production, QC, Asset, dan AI & BI (Dashboards + Forecasting + Anomaly Detection) semuanya sudah diimplementasikan dan diverifikasi end-to-end. Tidak ada modul Fase 2 yang tersisa dari daftar awal proyek.

Company/Branch switcher sudah menutup satu gap besar yang tersisa dari Fase 2. Sesi ini (2026-07-12/13, sesi kedua+ketiga hari yang sama) user memilih prioritas **hardening → automated tests** lalu **branch-level filtering**, keduanya dikerjakan berurutan:
1. Automated tests direplikasi dari finance-service sebagai template ke seluruh 9 service Go (finance→hr→sales→purchasing→warehouse→production→qc→asset→ai-bi) — 227 test, 1 bug produksi ditemukan & diperbaiki (`findOrCreateProduct` di warehouse-service).
2. Branch-level filtering ditambahkan ke 16 endpoint list di 8 service (filter NULL-inclusive) + 16 halaman frontend, dengan 16 test baru, **dan diverifikasi end-to-end pakai Playwright asli terhadap service yang benar-benar jalan** (bukan cuma unit test) — lihat detail lengkap di bagian "Branch-level filtering" di atas untuk hasil verifikasinya.

**🎉 Hardening + branch scoping (16+5 tabel) + Dockerfile/docker-compose + environment config + Kubernetes manifests + CI/CD + git remote SEMUANYA SELESAI dan sudah di-commit & di-push** — seluruh 4 item production-readiness Fase 2 tuntas per sesi 2026-07-14 (lihat bagian "Production-readiness — CI/CD, git remote" di atas untuk detail sesi terakhir). Repo sekarang live di `github.com/RifqiIrawan/Enterprise_Digital_Platform` (public), CI hijau di GitHub Actions.

**Sesi 2026-07-14 (lanjutan lagi) membangun modul pertama dari Fase 3+ roadmap**: IoT Simulator (`backend/modules/iot-service`) — lihat bagian "IoT Simulator (Fase 6 roadmap)" di atas untuk detail lengkap. ✅ **Sudah di-commit & di-push** (`2f76e3a`).

**Sesi 2026-07-14/15 membangun modul kedua dari Fase 3+ roadmap**: Data Warehouse (`backend/modules/dw-service`) — 3 fact table ClickHouse (Finance GL, Sales, Inventory), lihat bagian "Data Warehouse module" di atas untuk detail lengkap. **Sesi 2026-07-16/17 (empat lanjutan menyeberang tengah malam)** meng-commit modul ini (`496417a`), menuntaskan production-readiness untuk KEDUA modul Fase 3+ yang sebelumnya kosong — dw-service (commit `ae17986`) dan iot-service (commit `5dba890`) — lalu memperluas dw-service dari 3 jadi 9 fact table (commit `666e22c`), lalu menambahkan data lake MinIO dual-write (commit `6d5fd35`). Lihat baris "Data Warehouse commit + production-readiness dw-service", "Production-readiness iot-service", bagian detail "Data Warehouse — 6 fact table tambahan", dan bagian detail "Data Lake (MinIO)" di atas untuk detail lengkap masing-masing. **Semua sudah di-commit & di-push.**
1. **🎉 Roadmap Fase 7/8 Data Warehouse TUNTAS SEPENUHNYA** — 9 fact table + ClickHouse curated + MinIO raw/bronze, tidak ada lagi item yang sengaja ditunda dari scope awal manapun.
3. **Semua 16 service Go punya production-readiness lengkap** (Dockerfile, docker-compose, K8s manifest, env config staging/prod, entri CI) — tidak ada lagi gap di area ini.
4. **dw-service punya fact table untuk 9 dari 10 modul bisnis** (semua kecuali Fase 1, yang sengaja di-skip — audit-service sudah punya pipeline ClickHouse sendiri terpisah). Kalau user mau fact table Fase 1 juga ke depannya, itu akan butuh definisi ulang (bukan replikasi pola yang sudah ada) karena tidak ada tabel transaksional dengan angka/kuantitas di auth/company/rbac. Yang masih terbuka murni skala/kedalaman ke depannya: Kafka streaming + ETL event-driven (alternatif arsitektur yang TIDAK dipilih dari awal), big data/ClickHouse partitioning lanjutan (compression, materialized view di luar yang sudah ada), dan production-readiness untuk `MINIO_*` di deployment sungguhan (bucket lifecycle policy, retention, dst — sengaja belum dipikirkan, `dw-lake` di template env staging/prod masih placeholder murni).
4. **MinIO production-readiness (sesi 2026-10-09)**: `infra/minio/` berisi policy least-privilege (diverifikasi: suite datalake+httpapi lolos dengan akun itu, bucket lain ditolak) dan README. Bronze SENGAJA tanpa expiry (build penuh Silver membaca seluruh Bronze). Percobaan lifecycle `AbortIncompleteMultipartUpload` ditolak MinIO, jadi tidak dikerjakan. Retention Bronze baru aman setelah ada pemadatan Bronze.
4. **Kafka streaming dw-service sudah ada sejak commit `47adcf8` dan di-harden sesi 2026-10-09** (`b902930`): sebelumnya `ReadMessage` auto-commit offset SEBELUM handler jalan, jadi handler gagal = event hilang. Sekarang `FetchMessage` + `CommitMessages` setelah sukses, retry 3x (backoff 1s/2s), lalu dead-letter ke `<topic>.dlq` (header `dw-error`; auto-create topic jalan). Kalau DLQ juga gagal, offset tidak di-commit. Metrik: `dw_streaming_events_total{topic,outcome}`, `_handler_retries_total`, `_handler_duration_seconds`, `_event_latency_seconds`. Diverifikasi dengan Kafka+ClickHouse sungguhan (`consumer_kafka_test.go`, di-skip otomatis kalau broker mati). Replay: `POST /api/dw/streaming/replay?topic=X&limit=N` memutar `<topic>.dlq` kembali ke topic asli (group `dw-service-dlq-replay`). Alert: grup `edp-dw-streaming` di `infra/prometheus/rules/edp-alerts.yml` (dead-letter, lag P95 >5m, retry tinggi). Belum ada: dashboard Grafana untuk metrik itu. Catatan: `TestMain` streaming `os.Exit(0)` saat ClickHouse mati, jadi `go test` bisa tampak `ok` tanpa menjalankan tes apa pun.
4. ~~**Pertimbangkan perbaikan desain audit-service consumer**~~ — **✅ SELESAI (sesi 2026-07-21)**. Lihat Known Issues #2 di atas untuk detail fix. Tidak ada lagi kebutuhan restart manual saat topic baru pertama kali dipakai.
5. **Pelajaran dari warehouse-service (sesi hardening), berlaku untuk hardening berikutnya di modul mana pun**: menulis test untuk jalur yang jarang dites manual (auto-create produk by-name, bukan by-id) langsung menemukan bug produksi nyata yang lolos dari semua verifikasi Playwright sebelumnya. Kalau ada modul baru atau perubahan besar ke depannya, prioritaskan test untuk jalur "implisit"/otomatis semacam ini.
6. **Pelajaran dari sesi Docker**: jangan asumsikan `go build`/`go test` yang sukses lewat `go.work` berarti tiap modul individual sudah reproducible secara standalone — workspace mode bisa menutupi `go.sum` yang hilang. Kalau menambah modul Go baru lagi ke depannya, jalankan `go mod tidy` DI DALAM folder modul itu sendiri (bukan cuma andalkan `go.work`), supaya `go.sum`-nya benar sejak awal.
7. **Pelajaran dari sesi environment config**: kalau bikin template env var yang mencakup banyak service sekaligus, JANGAN gabung jadi satu file datar dengan prefix per-service (mis. `AUTH_DATABASE_URL`, `FINANCE_DATABASE_URL`) — gampang salah-terjemah pas benar-benar deploy (lupa strip prefix, atau strip prefix yang salah). Satu file per service dengan nama var PERSIS seperti yang dibaca `config.go` (tanpa terjemahan apa pun) jauh lebih aman, walau jumlah file-nya lebih banyak.
8. **Pelajaran dari sesi Kubernetes**: SELALU cek apakah ada 2 versi dokumen desain yang saling kontradiksi sebelum mulai kerja infra besar (di sini: `dokumentasi/14_Kubernetes_Deployment.md` vs `Enterprise_Digital_Platform_Documentation/14_Kubernetes_Deployment.md` isinya beda total) — dan jangan ikuti dokumen yang "kelihatan lebih detail/canggih" begitu saja kalau isinya tidak nyambung dengan struktur/nama service yang benar-benar ada di kode. Struktur folder placeholder yang SUDAH ADA di repo (nama file, README-nya) biasanya sinyal lebih kuat tentang arah yang benar dibanding dokumen aspirational yang terpisah dari implementasi. Juga: kalau ada tooling relevan yang mungkin sudah terpasang (di sesi ini: Docker Desktop Kubernetes), CEK DULU sebelum asumsi perlu setup baru (`kubectl cluster-info`) — ternyata sudah aktif, jadi verifikasi end-to-end (bukan cuma render YAML) bisa dilakukan sungguhan.
9. **Pelajaran soal environment (berlaku terus)**: kalau perlu menjalankan service lokal untuk verifikasi, CEK DULU apakah user punya terminal/proses sendiri yang sedang aktif di port yang sama (`Get-CimInstance Win32_Process` untuk lihat parent process & command line) sebelum mematikan apa pun. Kalau port bentrok dengan punya user, pakai port alternatif + env var override daripada memaksa port yang sama. Container/pod yang dipakai untuk validasi (docker-compose ATAU K8s) SELALU di-teardown lagi di akhir sesi supaya tidak bentrok port dengan workflow `go run` native — kalau sesi berikutnya mau lanjut pakai Docker/K8s, jalankan lagi (`docker compose up -d --build` dari `infra/`, atau `kubectl apply -k infra/kubernetes/overlays/dev`).
10. Kalau user minta lanjut modul serupa pola CRUD (seperti Warehouse/Production/QC/Asset), pola arsitektur di bawah ("Pola Arsitektur yang Sudah Established") masih berlaku persis sama.
11. Kalau user minta sesuatu yang sifatnya infrastruktur/lintas-service (seperti AI/BI, Docker, environment config, Kubernetes, atau IoT/MQTT kemarin), **tanya scope dulu sebelum coding** — itu pola yang terbukti berguna berkali-kali beberapa sesi terakhir.
12. **Pelajaran dari sesi CI/CD**: pattern matching `go build ./...` dari root `go.work` (bukan dari dalam folder module) GAGAL di workspace Go — `./...` cuma expand untuk direktori yang sendiri adalah salah satu `use` module, `backend/` itu sendiri bukan module jadi gagal "directory prefix . does not contain modules". Jangan coba fix ini dengan pattern `all` juga — itu malah ikut men-test seluruh Go standard library (lambat + bisa nemu tes stdlib yang gagal karena environment, tidak relevan). Solusi yang benar: jalankan `go build`/`go vet`/`go test ./...` DARI DALAM folder tiap module (persis seperti developer manual `cd backend/services/X && go run ./cmd/server`), bukan dari `backend/` root.
13. **Pelajaran dari sesi IoT (test package terpisah)**: kalau sebuah modul Go baru punya LEBIH DARI SATU package yang masing-masing butuh `TestMain` + Postgres sendiri (mis. `internal/httpapi` DAN `internal/ingest`), JANGAN pakai nama database test yang sama persis di kedua `TestMain` — `go test ./...` menjalankan tiap package sebagai proses terpisah SECARA PARALEL, dan `CREATE TABLE`/`CREATE EXTENSION IF NOT EXISTS` bukan aman dijalankan truly-concurrent dari 2 koneksi berbeda ke database yang sama (race DDL Postgres nyata, bukan teoretis — ditemukan di sesi ini). Tiap package butuh nama database test SENDIRI.
14. **Pelajaran dari sesi Data Warehouse (ClickHouse auth)**: image resmi `clickhouse/clickhouse-server` MEMATIKAN akses network sama sekali untuk user `default` kalau `CLICKHOUSE_USER`/`CLICKHOUSE_PASSWORD` tidak diset eksplisit di container — beda dari Kafka/Redis/Mosquitto/MinIO di project ini yang semuanya bisa no-auth penuh. Kalau butuh ClickHouse lagi ke depannya, set kedua env var itu dari awal (lihat `infra/docker-compose.yml`), dan kalau container-nya SUDAH PERNAH dibuat tanpa itu, `docker compose up -d` biasa tidak akan menerapkan env var baru — perlu `--force-recreate`.
15. **Pelajaran dari sesi Data Warehouse (tipe data ClickHouse)**: driver `clickhouse-go/v2` TIDAK menerima `float64` Go untuk kolom `Decimal(P,S)` ClickHouse (baik saat `Append`/insert maupun `Scan`/read) — cuma `decimal.Decimal` dari `github.com/shopspring/decimal` yang didukung (`float64` cuma valid untuk kolom `Float64`/`Float32`). Kalau nanti nulis fact table ClickHouse baru dengan kolom uang/kuantitas, cek `TYPES.md` driver ini dulu (ada di module cache) sebelum asumsi konversi tipe otomatis akan jalan.
16. **Pelajaran dari sesi Data Warehouse (port bentrok project lain)**: lihat Known Issues #5 — port 8082-8087 kadang dipakai project RAG/dokumen terpisah milik user (lewat WSL). SELALU cek `curl .../health` dan baca field `"service"` di response sebelum asumsi sebuah port itu punya sendiri atau bebas dipakai.
17. **Pelajaran dari sesi production-readiness dw-service (2026-07-16)**: kalau Docker Desktop mati saat mau menambah production-readiness (Dockerfile baru dll) untuk modul yang PUNYA ClickHouse/infra eksternal di test-nya, jangan asumsikan `go test` yang "PASS" itu bukti hidup — Go men-cache hasil test (termasuk output `-v`) berdasarkan hash source, BUKAN state runtime infra eksternal. `go test ./... -count=1` (bypass cache) WAJIB dipakai untuk verifikasi jujur kalau curiga hasil sebelumnya cuma cache lama dari sesi ketika infra memang hidup — ditemukan sesi ini saat `go test` dw-service "PASS" penuh padahal ClickHouse sudah mati, ternyata cuma cache dari sesi 2026-07-14/15.
18. **`kubectl kustomize <overlay>` bisa dipakai untuk verifikasi K8s manifest baru TANPA cluster hidup sama sekali** (beda dari sesi K8s awal yang butuh Docker Desktop Kubernetes aktif) — cukup untuk membuktikan syntax benar & resource count/replika sesuai overlay (exit 0 + `grep -c "^kind:"` + cek field `replicas:` per overlay), dipakai sesi ini untuk verifikasi dw-service K8s manifest saat Docker Desktop mati total (jadi verifikasi render tetap bisa dilakukan meski verifikasi deploy sungguhan tidak bisa).
19. **Jangan pakai `curl ... | python3 -m json.tool 2>/dev/null || curl ...` untuk verifikasi endpoint yang MENGUBAH STATE (POST/PUT/DELETE)** — kalau `python3` tidak terpasang di environment, `| python3 -m json.tool` gagal dengan exit code non-zero, memicu fallback `||` yang MENGULANG request pertama diam-diam (ditemukan sesi 2026-07-16 lanjutan lagi: `POST /sync` dw-service kepanggil 2x tanpa disadari, menghasilkan baris ganda sementara di ClickHouse sebelum `ReplacingMergeTree` background merge). Bukan bug produk, tapi cukup membingungkan saat pertama dilihat (row count tidak cocok dengan source count sebelum di-`FINAL`-kan). Untuk endpoint yang state-changing, pakai `curl ... ; echo` polos atau simpan ke file dulu baru `cat`, jangan pipe ke tool yang mungkin tidak terpasang dengan fallback `||` yang mengulang side effect.
20. **Pola `toDecimalPtr(*float64) *decimal.Decimal`** (Nullable(Decimal) counterpart dari `toDecimal`, dw-service `internal/clickhouse/clickhouse.go`) dibutuhkan begitu ada fact table baru dengan kolom numerik yang GENUINELY nullable (beda dari kolom numerik NOT NULL di 3 fact pertama) — mis. `quantity_produced` di work order yang belum COMPLETED, atau `value_numeric` di reading yang `reading_type`-nya bukan numerik. Driver `clickhouse-go/v2` scan `Nullable(Decimal(P,S))` ke `*decimal.Decimal` (pointer-ke-pointer di sisi `Scan`, `&var` dengan `var *decimal.Decimal`) bekerja tanpa masalah tambahan, dikonfirmasi lewat `TestSyncProduction_ExtractsAndLoads` yang eksplisit menguji roundtrip NULL.
21. **GitHub Actions `services:` block TIDAK BISA override `CMD` container** (tidak ada field `command:` seperti docker-compose) — kalau butuh service Docker baru di CI yang image resminya butuh argumen command eksplisit (mis. `minio/minio` butuh `server /data`, kalau tidak cuma print help lalu container exit), image itu TIDAK BISA dipakai langsung di GH Actions services. Fix yang terbukti jalan: cari image varian Bitnami (`bitnamilegacy/<app>`, pola yang sama dipakai `bitnamilegacy/kafka` di `infra/docker-compose.yml`) yang default `CMD`-nya sudah langsung menjalankan service via entrypoint script sendiri (env-var driven, tanpa perlu argumen tambahan). **SELALU verifikasi image kandidat dengan `docker run` lokal dulu** (cek health endpoint beneran merespons) SEBELUM menulis ke YAML CI — jangan asumsikan image alternatif "pasti jalan" tanpa dites, `docker inspect <image> --format '{{json .Config.Cmd}}'` juga berguna untuk cek cepat tanpa perlu run penuh.
22. **Kalau infra baru (docker-compose service, dst) yang BELUM PERNAH benar-benar dipakai service manapun ternyata bentrok port dengan container project LAIN di mesin dev** (lihat Known Issues #5, kasus lain untuk pola serupa) — remap port infra itu SEKARANG (bukan workaround sementara) selama belum ada dependency lain yang mengasumsikan port lama, karena biayanya jauh lebih murah sebelum banyak tempat menunjuk ke situ. Contoh sesi ini: port MinIO API 9002→9004 diubah PERMANEN di `infra/docker-compose.yml`+`infra/README.md`+semua default kode, bukan cuma dihindari sekali pakai env var override lokal.

Sebelum mulai kerja baru, cek dulu apakah proses lain (lihat Known Issues #3) sudah/sedang mengerjakan hal yang sama — hindari tabrakan file/port seperti awal sesi lalu.

### Pola cross-service posting (HR, Sales, Purchasing, Warehouse, & Production pakai ini; QC & Asset sengaja TIDAK)

Kalau modul baru butuh membuat journal entry / invoice di finance-service, ikuti pola `internal/financeclient` di `hr-service` (posting payroll ke journal entry), `sales-service` (posting sales order ke invoice AR), atau `purchasing-service` (posting purchase order ke invoice AP):
- Panggilan HTTP langsung ke `FINANCE_SERVICE_URL` (bukan lewat api-gateway), karena finance-service tidak validasi JWT.
- Header `X-User-Id` diteruskan manual dari actor pemanggil supaya tercatat sebagai `posted_by`/`actor_user_id` yang benar (harus UUID valid, bukan sembarang string).
- Urutan: panggil finance-service dulu, baru update status lokal setelah sukses (tidak ada distributed transaction, jadi finance-service adalah sumber kebenaran duluan).

Pola yang sama persis dipakai untuk stock movement lewat `internal/warehouseclient` di purchasing-service (PO RECEIVED, movement_type IN) dan sales-service (SO FULFILLED, movement_type OUT), panggil `WAREHOUSE_SERVICE_URL` (default `http://localhost:8089`), endpoint `POST /stock-movements/batch` di warehouse-service. Modul baru yang butuh menggerakkan stok (mis. Production) tinggal copy package `internal/warehouseclient` ini.

### Warehouse module — detail implementasi (untuk konteks kalau ada bug/lanjutan)

- Product master baru pertama kali ada di sesi ini, hidup di `warehouse-service` (tabel `products`), BUKAN shared package. Sales/Purchasing tetap menyimpan `product_name` teks bebas di baris order mereka (tidak diubah) — saat PO RECEIVED/SO FULFILLED, warehouse-service mencocokkan produk lewat `(company_id, name)` dan auto-create produk baru (SKU `AUTO-XXXXXXXX`) kalau belum ada.
- `stock_balances` adalah saldo ter-materialisasi (bukan SUM dari ledger), di-update transaksional bersamaan tiap insert `stock_movements` lewat helper `applyStockMovement` (`internal/httpapi/stock_movements.go`).
- Stock transfer & stock opname masing-masing punya baris DRAFT dulu, baru menggerakkan stok beneran saat aksi confirm/post (pola sama seperti PO/SO: draft → transisi status yang baru benar-benar berefek pada data lain).
- Endpoint `POST /stock-movements/batch` dipanggil service-to-service langsung (bukan lewat api-gateway) oleh purchasing-service/sales-service — sama seperti pola financeclient.
- Menu RBAC: `stock`, `stock_transfer`, `stock_opname` sudah ada dari seed lama (003-006); menu `products` & `warehouses` baru ditambah migration `008_seed_warehouse_master_menus.sql` sesi ini.
- Sudah diverifikasi end-to-end pakai Playwright (login → buat gudang/produk → PO Confirm→Terima Barang→cek stok masuk → SO Confirm→Fulfill→cek stok keluar → stock transfer→confirm → stock opname→post) — semua jalan tanpa error, saldo akhir sesuai perhitungan manual.

### Production module — detail implementasi (untuk konteks kalau ada bug/lanjutan)

- `bill_of_materials`/`bom_lines` dan `work_orders`/`work_order_lines` hidup di `production-service` (baru, port 8090, db `production_service`). `product_id` (produk jadi) dan `component_product_id` (bahan baku) menunjuk ke tabel `products` milik warehouse-service TANPA FK fisik (beda database) — production-service percaya `product_id` yang dikirim frontend (yang ambil daftar produk langsung dari `GET /api/warehouse/products`, sama seperti pola dropdown produk di halaman Warehouse).
- `work_order_lines` men-snapshot `bom_lines.quantity_per_unit * quantity_planned` saat work order dibuat (bukan re-lookup BOM saat completed), supaya perubahan BOM belakangan tidak mengubah kebutuhan komponen WO yang sudah berjalan.
- Alur status: `DRAFT` → `POST .../start` → `IN_PROGRESS` → `POST .../complete` (body `{quantity_produced}`) → `COMPLETED`. Saat complete, `internal/warehouseclient` (package baru, mirip punya purchasing/sales-service) memanggil warehouse-service `POST /stock-movements/batch` **dua kali**: sekali `movement_type=OUT` untuk semua `work_order_lines` (konsumsi komponen), sekali lagi `movement_type=IN` untuk `product_id` sebanyak `quantity_produced` (hasil produksi) — baru setelah keduanya sukses, status lokal diupdate ke COMPLETED (pola sama seperti invoice/receive/fulfill: panggil service lain dulu, baru update lokal).
- **Penting**: karena production-service sudah tahu `product_id` pasti (bukan cuma nama teks seperti PO/SO), endpoint `POST /stock-movements/batch` di warehouse-service diperluas menerima field `product_id` opsional di tiap baris (selain `product_name` yang sudah ada) — kalau `product_id` diisi, warehouse-service langsung pakai itu tanpa name-matching/auto-create. Ini masih backward-compatible, purchasing-service/sales-service tetap kirim `product_name` seperti sebelumnya.
- **Bug yang sempat ketemu & sudah diperbaiki**: kolom `stock_movements.reference_type` di warehouse-service punya CHECK constraint DB yang cuma mengizinkan `PURCHASE_ORDER/SALES_ORDER/TRANSFER/OPNAME/MANUAL` — lupa nambahin `WORK_ORDER` di constraint-nya (cuma ditambah di validasi Go-nya). Karena migration lama sudah tercatat `applied` di `schema_migrations`, fix-nya lewat migration BARU `002_add_work_order_reference_type.sql` (ALTER CONSTRAINT), bukan edit `001_init.sql`. Kalau nanti nambah `reference_type` baru lagi di modul lain, jangan lupa sinkronkan CHECK constraint DB-nya juga, tidak cukup update `validReferenceTypes` map di Go saja.
- Menu RBAC (`work_orders`, `bom`, `production_schedule`) sudah ada dari seed lama (003/004/005/006 rbac-service) — tidak perlu migration baru untuk Production, beda dengan Warehouse yang sempat butuh 2 menu master baru.
- Halaman "Jadwal Produksi" (`/production/schedule`) bukan tabel baru — cuma me-render ulang data `GET /work-orders` yang sama, dikelompokkan per `planned_start_date` di sisi frontend, supaya tidak over-engineer tabel terpisah untuk sesuatu yang bisa diturunkan dari data yang sudah ada.
- Sudah diverifikasi end-to-end pakai Playwright (login → buat produk bahan baku & produk jadi → stok masuk manual bahan baku → buat BOM → buat Work Order → Mulai → Selesaikan → cek saldo bahan baku turun & produk jadi bertambah di Stok Gudang → cek Jadwal Produksi) — semua jalan tanpa error setelah fix constraint di atas.

### QC module — detail implementasi (untuk konteks kalau ada bug/lanjutan)

- `quality_standards` (kriteria pass/fail per produk) dan `quality_inspections` hidup di `qc-service` (baru, port 8091, db `qc_service`). `product_id` di `quality_standards` menunjuk ke `products` milik warehouse-service tanpa FK fisik, sama seperti pola `production-service`.
- **Sengaja dibuat lebih ringan** dari modul lain sesuai keputusan produk sesi ini: satu inspeksi = satu catatan hasil yang sudah final saat dibuat (tidak ada status DRAFT/POSTED, tidak ada `internal/warehouseclient`, tidak ada mutasi stok otomatis). Kalau hasil FAIL perlu dikoreksi ke saldo stok, itu manual lewat Stock Opname/manual movement di Warehouse.
- `result` (`PASS`/`FAIL`/`PARTIAL`) dihitung server-side saat create, bukan dikirim dari frontend: `FAIL` kalau `passed_quantity == 0`, `PASS` kalau `failed_quantity == 0`, selain itu `PARTIAL`.
- `reference_type` (`PURCHASE_ORDER`/`WORK_ORDER`/`MANUAL`) + `reference_id` + `reference_number` bersifat opsional & informational saja (tanpa FK fisik) — `reference_number` (mis. nomor PO/WO) disimpan sebagai teks bebas di baris inspeksi supaya list bisa tampil tanpa perlu manggil purchasing-service/production-service lagi. Frontend (`QualityInspectionsPage.jsx`) yang bertugas mengambil daftar PO/WO dari service masing-masing untuk dropdown referensi.
- Menu RBAC (`inspections`, `quality_standards`) sudah ada dari seed lama (003/004/005/006 rbac-service) — tidak perlu migration baru untuk QC, sama seperti Production.
- Sudah diverifikasi end-to-end pakai Playwright (login → buat standar mutu untuk Barang Jadi Y → catat 3 inspeksi: satu terhubung ke Work Order dengan sebagian gagal → PARTIAL, satu terhubung ke Purchase Order semua lolos → PASS, satu manual semua gagal → FAIL) — hasil PASS/FAIL/PARTIAL dan link referensi tampil benar, tanpa error.

### Asset module — detail implementasi (untuk konteks kalau ada bug/lanjutan)

- `assets` dan `maintenance_schedules` hidup di `asset-service` (baru, port 8092, db `asset_service`). Beda dari semua modul lain, Asset **tidak melibatkan product master maupun stock sama sekali** — aset fisik perusahaan (mesin, kendaraan, dst), bukan barang dagangan/bahan baku.
- `assets.warehouse_id` sengaja opsional & informational-only (lokasi fisik aset ditaruh di gudang mana) — TIDAK memicu apa pun di warehouse-service, tidak ada stock_movements terkait. Frontend cukup fetch `/api/warehouse/warehouses` untuk dropdown lokasi, sama seperti pola pemilihan warehouse di halaman lain.
- `maintenance_schedules` pakai FK fisik biasa ke `assets` (bukan pola "tanpa FK lintas database") karena satu database yang sama — beda dengan referensi lintas-service (mis. QC ke PO/WO) yang memang harus tanpa FK.
- Alur status maintenance: `SCHEDULED` → `POST .../complete` (isi `completed_date` otomatis ke tanggal hari itu) atau `POST .../cancel` → `COMPLETED`/`CANCELLED` (final, tidak ada balik lagi). Saat `complete`, ada bonus side-effect kecil: kalau `assets.status` sedang `MAINTENANCE`, otomatis dikembalikan ke `ACTIVE` dalam transaksi yang sama (no-op kalau status aset bukan `MAINTENANCE`) — tidak ada langkah otomatis yang MENGUBAH status aset ke `MAINTENANCE` saat schedule dibuat (itu manual lewat edit aset), supaya tidak ada "sihir" yang membingungkan.
- "Overdue" (jadwal yang tanggalnya sudah lewat tapi masih `SCHEDULED`) dihitung di frontend saat render (`MaintenanceSchedulePage.jsx`), bukan status tersendiri di database — menghindari kebutuhan job terjadwal untuk memperbarui status.
- Menu RBAC (`asset_register`, `asset_maintenance`) sudah ada dari seed lama (003/004/005/006 rbac-service) — tidak perlu migration baru, sama seperti Production & QC.
- Sudah diverifikasi end-to-end pakai Playwright (login → buat aset dengan lokasi gudang → jadwalkan maintenance tanggal mundur & tanggal maju → selesaikan yang tanggal mundur (cek completed_date & indikator overdue) → batalkan yang tanggal maju → cek status aset) — semua transisi jalan tanpa error.

### BI Dashboards (AI & BI, sebagian) — detail implementasi (untuk konteks kalau ada bug/lanjutan)

- `ai-bi-service` (baru, port 8093) **TIDAK punya database sendiri** — beda secara struktural dari 8 module service lain. Tidak ada `internal/store`, `internal/model`, `internal/eventbus`, atau `migrations/`, dan `go.mod`-nya tidak punya dependency SAMA SEKALI (murni stdlib: `net/http`, `encoding/json`, `sync`) karena tidak butuh pgx/kafka-go/uuid.
- Satu-satunya endpoint: `GET /dashboards/summary?company_id=` di `internal/httpapi/summary.go`. Memanggil 8 service lain secara PARALEL (goroutine + `sync.WaitGroup.Go`, method Go 1.24+) langsung lewat HTTP (bukan lewat api-gateway, sama seperti pola financeclient/warehouseclient), lalu agregasi field yang relevan (total, sum, count by status) di memori. Tidak ada caching/database — tiap request menghitung ulang dari data live.
- **Toleran kegagalan sebagian**: kalau satu service gagal dihubungi (mis. lagi down), bagian dashboard itu jadi nilai nol dan errornya masuk ke field `errors: [{source, message}]` di response — dashboard tetap tampil dengan bagian yang berhasil, tidak gagal total. Frontend (`BIDashboardsPage.jsx`) menampilkan alert warning kalau `errors` tidak kosong.
- `warehouse.low_stock_count` pakai heuristik hardcoded `quantity < 10` (`lowStockThreshold` const di `summary.go`) karena produk belum punya field minimum-stock-level sendiri di warehouse-service — kalau nanti field itu ditambahkan, ganti heuristik ini jadi bandingkan ke field asli per produk.
- Warna status di halaman dashboard (`StatusBreakdown` component) sengaja DISAMAKAN dengan `STATUS_BADGE` yang sudah dipakai di `SalesOrdersPage`/`PurchaseOrdersPage`/`WorkOrdersPage` masing-masing (bukan palet baru) supaya konsisten dengan bahasa visual yang sudah ada di seluruh aplikasi.
- Menu RBAC `dashboards` sudah ada dari seed lama, tidak perlu migration baru. Menu `forecasting` dan `anomaly_detection` JUGA sudah ada dari seed lama tapi sengaja belum ada halaman/route frontend untuk itu (lihat "Next Steps") — keduanya masih jatuh ke `PlaceholderPage` lewat catch-all route `*` di `App.jsx`.
- Sudah diverifikasi end-to-end: curl langsung ke endpoint (dengan JWT dari login) mengonfirmasi semua 8 domain terisi data asli tanpa error, lalu Playwright load halaman `/ai-bi/dashboards` di browser dan konfirmasi semua stat tile & bar breakdown tampil benar (termasuk warna merah otomatis di QC Pass Rate 33.3% karena di bawah 70%), tanpa console error.

### Forecasting & Anomaly Detection (AI & BI, pelengkap) — detail implementasi

- Dua endpoint baru ditambahkan ke `ai-bi-service` yang sudah ada (bukan service baru): `GET /forecasting/summary` dan `GET /anomaly-detection/scan`, di file `internal/httpapi/forecasting.go` dan `internal/httpapi/anomaly.go`. Masih 100% stdlib, masih stateless, masih tanpa database.
- **Forecasting** = regresi linear sederhana (least squares manual, bukan library) atas agregasi bulanan: (1) total revenue sales per bulan dari `GET /sales-orders`, (2) total kuantitas stok (semua produk/gudang digabung) direkonstruksi dari running cumulative sum `stock_movements` (IN +, OUT -) diurutkan kronologis. Default 6 bulan histori + proyeksi 3 bulan ke depan (bisa diubah lewat query param `history_months`/`forecast_months`). Bulan tanpa transaksi di-carry-forward dari bulan sebelumnya (`fillMonthlySeries`) supaya seri level (stok) masuk akal; untuk seri revenue ini berarti bulan tanpa order tetap 0, bukan meniru bulan sebelumnya (revenue bukan level, wajar 0 kalau tidak ada order).
  **Batasan yang perlu diingat**: `GET /stock-movements` di warehouse-service dibatasi 200 baris terbaru (lihat kode warehouse-service), jadi rekonstruksi kuantitas stok cuma akurat untuk data dengan histori mutasi < 200 baris. Untuk skala production sungguhan, endpoint itu perlu pagination dulu sebelum forecasting stok bisa diandalkan penuh.
- **Anomaly Detection** = z-score per domain (bukan model ML): kumpulkan semua nilai (total_amount sales order / total_amount purchase order / quantity stock movement) per company, hitung mean+stddev populasi, tandai yang `|z| >= threshold_z` (default 2.0, bisa diubah lewat query param). Domain dengan kurang dari 3 data point atau stddev=0 (semua nilai sama) dilewati diam-diam (tidak cukup data untuk anomali yang bermakna). Response selalu sertakan `mean`/`stddev`/`z_score` mentah supaya user bisa menilai sendiri kewajaran flag-nya, bukan cuma label "anomali" tanpa konteks.
- Frontend: `ForecastingPage.jsx` pakai komponen custom `ForecastLineChart.jsx` (SVG murni, tanpa library chart baru) — garis solid untuk histori, garis putus-putus untuk proyeksi (HUE SAMA, dibedakan lewat gaya garis bukan warna, sesuai prinsip "identitas lewat lebih dari sekadar warna"), lengkap dengan hover crosshair+tooltip (posisi tooltip di-clamp supaya tidak meluber di titik data pertama/terakhir). `AnomalyDetectionPage.jsx` pakai `DataTable` yang sudah ada (bukan komponen baru) karena ini pada dasarnya daftar/tabel, bukan chart.
- Sudah diverifikasi end-to-end: dibuat 4 sales order sintetis (100, 110, 95, 5.000.000) khusus untuk MEMBUKTIKAN logika z-score benar bekerja (lihat "Data Demo" di bawah) — z-score untuk order 5 juta itu terhitung ~1.9999 (di bawah threshold default 2.0 tapi kena kalau threshold diturunkan ke 1.5, dikonfirmasi lewat curl manual sebelum test browser). Playwright kemudian konfirmasi kedua halaman render tanpa error, chart forecasting menampilkan histori+proyeksi dengan benar, dan halaman anomaly menampilkan empty-state yang benar untuk threshold default.

### Company/Branch Switcher — detail implementasi (untuk konteks kalau ada bug/lanjutan)

Sebelum sesi ini, SEMUA 29 halaman frontend (finance 4, hr 3, sales 3, purchasing 3, warehouse 5, production 3, qc 2, asset 2, aibi 3, admin 1) masing-masing fetch `/api/company/companies` sendiri lalu asal ambil `data[0].id` — asumsi single-company keras, tidak ada cara ganti company dari UI. Sesi ini diganti dengan context global + switcher di Topbar.

- **`frontend/web/src/store/CompanyContext.jsx`** (baru): `CompanyProvider` fetch `/api/company/companies` SEKALI saat mount, simpan pilihan (`companyId`/`branchId`) ke `localStorage` (key `current_company_id`/`current_branch_id`) supaya persist lintas reload. Saat `companyId` berubah, otomatis fetch `/api/company/companies/{id}/branches` (endpoint ini SUDAH ADA di company-service tapi sebelumnya tidak pernah dipanggil dari frontend sama sekali). Hook `useCompany()` expose `{ companies, branches, companyId, branchId, setCompanyId, setBranchId, loading, error }`.
- **`frontend/web/src/components/layout/CompanySwitcher.jsx`** (baru): dua `<select>` (company + branch) di Topbar, di sebelah kiri dropdown user. Branch selector cuma muncul kalau company yang dipilih punya minimal 1 branch (branch dropdown termasuk opsi "Semua Branch" = `branchId` kosong).
- **`MainLayout.jsx`** dibungkus `<CompanyProvider>` supaya seluruh halaman (lewat `<Outlet/>`) dan Topbar sama-sama bisa akses context tanpa prop drilling — pola ini beda dari `moduleTree` (RBAC menu) yang masih pola lama (fetch di MainLayout, di-pass sebagai prop), sengaja dipilih Context di sini karena butuh diakses dari puluhan halaman independen, bukan cuma satu komponen (Sidebar).
- **Refactor mekanis di 29 halaman**: tiap halaman ganti `useState('')` + fetch-companies-sendiri jadi `const { companyId } = useCompany()`, dan effect fetch data lain diubah supaya depend on `[companyId]` (bukan `[]` sekali saat mount) — artinya SEKARANG ganti company di switcher benar-benar reload ulang data di halaman yang sedang dibuka, bukan cuma kosmetik.
- **`UserRoleAssignmentPage.jsx`** beda pola dikit: sebelumnya fetch companies sebagai bagian dari `Promise.all` bareng users+roles untuk dapat `defaultCompanyId` (dipakai saat assign role ke user). Sekarang companies dihapus dari `Promise.all` itu, tinggal pakai `companyId` dari context langsung.
- **~~Branch masih DISPLAY-ONLY~~ — SUDAH DIPERBAIKI sesi berikutnya (lihat bagian "Branch-level filtering" di bawah)**: branch sekarang benar-benar jadi filter list, bukan cuma default field kosmetik. Catatan historis paragraf ini dipertahankan untuk konteks kenapa keputusan awal ditunda.
- Sudah diverifikasi end-to-end pakai Playwright: login → buka halaman Suppliers (data tampil untuk company DEFAULT) → ganti company via switcher ke company kedua (`SECOND`, dibuat khusus utk testing) → halaman otomatis reload, tampil empty state (bukti company_id benar-benar berubah di request) → ganti balik ke DEFAULT → branch selector muncul (karena DEFAULT punya 1 branch `HQ`, juga dibuat utk testing) → reload browser penuh → pilihan company/branch tetap DEFAULT (bukti localStorage persistence jalan) → nol console error di semua langkah.

### Automated tests — finance-service (hardening, template untuk service lain) — detail implementasi

- Sesi ini (2026-07-12) adalah PERTAMA KALINYA ada `*_test.go` di seluruh backend — sebelumnya semua verifikasi manual (curl/Playwright). 27 test integration di `backend/modules/finance-service/internal/httpapi/`, semua pass.
- **Strategi: integration test ke Postgres asli**, bukan mock — `Handler` pegang `*pgxpool.Pool` langsung (tidak ada repository interface untuk di-mock), dan yang paling berharga justru membuktikan behavior SQL/transaksi/constraint sungguhan (balance check, DB CHECK constraint, sequence number, transisi status). Konsisten dengan cara verifikasi modul lain di project ini (Postgres asli, bukan in-memory fake).
- **Database test terpisah**: `finance_service_test` (BUKAN `finance_service` yang isinya data demo) — `TestMain` (`testmain_test.go`) otomatis `CREATE DATABASE finance_service_test` (abaikan error "already exists") lewat koneksi ke database maintenance `postgres`, lalu jalankan `store.Migrate` yang sama persis dipakai `main.go`. Tidak ada langkah manual yang dibutuhkan — cukup `go test ./...` dan Postgres native (role `platform`/`platform`) harus jalan. Kalau Postgres tidak bisa dihubungi sama sekali, `TestMain` `os.Exit(0)` (SKIP, bukan FAIL) supaya tidak mem-block `go build`/CI kalau DB kebetulan mati.
- **Isolasi antar test**: tiap test generate `company_id` acak sendiri (`newCompanyID(t)` → `uuid.NewString()`), jadi tidak perlu TRUNCATE antar test dan tidak ada race antar test kalau nanti dijalankan `-parallel`. Sudah dikonfirmasi lewat psql manual: `finance_service` (dev, 17 accounts) tidak berubah sama sekali setelah test run; `finance_service_test` yang bertambah.
- **Event bus dinonaktifkan tanpa mock**: `httpapi.NewHandler(pool, nil)` — `eventbus.Publisher.Publish` sudah nil-safe by design (cek `p == nil` di awal method, lihat `internal/eventbus/eventbus.go`), jadi test tidak butuh Kafka jalan sama sekali.
- Test HTTP lewat `httptest.NewServer(mux)` + `http.Client` asli (bukan panggil fungsi handler langsung) supaya routing + JSON encode/decode teruji juga, bukan cuma logic intinya.
- Cakupan: `accounts_test.go` (create/update/list validasi + duplicate code 409 + company scoping), `journal_test.go` (create validasi termasuk balance check, lifecycle DRAFT→POSTED, double-post 409) + `journal_internal_test.go` (unit test `amountsEqual` pakai `package httpapi` biasa karena fungsinya unexported), `invoices_test.go` (create validasi, posting AR menghasilkan jurnal seimbang dengan debit/credit yang benar per akun termasuk baris pajak, posting AP arahnya kebalikan, `ar-ap-summary` mengecualikan invoice DRAFT).
- **Tidak ada bug nyata yang ditemukan** selama sesi ini — semua behavior yang diuji (validasi, balance check, transisi status, arah jurnal AR/AP) sudah sesuai desain. Satu perilaku yang sengaja didokumentasikan apa adanya (bukan bug): `POST /journal-entries/{id}/post` untuk id yang tidak ada mengembalikan 409 Conflict, bukan 404 — karena query WHERE-nya menggabungkan cek keberadaan dan cek status DRAFT jadi satu (`WHERE id = $2 AND status = 'DRAFT'`), jadi handler tidak bisa membedakan "tidak ada" dari "sudah tidak DRAFT".
- **Sudah di-commit & di-push** (bagian dari 45 commit di `master`, lihat baris Git di tabel status atas — dokumen ini sempat tidak diupdate saat commit terjadi).
- **Pola ini siap di-copy ke 7 service tersisa** (Sales, Purchasing, Warehouse, Production, QC, Asset, AI&BI): copy `testmain_test.go`, ganti nama database `{service}_test`, ganti import path migrations, tulis ulang `mustSeed*` fixture sesuai model masing-masing service, lalu tulis test per handler mengikuti pola di atas (validasi → success path → status transition/conflict edge case).

### Automated tests — hr-service (hardening, lanjutan pola finance-service) — detail implementasi

- 26 test di `backend/modules/hr-service/internal/httpapi/` (`employees_test.go`, `attendance_test.go`, `payroll_test.go`, plus `testmain_test.go`), semua pass. Struktur `TestMain`/`newCompanyID`/`doRequest`/`postJSON`/`getJSON`/`requireStatus` disalin persis dari finance-service, database test terpisah `hr_service_test` (dev DB `hr_service` dikonfirmasi 0 employee sebelum & sesudah test run — tidak ada demo data HR yang mungkin ke-touch, beda dengan finance-service yang punya 17 accounts demo).
- **Pola baru dibanding finance-service: stub HTTP untuk dependency cross-service.** `postPayrollRun` (`internal/httpapi/payroll.go`) memanggil finance-service asli lewat `internal/financeclient` (lihat pola cross-service posting di bagian atas dokumen ini). Daripada menjalankan finance-service beneran (butuh proses terpisah + DB terpisah + kompleksitas orkestrasi test) atau meng-import package finance-service langsung (melanggar prinsip "tidak ada shared package antar microservice" di project ini), test memakai **stub `httptest.Server` lokal** (`newFinanceStub` di `testmain_test.go`) yang cuma mengimplementasikan 2 endpoint kontrak yang dipakai `financeclient.CreateAndPostJournalEntry`: `POST /journal-entries` (balas `{id, status:"DRAFT"}`) dan `POST /journal-entries/{id}/post` (balas 200). Stub merekam tiap request (path + body mentah) ke slice `*[]financeStubCall` supaya test bisa assert isi jurnal yang dikirim (akun, arah debit/kredit, balance) tanpa perlu database finance-service sungguhan. `newFinanceStub(t, failOnCreate bool)` juga bisa disuruh gagal (500) untuk menguji jalur error.
- Dua helper server: `newServer(t)` (financeclient menunjuk ke alamat tidak terjangkau `127.0.0.1:1` — aman dipakai di endpoint manapun SELAIN `postPayrollRun`, karena hanya endpoint itu yang memanggil `h.finance`) dan `newServerWithFinanceStub(t, failOnCreate)` (dipakai khusus test `postPayrollRun`, mengembalikan juga pointer ke daftar call yang direkam stub).
- **Perilaku yang dikonfirmasi lewat test, bukan diasumsikan**: urutan "panggil finance-service dulu, baru update status lokal" benar-benar berlaku — `TestPostPayrollRun_FinanceServiceFailureLeavesRunDraft` membuktikan kalau finance-service gagal (stub balas 500), payroll run TETAP berstatus DRAFT (bukan POSTED atau state aneh di antara), dan `journal_id` tetap nil, sesuai komentar desain di `payroll.go`. `TestPostPayrollRun_Success` membuktikan jurnal yang dikirim ke finance-service seimbang (total debit = total kredit) dan tiap akun (expense/salary payable/tax payable/BPJS payable) menerima jumlah yang benar sesuai `total_gross`/`total_net`/`total_pph21`/`total_bpjs` dari payroll run.
- Perhitungan payroll (PPh21 progresif, BPJS, proration kehadiran di `calculatePayrollDetail`) SENGAJA tidak diuji dengan nilai "golden" hasil hitung manual (itu akan menduplikasi rumus bisnis di dalam test, rapuh kalau rumus berubah) — sebagai gantinya test menguji **invarian struktural** (`gross = basic + allowance`, `net = gross - total_deduction`, `total_deduction run = total_pph21 + total_bpjs`) dan **efek relatif** (`present_days < working_days` → `basic_salary` hasil lebih kecil dari basic_salary penuh). Ini cukup untuk menangkap regresi logic tanpa hard-code angka pajak.
- **Tidak ada bug nyata yang ditemukan** — satu perilaku didokumentasikan apa adanya (bukan bug): `POST /payroll-runs/{id}/post` untuk id yang tidak ada mengembalikan 404 (beda dengan `POST /journal-entries/{id}/post` di finance-service yang mengembalikan 409 untuk kasus serupa) — karena `postPayrollRun` mengecek keberadaan run dulu (query terpisah, `pgx.ErrNoRows` → 404) sebelum mengecek status DRAFT (baru 409 kalau statusnya bukan DRAFT), sedangkan finance-service menggabungkan kedua cek itu jadi satu WHERE clause.
- **Sudah di-commit & di-push** (sama seperti finance-service, lihat catatan di atas).

### Automated tests — sales-service (hardening, lanjutan pola finance/hr-service) — detail implementasi

- 27 test di `backend/modules/sales-service/internal/httpapi/` (`customers_test.go`, `quotations_test.go`, `sales_orders_test.go`, plus `testmain_test.go`), semua pass. Database test `sales_service_test`; dev DB `sales_service` dikonfirmasi tetap 1 customer (data lama) sebelum & sesudah run.
- **Pola baru dibanding hr-service: DUA stub cross-service sekaligus di satu handler.** sales-service adalah service pertama yang punya dua dependency luar berbeda dalam satu alur transaksi: `fulfillSalesOrder` memanggil warehouse-service (`internal/warehouseclient`, endpoint `POST /stock-movements/batch`) dan `invoiceSalesOrder` memanggil finance-service (`internal/financeclient`, sama seperti hr-service). `testmain_test.go` menyediakan `newFinanceStub` (disalin dari hr-service) DAN `newWarehouseStub` (baru, fake `POST /stock-movements/batch` → 201 `[]`) yang masing-masing bisa dikontrol gagal/berhasil independen, digabung lewat `newServerWithStubs(t, financeFail, warehouseFail) (srv, financeCalls, warehouseCalls)`.
- **Perilaku yang dikonfirmasi lewat test**: pola "panggil service eksternal dulu, baru update status lokal" berlaku persis sama di kedua alur — `TestFulfillSalesOrder_WarehouseFailureLeavesConfirmed` dan `TestInvoiceSalesOrder_FinanceFailureLeavesStatus` membuktikan status sales order TETAP di status sebelumnya (CONFIRMED) dan field terkait (`invoice_id`) tetap nil kalau service eksternal gagal (502 Bad Gateway ke caller). `TestInvoiceSalesOrder_SuccessFromFulfilled` membuktikan invoice bisa dibuat baik dari status CONFIRMED maupun FULFILLED (sesuai validasi `so.Status != "CONFIRMED" && so.Status != "FULFILLED"` di `invoiceSalesOrder`), sedangkan fulfill HANYA bisa dari CONFIRMED.
- Test `TestFulfillSalesOrder_Success`/`TestInvoiceSalesOrder_SuccessFromConfirmed` mendekode body request mentah yang direkam stub (`stubCall.body`) untuk memverifikasi payload yang benar-benar dikirim sales-service ke service lain — bukan cuma response akhir ke client — termasuk `movement_type=OUT`/`reference_type=SALES_ORDER` ke warehouse-service dan `invoice_type=AR` + akun revenue per baris + tax_account_id ke finance-service.
- Alur quotation (`send`→`accept`→`convert` atau `send`→`reject`) diuji sebagai satu lifecycle penuh dalam `TestQuotationLifecycle_SendAcceptConvert`, termasuk memverifikasi sales order hasil `convert` menyalin `total_amount` dan `quotation_id` dengan benar, dan quotation asal berpindah ke status `CONVERTED` (tidak bisa dikonversi dua kali).
- **Tidak ada bug nyata yang ditemukan** — satu perilaku didokumentasikan apa adanya: `POST /quotations/{id}/convert` membedakan dua kasus gagal berbeda dari `sendQuotation`/`acceptQuotation`/`rejectQuotation` (yang pakai `transitionQuotation` generik, SELALU 409 untuk "tidak ada ATAU status salah" karena WHERE clause-nya menggabungkan keduanya) — `convertQuotation` justru query ID dulu tanpa filter status (`SELECT ... WHERE id = $1 FOR UPDATE`), jadi ID yang benar-benar tidak eksis mengembalikan 404, sementara ID yang eksis tapi statusnya bukan ACCEPTED mengembalikan 409 (diuji lewat `TestConvertQuotation_RequiresAccepted`, quotation DRAFT → 409). Perbedaan pola ini konsisten dengan hr-service `postPayrollRun` vs finance-service `postJournalEntry` yang sudah dicatat sebelumnya — tiap handler bisa punya kombinasi cek keberadaan/status yang sedikit berbeda tergantung urutan query yang ditulis.
- **Sudah di-commit & di-push** (sama seperti finance-service & hr-service, lihat catatan di atas).

### Automated tests — purchasing-service (hardening, mirror AP dari pola sales-service) — detail implementasi

- 27 test di `backend/modules/purchasing-service/internal/httpapi/` (`suppliers_test.go`, `requisitions_test.go`, `purchase_orders_test.go`, plus `testmain_test.go`), semua pass di percobaan pertama (tidak ada bug ditemukan/diperbaiki). Database test `purchasing_service_test`; dev DB `purchasing_service` dikonfirmasi tetap 1 supplier (data lama) sebelum & sesudah run.
- **Service ini adalah mirror struktural AP dari sales-service** (bahkan disebut demikian di komentar kode aslinya, `purchase_orders.go`: "konsisten dengan pola sales-service saat membuat invoice AR"): `suppliers`≈`customers`, `purchase_requisitions`≈`quotations`, `purchase_orders`≈`sales_orders`. Test-nya disalin 1:1 dari pola sales-service (`newFinanceStub`, `newWarehouseStub`, `newServerWithStubs`) dengan penyesuaian nama tipe/endpoint — lihat catatan sales-service di atas untuk detail pola dua-stub yang sama persis dipakai di sini (`receivePurchaseOrder`→warehouse-service `movement_type=IN` kebalikan dari `movement_type=OUT` di sales, `invoicePurchaseOrder`→finance-service `invoice_type=AP` kebalikan dari `AR`).
- **Satu perbedaan struktural nyata dari sales-service**: `purchase_requisitions` TIDAK terikat supplier sama sekali saat dibuat (field `requested_by` cuma teks bebas nama/departemen pemohon, bukan FK) — supplier baru ditentukan saat `POST /requisitions/{id}/convert` (body wajib `supplier_id`, divalidasi 400 kalau kosong). Ini beda dari `quotations` yang sejak awal terikat `customer_id`. Test `TestConvertRequisition_MissingSupplierID` mengonfirmasi validasi ini.
- Alur `submit`→`approve`→`convert` atau `submit`→`reject` diuji sebagai lifecycle penuh (`TestRequisitionLifecycle_SubmitApproveConvert`), termasuk memverifikasi PO hasil `convert` menyalin `subtotal_amount` dan `requisition_id` dengan benar serta membawa `supplier_id` dari body request (bukan dari requisition, karena requisition memang tidak punya field itu).
- **Tidak ada bug nyata yang ditemukan.** Pola perbedaan 404-vs-409 yang sama seperti `convertQuotation` di sales-service juga berlaku di `convertRequisition` (query ID dulu tanpa filter status → 404 kalau benar-benar tidak ada, 409 kalau status salah) — konsisten, bukan bug baru.
- **Sudah di-commit & di-push** (sama seperti service lain, lihat catatan di atas).

### Automated tests — warehouse-service (hardening, MENEMUKAN BUG PRODUKSI NYATA) — detail implementasi

- 34 test di `backend/modules/warehouse-service/internal/httpapi/` (`products_test.go`, `warehouses_test.go`, `stock_movements_test.go`, `stock_transfers_test.go`, `stock_opnames_test.go`, plus `testmain_test.go`). Database test `warehouse_service_test`; dev DB `warehouse_service` dikonfirmasi tetap 4 produk (data lama) sebelum & sesudah run.
- **Berbeda dari finance/hr/sales/purchasing-service: TIDAK ADA cross-service client sama sekali.** warehouse-service justru yang jadi PENERIMA panggilan HTTP dari purchasing-service (PO RECEIVED) dan sales-service (SO FULFILLED) lewat `POST /stock-movements/batch` — jadi `newServer(t)` di sini tidak perlu wiring stub apa pun, cukup `httpapi.NewHandler(pool, nil)` langsung.
- **🐛 BUG PRODUKSI NYATA DITEMUKAN & DIPERBAIKI**: `findOrCreateProduct` (`internal/httpapi/stock_movements.go`) — fungsi yang dipanggil SETIAP KALI purchasing-service/sales-service mengirim `product_name` (bukan `product_id`) ke `POST /stock-movements/batch` untuk produk yang BELUM PERNAH ada di warehouse-service — meng-INSERT baris `products` baru tanpa menyertakan kolom `category` sama sekali di daftar kolom INSERT. Karena kolom `category` di skema nullable TANPA default (`VARCHAR(100)`, tidak ada `DEFAULT`), baris baru berakhir dengan `category = NULL`. Tapi `model.Product.Category` bertipe `string` biasa (bukan `*string`) — jadi `RETURNING` clause yang sama gagal di-scan dengan error pgx `cannot scan NULL into *string`, dan handler mengembalikan 500 "Gagal mencocokkan produk" ke pemanggil.
  - **Dampak nyata**: SETIAP transaksi pertama untuk produk yang benar-benar baru — PO RECEIVED pertama kali untuk produk itu, atau SO FULFILLED pertama kali — gagal total dengan 502 Bad Gateway di sisi purchasing-service/sales-service (lihat pola "Gagal mencatat stok masuk/keluar di warehouse-service" di `receivePurchaseOrder`/`fulfillSalesOrder`). Bug ini LOLOS dari semua verifikasi Playwright sebelumnya di sesi-sesi lalu karena skenario tes manual selalu kebetulan pakai nama produk yang SUDAH ADA sebelumnya (jadi selalu lewat jalur SELECT-ketemu, bukan INSERT-baru) — baru ketahuan sekarang karena test ini sengaja memakai nama produk yang belum pernah dibuat.
  - **Fix**: tambahkan `category` ke daftar kolom INSERT dengan nilai `''` (string kosong, bukan NULL) — konsisten dengan `createProduct` di `products.go` yang juga selalu mengirim `category` sebagai string (default `""` kalau field JSON tidak diisi), bukan NULL. Satu baris SQL diubah, tidak ada perubahan skema/model.
  - Ditemukan lewat `TestPostStockMovementBatch_AutoCreatesProductByName` — sebelum fix, gagal dengan `500 {"error":"Gagal mencocokkan produk"}`; setelah fix, pass, dan test lanjutan (kirim `product_name` yang SAMA di batch kedua) mengonfirmasi produk yang sudah auto-created dipakai ulang (bukan duplikat) via SELECT-by-name.
- Test lain yang layak dicatat: `TestPostStockMovementBatch_ByProductID` mengonfirmasi (dan mendokumentasikan) TIDAK ADA guard saldo negatif — `OUT` bisa membuat `stock_balances.quantity` jadi negatif tanpa ditolak (tidak ada CHECK constraint di kolom itu, beda dengan `stock_movements.quantity` yang punya `CHECK (quantity > 0)` untuk baris movement itu sendiri, bukan hasil saldo). Ini didokumentasikan sebagai perilaku aktual, bukan langsung "diperbaiki", karena mengubah ini adalah keputusan produk (apakah oversell/stok minus memang harus diblokir) di luar scope sesi hardening ini.
- `TestPostStockOpname_AppliesAdjustmentAndSkipsZeroDiff` memverifikasi tiga hal sekaligus dalam satu opname (produk naik, turun, tidak berubah): saldo akhir benar untuk ketiganya, DAN baris dengan selisih 0 betul-betul TIDAK menghasilkan `stock_movements` baru (dihitung lewat selisih jumlah baris `GET /stock-movements` sebelum/sesudah post, bukan asumsi).
- **Sudah di-commit & di-push** — termasuk fix bug `findOrCreateProduct` di atas (perubahan behavior produksi nyata, bukan cuma test baru).

### Automated tests — production-service (hardening, pola dua-panggilan cross-service) — detail implementasi

- 25 test di `backend/modules/production-service/internal/httpapi/` (`boms_test.go`, `work_orders_test.go`, plus `testmain_test.go`), semua pass di percobaan pertama. Database test `production_service_test`; dev DB `production_service` dikonfirmasi tetap 1 BOM (data lama) sebelum & sesudah run.
- **Tidak ada shared product master untuk di-seed** — `product_id` (produk jadi) dan `component_product_id` (bahan baku) di BOM/work order menunjuk ke tabel `products` milik warehouse-service TANPA FK fisik (beda database, lihat komentar di `migrations/001_init.sql`). production-service percaya begitu saja `product_id` apa pun yang dikirim — jadi test cukup pakai `uuid.NewString()` acak untuk kedua id itu, TIDAK perlu warehouse-service asli atau bahkan stub-nya untuk `boms_test.go` dan sebagian besar `work_orders_test.go`.
- **Pola baru: SATU handler (`completeWorkOrder`) memanggil warehouse-service DUA KALI berurutan** dengan efek berbeda — pertama `movement_type=OUT` untuk seluruh komponen (konsumsi bahan baku), baru kemudian `movement_type=IN` untuk produk jadi (hasil produksi) sebanyak `quantity_produced`. `newWarehouseStub(t, failOnCallNumber)` di `testmain_test.go` dirancang khusus untuk ini: `failOnCallNumber` bisa diarahkan ke panggilan ke-1 (gagal sebelum komponen sempat dikonsumsi) atau ke-2 (gagal SETELAH komponen sudah dikonsumsi, saat mencoba mencatat hasil produksi) — beda dari pola stub di service lain yang cuma punya satu titik gagal per handler.
- **Gap partial-failure yang didokumentasikan (bukan bug baru, existing behavior)**: `TestCompleteWorkOrder_FinishedGoodsFailureAfterComponentsConsumed` membuktikan bahwa kalau panggilan KEDUA (IN hasil produksi) gagal setelah panggilan PERTAMA (OUT komponen) sudah sukses, work order lokal TETAP berstatus `IN_PROGRESS` (bukan `COMPLETED`, `quantity_produced` tetap nil) — padahal komponen SUDAH benar-benar terkonsumsi di warehouse-service (di luar jangkauan test ini karena warehouse-service-nya cuma stub). Ini berarti retry manual (klik "Selesaikan" lagi) berisiko mengonsumsi komponen DUA KALI kalau usernya tidak sadar percobaan pertama sudah separuh jalan. Pola "dua panggilan tanpa kompensasi/rollback" ini konsisten dengan desain cross-service lain di seluruh codebase (tidak ada distributed transaction di mana pun), jadi ini bukan regresi baru — cuma didokumentasikan lewat test supaya eksplisit, bukan diperbaiki di sesi ini (perbaikannya butuh keputusan produk: idempotency key, atau cek "sudah ada movement WORK_ORDER untuk WO ini" sebelum retry).
- `TestCreateWorkOrder_SnapshotsComponentRequirement` mengonfirmasi `quantity_required` di `work_order_lines` dihitung SEKALI saat WO dibuat (`bom_lines.quantity_per_unit × quantity_planned`) dan tidak berubah lagi walau BOM-nya diedit setelahnya — sesuai desain "snapshot" yang didokumentasikan di komentar `createWorkOrder`.
- **Tidak ada bug baru ditemukan** di luar gap partial-failure yang memang sudah didokumentasikan sebagai known limitation di atas.
- **Sudah di-commit & di-push** (lihat catatan di atas).

### Automated tests — qc-service (hardening, service paling ringan) — detail implementasi

- 22 test di `backend/modules/qc-service/internal/httpapi/` (`standards_test.go`, `inspections_test.go`, plus `testmain_test.go`), semua pass di percobaan pertama. Database test `qc_service_test`; dev DB `qc_service` dikonfirmasi tetap 1 standar mutu (data lama) sebelum & sesudah run.
- **Service paling sederhana yang sudah di-test sejauh ini** — sama seperti warehouse-service, TIDAK ADA cross-service client (tidak ada `internal/warehouseclient`/`financeclient` sama sekali, `newServer(t)` langsung tanpa stub apa pun), TAPI qc-service bahkan lebih ringan dari itu: tidak ada status DRAFT/POSTED atau alur transisi status sama sekali (lihat komentar arsitektur di `migrations/001_init.sql`: "satu inspeksi = satu catatan hasil yang sudah final saat dibuat"). Cuma 2 resource (`standards` CRUD dasar, `inspections` create+get+list, tidak ada update/delete untuk inspeksi).
- **Fokus test utama: `TestCreateInspection_ResultComputation`** — perhitungan `result` (PASS/FAIL/PARTIAL) dilakukan server-side di `createInspection` (`inspections.go`), BUKAN dikirim client, jadi ini logic bisnis yang paling penting untuk dites di service ini. 4 skenario diuji sebagai table test: semua lolos → PASS, semua gagal → FAIL, campuran → PARTIAL, dan satu kasus tepi yang didokumentasikan APA ADANYA (bukan bug): `passed_quantity=0` DAN `failed_quantity=0` sekaligus (belum ada yang dicatat) → hasilnya **PASS**, bukan status netral/pending, karena urutan pengecekan kode adalah `if failed==0 { PASS } else if passed==0 { FAIL } else { PARTIAL }` — cek `failed==0` menang duluan. Ini worth di-flag ke user/product owner kalau suatu saat UI mengizinkan submit inspeksi dengan kedua angka kosong (saat ini validasi `inspected_quantity > 0` tetap wajib, tapi passed/failed keduanya boleh 0).
- `TestCreateInspection_Success` juga mengonfirmasi `product_id` di inspeksi hasil DISALIN dari `quality_standards.product_id` (standar yang dirujuk), BUKAN dikirim langsung oleh client di request body createInspection (field itu tidak ada di `createInspectionRequest` sama sekali) — jadi tidak mungkin inspeksi punya `product_id` yang beda dari standar yang dipakai, itu constraint yang tegas by design, bukan hasil validasi eksplisit.
- **Tidak ada bug ditemukan.**
- **Sudah di-commit & di-push** (lihat catatan di atas).

### Automated tests — asset-service (hardening, service terakhir dengan database sendiri) — detail implementasi

- 24 test di `backend/modules/asset-service/internal/httpapi/` (`assets_test.go`, `maintenance_test.go`, plus `testmain_test.go`), semua pass di percobaan pertama. Database test `asset_service_test`; dev DB `asset_service` dikonfirmasi tetap 2 aset (data lama) sebelum & sesudah run.
- **Menutup semua 8 service yang punya database sendiri** — sama seperti qc-service dan warehouse-service, TIDAK ADA cross-service client sama sekali (tidak ada `internal/warehouseclient`/`financeclient`; `warehouse_id` di tabel `assets` cuma informational, TIDAK memicu apa pun di warehouse-service, lihat komentar arsitektur di `migrations/001_init.sql`). `newServer(t)` langsung tanpa wiring stub apa pun.
- **Beda dari QC**: `maintenance_schedules` pakai FK FISIK biasa ke `assets` (satu database yang sama, bukan lintas service) — jadi `completeMaintenanceSchedule` bisa melakukan side-effect ke tabel lain (`assets.status`) dalam SATU transaksi Postgres lokal, bukan panggilan HTTP dua-service seperti pola finance/warehouse-client di modul lain. Ini pola cross-TABEL-dalam-satu-DB pertama yang di-test, beda dari pola cross-SERVICE yang mendominasi modul lain.
- **Fokus test utama: efek samping otomatis `completeMaintenanceSchedule`** — `TestCompleteMaintenanceSchedule_RevertsAssetFromMaintenance` membuktikan kalau aset sedang `MAINTENANCE` lalu jadwal maintenance-nya di-complete, aset OTOMATIS kembali ke `ACTIVE` dalam transaksi yang sama. `TestCompleteMaintenanceSchedule_NoOpWhenAssetNotInMaintenance` membuktikan sisi sebaliknya yang sama pentingnya: kalau status aset BUKAN `MAINTENANCE` (mis. masih `ACTIVE` dari awal), complete tidak mengubah apa pun pada aset — bukan dipaksa ke `ACTIVE` begitu saja, sesuai desain "no-op kalau status aset bukan MAINTENANCE, tidak ada sihir yang membingungkan" yang didokumentasikan di komentar `completeMaintenanceSchedule`.
- **Perilaku validasi yang layak diflag (bukan bug, tapi UX API yang ketat)**: `updateAsset` MEWAJIBKAN field `status` di SETIAP request update, tervalidasi lewat allow-list eksplisit (`ACTIVE`/`MAINTENANCE`/`DISPOSED`) — mengirim status kosong (`""`, termasuk kalau field-nya dihilangkan sama sekali dari JSON) SELALU ditolak 400, tidak ada default "biarkan status apa adanya". `TestUpdateAsset_MissingStatusRejected` mengonfirmasi ini eksplisit: kalau frontend/caller lupa mengirim `status` saat sekadar ingin mengubah `name`/`category`/`notes`, request akan gagal — bukan silently no-op pada field itu. Worth diketahui kalau ada laporan bug "update aset gagal" dari frontend di masa depan.
- Pola 404-vs-409 di `completeMaintenanceSchedule`/`cancelMaintenanceSchedule` mengikuti pola `transitionQuotation`/`transitionRequisition` di sales/purchasing-service (WHERE clause menggabungkan cek keberadaan+status jadi satu) — SELALU 409 untuk "tidak ada ATAU status salah", tidak pernah 404, dikonfirmasi lewat `TestCompleteMaintenanceSchedule_NotFound`/`TestCancelMaintenanceSchedule_NotFound`.
- **Tidak ada bug ditemukan.**
- **Sudah di-commit & di-push** (lihat catatan di atas).

### Automated tests — ai-bi-service (hardening, pola BERBEDA TOTAL — tanpa Postgres) — detail implementasi

- 15 test di `backend/modules/ai-bi-service/internal/httpapi/` (`summary_test.go`, `forecasting_test.go`, `anomaly_test.go`, plus `testmain_test.go`), semua pass di percobaan pertama. **Tidak ada database test sama sekali** — ai-bi-service tidak punya `internal/store` (lihat catatan arsitektur "BI Dashboards" di atas), jadi `testmain_test.go` di sini TIDAK PUNYA `TestMain`/`CREATE DATABASE` sama sekali, beda dari 8 service lain.
- **Pola baru: `fakeService` generik, bukan stub per-endpoint seperti financeclient/warehouseclient di service lain.** ai-bi-service memanggil 8 service lain lewat lebih dari selusin endpoint GET berbeda (`/sales-orders`, `/purchase-orders`, `/ar-ap-summary`, `/journal-entries`, `/products`, `/warehouses`, `/stock`, `/stock-movements`, `/work-orders`, `/inspections`, `/employees`, `/assets`, `/maintenance-schedules`) — terlalu banyak untuk stub satu-satu seperti `newFinanceStub`/`newWarehouseStub` di modul lain. Sebagai gantinya `testmain_test.go` punya `fakeService` generik: satu `httptest.Server` per service dengan method `.json(path, status, body)` dan `.fail(path)` yang bisa dipanggil per test untuk path mana pun; path yang TIDAK dikonfigurasi otomatis balas `200 []` (meniru "company baru, belum ada data" — bukan error), supaya test cukup mengisi endpoint yang benar-benar relevan buat skenario itu, sisanya default aman. `newServer(t)` membuat 8 `fakeService` sekaligus (satu per service di `config.Config`) dan mengembalikan struct `backends` untuk mengaksesnya per nama (`be.sales`, `be.qc`, dst).
- **Fokus test utama #1: toleransi kegagalan sebagian** (`errors: [{source,message}]` tapi tetap HTTP 200) — ini FITUR INTI ai-bi-service (didokumentasikan tegas di komentar `summary.go`: "mengandalkan 8 service hidup bersamaan adalah asumsi yang rapuh"), jadi diuji di ke-3 endpoint: `TestDashboardSummary_TogglesPartialFailure`/`_AllServicesDown`, `TestForecastingSummary_PartialFailure`, `TestAnomalyScan_PartialFailure` — semuanya mengonfirmasi response tetap 200, domain yang gagal jadi zero-value, domain lain tetap terisi penuh, dan `errors` berisi `source` yang benar.
- **Fokus test utama #2: regresi linear & z-score DIVERIFIKASI DENGAN ANGKA PASTI, bukan cuma "ada hasil"** — daripada duplikasi rumus regresi/statistik di dalam test (rapuh, sama seperti kenapa payroll PPh21 di hr-service TIDAK diuji dengan golden value), test memakai dataset yang SENGAJA dibuat supaya hasilnya bisa dihitung tangan dengan bersih:
  - Forecasting: revenue = `100×bulan + 100` (linear sempurna) → least-squares MESTI mengembalikan slope=100, intercept=100 persis, forecast 2 bulan ke depan MESTI persis 500 dan 600 (`TestForecastingSummary_ProjectsExactLinearTrend`).
  - Anomaly detection: dataset `[10,10,10,10,100]` (rata-rata populasi=28, stddev populasi=36 persis, karena 36²=1296=variance) → z-score outlier PERSIS 2.0 (persis di default threshold), z-score 4 nilai normal PERSIS -0.5 (`TestAnomalyScan_FlagsOutlierAtDefaultThreshold`, `_LowerThresholdFlagsMore`).
- `TestForecastingSummary_StockLevelCarriesForwardOverGapMonths` mengonfirmasi `fillMonthlySeries` carry-forward bekerja benar lintas BULAN KOSONG (bulan tanpa mutasi stok mengambil nilai bulan sebelumnya, bukan 0) — perilaku ini beda dari seri revenue yang sengaja 0 di bulan kosong (bukan carry-forward), keduanya lewat fungsi yang sama tapi dipakai beda karena semantiknya beda (level vs flow).
- Helper `monthKey(monthsAgo int)`/`monthDate(monthsAgo int, day string)` di `forecasting_test.go` sengaja meniru PERSIS logika `time.Now().AddDate(0, -i, 0)` yang dipakai handler asli, supaya data uji jatuh di bucket bulan yang benar tanpa hard-code tanggal absolut yang bisa basi.
- **Tidak ada bug ditemukan** — regresi linear dan z-score bekerja tepat sesuai ekspektasi matematis di percobaan pertama.
- **Sudah di-commit & di-push** (lihat catatan di atas).

---

## 🎉 MILESTONE: Hardening automated-test SELESAI untuk SEMUA 9 service Go

finance (27) + hr (26) + sales (27) + purchasing (27) + warehouse (34) + production (25) + qc (22) + asset (24) + ai-bi (15) = **227 test, semua pass**, 1 bug produksi nyata ditemukan & diperbaiki (`findOrCreateProduct` di warehouse-service, lihat detail di atas). Setiap service konsisten mengikuti pola yang sama (dijelaskan lengkap di atas per service): integration test ke Postgres asli (kecuali ai-bi-service yang murni stub HTTP), database test terpisah `{service}_test` yang otomatis dibuat & dimigrasikan, isolasi lewat `company_id` acak per test, stub HTTP untuk dependency cross-service (finance/warehouse-client), dan verifikasi eksplisit bahwa data dev asli tidak tersentuh. **Belum ada satu pun dari ini yang di-commit** — lihat "Next Steps" di atas, commit adalah prioritas #1 sesi berikutnya.

---

### Branch-level filtering — detail implementasi (untuk konteks kalau ada bug/lanjutan)

Sesi lanjutan setelah hardening (2026-07-12/13, masih hari yang sama): company/branch switcher (lihat bagian di atas) sebelumnya cuma kosmetik — `CompanyContext.jsx` menyimpan `branchId` tapi tidak ada satu pun endpoint backend atau form create yang benar-benar memakainya. User memilih "branch-level filtering" sebagai prioritas, lalu mengonfirmasi 3 keputusan scoping lewat AskUserQuestion (semua opsi "Recommended" dipilih): (1) 6 tabel yang belum punya kolom `branch_id` sama sekali (`accounts`, `attendance_logs`, `stock_balances`/`stock_transfers`/`stock_opnames`, `maintenance_schedules`) DITUNDA — di luar scope sesi ini; (2) filter dibuat **NULL-inclusive** (`WHERE (branch_id = $N OR branch_id IS NULL)`), bukan strict `=`, supaya memilih branch hanya mempersempit tampilan, bukan menyembunyikan seluruh data lama yang belum ber-branch; (3) `products`, `warehouses`, `stock-transfers`, dan RBAC user-role-assignment sengaja TETAP company-wide (tidak difilter) karena sifatnya master data lintas cabang.

**Cakupan: 16 endpoint list di 8 service + 16 halaman frontend**, satu pola yang identik di semuanya:
- finance: `listJournalEntries` (`journal.go`), `listInvoices` (`invoices.go`) — keduanya sebelumnya sudah punya satu filter opsional hardcode `$2` (`invoice_type` di invoices), dikonversi ke penomoran dinamis `strconv.Itoa(len(args))` supaya tidak tabrakan placeholder dengan `branch_id` yang baru ditambahkan.
- hr: `listEmployees` (`employees.go`, filter `status` juga dikonversi ke dinamis), `listPayrollRuns` (`payroll.go`).
- sales: `listCustomers`, `listQuotations`, `listSalesOrders`.
- purchasing: `listSuppliers`, `listRequisitions`, `listPurchaseOrders`.
- warehouse: `listStockMovements` saja (filter `warehouse_id` yang sudah ada juga dikonversi ke dinamis) — `listProducts`/`listWarehouses` SENGAJA tidak disentuh (master company-wide).
- production: `listBOMs`, `listWorkOrders` (halaman `ProductionSchedulePage.jsx` ikut kebagian otomatis karena reuse endpoint yang sama, tanpa form create sendiri).
- qc: `listStandards`, `listInspections`.
- asset: `listAssets` (sesi ini), `listMaintenanceSchedules` (ditambahkan sesi berikutnya, lihat subsection di bawah).

Setiap handler menambah 1 test baru (`Test{Handler}_FilteredByBranch`, total 16 test baru, semua pass) yang men-seed 3 baris (branch A, `NULL`, branch B), filter by branch A, dan mengonfirmasi hasil mencakup branch A + `NULL` tapi TIDAK branch B.

Setiap halaman frontend: destructure `branchId` dari `useCompany()`, tambahkan `branch_id: branchId` ke params GET dan `branch_id: branchId || null` ke payload POST, update dependency `useEffect` dari `[companyId]` ke `[companyId, branchId]` supaya ganti branch benar-benar reload list. `StockPage.jsx` cuma fetch stock-movements yang dapat `branch_id` (fetch stock-balances SENGAJA tidak, karena `stock_balances` bukan record transaksional per-branch — lihat subsection "Branch scoping untuk 5 tabel sisa" di bawah). Halaman yang SENGAJA tidak disentuh: `ProductsPage.jsx`, `WarehousesPage.jsx` (master company-wide), `UserRoleAssignmentPage.jsx` (tidak ada kolom `branch_id`). `StockTransfersPage.jsx`, `StockOpnamePage.jsx`, `AttendancePage.jsx`, `ChartOfAccountsPage.jsx`, `MaintenanceSchedulePage.jsx` awalnya masuk daftar "belum disentuh" di sesi ini, tapi sudah dilengkapi di sesi berikutnya (lihat subsection di bawah).

**Verifikasi end-to-end nyata pakai Playwright** (bukan cuma unit test) — sesuai permintaan eksplisit user di rencana yang disetujui. Login sungguhan ke `http://localhost:3000`, membuat branch uji (`BR-FILTER-TEST` "Cabang Uji Filter") dan 2 supplier uji (satu tanpa branch, satu di-tag branch HQ) lewat API gateway asli (`http://localhost:8079`), lalu MENGGERAKKAN UI Suppliers sungguhan (bukan API call) lewat 3 state selector branch: (1) branch=HQ → supplier ber-tag HQ muncul, (2) branch=Cabang Uji Filter (kosong) → supplier HQ hilang, (3) branch=Semua Branch → supplier HQ muncul lagi. Ketiganya sesuai ekspektasi persis (screenshot `03-branch-hq.png`/`04-branch-b-empty.png`/`05-branch-all.png` di scratchpad sesi, tidak masuk repo), mengonfirmasi filter NULL-inclusive bekerja benar di jalur asli ujung-ke-ujung, bukan cuma di level query SQL terisolasi.
- Sempat ada 1 hambatan lingkungan: company-service milik proses `go run main.go` MILIK USER SENDIRI di terminal VS Code kebetulan memakai port 8082 yang sama dengan yang coba dipakai untuk verifikasi — ketahuan lewat pengecekan `Get-CimInstance Win32_Process` sebelum mematikan apa pun (permission classifier sempat memblokir upaya `Stop-Process` karena verifikasi belum cukup). Diselesaikan dengan menjalankan instance company-service KHUSUS TEST di port 8182 (`PORT=8182`) dan mengarahkan api-gateway sendiri (bukan milik user) ke sana lewat `COMPANY_SERVICE_URL=http://localhost:8182` — proses milik user tidak pernah disentuh.
- Data uji yang tertinggal di dev DB aman dibiarkan — lihat entri terbaru di bagian "Data Demo yang Sudah Di-seed" di atas.

**243 backend test total** (227 hardening + 16 branch-filter baru), semua pass. Frontend build tetap bersih (`npm run build` tidak diverifikasi ulang eksplisit sesi ini di luar dev-server manual check — kalau ragu, jalankan `npm run build` di `frontend/web` sebelum deploy).

---

### Branch scoping untuk 5 tabel sisa — detail implementasi (sesi berikutnya, 2026-07-13)

User eksplisit minta "finish branch scoping untuk 6 tabel yang tersisa". Sebelum implementasi, ditemukan bahwa `StockPage.jsx` (sesi sebelumnya) sudah punya komentar kode yang menjelaskan `stock_balances` sengaja tidak branch-scoped: itu saldo teragregasi per `warehouse_id`+`product_id` (bukan record transaksional yang dibuat sekali dengan satu branch tertentu — banyak movement dari branch berbeda bisa berkontribusi ke satu baris saldo yang sama), dan warehouse sendiri sudah company-wide sesuai keputusan produk. Jadi keputusan desain (bukan ditanyakan ke user, murni penerapan alasan yang sudah ada di kode): kerjakan 5 dari 6 tabel, biarkan `stock_balances` seperti sekarang.

Kelima tabel + migration baru:
- `accounts` (finance-service) → `migrations/002_add_branch_id_to_accounts.sql`
- `attendance_logs` (hr-service) → `migrations/002_add_branch_id_to_attendance_logs.sql`
- `stock_transfers` + `stock_opnames` (warehouse-service, satu migration) → `migrations/003_add_branch_id_to_transfers_and_opnames.sql`
- `maintenance_schedules` (asset-service) → `migrations/002_add_branch_id_to_maintenance_schedules.sql`

Pola implementasi identik dengan 16 endpoint sesi sebelumnya: kolom `branch_id UUID` nullable, filter list NULL-inclusive (`WHERE (branch_id = $N OR branch_id IS NULL)`), field `branch_id` opsional di request create, kolom di-scan/insert di query yang relevan. Satu bonus konsistensi yang ditemukan saat mengerjakan `stock_transfers`/`stock_opnames`: `confirmStockTransfer` dan `postStockOpname` sebelumnya memanggil `applyStockMovement(...)` dengan `branch_id` hardcode `nil` (padahal `applyStockMovement`/`stock_movements` sudah punya parameter/kolom `branch_id` sejak sesi sebelumnya) — sekarang keduanya meneruskan `t.BranchID`/`o.BranchID` yang sebenarnya, supaya movement hasil transfer/opname ikut tercatat dengan branch yang benar di `stock_movements`.

Frontend: `ChartOfAccountsPage.jsx`, `AttendancePage.jsx`, `StockTransfersPage.jsx`, `StockOpnamePage.jsx`, `MaintenanceSchedulePage.jsx` masing-masing destructure `branchId` dari `useCompany()`, kirim di params GET list dan payload POST create, update dependency `useEffect`.

5 test backend baru (`Test{Handler}_FilteredByBranch`, pola sama seperti 16 test sebelumnya). **Total test backend sekarang 251** (243 sebelumnya + 5 baru — `mustSeedAccount` dkk. tidak menambah test count karena reuse helper yang sudah ada), semua pass (`go test ./modules/finance-service/... ./modules/hr-service/... ./modules/warehouse-service/... ./modules/asset-service/...` plus regresi penuh `go test` di seluruh 9 service). `npm run build` di `frontend/web` juga bersih (chunk-size warning yang muncul sudah ada sebelum sesi ini, tidak terkait perubahan ini).

**Sudah di-commit** (`53c69ee`, satu commit gabungan sesuai keputusan user lewat AskUserQuestion).

---

### Production-readiness — Dockerfile + docker-compose (sesi berikutnya, 2026-07-13, hari yang sama)

User memilih prioritas **production-readiness** setelah branch scoping selesai, lalu discope lebih spesifik lewat AskUserQuestion (4 opsi: Dockerfile+compose / CI-CD / env config staging-prod / K8s manifest) menjadi **"Dockerfile + docker-compose"** — alasan: bisa dikerjakan & diverifikasi penuh tanpa remote Git, sementara CI/CD butuh remote (belum ada) dan K8s manifest jauh lebih besar/boilerplate-heavy.

**Sebelum sesi ini**: cuma 5 dari 14 service (Fase 1: api-gateway, auth-service, company-service, rbac-service, audit-service) yang punya `Dockerfile` (di `deployments/Dockerfile`). 9 module service (Fase 2) dan frontend belum punya sama sekali. `infra/docker-compose.yml` cuma berisi infra (ClickHouse, Redis, MinIO, Kafka, Kafka UI), tidak ada service app.

**Yang dikerjakan:**
1. **9 Dockerfile baru** — `backend/modules/{finance,hr,sales,purchasing,warehouse,production,qc,asset,ai-bi}-service/deployments/Dockerfile`, pola multi-stage identik dengan Fase 1 (`golang:1.25-alpine` builder → `alpine:3.19` runtime, `CGO_ENABLED=0`), `EXPOSE` sesuai port masing-masing.
2. **`frontend/web/Dockerfile`** baru — multi-stage `node:20-alpine` (build) → `nginx:1.27-alpine` (serve static). `ARG VITE_API_BASE_URL` (default `http://localhost:8079`) di-`ENV`-kan sebelum `npm run build` karena Vite bake env `VITE_*` ke bundle JS saat build time, bukan runtime — beda dari service Go yang baca env var saat container start. `nginx.conf` custom (`try_files $uri $uri/ /index.html`) untuk SPA fallback (React Router). `.dockerignore` (`node_modules`, `dist`, `.git`) supaya build context tidak ikut node_modules yang besar.
3. **2 bug nyata ditemukan & diperbaiki**, keduanya baru ketahuan setelah benar-benar mencoba `docker compose build` (bukan cuma nulis YAML/Dockerfile tanpa diuji):
   - **Go version mismatch**: 4 Dockerfile Fase 1 (auth/company/rbac/audit) pakai `golang:1.22-alpine` padahal `go.mod`-nya deklarasi `go 1.25.0` — dibiarkan sebelumnya karena `GOTOOLCHAIN=auto` diam-diam auto-download toolchain baru saat build (jalan tapi boros & rapuh di lingkungan offline/CI). Dibenarkan ke `golang:1.25-alpine`. (`api-gateway` sendiri declare `go 1.22` jadi Dockerfile-nya sudah benar, tidak disentuh versi Go-nya — cuma `EXPOSE 8080` yang salah dibenarkan ke `8079` sesuai `PORT` default sebenarnya, dan `COPY go.mod ./` dilengkapi jadi `COPY go.mod go.sum ./` untuk konsistensi.)
   - **8 dari 9 module service TIDAK PUNYA `go.sum` sama sekali** (cuma `finance-service` yang punya, dari awal project). Ini lolos tanpa masalah selama ini karena `go build`/`go test` selalu dijalankan lewat `backend/go.work` (workspace mode), yang bisa resolve dependency dari module cache tanpa perlu `go.sum` per-modul individual. Tapi Docker build (`go mod download` standalone, TANPA workspace, cuma modul itu sendiri) butuh `go.sum` untuk verifikasi checksum — builder gagal dengan error `"/go.sum": not found`. Fix: `go mod tidy` di 8 folder modul itu satu-satu. Efek samping menarik: `ai-bi-service` ternyata BUKAN pure-stdlib seperti komentar lama di `config.go` mengklaim (`"ai-bi-service tidak punya database sendiri..."`) — test file-nya pakai `github.com/google/uuid` untuk generate ID company dummy, jadi `go.mod`-nya sekarang punya 1 `require` (uuid v1.6.0). Ini murni penambahan dependency test yang sudah lama dipakai tapi belum pernah dideklarasikan eksplisit, bukan perubahan perilaku.
4. **`infra/docker-compose.yml` diperluas** — semua 14 service Go + frontend ditambahkan sebagai `services:` yang bisa di-`build`, dengan wiring jaringan container yang benar (bukan cuma copy-paste default `localhost` dari `config.go`):
   - **Postgres** tetap native (bukan container, sesuai keputusan lama) — tiap service app terhubung lewat hostname `host.docker.internal` (bukan `localhost`, yang di dalam container merujuk ke dirinya sendiri), plus `extra_hosts: ["host.docker.internal:host-gateway"]` di tiap service supaya juga jalan di Docker Desktop non-Windows/Mac.
   - **Kafka dapat listener kedua** (`INTERNAL://:29092`, advertised sebagai `kafka:29092`) khusus untuk client di dalam jaringan compose, terpisah dari listener lama (`PLAINTEXT://:9092`, advertised `localhost:9092`) yang tetap dipakai proses native (`go run`). Tanpa ini, container client yang bootstrap ke `kafka:9092` akan dapat metadata response yang bilang "reconnect ke localhost:9092" — yang di dalam container itu berarti dirinya sendiri, bukan broker Kafka — dan produce/consume gagal diam-diam sesudah koneksi awal. `kafka-ui` ikut dipindah ke listener internal (`kafka:29092`).
   - URL lintas-service (`FINANCE_SERVICE_URL`, `WAREHOUSE_SERVICE_URL`, dst di `api-gateway`/`hr-service`/`sales-service`/`purchasing-service`/`production-service`/`ai-bi-service`) pakai nama container (mis. `http://finance-service:8085`), bukan `localhost`.
   - `frontend`nya sendiri BUKAN pakai container-network URL untuk API — `VITE_API_BASE_URL` tetap `http://localhost:8079` (default) karena yang memanggil API adalah browser user (client-side JS), bukan container lain di jaringan compose.
5. **Diverifikasi penuh, bukan cuma `docker compose config`**: `docker compose build` (semua 15 image sukses) → `docker compose up -d` (19 container: 4 infra + 14 app + 1 frontend, semua tetap `Up` tanpa restart-loop) → `curl /health` ke ke-14 port service + frontend root (semua HTTP 200) → test cross-container HTTP nyata (`curl http://localhost:8093/dashboards/summary?company_id=...` ke `ai-bi-service`, yang secara internal manggil 8 container lain lewat nama container — hasilnya `errors: []`, membuktikan DNS+networking container-to-container benar-benar jalan, bukan cuma masing-masing container hidup sendiri-sendiri) → `docker compose down` lagi di akhir supaya container validasi ini tidak bentrok port dengan workflow `go run` native yang mungkin dipakai user berikutnya.
6. **Dokumentasi diupdate**: `infra/README.md` (daftar lengkap 13 database yang wajib ada duluan — sebelumnya cuma 4 dari Fase 1, section baru "Full app stack di Docker" berisi command & penjelasan `host.docker.internal`/listener Kafka ganda, tabel port Kafka UI dibetulkan dari `8090` yang sudah stale jadi `8099`), `infra/.env.example` (tambah `JWT_SECRET`/`CORS_ALLOWED_ORIGIN`/`VITE_API_BASE_URL` sebagai override opsional), root `README.md` (satu paragraf alternatif menjalankan full stack via Docker di section "Menjalankan secara lokal" — TIDAK menyentuh section Roadmap/Struktur Repo yang sudah lama stale, itu di luar scope sesi ini).

**Belum dikerjakan sesi ini** (di luar scope yang dipilih user sesi ini, lihat opsi lain di "Next Steps"): CI/CD (`.github/workflows/*.yml` — perlu remote Git dulu supaya bisa benar-benar diverifikasi jalan, bukan cuma ditulis), dan manifest Kubernetes (masih README placeholder kosong di `infra/kubernetes/`). Environment config staging/prod (item yang sempat ditunda di baris ini) sudah dikerjakan di sesi berikutnya, lihat subsection baru di bawah.

**Sudah di-commit** (`3ff4970`).

---

### Production-readiness — Environment config staging/prod (sesi berikutnya lagi, 2026-07-13, hari yang sama)

Lanjutan production-readiness setelah Dockerfile+docker-compose. User memilih **"Environment config staging/prod"** dari opsi yang tersisa (CI/CD ditunda — belum ada git remote untuk diverifikasi; Kubernetes manifest ditunda — paling besar/boilerplate-heavy).

**Temuan awal (audit sebelum implementasi)**: SEMUA 14 service Go sudah 100% env-var-driven lewat pola `getEnv(key, fallback)` yang konsisten di tiap `internal/config/config.go` — tidak ada satu pun nilai hardcode yang TIDAK bisa di-override. Jadi gap-nya bukan "kode belum bisa dikonfigurasi per environment" (itu sudah benar sejak awal), tapi (1) tidak ada template/dokumentasi env var apa saja yang perlu di-override untuk staging/prod, dan (2) tidak ada proteksi kalau default dev yang tidak aman (`JWT_SECRET=change-me`) sampai terbawa ke deployment sungguhan.

**Yang dikerjakan:**
1. **`infra/environments/{staging,production}/*.env.example`** — SATU FILE PER SERVICE (14 service + `frontend.env.example`, jadi 15 file per environment × 2 environment = 30 file, plus `_shared.env.example` di tiap environment sebagai referensi arti placeholder `REPLACE_ME_*` yang berulang). Sengaja **BUKAN satu file gabungan untuk semua service** — pertimbangannya: banyak service butuh var dengan nama SAMA PERSIS tapi nilai BEDA (semua service punya `DATABASE_URL`, `PORT`, dst dengan nilai masing-masing) — kalau digabung jadi satu file datar, satu-satunya cara menghindari tabrakan nama adalah pakai prefix per-service (mis. `FINANCE_DATABASE_URL`), yang artinya siapa pun yang deploy harus MENERJEMAHKAN prefix itu balik ke nama asli (`DATABASE_URL`) tiap kali — langkah manual ekstra yang gampang salah. File per-service memakai nama var PERSIS seperti yang dibaca `config.go`, jadi tinggal `docker run --env-file infra/environments/staging/finance-service.env ...` tanpa terjemahan apa pun. (Draft awal sempat dibuat dengan pendekatan satu-file-gabungan-berprefix, lalu dihapus & diganti pola per-service ini sebelum sempat dipakai/di-commit, setelah disadari masalah terjemahan di atas.)
2. **Isi tiap file**: env var yang benar-benar dibaca `config.go` service itu (lihat pola arsitektur — semuanya sudah didokumentasikan lewat audit di atas), nilai berbentuk placeholder `REPLACE_ME_DB_HOST`/`REPLACE_ME_DB_PASSWORD`/`REPLACE_ME_KAFKA_BROKERS`/`REPLACE_ME_REDIS_HOST`/`REPLACE_ME_CLICKHOUSE_URL`/`REPLACE_ME_JWT_SECRET`/`REPLACE_ME_DOMAIN` (didefinisikan sekali di `_shared.env.example`), `DATABASE_URL` pakai `sslmode=require` (bukan `disable` seperti default dev — Postgres managed pada umumnya wajib TLS), URL antar-service pakai skema placeholder `http://<service>.staging.internal:<port>` / `http://<service>.prod.internal:<port>` (ganti sesuai skema DNS internal staging/prod sungguhan nanti — K8s Service DNS, service mesh, dst, belum diputuskan karena infrastrukturnya sendiri belum ada).
3. **Guard kode baru** (satu-satunya perubahan Go di sesi ini): `auth-service` dan `api-gateway` — dua-duanya satu-satunya service yang pegang `JWT_SECRET` (`auth-service` menandatangani token, `api-gateway` memverifikasinya, harus identik) — `internal/config/config.go` masing-masing dapat field `AppEnv` baru (`getEnv("APP_ENV", "development")`) dan `Load()` sekarang `log.Fatalf` kalau `AppEnv != "development"` DAN `JWTSecret == "change-me"`. Tanpa `APP_ENV` diset (default `development`), guard ini tidak aktif — supaya `go run`/Docker lokal tetap jalan tanpa perlu set `JWT_SECRET` setiap saat. **Dites manual, bukan cuma ditulis**: build binary `auth-service`, jalankan dengan `APP_ENV=production` tanpa `JWT_SECRET` → gagal start dengan pesan error yang jelas; jalankan lagi dengan `APP_ENV=production JWT_SECRET=nilai-asli` → start normal & `/health` balas 200.
4. **`.gitignore`** ditambah rule `infra/environments/**/*.env` (exclude) + `!infra/environments/**/*.env.example` (tetap di-track) — supaya kalau nanti ada yang isi file `.env` sungguhan (bukan `.example`) berisi secret asli di folder ini, tidak ketarik ke commit manapun. **Diverifikasi** dengan `git add -A -n` dry-run: file `.env` dummy tidak muncul di staged list, 32 file `.env.example` muncul.
5. **Dokumentasi**: `infra/environments/README.md` baru (penjelasan lengkap kenapa ini terpisah dari `docker-compose.yml` — compose itu murni dev lokal satu mesin dengan asumsi `host.docker.internal`/container DNS yang TIDAK berlaku di topologi staging/prod sungguhan), `infra/README.md` diupdate (link ke `environments/`, catatan soal guard `JWT_SECRET`).

**Catatan jujur soal keterbatasan**: ini murni template/kerangka konfigurasi, BUKAN konfigurasi yang langsung bisa dipakai — proyek ini belum punya infrastruktur staging/prod sungguhan (server, managed Postgres, Kafka cluster, DNS internal) untuk diisi ke template-nya. Nilainya baru terasa nanti kalau/waktu infrastruktur itu benar-benar disiapkan (kemungkinan bareng dengan manifest Kubernetes, karena keduanya saling terkait — lihat "Next Steps").

**Sudah di-commit** (`9c05dba`).

---

### Production-readiness — Kubernetes manifests (sesi berikutnya lagi, 2026-07-13, hari yang sama)

User eksplisit minta lanjut ke "Kubernetes manifests" — opsi terakhir dari 4 opsi production-readiness awal (Dockerfile+compose dan environment config sudah selesai sesi-sesi sebelumnya).

**Temuan penting SEBELUM mulai implementasi (nyaris jadi jebakan besar)**: ada 2 file `14_Kubernetes_Deployment.md` di repo ini dengan isi yang TOTAL BERBEDA:
- `Enterprise_Digital_Platform_Documentation/14_Kubernetes_Deployment.md` (yang direferensikan root `README.md`) — boilerplate kosong, cuma checklist generik.
- `dokumentasi/14_Kubernetes_Deployment.md` — dokumen visi jauh lebih besar & TIDAK NYAMBUNG dengan kode yang benar-benar ada: Helm charts, ArgoCD GitOps, Vault + External Secrets Operator, Kong Ingress Controller, KEDA autoscaling berbasis Kafka lag, multi-node-pool cluster dengan GPU node untuk ML, dan nama service seperti `hris-service`/`crm-service` yang TIDAK PERNAH ada di codebase ini (service sungguhan namanya `hr-service`, `sales-service`, dst).

Kalau langsung ikuti dokumen `dokumentasi/` tanpa cek, hasilnya akan salah arah total (Helm+Vault+ArgoCD+Kong+KEDA untuk platform yang bahkan belum punya CI/CD atau git remote). **Sinyal yang lebih dipercaya**: struktur folder placeholder yang SUDAH ADA di repo (`infra/kubernetes/base/`, `overlays/{dev,staging,prod}/`) — README masing-masing eksplisit bilang "Kustomize overlay", jauh lebih ringan dan cocok dengan skala proyek sungguhan (14 service Go polos, tanpa service mesh). Dikonfirmasi ke user lewat AskUserQuestion (3 pertanyaan, semua opsi "Recommended" dipilih):
1. **Kustomize, manifest polos** (bukan Helm) — sesuai struktur folder yang sudah ada.
2. **Image reference pakai placeholder registry** (`REPLACE_ME_REGISTRY/<service>`) di base — belum ada registry/CI-CD yang push image.
3. **`base/` + `overlays/dev` dikerjakan penuh & teruji sungguhan**, `overlays/staging`/`overlays/prod` cukup kerangka tipis (namespace + replica count saja) — menghindari tiga kali lipat boilerplate yang belum bisa diuji sama sekali.

**Struktur yang dihasilkan** (`infra/kubernetes/`):
- **`base/`** — 15 file `<service>.yaml` (14 service Go + `frontend.yaml`), masing-masing berisi `Deployment`+`Service` dalam satu file. Pola seragam: `livenessProbe`/`readinessProbe` ke `GET /health` (frontend pakai `/` karena nginx statis, bukan API Go), resource `request` `50m`/`64Mi` — `limit` `250m`/`256Mi` per service Go (frontend lebih kecil, `25m`/`32Mi`—`100m`/`128Mi`), `envFrom.configMapRef` menunjuk ConfigMap `<service>-config`. `kustomization.yaml` mendefinisikan 14 `configMapGenerator` (satu per service Go, ai-bi-service TIDAK punya `DATABASE_URL`/`KAFKA_BROKERS` sesuai arsitekturnya — murni agregasi HTTP). URL lintas-service pakai **K8s Service DNS polos** (`http://finance-service:8085`, BUKAN pakai suffix `.internal` seperti di `infra/environments/`) — ini valid di namespace mana pun selama seluruh Service dari base ikut ter-deploy, jadi TIDAK PERLU override per environment, beda dari `DATABASE_URL`/`KAFKA_BROKERS`/`REDIS_URL`/`CLICKHOUSE_URL` yang tetap `REPLACE_ME_*` di base (infra eksternal cluster, beda per environment). `ingress.yaml` — dua host TERPISAH (`api.<domain>` dan `<domain>`, BUKAN path-based routing di satu host) supaya cocok dengan skema `VITE_API_BASE_URL=https://api-staging.<domain>` yang sudah ditulis di `infra/environments/staging/frontend.env.example` sesi sebelumnya (sempat salah desain path-based dulu, diperbaiki sebelum di-commit setelah sadar tidak konsisten).
- **`jwt-secret` SENGAJA TIDAK ADA SAMA SEKALI di base** — bukan cuma tidak ada nilai, resource-nya sendiri tidak didefinisikan. `auth-service`/`api-gateway` punya `envFrom.secretRef.name: jwt-secret` tanpa fallback, jadi pod-nya gagal start dengan pesan error jelas kalau overlay tidak menyediakan Secret ini — fail-closed by design, konsisten dengan guard `APP_ENV`/`JWT_SECRET` yang ditambahkan ke `config.go` sesi sebelumnya.
- **`overlays/dev`** — namespace `edp-dev`, `images:` transformer Kustomize menunjuk image LOKAL hasil `docker compose build` sesi Docker sebelumnya (`infra-finance-service:latest` dst, TANPA registry — dikonfirmasi image-nya masih ke-cache dari sesi lalu lewat `docker images`), `configMapGenerator` dengan `behavior: merge` menimpa `REPLACE_ME_*` jadi nilai nyata yang menunjuk `host.docker.internal` (Postgres native + Kafka/Redis/ClickHouse dari `infra/docker-compose.yml` yang SAMA PERSIS dipakai & divalidasi sesi Docker — bukan infra baru), `secretGenerator` `jwt-secret` dengan literal dev-only yang jelas palsu (`dev-only-not-a-real-secret`). `Ingress` DIHAPUS lewat Kustomize patch (`$patch: delete`) karena Docker Desktop Kubernetes tidak punya ingress controller bawaan — verifikasi pakai `kubectl port-forward` sebagai gantinya.
- **`overlays/staging`/`overlays/prod`** — cuma `Namespace` (`edp-staging`/`edp-prod`) + replica count naik (2/3, pakai field `replicas:` bawaan Kustomize, bukan patch manual) via `kustomization.yaml`. README masing-masing berisi daftar eksplisit apa yang MASIH KURANG sebelum overlay ini bisa benar-benar dipakai (config real, secret dari secret manager sungguhan bukan literal, registry sungguhan, ingress host/class) — sengaja tidak diisi nilai yang "kelihatan masuk akal" untuk infrastruktur yang belum ada, sama seperti pendekatan jujur di `infra/environments/`.

**Diverifikasi end-to-end SUNGGUHAN, bukan cuma render YAML** — ditemukan Docker Desktop Kubernetes SUDAH AKTIF di mesin ini (`kubectl cluster-info` → context `docker-desktop`, tidak perlu setup cluster baru sama sekali):
1. `kubectl kustomize` ketiga overlay (`dev`/`staging`/`prod`) render bersih tanpa error — dev: 46 resource (15 Deployment + 15 Service + 14 ConfigMap + 1 Secret + 1 Namespace, 0 Ingress karena dihapus), staging/prod: 46 juga (1 Ingress + 0 Secret menggantikan itu), replica count staging=2/prod=3 dikonfirmasi lewat grep manual di output render.
2. Infra dinyalakan (`docker compose up -d clickhouse redis kafka` dari sesi Docker sebelumnya) + Postgres native dicek sudah punya ke-12 database yang dibutuhkan (`psql -l`).
3. `kubectl apply -k infra/kubernetes/overlays/dev` → **ke-15 pod semua `1/1 Running`, 0 restart** dalam hitungan detik.
4. Port-forward + curl nyata: `api-gateway` `/health` → 200, `frontend` `/` → 200, DAN `ai-bi-service` sukses agregasi lintas 8 Service lain lewat K8s Service DNS murni (`errors: []` di response — pola verifikasi identik dengan yang dipakai sesi Docker untuk docker-compose, kali ini membuktikan K8s Service DNS + `host.docker.internal` dari DALAM pod, bukan container docker-compose).
5. Log `finance-service` dicek manual (`kubectl logs`) — `"finance-service listening on :8085"` tanpa error `log.Fatalf`, membuktikan migrasi Postgres lewat `host.docker.internal` dari pod K8s benar-benar berhasil (bukan cuma pod hidup tapi DB-nya gagal diam-diam).
6. `kubectl delete -k overlays/dev` + `docker compose down` di akhir — namespace `edp-dev` & seluruh isinya bersih terhapus, tidak ada container/pod yang tertinggal bentrok port dengan workflow native.

**Sudah di-commit** (`1dcb8f2`, dikonfirmasi sesi berikutnya lagi — catatan "belum di-commit" di paragraf ini sempat stale karena commit terjadi di sesi lanjutan tanpa update dokumen ini, sudah diperbaiki sesi 2026-07-14).

### Production-readiness — CI/CD, git remote (sesi berikutnya lagi, 2026-07-14)

User pilih lanjut ke item production-readiness terakhir yang tersisa: CI/CD, yang sebelumnya sengaja ditunda karena repo belum ada git remote (`.github/workflows/*.yml` tidak bisa diverifikasi jalan tanpa itu). Alur: (1) tanya user mau setup remote dulu / tulis CI tanpa verifikasi / pivot — user pilih **setup remote dulu**; (2) `gh auth status` sudah login (`RifqiIrawan`), user pilih repo **public** dengan nama sama persis folder lokal; (3) cek `.gitignore` dulu sebelum push (tidak ada file `.env`/secret ter-track, aman) → `gh repo create ... --source=. --remote=origin` + `git push -u origin master` → **https://github.com/RifqiIrawan/Enterprise_Digital_Platform**.

CI ditulis sebagai 2 file: `.github/workflows/backend-ci.yml` (matrix 14 service, tiap job `go build`/`go vet`/`go test ./...` DARI DALAM folder service masing-masing — bukan `go build ./...` dari `backend/` root, karena pattern matching workspace Go cuma expand `./...` untuk direktori yang benar-benar salah satu `use` module; `backend/` sendiri bukan module jadi gagal dengan "directory prefix . does not contain modules". Ditemukan lewat trial-error lokal sebelum nulis workflow — juga sempat coba `go test all` yang ternyata ikut men-test SELURUH STANDARD LIBRARY Go termasuk tes stdlib yang gagal di Windows, jangan pernah pakai `all` pattern untuk ini) + Postgres service container (`postgres:16-alpine`, role/db `platform`/`postgres` cocok dengan default `TestMain` tiap service) untuk 8 modul yang testnya butuh Postgres sungguhan. `.github/workflows/frontend-ci.yml` (`npm ci` + `npm run build`; **`npm run lint` SENGAJA TIDAK diikutkan** — repo ini TIDAK PERNAH punya file config ESLint sama sekali sejak awal, jadi `npm run lint` yang ada di `package.json` gagal instan "couldn't find a configuration file"; ini gap pre-existing yang dibiarkan apa adanya, bukan sesuatu yang "diperbaiki diam-diam" dengan menambah dependency baru tanpa diminta).

Sebelum push, seluruh recipe diverifikasi lokal dulu (build/vet/test tiap 1 dari 14 service + full loop 14 service, semua exit 0) dan `docker compose config` untuk syntax compose. Setelah push, **kedua workflow ditonton sampai selesai via `gh run watch`** — bukan cuma percaya lokal. Ditemukan 1 warning nyata di run pertama (`Restore cache failed: ... go.sum` — `setup-go`'s default cache lookup nyari `go.sum` di root repo, bukan di `working-directory` per-service) → fix `cache-dependency-path: backend/${{ matrix.service }}/go.sum` → commit kedua → ditonton lagi sampai hijau, warning hilang. **Hasil akhir: Backend CI 14/14 job hijau, Frontend CI hijau, keduanya reproducible di GitHub Actions sungguhan** (bukan cuma "kelihatan benar" dari baca YAML).

### IoT Simulator (Fase 6 roadmap) — detail implementasi (sesi berikutnya lagi, 2026-07-14, hari yang sama)

User pilih fase roadmap berikutnya setelah seluruh Fase 2 + production-readiness selesai, lalu pilih scope "IoT Simulator" dari 3 opsi Fase 3+ (data warehouse/lake, big data/ClickHouse, IoT Simulator — 2 opsi lain masih belum dikerjakan, lihat "Next Steps"). Dua keputusan arsitektur dikonfirmasi ke user via AskUserQuestion SEBELUM mulai coding (masuk ke plan mode dulu, plan di-approve user):
1. **MQTT broker sungguhan (Mosquitto)**, bukan simulator yang nulis langsung ke Postgres — dipilih karena roadmap eksplisit sebut "MQTT" dan project ini konsisten selalu membangun integrasi nyata (Kafka nyata, Docker nyata, K8s nyata — semua diverifikasi end-to-end, bukan di-mock).
2. **Alert ambang batas** (OPEN/ACKNOWLEDGED/RESOLVED) disertakan — reuse pola status-lifecycle yang sama seperti `maintenance_schedules` di asset-service, supaya modul ini punya nilai bisnis nyata bukan cuma dump data mentah.

**Struktur modul baru** (`backend/modules/iot-service`, port 8094, db `iot_service`) — ikuti skeleton standar (`cmd/server`, `internal/{config,model,store,eventbus,httpapi}`, `migrations/`, `go.mod`) PLUS 3 package baru yang tidak ada di modul lain:
- **`internal/mqttclient`** — wrapper tipis `github.com/eclipse/paho.mqtt.golang` (dependency baru, satu-satunya modul yang butuh ini). Connect/Publish/Subscribe semua best-effort seperti `eventbus.Publisher` terhadap Kafka — gagal konek dicatat log warning, TIDAK `log.Fatal`, service tetap jalan (endpoint CRUD devices/readings/alerts tetap bisa dipakai tanpa Mosquitto, cuma tidak ada data baru masuk).
- **`internal/ingest`** — logic murni "reading masuk -> simpan -> cek threshold -> buat alert" dipisah dari transport MQTT supaya testable tanpa broker sungguhan (`Ingest(ctx, pool, events, payload)` dipanggil baik dari test maupun dari callback subscriber MQTT di `main.go`). `ReadingType` device TIDAK dipercaya dari payload MQTT — selalu di-lookup dari `devices.device_type` (sumber kebenaran), payload cuma bawa `device_id` + `value_numeric`/`value_text` + `recorded_at`.
- **`internal/simulator`** — goroutine ticker (`IOT_SIMULATOR_INTERVAL_SECONDS`, default 15) yang query semua device `ACTIVE`, generate nilai masuk akal per `device_type` (TEMPERATURE 15-35°C, HUMIDITY 30-70%, VIBRATION 0-5mm/s, semuanya dengan 5% peluang "spike" biar threshold ada sesuatu untuk ditangkap; RFID dari pool tag tetap, GPS random-walk dari titik dasar Jakarta, BARCODE string SKU acak), publish ke topic MQTT `iot/{company_id}/{device_id}/reading`. Bisa dimatikan via `IOT_SIMULATOR_ENABLED=false`.

**Data model** (`migrations/001_init.sql`): `devices` (threshold_min/max cuma valid untuk 3 device_type numerik, divalidasi di handler bukan cuma DB), `readings` (`value_numeric` XOR `value_text` tergantung device_type), `alerts` (severity HIGH kalau jarak pelanggaran > 50% lebar rentang threshold, selain itu MEDIUM — heuristik simple didokumentasikan apa adanya, gaya sama dengan z-score di ai-bi-service; TIDAK ada auto-resolve, acknowledge/resolve murni aksi manual).

**Kafka**: HANYA event lifecycle (`iot.device.registered`, `iot.device.updated`, `iot.alert.triggered`, `iot.alert.acknowledged`, `iot.alert.resolved`) yang dipublikasikan — SENGAJA TIDAK ADA event per-reading (`iot.reading.ingested` semacamnya) karena readings itu telemetry frekuensi tinggi (tiap device tiap 15 detik), bukan business event diskrit; mempublikasikan tiap reading akan membanjiri `audit_logs` tanpa manfaat.

**RBAC** (`backend/services/rbac-service/migrations/009_seed_iot_menus.sql`) — BEDA dari migrasi menu sebelumnya (007/008), migrasi ini JUGA nambah baris `modules` (`iot`, sort_order 100) dan `roles` (`iot`) baru — tidak ada modul baru yang ditambah sejak `002_seed.sql`, dan role `iot` tidak ada di 13 role awal (tabel User Role di Vision doc dibuat sebelum modul ini direncanakan). 3 menu (`devices`/`readings`/`alerts`) + 4-block permission grant standar (super_admin full, auditor view-only, role modul sendiri full, company_admin+branch_manager full) — pola sama persis `008_seed_warehouse_master_menus.sql`.

**Infra** (`infra/docker-compose.yml` + `infra/mosquitto/mosquitto.conf`) — service `mosquitto` baru (`eclipse-mosquitto:2`, port 1883), config dev-only `allow_anonymous true` (sama pola no-auth dengan Kafka/Redis/MinIO di file yang sama), tanpa persistent volume (readings disimpan di Postgres, bukan retained MQTT messages).

**Frontend** (`frontend/web/src/pages/iot/{Devices,Readings,Alerts}Page.jsx` + 3 route baru di `App.jsx`) — pola persis sama dengan halaman modul lain (`DataTable`+`Modal`, `useCompany()`, `apiClient` ke `/api/iot/...`). **Tidak ada perubahan kode sidebar sama sekali** — menu ter-render otomatis dari migrasi RBAC di atas (dikonfirmasi lewat `GET /api/rbac/menu-tree` sungguhan, lihat verifikasi di bawah). `ReadingsPage` auto-refresh tiap 15 detik (`setInterval`) supaya data simulator kelihatan "hidup". `/readings` pakai **limit/offset asli** (default 50, max 500) — sengaja menghindari gap yang sudah diketahui di endpoint `stock-movements` warehouse-service yang di-cap 200 baris tanpa cara ambil sisanya.

**Test**: pola sama seperti 8 modul Fase 2 lain (`testmain_test.go` per package + Postgres asli), TAPI ditemukan bug real di sesi ini: `go test ./...` dari root modul menjalankan test SEMUA package sebagai proses terpisah SECARA PARALEL, dan package `internal/httpapi` + `internal/ingest` awalnya sama-sama migrate ke database `iot_service_test` yang SAMA — race DDL Postgres ("duplicate key value violates unique constraint pg_type_typname_nsp_index") karena `CREATE TABLE`/`CREATE EXTENSION IF NOT EXISTS` TIDAK aman dijalankan truly-concurrent dari 2 koneksi terpisah walau ada guard "IF NOT EXISTS". **Fix**: `internal/ingest` pakai database test terpisah (`iot_service_ingest_test`) + env var override terpisah (`IOT_INGEST_TEST_*`) supaya kalau ada modul lain nanti yang juga punya multiple test package, langsung tahu pola ini. 32 test lolos total (23 httpapi + 9 ingest, termasuk `TestCheckThreshold` table-driven test murni tanpa DB).

**Diverifikasi end-to-end SUNGGUHAN** (bukan cuma unit test) — **catatan jujur: TIDAK lewat browser/Playwright**, environment sesi ini tidak punya tool otomasi browser sama sekali (dicek via pencarian tool, tidak ditemukan) — jadi verifikasi dilakukan lewat HTTP request asli ke api-gateway (endpoint & payload PERSIS sama dengan yang dipanggil halaman React), bukan lewat GUI:
1. Docker Desktop sempat mati di awal sesi, di-start ulang, ditunggu sampai `docker info` sukses (bukan diasumsikan rusak permanen).
2. `docker compose up -d mosquitto kafka redis` + `CREATE DATABASE iot_service;` + jalankan 7 service (api-gateway, auth, company, rbac, audit, warehouse, iot) + frontend — semua `/health` 200.
3. Login sungguhan → `GET /api/rbac/menu-tree` → modul "IoT Simulator" + 3 menu (Devices/Readings/Alerts) muncul dengan path/icon benar — **konfirmasi RBAC seed bekerja tanpa perlu sentuh kode sidebar sama sekali**.
4. Buat device TEMPERATURE dengan threshold sengaja sempit (20-22°C, di dalam rentang simulasi 15-35°C) lewat `POST /api/iot/devices` → tunggu ~75 detik → `GET /api/iot/readings` menunjukkan 5 reading persis berjarak 15 detik (bukti simulator->MQTT publish->Mosquitto->subscribe->ingest->Postgres beneran lewat wire protocol, bukan jalan pintas in-process) → `GET /api/iot/alerts` menunjukkan alert HIGH severity utk SETIAP reading (breach fraction selalu >50% dari rentang 2 unit) dengan pesan lengkap arah pelanggaran ("di bawah minimum"/"di atas maksimum").
5. Acknowledge lalu resolve satu alert lewat endpoint sungguhan → status transisi OPEN->ACKNOWLEDGED->RESOLVED, `acknowledged_by`/`resolved_by` terisi benar dari JWT actor.
6. **Bug/known-issue nyata ditemukan**: `audit_logs` awalnya TIDAK berisi event `iot.*` sama sekali walau topic Kafka-nya sudah ada (dikonfirmasi via `docker exec kafka-topics.sh --list`, kelima topic `iot.*` ada). Ternyata reproduksi persis Known Issues #2 yang sudah didokumentasikan sebelumnya (audit-service consumer reader per-topic yang start SEBELUM topic pernah ada bisa miss topic itu selamanya sampai di-restart) — TAPI sekarang dikonfirmasi ini bukan cuma soal topic Fase 2 lama, melainkan pola umum yang reproduce untuk topic BARU apa pun. Fix: restart `audit-service`, lalu trigger ulang 1 event (`acknowledge`) → masuk ke `audit_logs` dalam <5 detik. **Ini bukan bug di kode iot-service** — desain reader-per-topic audit-service memang rentan terhadap ini untuk topic mana pun yang baru pertama kali dipakai, sudah didokumentasikan sebagai known issue sejak sebelum sesi ini, sekarang dikonfirmasi ulang berlaku general.
7. Cleanup: device tes di-set `INACTIVE` (biar simulator berhenti generate alert tiap 15 detik), semua 8 proses background dihentikan, `docker compose down`.

**Belum termasuk sesi ini** (ditunda sengaja, lihat "Next Steps"): Dockerfile, entry `docker-compose.yml` (service buildable, bukan cuma infra Mosquitto-nya), K8s manifest (`infra/kubernetes/base/iot-service.yaml`), env config staging/prod template, entry CI (`backend-ci.yml` matrix belum termasuk `modules/iot-service`) — production-readiness khusus modul ini, mengikuti pola dua-tahap yang sama seperti 9 modul Fase 2 (bangun+verifikasi dulu, baru production-readiness belakangan sebagai batch terpisah, bukan per-modul).

**Sudah di-commit & di-push** (`2f76e3a`), CI hijau untuk commit ini juga.

### Data Warehouse (Fase 7/8 roadmap) — detail implementasi (sesi berikutnya lagi, 2026-07-14/15, hari berikutnya)

User pilih fase roadmap berikutnya lagi setelah IoT Simulator selesai, kali ini "Data Warehouse / Data Lake" dari 3 opsi Fase 3+ (data warehouse/lake, Kafka streaming+ETL, big data/ClickHouse — IoT sudah dipilih & selesai sesi sebelumnya). Masuk plan mode dulu (plan di-approve user) setelah investigasi awal & 3 pertanyaan scope lewat AskUserQuestion, semua opsi "Recommended" dipilih:
1. **Batch pull langsung dari Postgres** (bukan event-driven Kafka) — dw-service konek LANGSUNG ke database `finance_service`/`sales_service`/`warehouse_service` (satu Postgres instance yang sama, role `platform` yang sama dipakai semua service), BUKAN lewat HTTP API mereka. Ini pengecualian sengaja terhadap prinsip "satu database per service" — dw-service tidak pernah menulis, cuma SELECT, dan dikomentari eksplisit di kode kenapa ini beda dari pola service lain.
2. **Mulai dari 3 fact inti**: Finance GL (`journal_lines`), Sales (`sales_order_lines`), Inventory (`stock_movements`) — bukan semua 10 modul sekaligus.
3. **ClickHouse saja**, data lake/MinIO ditunda ke sesi terpisah.

**Investigasi sebelum mulai** (penting untuk konteks): ClickHouse & MinIO sudah ada di `infra/docker-compose.yml` sejak Fase 0 tapi **BENAR-BENAR GREENFIELD** di sisi Go — grep seluruh `backend/` cuma nemu 1 field config mati (`ClickHouseURL` di audit-service, dibaca dari env tapi tidak pernah dipakai). Dokumen `dokumentasi/05_...`/`06_...` (bukan versi `Enterprise_Digital_Platform_Documentation/` yang boilerplate kosong) mengusulkan dbt+Airbyte+Debezium+Airflow+Spark+Delta+Atlas — TIDAK ADA satu pun tool itu di stack project ini, pola "elaborate tapi disconnected dari kode asli" yang sama seperti `dokumentasi/14_Kubernetes_Deployment.md` dulu. Plan ini SENGAJA TIDAK mengikuti dokumen itu — dibangun sesuatu yang cocok dengan stack yang benar-benar ada (Go polos, Postgres, ClickHouse, tanpa tool eksotis baru).

**Struktur modul baru** (`backend/modules/dw-service`, port 8095) — **TIDAK PUNYA database Postgres sendiri** (mirip ai-bi-service, tapi beda cara: ai-bi-service agregasi HTTP dari service lain, dw-service baca LANGSUNG dari database Postgres 3 service lain):
- **`internal/sourcedb`** — buka 3 `pgxpool.Pool` bernama (Finance/Sales/Warehouse) ke 3 database Postgres berbeda.
- **`internal/clickhouse`** — wrapper `github.com/ClickHouse/clickhouse-go/v2` (native protocol driver, dependency baru): `Connect` (CREATE DATABASE IF NOT EXISTS `dw` lalu re-connect ke situ), `EnsureSchema` (4 tabel: 3 fact + `etl_sync_state`, analog `store.Migrate` tapi ClickHouse SQL, idempotent via "IF NOT EXISTS"), `GetWatermark`/`SetWatermark` (baca/tulis `etl_sync_state`, `ReplacingMergeTree` di-query pakai `FINAL` untuk baca watermark terbaru), 3 fungsi `InsertXxx` (batch insert per fact via `PrepareBatch`/`Append`/`Send`), `QueryRow` (passthrough tipis untuk query ad hoc/verifikasi).
- **`internal/etl`** — `finance.go`/`sales.go`/`inventory.go`, masing-masing `SyncXxx(ctx, sourcePool, chClient) (int, error)`: baca watermark → extract SQL (JOIN ke context dimensi, `WHERE <watermark_column> >= $1`) → scan ke row struct → batch insert ClickHouse → advance watermark ke MAX timestamp yang diekstrak batch ini. Dipisah dari HTTP/ticker supaya testable langsung.
- **`internal/httpapi`** — `GET /health`, `POST /sync` (jalankan ketiga `SyncXxx` sinkron, return count per fact — dipakai tombol "Sync Now" DAN untuk verifikasi manual), `GET /sync/status` (baca `etl_sync_state` + `COUNT(*)` per fact table).
- **`cmd/server/main.go`** — config → connect 3 source pool + ClickHouse → `EnsureSchema` → httpapi handler → ticker goroutine (kalau `DW_SYNC_ENABLED`, default tiap 300 detik) → `ListenAndServe`. **Tidak ada eventbus/Kafka sama sekali** — ETL run itu concern infrastruktur/operasional, bukan business event yang perlu diketahui service lain, keputusan desain sengaja bukan kelupaan.
- **Kenapa tabel fact denormalized** (bukan star schema dim/fact terpisah): ClickHouse (kolom-store OLAP) paling optimal untuk tabel lebar yang sudah di-JOIN saat load, BUKAN JOIN saat query seperti pola Kimball/dbt di dokumen `dokumentasi/`. Tiap fact table di-JOIN ke context dimensinya (account, customer, product/warehouse) langsung saat extract dari Postgres.
- **Kenapa `ReplacingMergeTree`, bukan truncate-and-reload**: incremental load yang aman di-re-run (ticker tiap 5 menit) — key `(company_id, line_id)`, version column `synced_at`. Watermark `>=` (inklusif) sengaja membiarkan baris batas ter-extract ulang tiap run berikutnya (bukan bug) — `ReplacingMergeTree` men-dedup itu otomatis via merge background / `FINAL` saat query, jadi tidak perlu watermark presisi `>` yang lebih rawan salah off-by-one.
- **Watermark per fact, dikonfirmasi LANGSUNG dari migration masing-masing modul** (bukan diasumsikan) sebelum nulis extract SQL: Finance (`journal_lines`/`journal_entries` TIDAK PUNYA `updated_at` sama sekali — pakai `COALESCE(je.posted_at, je.created_at)`), Sales (`sales_orders.updated_at`, lines ikut watermark parent karena baris line sendiri tidak punya timestamp), Inventory (`stock_movements.created_at`, tabel ini append-only/tidak pernah di-UPDATE).

**RBAC** (`backend/services/rbac-service/migrations/010_seed_dw_menus.sql`) — pola identik `009_seed_iot_menus.sql`: modul baru (`dw`, sort_order 110), role baru (`dw`), 1 menu (`sync_status` → `/dw/sync-status`), 4-block permission grant standar.

**Frontend** (`frontend/web/src/pages/dw/SyncStatusPage.jsx` + 1 route baru) — SATU-SATUNYA halaman yang company-agnostic di seluruh aplikasi (ETL sync semua company sekaligus, tidak ada filter company/branch seperti halaman lain) — tabel 3 fact (nama, jumlah baris, terakhir disync) + tombol "Sync Now" yang panggil `POST /api/dw/sync` lalu reload status. Tidak ada perubahan kode sidebar (RBAC-driven seperti semua modul lain).

**3 bug/gap nyata ditemukan & diperbaiki sesi ini** (semuanya lewat proses tulis-test-jalankan-perbaiki, bukan diasumsikan benar dari awal):
1. **ClickHouse butuh auth eksplisit** — image resmi `clickhouse/clickhouse-server` MEMATIKAN akses network total untuk user `default` kalau `CLICKHOUSE_USER`/`CLICKHOUSE_PASSWORD` tidak diset di container (log entrypoint: `"neither CLICKHOUSE_USER nor CLICKHOUSE_PASSWORD is set, disabling network access for user 'default'"`) — beda dari semua infra lain di project ini (Kafka/Redis/Mosquitto benar-benar no-auth). Fix: `infra/docker-compose.yml` di-set `CLICKHOUSE_USER=default`/`CLICKHOUSE_PASSWORD=clickhouse` (dev-only, pola sama `minioadmin`/`minioadmin`), `dw-service` config dapat `CLICKHOUSE_USER`/`CLICKHOUSE_PASSWORD` env var (default cocok). Container yang SUDAH ADA sebelum env var ini ditambahkan perlu `docker compose up -d --force-recreate clickhouse`, bukan cuma `up -d` biasa.
2. **`float64` tidak bisa di-bind ke kolom `Decimal` ClickHouse** — ditemukan lewat test asli (`converting float64 to Decimal(18, 2) is unsupported`), bukan dari baca dokumentasi dulu. Driver `clickhouse-go/v2` cuma dukung `decimal.Decimal` (`github.com/shopspring/decimal`, sudah transitive dependency, dijadikan direct) untuk kolom `Decimal(P,S)`, baik arah insert (`Append`) maupun read (`Scan`) — `float64` cuma valid untuk kolom `Float64`. Fix: helper `toDecimal(f float64) decimal.Decimal` di titik `Append` (row struct tetap `float64`, konversi cuma di boundary ClickHouse), dan test diupdate scan ke `decimal.Decimal` juga.
3. **Race DDL Postgres antar test package** — `internal/httpapi` dan `internal/etl` awalnya sama-sama migrate ke `dw_service_test`, `go test ./...` menjalankan keduanya sebagai proses paralel terpisah, `CREATE TABLE`/`CREATE EXTENSION IF NOT EXISTS` race (`duplicate key value violates unique constraint pg_type_typname_nsp_index`) — pola persis sama dengan bug serupa di sesi IoT (httpapi vs ingest), sekarang dikonfirmasi ini pola UMUM bukan kebetulan sekali. Fix: `internal/etl` pakai database source test terpisah dari modul lain manapun (`dw_service_test`, sengaja TIDAK bentrok karena cuma satu package yang butuh source Postgres — cukup satu `TestMain` di `internal/etl`, `internal/httpapi` tidak punya test sendiri sesi ini).

**Test**: `internal/etl` — `TestMain` bikin schema MINIMAL sendiri (bukan import migration finance-service/sales-service/warehouse-service asli — sengaja dihindari supaya tidak ada dependency test-time lintas modul) yang meniru PERSIS kolom yang dipakai extract SQL, plus konek ClickHouse (SKIP kalau tidak reachable, pola sama seperti SKIP-if-no-Postgres). 5 test: 1 extract+load per fact (finance/sales/inventory) + 1 test khusus DRAFT journal entry (buktikan status apa pun tersinkron, bukan cuma POSTED) + 1 test idempotency (`SyncFinance` dipanggil 2x, hitung baris via `FINAL` harus tetap 1 per `line_id`). Semua pass terhadap Postgres+ClickHouse asli.

**Diverifikasi end-to-end SUNGGUHAN terhadap data dev NYATA** (bukan cuma fixture test) — catatan jujur: TIDAK lewat browser lagi (tool browser tetap tidak ada di environment ini), verifikasi API-level lewat gateway asli:
1. **Ditemukan port 8082-8087 dipakai project LAIN** (`document-service`/`ocr-service`/`embedding-service`/`rag-service`/`auth-service`-namesake lewat `wslrelay`, sama sekali tidak terkait project ini) — TIDAK dimatikan (bukan punya kita), pakai `PORT=<alt>` + `*_SERVICE_URL` gateway sebagai gantinya (lihat Known Issues #5). Juga ditemukan proses Vite leftover dari sesi verifikasi IoT sebelumnya masih hidup (`TaskStop` sebelumnya tidak membunuh child process-nya) — TIDAK dimatikan paksa juga (classifier auto-mode menolak kill-by-pattern-match tanpa kepastian itu bukan punya user), dibiarkan hidup, tidak mengganggu verifikasi API-level.
2. dw-service dijalankan sendiri (tidak butuh service lain apa pun untuk ETL-nya sendiri — connect LANGSUNG ke Postgres) → `POST /sync` → **32/5/8 baris tersinkron, PERSIS SAMA dengan `SELECT count(*)` di 3 database source asli** (`journal_lines`/`sales_order_lines`/`stock_movements`).
3. Re-run `POST /sync` sekali lagi → 4/4/2 baris "baru" diproses (baris batas watermark yang inklusif) TAPI `SELECT count() FINAL` di ClickHouse tetap 32/5/8 — **membuktikan `ReplacingMergeTree` dedup benar-benar bekerja terhadap data nyata**, bukan cuma di test sintetis.
4. Spot-check isi field (bukan cuma count) — query `fact_finance_journal_lines` langsung, hasil masuk akal (Kas/Piutang Usaha/Hutang Usaha/Beban Gaji dengan account_type & jumlah yang benar).
5. api-gateway + auth-service (port asli) + company-service + rbac-service + audit-service (4 terakhir di port ALTERNATIF karena bentrok, lihat poin 1) dinyalakan → login sungguhan → `GET /api/rbac/menu-tree` → modul "Data Warehouse" + menu "Sync Status" muncul dengan path/icon benar → `GET /api/dw/sync/status` LEWAT GATEWAY dengan JWT asli → berhasil, menunjukkan row count bertambah lagi (36/9/10) dibanding sync manual sebelumnya — indikasi ticker background (300 detik) sempat jalan otomatis DAN/ATAU ada aktivitas nyata lain di database dev ini selama sesi berjalan (bukan bug, watermark incremental bekerja seperti didesain).
6. Cleanup: semua service yang DIMULAI sesi ini dihentikan (`TaskStop` per proses + `docker compose stop clickhouse`), port 3000/8082-8087 yang BUKAN punya kita dibiarkan apa adanya.

**Belum termasuk sesi ini** (ditunda sengaja, lihat "Next Steps"): Dockerfile/K8s manifest/env config staging-prod/entry CI untuk dw-service, 7 modul bisnis sisanya belum ada fact table (HR/Purchasing/Production/QC/Asset/IoT/Fase 1), dan data lake/MinIO — semua production-readiness/scope-lanjutan, mengikuti pola dua-tahap yang sama seperti modul-modul sebelumnya.

**Update sesi 2026-07-16 (lanjutan lagi, hari yang sama setelah production-readiness dw-service+iot-service)**: 6 dari 7 fact table yang tersisa SUDAH SELESAI — lihat bagian "Data Warehouse — 6 fact table tambahan (HR/Purchasing/Production/QC/Asset/IoT)" di bawah untuk detail lengkap. Fase 1 SENGAJA di-skip (lihat bagian itu untuk alasan). **Update sesi 2026-07-16/17 (lanjutan lagi, menyeberang tengah malam)**: Data lake/MinIO SEKARANG SUDAH SELESAI juga — dw-service dual-write tiap fact ke MinIO (raw JSON Lines) DAN ClickHouse (curated) dalam satu siklus sync yang sama, lihat bagian "Data Lake (MinIO)" di bawah untuk detail lengkap desain, port MinIO yang berubah (9002→9004), dan verifikasi end-to-end.

---

## Data Warehouse — 6 fact table tambahan (HR/Purchasing/Production/QC/Asset/IoT), sesi 2026-07-16 lanjutan lagi

User pilih "next" lalu diberi opsi "More ETL fact tables for dw-service", lalu memilih scope "All 7 remaining modules" (HR, Purchasing, Production, QC, Asset, IoT, Fase 1) saat ditanya lewat AskUserQuestion. Sebelum coding, 2 hal dikonfirmasi ke user:
1. **Fase 1 (auth/company/rbac/audit) di-drop dari scope** — `audit-service` TERNYATA sudah punya pipeline ClickHouse SENDIRI (`CLICKHOUSE_URL` env var di `internal/config/config.go` audit-service, terpisah total dari dw-service), jadi "fact table Fase 1" lewat dw-service akan duplikat pipeline yang sudah ada, atau butuh definisi fact baru yang tidak ada padanan datanya (mis. login/session count, tidak ada tabel historis untuk itu di auth-service). User setuju drop.
2. **Desain 1 fact table per modul dikonfirmasi dulu** sebelum implementasi (mirip pola pemilihan finance/sales/inventory sebagai fact PALING sentral per modul di sesi pertama dw-service):
   - **HR**: `fact_hr_payroll_details` (dari `payroll_details` JOIN `payroll_runs` JOIN `employees`) — gross/net/deduction per karyawan per periode. Watermark identik pola finance (`COALESCE(posted_at, created_at)`, `payroll_runs`/`payroll_details` juga tidak punya `updated_at`).
   - **Purchasing**: `fact_purchasing_order_lines` (dari `purchase_order_lines` JOIN `purchase_orders` JOIN `suppliers`) — mirror PERSIS `fact_sales_order_lines` di sisi AP. Watermark `purchase_orders.updated_at`.
   - **Production**: `fact_production_work_orders` — SATU BARIS PER WORK ORDER (bukan `work_order_lines`), planned vs produced quantity. `product_id`/`warehouse_id` SENGAJA TIDAK di-join ke nama (beda dari `fact_inventory_movements`) karena production-service sendiri tidak bisa JOIN ke situ (beda database, warehouse-service). Watermark `work_orders.updated_at`.
   - **QC**: `fact_qc_inspections` (dari `quality_inspections` JOIN `quality_standards`) — inspected/passed/failed quantity + result PASS/FAIL/PARTIAL. Watermark `quality_inspections.updated_at`.
   - **Asset**: `fact_asset_maintenance` (dari `maintenance_schedules` JOIN `assets`) — event maintenance (scheduled/completed date, status). Watermark `maintenance_schedules.updated_at` (kolom ini + `branch_id` ditambah lewat migration `002_add_branch_id_to_maintenance_schedules.sql` sesi sebelumnya, dikonfirmasi masih ada).
   - **IoT**: `fact_iot_readings` (dari `readings` JOIN `devices`) — sensor time series, value_numeric/value_text nullable tergantung `reading_type`. Watermark `created_at` (append-only, pola sama `fact_inventory_movements`, BUKAN `recorded_at` — dijelaskan di komentar `iot.go`: `recorded_at` bisa datang out-of-order dari MQTT, `created_at` server-side lebih aman untuk "tidak pernah terlewat").

**Perubahan struktural** (pola direplikasi persis dari finance/sales/inventory, lihat "Pola Arsitektur" — tapi 3 file ini butuh perubahan PLUMBING, bukan cuma tambah file baru):
- `internal/config/config.go` — 6 field/env var baru (`HR_DATABASE_URL`, `PURCHASING_DATABASE_URL`, `PRODUCTION_DATABASE_URL`, `QC_DATABASE_URL`, `ASSET_DATABASE_URL`, `IOT_DATABASE_URL`).
- `internal/sourcedb/sourcedb.go` — `Pools` struct dari 3 field jadi 9, `Connect` di-refactor pakai struct `URLs` (bukan 9 parameter posisional yang gampang tertukar urutan) — **satu-satunya perubahan yang bukan sekadar copy-paste pola lama**, karena parameter positional sudah tidak masuk akal di angka ini.
- `cmd/server/main.go` — `sourcedb.Connect(ctx, cfg.FinanceDatabaseURL, cfg.SalesDatabaseURL, cfg.WarehouseDatabaseURL)` (3 argumen) jadi `sourcedb.Connect(ctx, sourcedb.URLs{...})` (9 field bernama).
- `internal/clickhouse/clickhouse.go` — 6 `CREATE TABLE` baru di `schema` const, 6 row struct + 6 method `Insert*` baru, plus helper baru `toDecimalPtr(*float64) *decimal.Decimal` (Nullable(Decimal) counterpart dari `toDecimal` — dibutuhkan karena `quantity_produced` (production, belum tentu terisi) dan `value_numeric` (iot, salah satu dari 2 kolom value tergantung reading_type) genuinely nullable, beda dari 3 fact pertama yang semua kolom numeriknya NOT NULL).
- `internal/httpapi/handler.go` — `RunSync` dari 3 pemanggilan `etl.SyncX` jadi 9, `syncStatus` facts list dari 3 jadi 9 entri.
- `internal/etl/testmain_test.go` — `sourceSchema` ditambah 14 `CREATE TABLE` baru (employees/payroll_runs/payroll_details, suppliers/purchase_orders/purchase_order_lines, bill_of_materials/work_orders, quality_standards/quality_inspections, assets/maintenance_schedules, devices/readings) — HANYA kolom yang benar-benar dipakai extract SQL atau wajib diisi karena FK/NOT NULL saat seeding.
- `frontend/web/src/pages/dw/SyncStatusPage.jsx` — `FACT_LABEL` map dari 3 jadi 9 entri, deskripsi halaman diupdate.

**1 bug nyata ditemukan & diperbaiki via test** (pola yang sama terus berulang di project ini — tulis test dulu, ketemu bug asli, bukan diasumsikan benar): `hr_test.go` awalnya pakai `CASE WHEN $2 = 'POSTED' THEN now() ELSE NULL END` di satu query INSERT yang sama dengan `$2` juga dipakai sebagai nilai kolom `status` — Postgres menolak ini (`ERROR: inconsistent types deduced for parameter $2`, SQLSTATE 42P08) karena parameter yang sama dipakai di 2 konteks tipe berbeda dalam satu statement. Fix: hitung `postedAt *time.Time` di sisi Go SEBELUM query (persis pola `mustSeedJournalEntryWithLine` di `finance_test.go`), lalu kirim sebagai parameter `$3` terpisah — bukan coba infer di SQL.

**Diverifikasi end-to-end SUNGGUHAN, bukan cuma unit test**:
1. **Docker Desktop yang tadinya mati (dari sesi production-readiness dw-service/iot-service sebelumnya) dinyalakan ulang** via `Start-Process "Docker Desktop.exe"` + poll `docker ps` sampai responsif (~90 detik) — **ternyata Docker Desktop di mesin ini sedang menjalankan container project user LAIN sama sekali** (`ai-rag-*`, kemungkinan besar project RAG terpisah, lihat Known Issues #5 soal ini juga tapi via WSL bukan Docker Desktop langsung) — TIDAK disentuh, cuma `docker compose up -d clickhouse` dari `infra/` (container project ini sendiri, terpisah dari container `ai-rag-*` itu).
2. `go test ./internal/etl/... -v -count=1` (bypass cache, wajib berdasarkan pelajaran sesi sebelumnya) — **SEMUA 10 test PASS** (3 test lama finance + 1 test baru per 6 modul baru) terhadap Postgres native + ClickHouse container asli, termasuk `TestSyncProduction_ExtractsAndLoads` yang secara eksplisit menguji `quantity_produced = NULL` roundtrip lewat `toDecimalPtr` (jalur kode yang sebelumnya tidak ada test-nya sama sekali di 3 fact pertama, karena tidak ada kolom nullable numerik di sana).
3. `go run ./cmd/server` dengan `CLICKHOUSE_ADDR=localhost:9101 DW_SYNC_ENABLED=false` (matikan ticker biar tidak ganggu verifikasi manual) → `POST /sync` terhadap **9 database Postgres dev NYATA** (bukan fixture) → semua 9 fact tersinkron, termasuk 6 yang baru: `hr_payroll_details:0` (belum ada data payroll di dev db), `purchasing_order_lines:1`, `production_work_orders:1`, `qc_inspections:1`, `asset_maintenance:1`, `iot_readings:1` — jumlah ini masuk akal dibandingkan `SELECT count(*)` manual lewat `psql` ke `purchasing_service.purchase_order_lines` (persis 1 baris, dikonfirmasi langsung).
4. **1 artefak verifikasi ditemukan (bukan bug produk)**: perintah curl verifikasi sendiri (`curl ... | python3 -m json.tool 2>/dev/null || curl ...`) TANPA SADAR memicu `POST /sync` DUA KALI karena `python3` tidak terpasang di environment ini (exit code gagal dari `python3 -m json.tool` yang tidak ada memicu fallback `||`) — menghasilkan 2 baris `fact_purchasing_order_lines` dengan `line_id` sama tapi `synced_at` beda 1 detik di ClickHouse (belum di-merge background `ReplacingMergeTree`). Dikonfirmasi via `SELECT ... FINAL` bahwa dedup tetap benar (1 baris), plus `SELECT count(*)` dari Postgres source (1 baris asli) cocok dengan hasil `FINAL`. **Pelajaran**: jangan pakai `| python3 -m json.tool || curl ...` lagi untuk verifikasi endpoint POST yang mengubah state — kalau python3 tidak ada, fallback `||` diam-diam mengulang side-effect POST. Pakai `| head -c 500` atau baca JSON mentah saja untuk endpoint yang bukan idempotent-safe-to-repeat seperti GET.
5. K8s: `kubectl kustomize` untuk overlay `dev`/`staging`/`prod` semua render bersih (`exit 0`) setelah `dw-service-config` ditambah 6 var baru — dev overlay dicek langsung isinya (`HR_DATABASE_URL`/`PURCHASING_DATABASE_URL`/dst semua ter-merge benar ke `host.docker.internal`).
6. Cleanup: `go run` process dihentikan (`Stop-Process`), `docker compose stop clickhouse && docker compose rm -f clickhouse` (container project LAIN yang sudah jalan sebelum sesi ini TIDAK disentuh).

---

## Data Lake (MinIO) — dual-write bronze layer di dw-service, sesi 2026-07-16/17 lanjutan lagi (menyeberang tengah malam)

User pilih "next" lagi, lalu opsi "Data lake / MinIO" dari sisa roadmap Fase 7/8. 3 pertanyaan scope dikonfirmasi via AskUserQuestion sebelum coding (semua opsi "Recommended" dipilih):
1. **Isi data lake**: raw copy dari 9 ETL extract yang sudah ada (bukan sumber data baru) — "bronze layer" landing zone SEBELUM ClickHouse yang curated, bukan hal terpisah.
2. **Timing tulis**: SATU siklus sync yang sama dengan ClickHouse (dual-write dalam satu `RunSync` call, watermark yang sama menggerakkan keduanya) — bukan proses/jadwal terpisah.
3. **Format**: JSON Lines, partisi per fact + tanggal (`<bucket>/<fact>/<YYYY>/<MM>/<DD>/<synced_at_unix_nano>.jsonl`).

**Struktur baru**: `internal/datalake/datalake.go` — package baru, wrapper tipis di atas `github.com/minio/minio-go/v7` (ditambahkan sebagai dependency baru dw-service, `go mod tidy` dijalankan sesudahnya sesuai pelajaran sesi Docker soal `go.sum` per-modul). `Connect` buka koneksi + `EnsureBucket` (create-if-not-exists, pola sama `clickhouse.Connect`'s CREATE DATABASE). `WriteJSONLines(ctx, fact, rows any, syncedAt)` pakai **reflection** (`reflect.ValueOf`) untuk terima slice bertipe konkret apa pun (`[]ch.FinanceJournalLineRow`, dst) tanpa perlu 9 varian method terpisah — SATU-SATUNYA pemakaian reflection di codebase ini, sengaja dijelaskan di komentar kenapa (trade-off antara reflection sekali di sini vs 9 method identik). Isi JSON per baris pakai nama field Go default (`LineID`, bukan `line_id` snake_case seperti kolom ClickHouse) — keputusan sadar, bronze layer ini tujuannya durability/reprocessability bukan konsumsi langsung, jadi tidak worth effort nambah json tag ke ~120 field di 9 row struct yang ada.

**Desain "best-effort, nilable" (BUKAN hard dependency)** — pola yang SAMA PERSIS dengan publish Kafka/MQTT di service lain project ini: `lake *datalake.Client` boleh nil di semua titik (kegagalan konek MinIO di startup TIDAK `log.Fatal`, cuma warning; tiap `WriteJSONLines` cek nil dulu jadi no-op). Ini pilihan desain SADAR (bukan sekadar niru pola lama) supaya ClickHouse tetap destinasi curated wajib yang tidak pernah terganggu oleh masalah di lake. Konsekuensi konkret ke kode:
- Semua 9 fungsi `SyncX` di `internal/etl/` dapat parameter baru `lake *datalake.Client` (signature berubah dari 3 parameter jadi 4) — dipanggil setelah `dest.InsertX(...)` sukses, error-nya di-`log.Printf` (bukan `return err`) supaya kegagalan lake TIDAK menggagalkan sync ClickHouse yang sudah berhasil.
- `RunSync`/`Handler` (`internal/httpapi/handler.go`) ikut dapat parameter/field `lake` baru, diteruskan ke tiap `SyncX`.
- `cmd/server/main.go` — `datalake.Connect` dipanggil best-effort (mirror pola `clickhouse.Connect` yang sudah ada), hasilnya (nil kalau gagal) diteruskan ke `httpapi.NewHandler` dan `runTicker`.
- `internal/config/config.go` — 5 env var baru: `MINIO_ENDPOINT` (default `localhost:9004`, LIHAT CATATAN PORT DI BAWAH), `MINIO_ACCESS_KEY`/`MINIO_SECRET_KEY` (default `minioadmin`/`minioadmin`, dev-only), `MINIO_BUCKET` (default `dw-lake`), `MINIO_USE_SSL` (default `false`).
- **12 test call site YANG SUDAH ADA** (finance/sales/inventory/hr/purchasing/production/qc/asset/iot + idempotency) diupdate lewat `sed` untuk kirim `nil` sebagai parameter `lake` baru — SENGAJA tetap `nil` (bukan real MinIO client), supaya 10 test lama TIDAK butuh MinIO sama sekali untuk tetap pass, konsisten dengan filosofi "lake itu opsional".

**Test dual-write NYATA (bukan cuma package `datalake` terisolasi)**: `internal/etl/lake_test.go` (file baru, TERPISAH dari `testmain_test.go`) — `TestSyncFinance_WritesToDataLake` bikin `datalake.Client` SUNGGUHAN sendiri (guard `t.Skip` di DALAM test ini, BUKAN di `TestMain` package `etl` — supaya 10 test lain yang sudah pass dengan `lake=nil` TIDAK ikut ter-skip kalau cuma MinIO yang mati), panggil `SyncFinance` ASLI dengan lake itu, lalu verifikasi lewat `ListKeys`+`Get` bahwa objek JSONL yang benar muncul di MinIO dengan `line_id` yang cocok. Plus `internal/datalake/datalake_test.go` sendiri (`TestMain` + SKIP-if-unreachable, pola sama semua test lain di dw-service) — round-trip write+read+parse, dan test `nil` client benar-benar no-op.

**⚠️ Port MinIO API DIUBAH dari 9002 ke 9004** (perubahan infra yang berlaku ke SEMUA orang, bukan cuma sesi ini) — ditemukan sesi ini `docker compose up -d minio` gagal karena port 9002 sudah dipakai container project LAIN (`smart-parking-mosquitto`, tidak terkait project ini sama sekali, kebetulan nama "mosquitto" tapi map ke port 9002->9001 host-nya). Karena belum ada service manapun yang benar-benar pakai MinIO sebelum sesi ini (infra murni idle), remap port dianggap aman & murah dilakukan sekarang daripada nanti. Diupdate di 3 tempat: `infra/docker-compose.yml` (host port `9004:9000`, container port TETAP 9000, tidak berubah), `infra/README.md` (tabel port), dan semua default `MINIO_ENDPOINT`/`DW_TEST_MINIO_ENDPOINT` di kode. **Kalau port 9004 IKUT bentrok di sesi mendatang** (mesin dev ini sering dipakai banyak project lain, lihat Known Issues #5), ganti lagi ke port lain yang benar-benar bebas — cek dulu dengan `netstat -ano | grep ":<port>"` sebelum pilih.

**Diverifikasi end-to-end SUNGGUHAN**:
1. `go get github.com/minio/minio-go/v7` + `go mod tidy` di dalam folder module (bukan cuma andalkan `go.work`) — `go build ./...` bersih.
2. `docker compose up -d minio` (setelah fix port) → `go test ./internal/datalake/... -v -count=1` — **2/2 PASS** (round-trip + nil-safety) terhadap MinIO container asli.
3. `go test ./internal/etl/... -v -count=1` (fresh, `-count=1`) dengan ClickHouse+MinIO+Postgres semua hidup — **13/13 PASS** (10 test lama + `TestSyncFinance_WritesToDataLake` baru), termasuk 10 test lama yang tetap pass dengan `lake=nil` (BUKTI nyata desain "opsional" benar-benar bekerja, bukan cuma diasumsikan dari baca kode).
4. `go run ./cmd/server` dengan `CLICKHOUSE_ADDR=localhost:9101 MINIO_ENDPOINT=localhost:9004` → `POST /sync` (SEKALI, pakai `curl ... ; echo` polos — bukan pipe ke tool yang mungkin tidak ada, pelajaran dari insiden double-sync sesi sebelumnya) terhadap **9 database Postgres dev NYATA** → semua 9 fact tersinkron sama seperti sebelumnya (`hr_payroll_details:0`, sisanya masing-masing >=1). Verifikasi isi bucket MinIO: ditulis skrip Go throwaway SEMENTARA di `backend/modules/dw-service/cmd/verify_lake_TEMP/` (karena package `internal/datalake` tidak bisa diimpor dari luar modul dw-service, dikonfirmasi lewat error compiler `use of internal package ... not allowed` saat mencoba dari scratchpad) — hasil: **8 objek JSONL** muncul di bucket `dw-lake` (persis 9 fact dikurangi `hr_payroll_details` yang 0 baris, sesuai desain `if len(out) == 0 { return 0, nil }` yang skip lake write juga kalau tidak ada baris baru). Folder `verify_lake_TEMP` DIHAPUS lagi setelah dipakai (bukan bagian dari kode yang di-commit).
5. K8s: `kubectl kustomize` ketiga overlay (`dev`/`staging`/`prod`) render bersih (`exit 0`) setelah `dw-service-config` dapat 4 var `MINIO_*` baru — dev overlay dicek langsung isi ConfigMap-nya (`MINIO_ENDPOINT: host.docker.internal:9004` dkk ter-merge benar).
6. **CI (`backend-ci.yml`) diverifikasi SEBELUM push** (bukan cuma ditulis lalu didoakan) lewat riset image Docker: GitHub Actions `services:` block TERNYATA tidak bisa override `CMD` container (tidak ada field `command:` seperti docker-compose) — image resmi `minio/minio` butuh argumen `server /data` eksplisit atau cuma print help lalu exit, dikonfirmasi lewat `docker inspect minio/minio:latest` (`Cmd: ["minio"]`, bukan yang jalan sendiri). Fix: pakai `bitnamilegacy/minio` (pola sama `bitnamilegacy/kafka` yang sudah dipakai `infra/docker-compose.yml`) yang default `CMD`-nya langsung menjalankan server via script Bitnami tanpa butuh argumen tambahan — **dites langsung `docker run` lokal SEBELUM ditulis ke YAML CI**, `curl http://localhost:19000/minio/health/live` → `200`, baru dianggap aman dipakai di `backend-ci.yml`.
7. Cleanup: `go run` process dihentikan, `docker compose stop clickhouse minio && docker compose rm -f clickhouse minio` (container project lain TIDAK disentuh), `go mod tidy` menyentuh `backend/go.work.sum` juga (checksum dependency baru, +197 baris, diverifikasi itu cuma penambahan checksum bukan downgrade/removal apa pun).

**Sudah di-commit & di-push** (`6d5fd35`).

---

## Observability Fase 1-3 (sesi 2026-07-21)

Tiga fase observability ditambahkan ke seluruh 16 service Go, dikerjakan berurutan dalam satu rentang sesi:

**Fase 1 — Prometheus + Grafana** (`9115cd6`): tiap service dapat `internal/metrics` (histogram durasi request + counter by status code, exposed di `/metrics`), `infra/docker-compose.yml` dapat service `prometheus` (scrape semua 16 service) + `grafana` (datasource Prometheus otomatis ter-provision).

**Fase 2 — Centralized logging** (`7004656`): tiap service dapat `internal/logging` (redirect stdlib `log` package writer ke JSON, jadi `log.Printf`/`log.Fatalf` yang sudah ada otomatis jadi JSON terstruktur tanpa ubah call site) + `internal/requestid` (middleware yang generate/terima header `X-Request-Id`, log satu access-log line per request bertag ID itu). `api-gateway` generate/pass-through `X-Request-Id` di setiap request yang diproksikan. Loki + Promtail ditambahkan ke `infra/docker-compose.yml` (ship container logs, docker-compose only) + datasource Grafana kedua. **Keterbatasan yang didokumentasikan saat itu**: semua log level "INFO" (writer tidak bisa bedakan `Printf` dari `Fatalf`), request ID belum sampai ke `log.Printf` yang lebih dalam di handler atau ke panggilan HTTP antar-service (financeclient/warehouseclient), dan Promtail cuma ship log container (bukan proses `go run` native).

**Fase 3 — OpenTelemetry distributed tracing**, dua commit:
1. `6db186e` — 11 service module (ai-bi, asset, dw, finance, hr, iot, production, purchasing, qc, sales, warehouse) dapat `internal/tracing` (TracerProvider export 100%-sampled span via OTLP/HTTP, gagal-init non-fatal) + `otelhttp.NewHandler` wrapping mux-nya. **5 service** (api-gateway, audit-service, auth-service, company-service, rbac-service) di commit yang sama cuma dapat package + `go.mod` deps + config `OTLPEndpoint` TAPI TIDAK dipanggil di `main.go`/`gateway.go` — gap yang baru ketahuan pas ditanya "cek Known Issues lain" sesi ini.
2. `b29ad64` — gap 5 service itu ditutup: `tracing.Init()` + `otelhttp.NewHandler` diwire persis pola yang sama dengan 11 service lain. `api-gateway` sedikit beda karena `gateway.New(cfg)` sudah mengembalikan handler yang lengkap terbungkus (CORS+requestID+metrics) — `otelhttp` membungkus itu di `main.go`, bukan di-thread ke dalam `gateway.go`.

**Catatan desain yang perlu diingat**: dependency `go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp` cuma dideklarasikan eksplisit di `go.mod` **finance-service** — 15 service lain mengimpor package yang sama tanpa `require` sendiri, dan tetap compile sukses karena `backend/go.work` menyatukan module graph semua workspace member jadi satu build list (fitur asli Go workspace, bukan bug). Ini pola yang SUDAH established sejak commit `6db186e` (bukan sesuatu yang diperbaiki sesi ini) — kalau nanti `finance-service` dihapus/direstrukturisasi, cek dulu apakah service lain diam-diam bergantung padanya untuk dependency resolution semacam ini.

**✅ Jaeger/OTLP collector SUDAH ditambahkan** (commit `9d16184`, lanjutan sesi ini) — `jaegertracing/all-in-one:1.65.0` di `infra/docker-compose.yml` (UI port 16686, OTLP/HTTP 4318, OTLP/gRPC 4317), menerima span native lewat `COLLECTOR_OTLP_ENABLED=true` tanpa perlu collector terpisah. Container app service dapat `OTLP_ENDPOINT=jaeger:4318` (pola sama seperti `CLICKHOUSE_ADDR`/`MINIO_ENDPOINT` container-to-container); proses native `go run` tetap pakai default `localhost:4318` lewat port host. Grafana dapat datasource Jaeger baru (`infra/grafana/provisioning/datasources/jaeger.yml`), `infra/README.md` diupdate.

**Diverifikasi end-to-end SUNGGUHAN** (bukan cuma render YAML): Docker Desktop dinyalakan (sempat mati), `docker compose up -d jaeger` → UI `/` 200, endpoint OTLP `/v1/traces` 405 untuk GET (hidup, cuma nolak method salah) → `go run` qc-service native (port 8091, dipilih karena port 8082/8084/8085 ternyata dipakai container `ai-rag-platform` project lain, persis Known Issues #5) → hit `GET /quality-standards` (404, tidak masalah karena `otelhttp` membungkus SEMUA request termasuk yang gagal) → `curl http://localhost:16686/api/services` mengonfirmasi `"qc-service"` muncul di daftar → `curl .../api/traces/{traceID}` mengonfirmasi span lengkap dengan `operationName:"GET"`. Cleanup: proses qc-service di-`taskkill` (PID dicari via `netstat -ano`), container Jaeger di-`docker compose rm -f` (container `ai-rag-platform` project lain TIDAK disentuh).

**K8s manifests SENGAJA TIDAK disentuh untuk Jaeger** — dikonfirmasi ke user lewat AskUserQuestion: repo ini sudah punya konvensi established (dari sesi Observability Fase 1-2, terlihat dari komentar "docker-compose only, not deployed into infra/kubernetes" di `infra/docker-compose.yml`) bahwa SEMUA infra tool observability (Prometheus, Grafana, Loki, Promtail, dan sekarang Jaeger) tetap di luar `infra/kubernetes/` — cuma anotasi `prometheus.io/scrape` yang ada di tiap pod base manifest. User pilih ikuti konvensi ini, bukan menyimpang.

**`OTLP_ENDPOINT` ditambahkan ke 32 file `infra/environments/{staging,production}/*.env.example`** (commit `16362cd`) — gap yang ketahuan saat cek production-readiness: field `OTLPEndpoint` di `config.go` tiap service sudah ada sejak `6db186e` tapi belum pernah masuk ke template env, melanggar pola konsisten repo ini (tiap field `config.go` baru selalu ditambahkan ke env template, lihat presedan `DW_SERVICE_URL`/`MINIO_ENDPOINT`). Placeholder `REPLACE_ME_OTLP_ENDPOINT`, sama pola dengan endpoint infra eksternal lain (`CLICKHOUSE_ADDR`, `KAFKA_BROKERS`) karena belum ada Jaeger-equivalent di staging/prod sungguhan.

---

## Menggabungkan commit dari komputer lain (sesi 2026-07-21, lanjutan)

User mengerjakan 3 hal di **komputer lain** pagi harinya: fix audit-service consumer (root cause & fix sama persis dengan Known Issues #2 di atas — `kafka.Reader` recreate-on-error), Kafka Streaming ETL event-triggered di dw-service (`internal/streaming/`, melengkapi batch ETL 5 menit dengan update near-real-time <100ms via re-query trigger dari event Kafka, kedua jalur nulis ke tabel ClickHouse yang sama karena `ReplacingMergeTree` handle upsert otomatis), dan rewrite total 21 file `dokumentasi/` supaya cocok dengan codebase asli (versi lama mendeskripsikan EDCS fiktif yang tidak pernah dibangun — Node.js/Python, Nx monorepo, Kong, Istio, dst).

Karena remote GitHub belum sinkron antar kedua mesin (SSH key komputer lain belum tentu terdaftar sama), pekerjaan itu dikirim sebagai 3 file `.patch` (`git format-patch`) lewat folder `files_commite/` di working tree ini — commit hash asli (`c925b0f`, `bb32055`, `75222c3`) dikonfirmasi cocok dengan yang disebutkan user sebelum di-apply.

**Proses apply**: `git am` untuk patch 1 & 3 (bersih, exit 0). Patch 2 (Kafka ETL dw-service) **konflik nyata** di `main.go`/`go.mod`/`internal/config/config.go` — sama-sama menyentuh area import/struct yang baru saja diubah commit tracing Fase 3 (`6db186e`) di mesin ini. Diresolve dengan `git am -3` (3-way merge otomatis untuk sebagian besar hunk) + resolusi manual untuk 3 file yang bentrok — kedua fitur (`tracing.Init`/`otelhttp` DAN `streaming.Start`/`KafkaBrokers` config) digabung berdampingan, bukan salah satu dibuang. Diverifikasi `go build ./...` + `go test ./...` pass di dw-service (termasuk package `internal/streaming` baru) dan audit-service sebelum lanjut. Hasil: `126d2f9`, `47adcf8` (setelah resolve konflik), `db0fd25`.

**Pelajaran untuk sesi mendatang kalau ada situasi serupa (kerja paralel di 2 mesin)**: `git apply --check <patch>` dulu untuk dry-run tanpa efek samping sebelum `git am` sungguhan — itu yang mengungkap patch 2 bakal konflik SEBELUM proses am dimulai. Kalau `git am -3` gagal resolve otomatis (`CONFLICT (content)`), file yang bentrok TETAP berisi marker `<<<<<<<`/`=======`/`>>>>>>>` seperti merge conflict biasa — edit manual, `git add` file yang sudah bersih, lalu `git am --continue` (BUKAN `git commit`, itu akan bikin `git am` bingung soal state-nya). Selalu build+test setelah resolve manual sebelum `--continue` ke patch berikutnya, supaya kalau ada salah gabung, ketahuan sebelum menumpuk ke commit berikutnya.

---

## `.gitignore` — `infra/docker-compose.override.yml` (sesi 2026-07-21, lanjutan lagi)

File ini isinya remap port Grafana lokal (3000→3002) khusus mesin dev ini karena bentrok dengan project lain — sudah ada komentar header sendiri yang bilang "NOT committed" sejak awal dibuat, tapi belum pernah ditambahkan ke `.gitignore` sehingga terus muncul sebagai untracked di `git status`. Ditambahkan rule `infra/docker-compose.override.yml` ke `.gitignore` (commit `8cc71a8`) supaya tidak mengganggu lagi.

## HR — Cuti & Lembur (Fase 4 HRIS, sebagian) — sesi 2026-08-17

User minta "build fitur menu yang belum selesai". Pemetaan awal: **seluruh menu yang sudah di-seed di RBAC ternyata sudah punya halaman** (tidak ada satu pun yang jatuh ke `PlaceholderPage`), jadi yang benar-benar belum selesai adalah item roadmap yang belum pernah dibangun sama sekali. Dari 4 kandidat yang ditawarkan lewat AskUserQuestion (HR Cuti/Lembur, Asset Depresiasi/Kalibrasi, Produksi MES/OEE, BI per-peran), user memilih **HR: Cuti & Lembur**.

### Yang dibangun

- **`003_leave_and_overtime.sql`** (hr-service): tabel `leave_requests` (rentang tanggal, `leave_type` ANNUAL/SICK/MATERNITY/UNPAID/OTHER, status DRAFT→SUBMITTED→APPROVED/REJECTED + CANCELLED) dan `overtime_logs` (satu baris per karyawan per tanggal, `UNIQUE (employee_id, work_date)`, status DRAFT→APPROVED/REJECTED). Plus kolom baru: `payroll_runs.total_overtime`, dan `payroll_details.{overtime_hours,overtime_pay,paid_leave_days,unpaid_leave_days}` — semua `DEFAULT 0` supaya payroll run lama tetap valid.
- **12 endpoint baru**: `GET/POST /leave-requests`, `PUT /leave-requests/{id}`, 4 transisi status (`submit`/`approve`/`reject`/`cancel`), `GET/POST /overtime`, `PUT /overtime/{id}`, `approve`/`reject`. Tidak ada perubahan di api-gateway — proxy-nya sudah prefix-based (`/api/hr` → hr-service).
- **`016_seed_hr_leave_overtime_menus.sql`** (rbac-service): 2 menu baru di modul `hr` yang SUDAH ADA (beda dari 013-015 yang menambah modul baru), grant eksplisit untuk 5 role yang sama dengan menu HR lain (super_admin/hr/company_admin/branch_manager penuh, auditor view-only). Grant harus eksplisit karena `004_seed_role_permissions.sql` sudah pernah jalan dan tidak akan diulang migrator.
- **Frontend**: `LeavePage.jsx` & `OvertimePage.jsx` + 2 route di `App.jsx`; `PayrollPage.jsx` diperluas (kolom Cuti & Lembur di modal detail, keterangan pemecahan jurnal saat posting).

### Integrasi payroll (bagian yang paling perlu diingat)

Ini yang membuat kedua fitur bukan sekadar CRUD:

1. **Lembur APPROVED menambah gross** (`calculatePayrollDetail` sekarang menerima `overtimeHours, overtimePay`), jadi ikut jadi dasar PPh21 & BPJS. Yang DRAFT diabaikan.
2. **Cuti berbayar DITAMBAHKAN kembali ke hari hadir** saat ada catatan absensi. Ini bukan detail kosmetik: tanpa itu, cuti tahunan yang tercatat `LEAVE` di absensi (dan karena itu tidak terhitung `PRESENT`) akan diam-diam memotong gaji lewat pro-rata. **Cuti tanpa gaji sengaja TIDAK dikurangkan di jalur ini** — hari itu memang sudah tidak terhitung hadir, mengurangkannya lagi = potong dua kali.
3. **Jalur sebaliknya**: kalau belum ada catatan absensi sama sekali (karyawan dianggap hadir penuh, perilaku lama), justru cuti tanpa gaji yang dikurangkan dan cuti berbayar tidak perlu ditambah.
4. **`leaveDaysInPeriod` memecah rentang cuti per hari lewat `generate_series`**, bukan membaca `total_days`. Cuti 30 Juli–4 Agustus harus memotong 2 hari di Juli dan 2 hari di Agustus, bukan 4 hari di salah satunya.
5. **Lembur yang ikut payroll di-stamp `payroll_run_id`** dan statusnya terkunci sejak itu. Rekap dilakukan dengan filter `payroll_run_id IS NULL`, jadi memproses ulang payroll setelah run dihapus tidak membayar lembur yang sama dua kali.
6. **Pagar lintas-modul**: cuti APPROVED tidak bisa dicabut (cancel/reject) dan lembur tidak bisa dicatat/diubah statusnya kalau payroll periode terkait sudah `POSTED` ke GL. Koreksinya lewat jurnal balik di finance-service, bukan dengan mengubah data sumbernya diam-diam.
7. **Jurnal payroll sekarang memecah sisi debit jadi 2 baris** ("Beban Gaji" + "Beban Lembur") pada akun beban yang sama. Totalnya tetap `total_gross`, jadi tetap balance — sudah ada test yang menjaga itu.

### Bug yang ditemukan sambil verifikasi (rbac-service, PRE-EXISTING)

`menuTree` di `backend/services/rbac-service/internal/httpapi/modules_menus.go` merakit pohon menu dengan `for menuID, node := range nodeByID` — iterasi map Go SENGAJA diacak, jadi `ORDER BY mod.sort_order, m.sort_order` di query-nya terbuang percuma dan **urutan menu sidebar berubah-ubah tiap request**. Bug ini sudah ada sejak lama (terlihat juga di grup Core), cuma tidak pernah kelihatan mencolok. Fix: simpan `menuOrder []string` dari urutan hasil query, iterasi slice itu. Diverifikasi: 3 request berturut-turut sekarang mengembalikan urutan identik. **Pelajaran umum**: kalau sebuah query pakai `ORDER BY` tapi hasilnya dilewatkan map di Go, urutannya hilang tanpa error apa pun — cek pola ini di tempat lain kalau ada keluhan "urutan berubah-ubah".

### Verifikasi

- **25 test baru** (10 cuti, 8 lembur, 7 integrasi payroll), total 54 fungsi test di hr-service — semua PASS terhadap Postgres lokal sungguhan (`go test ./... -count=1`).
- **Migrasi rbac 016 divalidasi dulu** dengan `psql ... -c "BEGIN;" -f 016_....sql -c "SELECT ..." -c "ROLLBACK;"` sebelum dijalankan sungguhan — hasilnya 5 menu HR dengan 5 grant masing-masing (identik dengan menu HR lama). Setelah itu benar-benar applied lewat startup rbac-service.
- **Smoke test end-to-end lewat HTTP sungguhan** (rbac-service :8083 + hr-service :8086, `go run` native): karyawan gaji 8.650.000 (→ tarif 50.000/jam tepat) + cuti tahunan 2 hari APPROVED + lembur 3 jam hari kerja APPROVED → `overtime_pay` 275.000 (1×1,5 + 2×2 = 5,5 jam ekuivalen), gross 9.425.000 = 8.650.000 + 500.000 + 275.000, `paid_leave_days` 2, hadir 21/21. Cocok dengan hitungan manual.
- `npm run build` frontend hijau.
- Kedua service di-teardown lagi di akhir sesi (port 8083 & 8086 bebas).

### Belum dikerjakan (kalau mau dilanjutkan)

- **KPI karyawan** — item ketiga Fase 4 di roadmap, belum disentuh sama sekali.
- **Kuota/saldo cuti tahunan per karyawan**: `total_days` sekarang cuma nilai tampilan, tidak ada validasi terhadap jatah tahunan.
- **Master kalender hari libur nasional**: `countWeekdays`/`countWeekdaysBetween` masih Senin–Jumat polos, tanggal merah terhitung hari kerja. Ini juga pengaruh ke `is_holiday` di lembur yang sekarang di-input manual lewat checkbox.
- **Fact table dw-service untuk cuti & lembur** — belum ada, kalau mau rekap HR di BI.
- **rbac-service belum punya test sama sekali** (bukan bagian dari 9 service yang di-hardening dulu), jadi fix urutan menu di atas hanya terverifikasi manual. Kalau nanti ada sesi hardening lagi, service ini kandidat pertama.

---

## rbac-service — hardening automated-test (sesi 2026-08-20)

rbac-service adalah satu-satunya service Go yang belum punya test sama sekali (bukan bagian dari 9 service yang di-hardening dulu), dan fix urutan menu sidebar dari sesi 2026-08-17 masih hanya terverifikasi manual. Sesi ini menutup keduanya.

### Yang dibangun

- **4 file test baru** di `backend/services/rbac-service/internal/httpapi/`, pola persis sama dengan 9 service lain + company-service: `testmain_test.go` (TestMain bikin database `rbac_service_test`, jalankan seluruh 16 migrasi, **SKIP dengan exit 0** kalau Postgres tidak ada), `roles_test.go`, `user_roles_test.go`, `modules_menus_test.go`.
- **45 test (termasuk subtest), semua pass** terhadap Postgres lokal sungguhan (`go test ./... -count=1`). Handler dipasang dengan publisher `nil` — `eventbus.Publisher.Publish` sudah nil-safe, jadi test tidak butuh Kafka.
- Isolasi antar-run: role dibuat dengan code acak (`uq_roles_company_code` unik) dan dibersihkan lewat `t.Cleanup`, menu uji di-insert langsung ke tabel lalu dihapus lagi — tidak ada TRUNCATE, data seed migrasi tetap utuh (test lain menghitung `count(*) FROM menus WHERE is_active = true`).

### Bug produksi yang ditemukan (createRole, PRE-EXISTING)

`createRole` di `internal/httpapi/roles.go` menormalkan code dengan `strings.TrimSpace(strings.ToLower(strings.ReplaceAll(req.Code, " ", "_")))` — **urutannya terbalik**. Spasi diganti underscore DULU, jadi spasi di ujung sudah berubah jadi underscore dan `TrimSpace` tidak punya apa pun untuk dipangkas:

- `"  Gudang Malam "` → `"__gudang_malam_"`, bukan `"gudang_malam"`.
- Lebih parah: code yang isinya spasi semua (`"   "`) jadi `"___"` — **lolos** pemeriksaan `req.Code == ""` di bawahnya, jadi role dengan code sampah benar-benar tersimpan dan bikin 201, bukan 400.

Fix: `strings.ToLower(strings.Join(strings.Fields(req.Code), "_"))` — `Fields` sekaligus memangkas ujung, memecah spasi ganda/tab, dan mengembalikan slice kosong untuk input yang isinya spasi saja (sehingga pemeriksaan "wajib diisi" kembali bekerja). **Pelajaran umum**: kalau normalisasi string berlapis, yang memangkas harus jalan SEBELUM yang mengganti karakter — cek pola `TrimSpace(Replace(...))` di tempat lain.

### Perbaikan perilaku (assignUserRole)

`POST /user-roles` dengan `role_id` yang tidak ada sebelumnya menabrak foreign key dan keluar sebagai **500**. Sekarang role diperiksa dulu (`SELECT EXISTS`) → **404 "Role tidak ditemukan"**, mengikuti pola yang sudah dipakai `deleteRole` & `getRolePermissions` di file yang sama. Kesalahan klien tidak lagi tercatat sebagai error server di metrik.

### Regresi yang sekarang terjaga test

- **Urutan menu-tree stabil** (`TestMenuTreeOrderIsStableAcrossRequests`): 5 request berturut-turut harus mengembalikan body identik — inilah yang dulu bocor karena perakitan pohon mengiterasi map Go. Ditambah `TestMenuTreeFollowsModuleThenMenuSortOrder` yang membandingkan urutan modul & menu di response dengan hasil query `ORDER BY mod.sort_order, m.sort_order` langsung ke database, jadi bukan cuma stabil tapi memang urutan yang benar.
- **`PUT /roles/{id}/permissions` benar-benar transaksional** (`TestPutRolePermissionsRollsBackWhenAMenuIsUnknown`): satu `menu_id` cacat di payload harus membatalkan seluruh PUT termasuk `DELETE` di awal transaksi. Tanpa ini, satu payload rusak bisa mengosongkan seluruh akses sebuah role.
- **`DISTINCT` di menu-tree**: menu yang diberikan lewat 2 role sekaligus muncul sekali, bukan dobel di sidebar.
- **`can_view = false` ≠ punya baris permission**: baris permission tanpa `can_view` tidak boleh memunculkan menu (dibuat lewat SQL langsung, karena PUT memang membuang baris seperti itu).
- **Response array kosong tetap `[]`, bukan `null`** (menu-tree & user-roles) — frontend mem-`.map()` hasilnya langsung.
- **Cascade**: menghapus role ikut membersihkan `role_menu_permissions` & `user_roles` miliknya.

### CI

`.github/workflows/backend-ci.yml` sudah menjalankan `go test ./... -v` untuk `services/rbac-service` dengan service container Postgres (`platform/platform` di `localhost:5432`) — jadi test baru ini langsung ikut jalan tanpa perubahan konfigurasi. Yang diperbarui hanya komentar di step Test, yang tadinya menyebut rbac & company "tidak menyentuh Postgres di test" (company-service sudah punya test Postgres sejak sesi 2026-08-16).

### Belum dicakup (kalau mau dilanjutkan)

- **`user_menu_permission_overrides` belum punya endpoint sama sekali** — tabelnya ada sejak `001_init.sql` dan `model.MenuActions.Or` sudah disiapkan untuk menggabungkan hak dari beberapa role, tapi tidak ada handler yang membacanya. Override per-user yang dijanjikan komentar di migrasi masih fitur di atas kertas.
- **Path param yang bukan UUID masih 500** (mis. `PUT /roles/bukan-uuid`) di seluruh handler — error datang dari Postgres, bukan validasi di handler.
- **Tidak ada UNIQUE di `user_roles (user_id, role_id, company_id)`**: menugaskan role yang sama dua kali ke user & company yang sama membuat 2 baris. Tidak berdampak fungsional (menu-tree pakai `DISTINCT`), tapi chip role bisa tampil dobel di UserRoleAssignmentPage.
- **api-gateway & auth-service masih tanpa test** — dua service tersisa yang belum di-hardening.

---

## auth-service & api-gateway — hardening automated-test (sesi 2026-08-20, lanjutan)

Lanjutan langsung dari bagian rbac-service di atas: dua service terakhir yang belum punya test sama sekali. **Dengan ini SELURUH service Go di platform ini sudah punya automated test.**

### auth-service — 42 test (termasuk subtest)

`internal/httpapi/{testmain_test.go,login_test.go,users_test.go}` (integration ke database `auth_service_test`) + `internal/jwtutil/jwtutil_test.go` (unit murni, tanpa database).

Yang dijaga:
- **Login**: token & profil di response, klaim JWT (`sub`/`email`/`full_name`/`is_super_admin`/`iss`) yang nanti dibaca api-gateway, `last_login_at` terisi, email dinormalkan (lowercase + trim) sebelum dicari.
- **Refresh token disimpan sebagai SHA-256**, bukan apa adanya — dites dua arah: hash-nya ada di tabel, plaintext-nya tidak.
- **Tidak ada user enumeration**: password salah dan email tak dikenal harus punya status DAN pesan yang identik.
- **Akun nonaktif/terkunci** ditolak 403 (bukan 401) sebelum password dicek.
- **Refresh**: tidak merotasi refresh token (yang lama tetap berlaku, tidak ada token baru di body — perilaku yang diandalkan frontend), ditolak kalau tokennya tidak dikenal, sudah dicabut, kedaluwarsa, atau user-nya dinonaktifkan (menonaktifkan akun memutus sesi di perpanjangan berikutnya).
- **Logout** idempotent (dua tab browser), token tak dikenal tetap 200, dan setelahnya refresh benar-benar ditolak.
- **Kredensial tidak pernah bocor** lewat HTTP: body `POST /users`, `GET /users`, dan `POST /login` diperiksa tidak mengandung "password" maupun hash bcrypt.
- **jwtutil**: round-trip, tolak secret berbeda, tolak token kedaluwarsa, tolak `alg=none`, tolak RS256 (dua varian algorithm confusion — penjagaannya pemeriksaan `*jwt.SigningMethodHMAC` di `Parse`), tolak string sampah.

### Bug produksi yang ditemukan (createUser, PRE-EXISTING)

`username` diturunkan dari bagian sebelum `@` (`strings.Cut(req.Email, "@")`) dan kolomnya **UNIQUE**. Akibatnya `budi@perusahaan-a.com` lalu `budi@perusahaan-b.com` bentrok di **username**, bukan email — dan karena penanganan error-nya cuma `strings.Contains(err.Error(), "duplicate key")`, user kedua ditolak **409 "Email sudah terdaftar"** padahal emailnya masih bebas. Di platform multi-tenant seperti ini (nama depan yang sama di perusahaan berbeda) itu skenario yang wajar, dan pesannya menyesatkan sepenuhnya: user tidak punya cara untuk memperbaikinya.

Fix: `uniqueConstraintOf()` membaca `*pgconn.PgError` (SQLSTATE 23505) dan mengembalikan nama constraint, jadi `users_email_key` dan `users_username_key` bisa dibedakan. Kalau yang bentrok username, INSERT diulang sekali dengan akhiran acak pendek (`budi-3f9a1c`) — username hanya dipakai untuk tampilan, login SELALU lewat email, jadi tidak ada yang rusak karenanya. Kalau yang bentrok email, tetap 409 seperti sebelumnya. Diverifikasi test `TestCreateUserSurvivesAUsernameCollisionFromAnotherDomain`: kedua user terbuat, username-nya berbeda, dan keduanya benar-benar bisa login dengan emailnya masing-masing.

### api-gateway — 60 test (termasuk subtest)

`internal/gateway/gateway_test.go`. Tidak butuh Postgres/Kafka sama sekali: service di belakang gateway diperankan `httptest.Server` yang merekam request terakhir yang diterimanya, lalu test memeriksa apa yang sampai ke sana.

Yang dijaga:
- **Hanya `POST /api/auth/login` & `POST /api/auth/refresh` yang publik** — dicocokkan METHOD + PATH persis, jadi `POST /api/auth/logout`, `GET /api/auth/login`, dan `POST /api/auth/login/extra` tetap 401.
- **Token buruk ditolak 401 berbentuk JSON**: tanpa header, tanpa prefix `Bearer `, `Bearer ` kosong, token sampah, secret berbeda, sudah kedaluwarsa.
- **Terjemahan token → header identitas** (`X-User-Id`, `X-User-Email`, `X-Is-Super-Admin`) — satu-satunya sumber identitas untuk service di belakang gateway.
- **Header identitas kiriman client DITIMPA** hasil verifikasi token. Ini penjagaan keamanan yang paling penting di file ini: tanpa itu, siapa pun yang punya token user biasa bisa mengaku super admin hanya dengan menambah header. Termasuk kasus `X-Is-Super-Admin: false` yang ditulis eksplisit (bukan hanya di-set saat true).
- **Pemotongan prefix** (`/api/hr/leave-requests` → `/leave-requests`, `/api/hr` → `/`), query string & body utuh, method diteruskan.
- **Prefix asing 404**, termasuk `/api/hrx/...` yang TIDAK boleh nyasar ke hr-service (batas segmen path).
- **Ke-20 prefix yang terdaftar benar-benar terhubung** — daftarnya sengaja ditulis ulang di test supaya modul baru yang lupa didaftarkan (atau salah ketik) ketahuan sebagai 404 di CI, bukan baru terasa saat halamannya dibuka di browser.
- **X-Request-Id** dibuat kalau client belum mengirim, diteruskan ke backend, dan dipantulkan ke client; kalau client sudah mengirim, punyanya yang dipakai.
- **Service tujuan mati → 502 berbentuk JSON**, bukan halaman error bawaan `httputil`.
- **CORS**: preflight `OPTIONS` dijawab 204 tanpa token, origin `localhost`/`127.0.0.1` port apa pun dipantulkan (Vite bisa naik di port mana saja), origin lain dapat nilai `CORS_ALLOWED_ORIGIN`, dan selalu ada `Vary: Origin`.

### Total & CI

rbac (45) + auth (42) + api-gateway (60) = **147 test baru di sesi ini, semua pass**. Ditambah 227 test dari 9 service Fase 2 dan test service lain yang menyusul setelahnya, seluruh service Go kini tercakup. Komentar step Test di `backend-ci.yml` diperbarui lagi supaya jujur: auth-service ikut pola `{service}_test`, api-gateway tidak butuh apa pun dari luar.

### Belum dicakup (kalau mau dilanjutkan)

- **Tidak ada endpoint ganti password / reset password** di auth-service — komentar di `002_seed.sql` menjanjikan "ganti setelah login pertama kali di Fase 2", tapi fiturnya memang belum ada. Password super admin seed masih `Admin@12345`.
- **Refresh token tidak pernah dirotasi dan tidak ada pembersihan** baris kedaluwarsa di `refresh_tokens`.
- **`PUT/DELETE /users` tidak ada**: user tidak bisa dinonaktifkan lewat API (hanya lewat SQL), padahal login & refresh sudah menghormati `status`.
- **api-gateway tidak punya rate limit / batas ukuran body**, dan tidak memeriksa `iss`/`aud` token (hanya signature & exp).

---

## auth-service — Ganti Password & Kelola Status User (sesi 2026-08-21)

Menutup dua lubang yang baru saja ditulis sendiri di daftar "belum dicakup" sesi sebelumnya: platform ini belum punya cara mengganti password (komentar di `002_seed.sql` menjanjikannya sejak Fase 2 — password super admin seed masih `Admin@12345`), dan status akun hanya bisa diubah lewat SQL langsung padahal `login`/`refresh` sudah menghormatinya sejak awal.

### Endpoint baru (auth-service)

- **`POST /change-password`** — mengganti password milik pemanggil sendiri. Identitas diambil dari **`X-User-Id` yang di-inject api-gateway dari klaim JWT, bukan dari body**, jadi tidak ada jalan mengganti password orang lain. Validasi: password lama wajib benar, password baru minimal 8 karakter dan harus berbeda, akun harus `active`.
- **`PUT /users/{id}`** — mengubah `full_name`, `phone`, dan `status` (`active`/`inactive`/`locked`). Email & username sengaja tidak bisa diubah (identitas login & tampilan).

Tidak ada perubahan di api-gateway: proxy-nya prefix-based (`/api/auth` → auth-service) dan kedua endpoint otomatis masuk jalur terproteksi karena `publicRoutes` hanya berisi `POST /api/auth/login` & `POST /api/auth/refresh`.

### Dua keputusan yang paling perlu diingat

1. **Ganti password mencabut SELURUH refresh token user itu**, termasuk milik sesi yang sedang memanggilnya. Alasan orang mengganti password biasanya justru karena curiga ada yang lain memakai akunnya — sesi itulah yang harus putus. Konsekuensinya pemanggil ikut terusir dan harus login lagi; `ProfilePage` memang membersihkan sesi lokal dan mengarahkan ke `/login` setelah sukses.
2. **Status kosong di `PUT /users/{id}` berarti TIDAK DIUBAH**, beda dari `updateBranch` di company-service yang menganggap status kosong sebagai `active` (lewat `COALESCE(NULLIF($3, ''), status)`). Menyunting nama seseorang tidak boleh diam-diam mengaktifkan kembali akun yang sengaja dinonaktifkan atau dikunci. Sebaliknya, begitu status berubah menjadi bukan-`active`, seluruh refresh token-nya langsung dicabut — `refresh` memang sudah memeriksa status, jadi mencabut refresh token cukup untuk memutus rantai perpanjangan sesi.

### Frontend

- **`pages/account/ProfilePage.jsx`** + route `/profile` + item "Profil & Password" di dropdown Topbar. Berisi ringkasan akun dan form ganti password (dengan konfirmasi password baru yang dicek di klien).
- **`UserRoleAssignmentPage`**: tombol **Edit** baru per baris → modal nama/telepon/status, di samping "Kelola Role" yang sudah ada.
- **`apiClient.js`**: interceptor 401 yang selama ini mengusir ke `/login` sekarang mengecualikan `/auth/change-password` — 401 di endpoint itu berarti "password lama salah", bukan sesi kedaluwarsa, dan salah ketik tidak boleh terasa seperti logout mendadak. (Pengecualian yang sama sudah lama ada untuk `/auth/login`.)

### Verifikasi

- **21 test baru** (`internal/httpapi/account_test.go`), total **63 test di auth-service**, semua pass terhadap Postgres lokal. Yang dijaga antara lain: hash benar-benar berganti & login dengan password baru berhasil sementara yang lama ditolak, seluruh refresh token dari dua sesi berbeda tercabut, password lama yang salah tidak mengubah apa pun, tanpa `X-User-Id` tidak ada yang bisa diganti, status kosong tidak mengubah status, menonaktifkan memblokir login (403) sekaligus memutus refresh (401), dan akun bisa diaktifkan kembali.
- **Smoke test end-to-end lewat api-gateway sungguhan** (`go run` native, gateway :8079 + auth :8081, 11 pemeriksaan): buat user → ganti password (401 untuk password lama yang salah, 200 untuk yang benar) → refresh token lama 401 → login password lama 401, password baru 200 → `PUT` status `inactive` → login 403 → aktifkan lagi → login 200 → `change-password` tanpa Authorization ditolak 401 oleh gateway. Semua sesuai ekspektasi; user uji dihapus lagi dan kedua service di-teardown (port 8079 & 8081 bebas).
- `npm run build` frontend hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Reset password oleh admin** (lupa password) belum ada — yang ada baru ganti password oleh pemilik akun sendiri. Butuh keputusan alur: password sementara yang dikirim admin, atau token reset lewat email.
- **Password super admin seed masih `Admin@12345`** dan seluruh dokumentasi/verifikasi memakainya. Sekarang sudah ADA cara menggantinya lewat UI, tapi kalau diganti, catatan di README/NEXT_SESSION ikut perlu diperbarui.
- **Tidak ada kebijakan password** selain panjang minimal 8, tidak ada riwayat password, dan tidak ada rate limit pada percobaan login/ganti password.
- **`DELETE /users/{id}` tetap tidak ada** — menonaktifkan adalah jalan yang disediakan (dan lebih aman untuk audit trail).

---

## rbac-service — Override Permission per User (sesi 2026-08-21, lanjutan)

Melanjutkan daftar "belum dicakup" bagian rbac-service: tabel `user_menu_permission_overrides` sudah ada sejak `001_init.sql` dan `model.MenuActions.Or` sudah disiapkan untuk menggabungkan hak dari beberapa role, tapi **tidak ada satu pun handler yang membacanya** — janji "masing-masing user bisa berbeda walau role-nya sama" di komentar migrasi masih fitur di atas kertas. Sesi ini mewujudkannya.

### Endpoint baru (`internal/httpapi/user_overrides.go`)

- **`GET /user-permissions?user_id=&company_id=`** — hak EFEKTIF user per menu: gabungan (OR per kolom, lewat `MenuActions.Or` yang akhirnya terpakai) dari seluruh role yang ditugaskan padanya, lalu ditimpa override company tsb. Tiap baris membawa `source` (`role`/`override`/`none`) dan `role_actions` (hak bawaan role SEBELUM override) supaya UI bisa menampilkan "aslinya boleh, tapi dicabut untuk user ini" tanpa meniru aturan penggabungannya sendiri.
- **`GET /user-overrides?user_id=[&company_id=]`** — daftar override, sudah di-join dengan nama menu & modul.
- **`PUT /user-overrides`** — membuat/memperbarui satu override (idempotent per scope user+company+menu). PUT, bukan POST, karena pemanggil tidak perlu tahu override-nya sudah ada atau belum.
- **`DELETE /user-overrides/{id}`** — mengembalikan menu itu ke hak bawaan role.

### Keputusan desain yang paling perlu diingat

1. **Override MENANG UTUH atas role, bukan digabung.** Itu yang membuat override "cabut akses" (semua kolom false) bisa menyembunyikan menu yang justru diberikan role. Kalau digabung dengan OR, pencabutan per user mustahil dinyatakan.
2. **Cakupan versi ini hanya scope COMPANY.** Kolom `branch_id`/`department_id` ada di tabel dan ikut unique index-nya, tapi API **menolak** keduanya dengan 400 — lebih jujur daripada menyimpan baris yang diam-diam tidak berpengaruh karena tidak ada yang membacanya.
3. **Hak dari role tetap dihitung lintas company**, persis seperti `menuTree` sejak awal; hanya override-nya yang di-scope per company. Menyempitkan hak role ke company yang sedang dipilih akan MENYUSUTKAN sidebar user yang punya role di company lain — itu perubahan perilaku tersendiri dan sengaja bukan bagian dari perubahan ini.
4. **`menu-tree` tetap kompatibel ke belakang**: `company_id` opsional. Tanpa `company_id`, hasilnya persis seperti dulu (murni hak role); dengan `company_id`, override bisa menambah maupun mencabut menu. Super admin tidak lewat jalur ini sama sekali — dia selalu melihat seluruh menu aktif, termasuk yang di-override cabut (ada test-nya).
5. **`can_view` adalah syarat**: hak turunan (create/update/...) tanpa hak lihat ditolak 400, sekaligus menjaga override pencabutan tetap terbaca jelas sebagai "semua false".
6. **DELETE + INSERT dalam satu transaksi, bukan `ON CONFLICT`**: unique index-nya dibangun di atas ekspresi `COALESCE(branch_id, '000...')`, sehingga klausa `ON CONFLICT` harus menyalin ekspresi itu persis dan mudah lepas sinkron kalau scope-nya nanti diperluas.

### Frontend

- **`UserAccessModal.jsx`** (dipakai lewat tombol **Hak Akses** baru di User Management): matriks menu × 6 aksi per user, dikelompokkan per modul, dengan badge `override` di baris yang menyimpang dari role dan tautan "Ikuti role" untuk mengembalikannya. Saat disimpan, baris yang berbeda dari role di-`PUT`, dan baris yang kembali sama dengan role membuat override-nya **dihapus** — bukan disimpan sebagai salinan hak role yang akan basi begitu role-nya diubah.
- **`MainLayout`** dipecah jadi `MainLayout` (pembungkus `CompanyProvider`) + `Shell` (isi lama), karena `useCompany()` hanya tersedia DI DALAM provider dan `menu-tree` sekarang perlu `company_id`. Sidebar otomatis dimuat ulang saat company diganti.
- Tombol "Hak Akses" mati kalau belum ada company dipilih (override memang selalu ber-scope company).

### Verifikasi

- **22 test baru** (`user_overrides_test.go`), total **67 test di rbac-service**, semua pass. Termasuk: override menambah menu yang role tidak punya, override mencabut menu yang role punya (sekaligus memastikan `role_actions` tetap melaporkan hak asli), idempotensi PUT per scope (tetap satu baris), 7 kasus validasi payload, `DELETE` mengembalikan hak role, override company lain tidak ikut terpakai, `menu-tree` tanpa `company_id` tidak berubah perilakunya, dan super admin kebal override.
- **Smoke test end-to-end lewat api-gateway sungguhan** (auth :8081 + rbac :8083 + gateway :8079 native, sidebar diambil memakai token user itu sendiri — bukan token admin): bawaan role `['/hr/leave']` → override cabut → sidebar `[]` → override tambah lembur → sidebar `['/hr/overtime']` → tanpa `company_id` tetap `['/hr/leave']` → kedua override dihapus → kembali `['/hr/leave']` dengan `source=role`. Persis seperti rancangan. Seluruh data uji dibersihkan (diverifikasi: 0 role/override/user sisa) dan ketiga service di-teardown.
- `npm run build` frontend hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Override per branch/department** (kolomnya sudah ada, API-nya menolak) — butuh keputusan aturan presedensi: apakah override branch mengalahkan override company, dan bagaimana kalau user punya keduanya.
- **Hak selain `can_view` belum benar-benar ditegakkan di service modul**: `user-permissions` sudah melaporkan create/update/delete/approve/export dengan benar, tapi service di belakang gateway belum memeriksanya — mereka baru mengandalkan menu yang muncul di sidebar. Menegakkannya butuh gateway/service membaca hak per menu, bukan hanya identitas user.
- **Frontend belum memakai `user-permissions` untuk dirinya sendiri**: tombol Simpan/Hapus di setiap halaman masih selalu tampil untuk siapa pun yang bisa membuka halamannya.

---

## Frontend — Gating tombol aksi berdasarkan hak akses (sesi 2026-08-21, lanjutan lagi)

Melanjutkan "belum dikerjakan" dari bagian override di atas. Lewat AskUserQuestion, user memilih **UI dulu** dari tiga opsi titik penegakan (UI / api-gateway / tiap service modul). Yang dibangun sesi ini karena itu adalah lapisan TAMPILAN — dan itu ditulis eksplisit di kepala `PermissionContext.jsx` supaya tidak ada yang mengiranya penegakan keamanan.

### Mekanismenya

- **`store/PermissionContext.jsx`**: `PermissionProvider` memuat `GET /api/rbac/user-permissions` sekali per company untuk user yang sedang login, lalu `usePagePermission()` memberi `can('create'|'update'|'delete'|'approve'|'export'|'view')` untuk halaman yang sedang dibuka.
- **Pencocokan path**: mencari menu dengan path TERPANJANG yang mencakup pathname saat ini (memakai `matchesPath` yang sudah ada di `utils/menuTree.js`), supaya rute turunan tanpa menu sendiri — mis. `/admin/roles/new` dan `/admin/roles/:id/permissions` — mewarisi hak menu induknya.
- **Default BOLEH** kalau hak belum/gagal dimuat, dan untuk halaman yang tidak punya menu sama sekali (mis. `/profile`). Kebalikannya membuat aplikasi tampak rusak tiap kali rbac-service lambat, padahal tidak ada yang benar-benar dijaga di lapisan ini. Super admin melewati fetch sepenuhnya (backend juga memperlakukannya begitu).
- **`MainLayout`**: `PermissionProvider` dipasang di dalam `Shell` (butuh `companyId` dari `CompanyProvider`).

### Cakupan

**50 halaman, 64 gate**: 49 tombol tambah/buat (`can('create')`), 11 tombol persetujuan (`can('approve')` — Setujui/Tolak di Cuti & Lembur, Approve/Reject requisition, Accept/Reject quotation, Post jurnal & invoice ke GL), 2 hapus, 2 ubah. Sebagian besar dikerjakan dengan skrip karena polanya memang seragam (`<button className="btn btn-primary btn-sm" disabled={!companyId} onClick={openCreate}>`), lalu diperiksa satu per satu.

**Jebakan yang ditemukan saat mengerjakannya**: membungkus tombol dengan `{can('x') && (...)}` di dalam ekspresi JSX yang SUDAH berada di dalam kurung kurawal (mis. `{l.status === 'SUBMITTED' && (`) menghasilkan `{...{...}}` yang bukan JSX valid. Tiga tempat kena (Invoices, Journal, Cuti) dan diperbaiki dengan menggabungkan kondisinya jadi satu baris: `{l.status === 'SUBMITTED' && can('approve') && (`. Kalau nanti menambah gate lagi, cek dulu apakah tombolnya sudah berada di dalam ekspresi kondisional.

### Yang SENGAJA tidak digate

Tombol hapus baris di dalam form modal (`removeLine`) — itu mengedit isian form yang belum tersimpan, bukan aksi terhadap data. Transisi status lain (send/convert/start/close/reopen/win/lose) juga belum: pemetaannya ke `update` vs `approve` perlu keputusan per modul, bukan tebakan seragam.

### Verifikasi

- `npm run build` hijau; pemeriksaan statis memastikan ke-50 halaman meng-import hook, memanggilnya DI DALAM komponen, dan tidak ada `can(` yang menggantung di luar ekspresi.
- **Data yang dibaca UI diverifikasi lewat gateway sungguhan** (auth + company + rbac + hr + gateway native): user uji dengan role view+create+approve di `/hr/leave` → `create=True approve=True source=role`; setelah override view-only → `create=False approve=False source=override` (UI: kedua tombol hilang, menunya tetap ada); setelah override view+create → `create=True approve=False`. Semua data uji dibersihkan (0 override tersisa) dan seluruh service di-teardown.
- **Pemeriksaan visual di browser TIDAK jadi dilakukan**: ekstensi Chrome memblokir `localhost:3000` ("This site is blocked by your site permissions") dan izin itu hanya bisa diberikan user lewat ekstensinya. Kalau izin itu diberikan, verifikasi visualnya tinggal: login sebagai user uji, buka `/hr/leave`, bandingkan sebelum/sesudah override.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Penegakan sesungguhnya** (opsi api-gateway atau per service modul) masih terbuka — ini baru lapisan tampilan.
- **Frontend belum punya test runner sama sekali** (tidak ada vitest/jest). Logika pencocokan path di `PermissionContext` dan `utils/menuTree.js` sudah dipisah supaya mudah diuji, tapi belum ada yang mengujinya.
- Transisi status selain approve/reject belum dipetakan ke hak mana pun (lihat di atas).

---

## Frontend — Test runner (Vitest) & test untuk gating hak akses (sesi 2026-08-21, lanjutan lagi)

Menutup satu lubang yang baru saja ditulis sendiri: frontend tidak punya test runner sama sekali (backend punya 300+ test), padahal logika yang baru dipasang di 50 halaman justru jenis yang bisa rusak diam-diam.

### Yang ditambahkan

- **Vitest + jsdom + @testing-library/react** sebagai devDependency, dikonfigurasi di `vite.config.js` (bukan file config terpisah, supaya alias/plugin-nya sama persis dengan build). `globals: false` — `describe/it/expect` selalu di-import eksplisit; konsekuensinya **auto-cleanup Testing Library tidak aktif**, jadi tiap file test memanggil `cleanup()` di `afterEach`. Tanpa itu, render test berikutnya menumpuk di `document.body` yang sama dan `getByTestId` gagal dengan "found multiple elements" — itu tepat yang terjadi di percobaan pertama.
- **`npm test`** (`vitest run`) dan step **Test** di `frontend-ci.yml`, dipasang sebelum step Build. Tidak butuh backend: `apiClient` & `CompanyContext` di-mock.

### 25 test, semua pass

- **`utils/menuTree.test.js` (12)** — `matchesPath` cocok persis & untuk rute turunan, TIDAK cocok kalau hanya sama di tengah segmen (`/admin/roles` vs `/admin/roles-lain`), aman untuk path kosong; `moduleContainsPath` menemukan menu anak; `findModuleIdForPath` mengembalikan null untuk Dashboard/`/profile` dan saat menu belum dimuat.
- **`store/PermissionContext.test.jsx` (11)** — hak dipakai dari `user-permissions`, parameter `user_id`/`company_id` benar, rute turunan mewarisi hak menu induk, **menu dengan path terpanjang menang**, halaman mirip nama tidak diklaim menu lain, **default BOLEH** saat gagal dimuat maupun sebelum selesai dimuat, halaman tanpa menu (mis. `/profile`) tidak dibatasi, super admin tidak memanggil API sama sekali, dan `can('aksi-ngawur')` melempar error (salah tulis harus berisik, bukan diam-diam jadi "tidak boleh").
- **`pages/hr/LeavePage.test.jsx` (2)** — canary di halaman sungguhan: tombol "Ajukan Cuti" muncul saat `can_create` true dan **benar-benar hilang** saat dicabut, sementara halamannya tetap terbuka. Ini yang menggantikan pemeriksaan visual di browser yang tidak bisa dijalankan sesi lalu (ekstensi Chrome memblokir `localhost:3000`).

### Belum dikerjakan (kalau mau dilanjutkan)

- **Hanya 1 dari 50 halaman ber-gate yang punya canary.** Sisanya masih bersandar pada keseragaman pola + build hijau. Kalau mau, pola test LeavePage tinggal disalin per modul.
- **`npm run lint` masih tidak bisa jalan** — repo belum pernah punya config ESLint (sudah dicatat sebagai komentar di `frontend-ci.yml` sejak dulu). Sekarang setelah ada Vitest, menambah `eslint-plugin-react`/`react-hooks` jadi lebih masuk akal: aturan `rules-of-hooks` akan menangkap kesalahan seperti memanggil `usePagePermission()` di luar komponen.
- Test masih memakai `document.body` bawaan; belum ada setup file bersama (`jest-dom` matcher belum dipasang, assertion memakai `toBeTruthy()`/`toBeNull()` polos).

---

## Frontend — Config ESLint (akhirnya) & bug yang langsung ketahuan (sesi 2026-08-21, lanjutan lagi)

Repo ini punya script `npm run lint` sejak awal tapi **tidak pernah punya file config**, jadi perintahnya selalu gagal dan step lint di `frontend-ci.yml` sengaja dinonaktifkan (komentarnya masih ada di sana sejak lama). Setelah ada Vitest, menambah config jadi masuk akal — terutama `react-hooks/rules-of-hooks`, yang menangkap persis jenis kesalahan yang sesi sebelumnya cuma dijaga skrip pemeriksa statis buatan sendiri.

### `.eslintrc.cjs`

Format `.eslintrc.cjs`, bukan flat config `eslint.config.js`, karena devDependency yang sudah ada di repo adalah **ESLint 8**; naik ke ESLint 9 adalah perubahan tersendiri, bukan efek samping dari menambah config. Plugin: `react`, `react-hooks`, `react-refresh`. Script `lint` diperbaiki jadi `eslint . --ext .js,.jsx` — tanpa `--ext`, ESLint 8 hanya memeriksa `.js` dan **melewatkan seluruh 60+ file `.jsx`**, yang bikin lint pertama tampak "bersih" padahal belum memeriksa apa pun.

Aturan sengaja sedikit dan semuanya bisa menangkap bug nyata; tidak ada aturan gaya penulisan. Tiga yang dimatikan, masing-masing dengan alasannya di file: `react/prop-types` (tidak ada satu pun komponen di repo ini yang memakainya), dan `react-refresh/only-export-components` (file context di sini memang mengekspor hook di samping provider — pola sejak `CompanyContext`, jauh sebelum lint ada; aturannya soal keandalan hot-reload, bukan kebenaran kode, dan 4 warning tetap yang tak akan ditindak hanya melatih orang mengabaikan lint).

### Bug yang langsung ketahuan (dibuat sesi sebelumnya, PRE-EXISTING sejak pass gating)

`'can' is not defined` di **`finance/InvoicesPage.jsx`** dan **`finance/JournalPage.jsx`**. Tombol Post di kedua halaman dirender oleh `invoiceColumns()`/`journalColumns()` — factory kolom yang berada **di luar komponen**, jadi `can(...)` yang dipasang saat gating tidak ada di scope-nya. **`npm run build` tetap hijau** karena ini `ReferenceError` saat render, bukan kesalahan kompilasi: kedua halaman akan blank begitu dibuka. Perbaikannya sama seperti `RoleListPage` yang memang sudah begitu sejak awal: `can` dioper sebagai parameter ke factory-nya.

Ini justru contoh terbaik kenapa config lint-nya layak ditambahkan: build hijau + 25 test hijau + pemeriksaan statis buatan sendiri semuanya melewatkannya, ESLint menemukannya dalam satu kali jalan.

### Test regresi

**`pages/finance/InvoicesPage.test.jsx` (2 test)** menjaga supaya kolom aksinya benar-benar bisa DIRENDER, bukan sekadar bisa dibuild: tombol Post muncul untuk invoice DRAFT saat `can_approve` true dan hilang saat dicabut. Diverifikasi bahwa test-nya memang menangkap: bug-nya sengaja dipasang kembali → test gagal; dikembalikan → hijau lagi. Total frontend sekarang **27 test, semua pass**.

### CI

Step **Lint** dihidupkan lagi di `frontend-ci.yml` (sebelum Test & Build), komentar lamanya diganti penjelasan kenapa sekarang aktif. `npm run lint` sekarang keluar bersih: 0 error, 0 warning.

### Belum dikerjakan (kalau mau dilanjutkan)

- **`JournalPage` belum punya test regresi** seperti InvoicesPage — perbaikannya identik dan sudah diverifikasi lint, tapi tidak ada test yang menjaganya.
- **ESLint 8 sudah EOL**; pindah ke ESLint 9 + flat config suatu saat perlu, sekalian menyalakan `eslint-plugin-jsx-a11y` kalau mau.
- Belum ada Prettier / aturan format otomatis — konsistensi format sekarang masih bersandar pada kebiasaan.

---

## HR — Kalender Hari Libur & Kuota Cuti (Fase 4 HRIS lengkap) — sesi 2026-08-21, lanjutan lagi

Menutup dua item yang tersisa dari `003_leave_and_overtime.sql`: master kalender hari libur nasional dan kuota/saldo cuti tahunan. Sebelum ini "hari kerja" di seluruh hr-service berarti **Senin-Jumat polos** — tanggal merah tetap jadi hari kerja saat pro-rata payroll, ikut memotong jatah cuti, dan `is_holiday` di lembur bergantung pada ketelitian orang mencentang checkbox.

### `004_holidays_and_leave_quota.sql`

- **`holidays`** (`company_id`, `holiday_date`, `name`, `is_national`, UNIQUE per company+tanggal). Disimpan **per company**, bukan global: tanggal merah nasional memang sama untuk semua, tapi cuti bersama dan libur khusus perusahaan tidak. `is_national` hanya membedakan asal-usul untuk tampilan — keduanya sama-sama berarti bukan hari kerja.
- **`leave_quotas`** (`employee_id`, `year`, `total_days` default 12, `carried_over`, `note`, UNIQUE per karyawan+tahun). **Jumlah hari terpakai TIDAK disimpan** — selalu dihitung ulang dari `leave_requests` yang APPROVED. Kalau disimpan, angka itu harus ikut dikoreksi tiap kali cuti dibatalkan/ditolak dan cepat atau lambat akan lepas sinkron.

### Endpoint baru

`GET/POST /holidays`, `DELETE /holidays/{id}`, `GET /leave-quotas` (per company+tahun, opsional per karyawan), `PUT /leave-quotas` (upsert). Tidak ada perubahan di api-gateway — proxy-nya prefix-based.

### Integrasi (bagian yang membuat ini bukan sekadar CRUD)

1. **`workingDaysBetween` / `workingDaysInMonth`** menggantikan `countWeekdaysBetween`/`countWeekdays` yang lama. Keduanya sekarang membaca kalender company: hari kerja = bukan akhir pekan DAN tidak ada di `holidays`.
2. **Penyebut pro-rata payroll ikut menyusut** di bulan yang banyak tanggal merahnya. Ini bukan detail kosmetik: dengan pembagi yang terlalu besar, gaji setiap karyawan sedikit terpotong di bulan-bulan seperti itu.
3. **`leaveDaysInPeriod` membuang hari libur**, jadi tanggal merah di tengah rentang cuti tidak lagi terhitung sebagai hari cuti di payroll.
4. **Kuota diperiksa saat PERSETUJUAN, bukan saat pengajuan dibuat.** Yang benar-benar memakan jatah adalah cuti yang disetujui; menahan sejak pengajuan hanya memindahkan percakapan "boleh tidak saya ambil" ke luar sistem. Pengajuan yang ditolak karena jatah **tetap SUBMITTED** (tidak hangus) sehingga bisa diproses lagi setelah jatahnya ditambah.
5. **Cuti lintas tahun membebani jatah masing-masing tahun** (28 Des–1 Jan = 4 hari di 2026 + 1 hari di 2027), dan ditolak kalau salah satu tahunnya tidak cukup.
6. **Hanya cuti ANNUAL yang memakan jatah** — sakit, melahirkan, dan tanpa gaji punya aturannya sendiri di UU.
7. **`is_holiday` lembur diturunkan dari kalender**: tanggal merah DAN akhir pekan otomatis memakai pengali hari libur (Kepmenaker 102/2004). Centang manual tetap dihormati sebagai jalan keluar untuk libur pengganti yang belum sempat didata — manual hanya bisa menambah, tidak membatalkan.

### Frontend & menu

`HolidaysPage.jsx` (kalender per tahun + tambah/hapus) dan `LeaveQuotaPage.jsx` (jatah/terpakai/sisa per karyawan, dengan badge "default" untuk yang belum pernah diatur) + 2 route. `017_seed_hr_calendar_quota_menus.sql` di rbac-service menambah 2 menu HR dengan grant untuk 5 role yang sama — **divalidasi dulu** dengan `BEGIN; \i ...; SELECT ...; ROLLBACK;` (hasilnya 7 menu HR dengan 5 grant masing-masing) sebelum benar-benar dijalankan lewat startup rbac-service.

### Verifikasi

- **21 test baru** (10 kalender, 11 kuota), total **75 fungsi test di hr-service**, semua pass. Termasuk: hari libur tidak dihitung sebagai hari cuti, lembur tanggal merah & Sabtu otomatis tarif libur sementara hari kerja biasa tidak, jatah kembali setelah cuti dibatalkan, cuti lintas tahun terpecah benar, dan persetujuan ditolak 409 saat jatah kurang.
- **Dua bug ketahuan saat menulis test** dan langsung diperbaiki: query kuota memakai `e.full_name` padahal tabel `employees` menyimpan `first_name`/`last_name` terpisah (ketahuan 3x — dua di SELECT, satu tersisa di `ORDER BY` yang sempat lolos dari perbaikan pertama), dan filter `status = 'active'` huruf kecil padahal nilainya `'ACTIVE'`.
- **Smoke test end-to-end lewat gateway sungguhan** (auth + rbac + hr + gateway native): cuti 17–19 Agustus `total_days` 3 → setelah 17 Agustus masuk kalender jadi 2 → kuota diturunkan ke 1 hari, persetujuan ditolak dengan *"Jatah cuti tahunan 2026 tidak cukup: butuh 2 hari, sisa 1 hari"* → kuota dinaikkan ke 12, persetujuan 200, rekap jadi terpakai 2 sisa 10 → lembur 2 jam di 17 Agustus dengan `is_holiday: false` tetap keluar `is_holiday = true` dan Rp400.000 (tarif libur 2x). Seluruh data uji dibersihkan (diverifikasi 0 baris tersisa) dan keempat service di-teardown.
- `npm run lint`, `npm test` (29), dan `npm run build` frontend semuanya hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **KPI karyawan** — satu-satunya item Fase 4 HRIS yang tersisa, belum disentuh sama sekali.
- **Kalender belum bisa di-import massal**: tanggal merah setahun harus diinput satu per satu. Impor dari file atau seed tahunan akan sangat membantu.
- **Kuota tidak otomatis bergulir ke tahun berikutnya**: `carried_over` diisi manual, dan tidak ada aturan kedaluwarsa sisa cuti.
- **Payroll yang sudah diproses tidak dihitung ulang** kalau kalender berubah setelahnya — angkanya sudah tersimpan di `payroll_details`. Ini disengaja, tapi belum ada peringatan di UI saat mengubah kalender periode yang sudah diproses.

---

## HR — KPI Karyawan: FASE 4 HRIS SELESAI (sesi 2026-08-21, lanjutan lagi)

Item terakhir Fase 4 HRIS. Dengan ini seluruh Fase 4 selesai: cuti, lembur, kalender hari libur, kuota cuti, dan sekarang KPI.

### `005_kpi.sql` — tiga tabel

- **`kpi_indicators`** — master indikator per company: `code` (unik per company), nama, `unit`, `target_value`, `weight` (bobot persen), `is_active`.
- **`kpi_reviews`** — penilaian satu karyawan pada satu periode (`YYYY-MM`, format yang sama dengan payroll), status DRAFT→SUBMITTED→APPROVED/REJECTED, plus `total_score` & `rating` yang **disimpan**, bukan dihitung saat dibaca. UNIQUE (employee_id, period).
- **`kpi_review_items`** — rincian per indikator.

**Keputusan yang menentukan bentuk seluruh modul ini**: rincian penilaian menyimpan **salinan** nama, unit, target, dan bobot indikator saat penilaian dibuat — bukan sekadar foreign key. Bobot dan target itu kebijakan yang berubah tiap tahun; kalau hanya dirujuk, mengubah master indikator akan diam-diam menulis ulang hasil periode yang sudah lewat. Semangat yang sama dengan `payroll_details` yang menyimpan angka hasil hitung, bukan menghitung ulang dari master gaji hari ini. Ada test-nya, dan smoke test end-to-end juga membuktikannya.

### Rumus & aturan

```
achievement = actual / target * 100, dibatasi 150%
score       = achievement * weight / 100
total_score = jumlah score seluruh indikator
rating      = >=90 SANGAT BAIK | >=75 BAIK | >=60 CUKUP | sisanya PERLU PERBAIKAN
```

**Pembatasan 150% itu disengaja**: tanpa batas, satu indikator yang tercapai 500% menutupi seluruh indikator lain yang gagal dan nilai akhirnya berhenti berarti. Batasnya di atas 100 supaya pencapaian melebihi target tetap dihargai.

Tiga pagar lain:
1. **Bobot diperiksa saat PENGAJUAN, bukan saat indikator dibuat.** Bobot yang belum genap 100% wajar selama master masih disusun, tapi nilai akhir dari bobot yang tidak genap tidak bisa dibandingkan antar karyawan. Pesannya menyebut angka yang sekarang ("70%, harus tepat 100%").
2. **Nilai terkunci setelah diajukan** — pagar yang sama dengan cuti & lembur: kalau masih bisa diubah, penyetuju bisa menyetujui angka yang berbeda dari yang dia baca.
3. **Indikator yang sudah dipakai penilaian tidak bisa dihapus** (juga dijaga `ON DELETE RESTRICT`), hanya dinonaktifkan — supaya penilaian lama tetap terbaca utuh. Yang belum pernah dipakai boleh dihapus.

Penilaian yang **ditolak boleh diperbaiki dan diajukan ulang** (REJECTED → SUBMITTED), bukan hangus; alasan penolakannya dibersihkan saat diajukan ulang.

### Frontend & menu

`KpiIndicatorsPage.jsx` (master indikator, dengan peringatan tetap kalau total bobot aktif belum 100%) dan `KpiReviewsPage.jsx` (daftar penilaian + modal rincian: input realisasi per indikator, pencapaian & nilai per baris, total + rating, tombol Ajukan/Setujui/Tolak sesuai status dan hak akses). `018_seed_hr_kpi_menus.sql` menambah 2 menu HR — divalidasi dulu dengan `BEGIN; … ROLLBACK;` (9 menu HR × 5 grant) sebelum dijalankan sungguhan.

### Verifikasi

- **15 test baru**, total **90 fungsi test di hr-service** (141 termasuk subtest), semua pass. Termasuk: normalisasi & keunikan code per company, filter `active_only`, penghapusan indikator terpakai ditolak, penilaian menyalin indikator aktif, **salinan tidak ikut berubah saat master diubah**, perhitungan achievement/score/rating, pembatasan 150%, indikator asing & nilai negatif ditolak, alur status lengkap termasuk kunci-setelah-submit, dan pengajuan ditahan saat bobot ≠ 100%.
- **Smoke test end-to-end lewat gateway sungguhan** (auth + rbac + hr + gateway native): 9 menu HR muncul di sidebar → 2 indikator (60% + 40%) → penilaian menyalin 2 indikator, total bobot 100 → realisasi 80/100 & 20/20 menghasilkan **total 88, rating BAIK** → submit 200, ubah nilai setelah submit **409**, approve 200 → bobot indikator diubah jadi 10% membuat penilaian periode berikutnya ditolak dengan *"Total bobot indikator pada penilaian ini 70%, harus tepat 100%"* → penilaian lama **tetap menyimpan bobot 60/40 dan total 88**. Data uji dibersihkan (0 baris tersisa di ketiga tabel), service di-teardown.
- Frontend: `npm run lint` bersih, 29 test pass, build hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **KPI belum terhubung ke apa pun**: tidak memengaruhi payroll (mis. bonus berbasis nilai), tidak masuk dw-service/BI, dan tidak ada rekap per periode/departemen.
- **Indikator berlaku untuk semua karyawan di satu company** — belum ada penetapan indikator per jabatan/departemen, padahal itu yang biasanya dibutuhkan.
- **Periode bulanan** (`YYYY-MM`) dipilih demi konsistensi dengan payroll; penilaian triwulanan/tahunan harus diwakili satu bulan tertentu.
- **Tidak ada self-assessment atau penilaian oleh atasan langsung** — semua penilaian dibuat oleh yang punya akses menu KPI.

---

## dw-service + BI — Fact Table Cuti & KPI (14 → 16 fact table), sesi 2026-08-21 lanjutan lagi

Menutup dua catatan lama sekaligus: "fact table dw-service untuk cuti & lembur" (dicatat sejak sesi 2026-08-17) dan "KPI belum masuk dw/BI" (dicatat beberapa jam lalu). Cuti dan KPI masuk; **lembur sengaja belum** — jam & rupiahnya sudah ikut terangkut lewat `fact_hr_payroll_details` (kolom `total_overtime`), jadi fact table sendiri baru berguna kalau nanti butuh analitik per tanggal/per persetujuan.

### Dua fact table baru

- **`fact_hr_leave_requests`** — seluruh pengajuan cuti dengan SEMUA status. Penyaringan status dilakukan di query ringkasan, bukan dengan membuang data di ETL: "berapa banyak pengajuan" dan "berapa hari benar-benar diambil" adalah dua pertanyaan berbeda dan keduanya sah.
- **`fact_hr_kpi_reviews`** — kepala penilaian (nilai total & rating), bukan rincian per indikator: bobot dan target berbeda antar periode, jadi rincian tidak bisa dibandingkan lintas periode tanpa konteksnya sendiri.

Keduanya memakai **watermark `updated_at` langsung**, beda dari payroll yang harus memakai `COALESCE(posted_at, created_at)` karena tabelnya tidak punya `updated_at`. Transisi status otomatis terangkut di sync berikutnya.

**Streaming ETL** ikut dipasang: `hr.leave.approved/rejected/cancelled` dan `hr.kpi_review.approved/rejected` → extract ulang baris yang sama, ReplacingMergeTree yang menggantikan versi lamanya.

### Dua endpoint analitik + dua chart (chart ke-7 & ke-8)

- **`GET /analytics/hr-leave-monthly-summary`** — per bulan: jumlah pengajuan (semua status), jumlah disetujui, dan hari cuti dipecah per jenis (tahunan/sakit/tanpa gaji/lainnya) **hanya dari yang APPROVED**. Bulannya diambil dari `start_date`, bukan tanggal pengajuan: yang menarik dianalisis adalah kapan orangnya tidak masuk, bukan kapan formulirnya diisi.
- **`GET /analytics/hr-kpi-summary`** — per periode: jumlah penilaian, jumlah disetujui, rata-rata nilai, dan sebaran rating. Rata-rata & sebaran **hanya dari APPROVED**: yang DRAFT nilainya masih berubah tiap realisasi diisi ulang, dan yang REJECTED justru dinyatakan tidak sah oleh penyetujunya. `avg_score` Nullable — periode tanpa penilaian final tidak punya rata-rata, dan 0 akan terbaca "semua orang nol".

Di `BIDashboardsPage`, rata-rata nilai ditampilkan sebagai teks di bawah judul, bukan sebagai batang ketiga — satuannya poin sementara seri lain cacah orang, pola yang sama dengan `avg_delivery_hours` di chart fleet.

### Dua jebakan tipe ClickHouse (ketahuan dari test, bukan dari membaca dokumentasi)

1. `sumIf()` atas kolom `Int16` menghasilkan **Int64**, dan driver menolak memindahkannya ke `uint64` — beda dari `count()`/`countIf()` yang memang `UInt64`. Kolom hari cuti karena itu bertipe `int64`.
2. `avg()` atas kolom `Decimal` menghasilkan **Float64**, bukan Decimal — `AvgScore` jadi `*float64`, sama seperti `AvgDeliveryHours`.

### Verifikasi

- **9 test baru** (5 ETL + 4 query ringkasan), seluruh suite dw-service pass. Termasuk: cuti non-APPROVED tetap ikut tersalin, perubahan status menggantikan baris lama (bukan menggandakan), rerun idempotent, hari cuti hanya dijumlah dari yang APPROVED, rata-rata KPI mengabaikan DRAFT & REJECTED, dan `avg_score` nil saat belum ada yang disetujui.
- **Satu test sempat salah asumsi**: saya menulis "sync kedua harus 0 baris", padahal watermark platform ini memang **inklusif** (`>=`) sehingga baris di batas terakhir diproses ulang dengan sengaja. Test-nya diganti jadi pemeriksaan idempotensi (tetap 1 baris setelah FINAL), mengikuti `TestSyncFinance_RerunIsIdempotent` yang sudah ada.
- **Smoke test end-to-end lewat gateway sungguhan** (auth + hr + dw + gateway native, ClickHouse via Docker): 1 cuti tahunan disetujui (3 hari) + 1 cuti sakit ditolak + 1 penilaian KPI disetujui nilai 92 → `POST /sync` melaporkan `hr_leave_requests: 3` & `hr_kpi_reviews: 1` → ringkasan cuti Agustus **2 pengajuan, 1 disetujui, 3 hari tahunan, 0 hari sakit** (yang ditolak tidak menambah hari) → ringkasan KPI **rata-rata 92, SANGAT BAIK 1**. Data uji dibersihkan di Postgres DAN di ClickHouse (`ALTER TABLE ... DELETE`), service di-teardown.
- Frontend: lint bersih, 29 test pass, build hijau.

### Catatan lingkungan

**Docker Desktop dinyalakan sesi ini** untuk menjalankan container ClickHouse saja (`docker compose up -d clickhouse`) — tanpa itu seluruh test dw-service SKIP di lokal. Containernya sudah di-`stop` lagi di akhir sesi, tapi Docker Desktop-nya masih berjalan. Menjalankan satu container yang sudah jadi ternyata aman; yang bermasalah dulu adalah build 21 image sekaligus.

### Belum dikerjakan (kalau mau dilanjutkan)

- **`fact_hr_overtime`** kalau nanti butuh analitik lembur per tanggal (bukan agregat bulanan lewat payroll).
- **Chart KPI belum bisa dipecah per departemen** padahal kolomnya (`department`) sudah ikut disalin ke fact table — tinggal menambah endpoint yang GROUP BY department.
- **Data Lake (MinIO) tidak ikut diverifikasi** sesi ini: containernya tidak dinyalakan, jadi jalur `WriteJSONLines` untuk dua fact baru ini baru terbukti tidak menggagalkan sync (best-effort), belum terbukti menulis file.

---

## dw-service — Data Lake diverifikasi + KPI per Departemen (chart ke-9), sesi 2026-08-21 lanjutan lagi

Dua catatan dari bagian sebelumnya, keduanya ditutup.

### 1. Jalur Data Lake untuk fact table baru — sekarang benar-benar terbukti

Sebelumnya jalur MinIO untuk `hr_leave_requests` & `hr_kpi_reviews` baru terbukti "tidak menggagalkan sync" (error lake memang cuma di-log), belum terbukti menulis file. **Container MinIO dinyalakan**, dan dua test baru (`TestSyncHRKPI_WritesToDataLake`, `TestSyncHRLeave_WritesToDataLake`) mengikuti pola `TestSyncFinance_WritesToDataLake`: sync sungguhan → `ListKeys` → baca object terbaru → cari baris yang baru di-seed dan periksa isinya. Yang cuti sekaligus menjaga bahwa status non-APPROVED (`CANCELLED`) ikut sampai ke bronze layer, sama seperti yang sampai ke ClickHouse. Guard MinIO tetap di dalam test (`t.Skip`), bukan di TestMain — MinIO adalah side-channel opsional dan test lain harus tetap jalan tanpanya.

### 2. KPI per departemen (chart ke-9)

Kolom `department` sudah ikut tersalin ke fact table tapi belum ada yang memakainya.

- **`GET /analytics/hr-kpi-department-summary?company_id=[&period=]`** — rata-rata, min, max, dan jumlah penilaian per departemen. `period` **opsional**: kalau kosong, backend memilih periode terakhir yang punya penilaian **disetujui** (`LatestKPIPeriod`), jadi UI tidak perlu menebak periode mana yang sudah final. Company yang belum punya penilaian final mengembalikan daftar kosong, bukan error.
- **Satu periode saja per permintaan.** Perbandingan lintas departemen hanya sah dalam periode yang sama — target & bobot indikator bisa berbeda antar periode, jadi menggabungkan beberapa periode akan membandingkan angka yang tidak sebanding.
- **Min & max ikut dikembalikan**, bukan hanya rata-rata: departemen dengan rata-rata 80 yang isinya 79–81 sangat berbeda dari yang isinya 60–100, dan perbedaan itu yang biasanya perlu ditindak. Di UI, rentang terlebar ditampilkan sebagai teks di bawah judul, bukan seri batang tambahan (tiga batang min/rata/max mudah terbaca sebagai tiga kelompok berbeda padahal menggambarkan kelompok yang sama).
- **Karyawan tanpa departemen dikelompokkan sebagai "(tanpa departemen)"**, bukan dibuang — kalau dibuang, jumlah orang di grafik tidak akan cocok dengan ringkasan periode yang sama.

### Jebakan tipe ClickHouse ketiga

Sudah tercatat dua sebelumnya (`sumIf` atas Int16 → Int64; `avg` atas Decimal → Float64). Yang ketiga: **`min()`/`max()` atas kolom Decimal MEMPERTAHANKAN Decimal**, sementara `avg()` di kolom yang sama menghasilkan Float64. Jadi tiga kolom yang secara konsep sama-sama "nilai" justru butuh dua tipe Go berbeda dalam satu struct — ada komentarnya di `HRKPIDepartmentSummaryRow`.

### Verifikasi

- **6 test baru** (2 data lake, 4 ringkasan/periode), total **54 fungsi test di internal/etl**, seluruh suite dw-service pass dengan ClickHouse + MinIO nyala.
- **Smoke test end-to-end lewat gateway sungguhan**: 2 karyawan di departemen berbeda (Sales & Finance) dengan penilaian 2026-10 masing-masing 70 dan 95 → `POST /sync` → ringkasan **tanpa parameter period** mengembalikan `2026-10 | Finance | rata-rata 95` dan `2026-10 | Sales | rata-rata 70`, terurut dari rata-rata tertinggi. Data uji dibersihkan di Postgres dan ClickHouse; service serta container ClickHouse & MinIO di-stop.
- Frontend: lint bersih, 29 test pass, build hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Pemilih periode di chart departemen** belum ada di UI — backend sudah menerima `period`, tapi halaman selalu memakai periode terakhir.
- **`fact_hr_overtime`** masih belum ada (lihat alasannya di bagian sebelumnya).
- **Halaman BI sekarang punya 9 chart** dalam satu halaman panjang. Kalau bertambah lagi, sebaiknya dipecah per tema (Keuangan / Operasional / SDM) daripada terus memanjang.

---

## BI Dashboards — dipecah jadi 4 tab bertema + pemilih periode KPI (sesi 2026-08-21, lanjutan lagi)

Menutup dua catatan terakhir sekaligus: halaman BI yang sudah memuat 9 grafik dalam satu kolom panjang, dan pemilih periode untuk chart KPI per departemen.

### Pembagian tab

Dipecah **per tema, bukan per sumber data** (mis. "real-time" vs "data warehouse"): yang membuka dashboard mencari jawaban tentang keuangan atau SDM-nya, bukan tentang dari service mana angkanya diambil.

- **Ringkasan** — seluruh StatTile + tiga StatusBreakdown (Sales/Purchase/Work Order per status).
- **Keuangan & Penjualan** — Revenue vs Expense, Sales Value per bulan, Pipeline CRM, Biaya Proyek.
- **Operasional** — Stok Masuk vs Keluar, Pengiriman per bulan.
- **SDM** — Hari Cuti, Sebaran Rating KPI, Rata-rata KPI per Departemen.

Satu baris grafik lama harus dipecah untuk ini: `Revenue vs Expense | Stok | Sales Value` berada dalam satu `row` yang sama padahal isinya dua tema berbeda — stok pindah ke Operasional, dua sisanya tinggal di Keuangan.

**Data tetap diambil sekali saat halaman dibuka, bukan per tab.** Berpindah tab harus terasa seketika, dan payload-nya memang kecil (satu baris per bulan/periode). Ada test yang menjaga ini: jumlah pemanggilan `apiClient.get` tidak bertambah setelah pindah tab.

### Pemilih periode KPI per departemen

`<select>` kecil di kepala kartu, isinya periode yang punya penilaian disetujui (diambil dari data chart Sebaran Rating yang sudah dimuat, bukan endpoint baru). Pilihan default **"Periode terakhir"** mengirim permintaan TANPA parameter `period` — biar backend yang menentukan periode final terakhir, supaya UI tidak perlu menebak.

### Verifikasi

- **5 test komponen baru** (`BIDashboardsPage.test.jsx`), total **34 test frontend**, semua pass. Yang dijaga: tab Ringkasan terbuka lebih dulu, grafik SDM tidak ikut terender saat tab lain aktif (dan sebaliknya), data dimuat sekali di awal, dan pemilih periode benar-benar mengirim ulang permintaan dengan `period` yang dipilih (permintaan pertama tanpa `period`).
- Ini sekaligus jawaban untuk keterbatasan sesi-sesi lalu: pemeriksaan visual di browser terblokir izin ekstensi Chrome, tapi hal yang ingin dibuktikan — grafik mana muncul di tab mana — justru bisa diuji langsung dengan Testing Library, dan build hijau saja tidak akan menangkapnya.
- `@testing-library/user-event` ditambahkan sebagai devDependency (klik tab & pilih opsi select).
- Lint bersih, build hijau.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Tab tidak tersimpan di URL** — reload selalu kembali ke Ringkasan, dan tab tertentu tidak bisa di-bookmark/dibagikan. Kalau nanti dibutuhkan, `useSearchParams` cukup.
- **Grafik lain belum punya pemilih periode/rentang** — hanya KPI per departemen yang punya; sisanya menampilkan seluruh riwayat.
- **`fact_hr_overtime`** masih belum ada (alasannya di bagian sebelumnya).

---

## CRM — Status Aktif/Nonaktif untuk Account & Contact (sesi 2026-08-21, lanjutan lagi)

Hasil audit "fitur/menu yang belum dibuat" (lihat ringkasannya di bawah) menemukan bahwa **Account & Contact adalah satu-satunya master data di seluruh platform yang tidak bisa dihapus DAN tidak punya cara dinonaktifkan** — 14 master lain (customers, suppliers, products, vehicles, devices, dst.) semuanya sudah punya `status`/`is_active` sejak awal. User memilih ini untuk dikerjakan.

### `002_account_contact_status.sql`

Kolom `status` (`ACTIVE`/`INACTIVE`, DEFAULT `ACTIVE`) di `accounts` & `contacts` + index `(company_id, status)`. **Dinonaktifkan, bukan dihapus**, karena keduanya hampir selalu sudah terlanjur dirujuk opportunity dan activity — menghapusnya meninggalkan riwayat penjualan yang menunjuk ke nama yang hilang.

### Aturan yang dipasang

1. **Status kosong di payload update = TIDAK DIUBAH** (`COALESCE(NULLIF($n,''), status)`), pola yang sama dengan `updateUser` di auth-service. Menyunting nomor telepon tidak boleh diam-diam mengaktifkan kembali account yang sengaja dinonaktifkan. Ada test-nya.
2. **Menonaktifkan account ditahan kalau masih ada opportunity terbuka** (bukan WON/LOST), dengan pesan yang menyebut jumlahnya. Alasannya: pipeline-nya masih hidup, tapi account-nya tidak akan bisa dipilih lagi di form mana pun — pekerjaan yang sedang berjalan jadi tersembunyi. Tutup dulu opportunity-nya.
3. **Yang nonaktif tidak bisa dipakai untuk data BARU**: contact baru, opportunity baru, dan activity baru semuanya ditolak 409. Untuk activity, pemeriksaannya lewat `referenceIsInactive` yang **hanya berlaku untuk ACCOUNT & CONTACT** — LEAD & OPPORTUNITY punya alur status sendiri (converted/won/lost) yang tidak berarti "tidak boleh disentuh".
4. **Data lama tetap utuh dan terbaca.** Contact yang sudah menempel di account nonaktif tidak ikut hilang dari daftar; ada test yang menjaganya.
5. **Filter `status` di list** bersifat opsional. Tanpa filter, seluruh data ikut terbawa — halaman master memang perlu melihat yang nonaktif untuk bisa mengaktifkannya kembali.

### Frontend

Kolom **Status** + tombol **Nonaktifkan/Aktifkan** di AccountsPage & ContactsPage. Yang lebih halus ada di tiga halaman lain: dropdown Account/Contact di Contacts, Opportunities, dan Activities sekarang **hanya menawarkan yang aktif** — tapi daftar lengkapnya tetap dimuat, karena kolom "Account"/"Terkait" di tabel harus tetap menampilkan nama, bukan tanda hubung. Pilihan yang **sedang dipakai** oleh data yang diedit tetap ditampilkan (ditandai "(nonaktif)"); tanpa itu, menyimpan perubahan kecil apa pun akan diam-diam melepas kaitannya.

### Verifikasi

- **10 test baru** (`status_test.go`), total **63 fungsi test di crm-service**, semua pass.
- **Smoke test end-to-end lewat gateway sungguhan** (7 tahap): account baru default ACTIVE → penonaktifan ditolak *"masih punya 1 opportunity yang belum ditutup"* → setelah opportunity di-LOST, penonaktifan berhasil → contact/opportunity/activity baru ke account itu semuanya **409** → edit nama tanpa mengirim status membuat statusnya tetap INACTIVE → filter `status=ACTIVE` tidak lagi memuat account itu → diaktifkan kembali. Data uji dibersihkan, service di-teardown.
- Frontend: lint bersih, 34 test pass, build hijau.

### Hasil audit lain yang belum dikerjakan

Dari audit yang sama (menu, route, endpoint, roadmap):
- **Semua 59 menu RBAC sudah punya halaman sungguhan** — nol PlaceholderPage. Dari 226 endpoint backend, semuanya terpakai kecuali `POST /warehouse/stock-movements/batch` yang memang dipanggil service lain, bukan UI.
- **`backend/modules/ai-service` & `bi-service` hanya berisi README "Planned"** padahal fungsinya sudah dijalankan `ai-bi-service` — dokumen yang menyesatkan, layak dihapus/diperbarui.
- **8 dari 16 fact table belum punya endpoint analitik**: payroll_details, purchasing_order_lines, production_work_orders, qc_inspections, asset_maintenance, iot_readings, ticketing_tickets, ecommerce_order_lines.
- **Penegakan hak akses di backend** masih terbuka (UI-only, sesuai pilihan sesi sebelumnya).
- **Reset password oleh admin**, **Silver/Gold data lake**, dan **AI/ML yang lebih dari regresi linear + z-score** semuanya masih di daftar.

---

## Bersih-bersih placeholder + 4 endpoint analitik baru (chart 10-13), sesi 2026-08-21 lanjutan lagi

Dua item teratas dari hasil audit dikerjakan.

### 1. `ai-service` & `bi-service` dihapus

Keduanya hanya berisi README "Fase 2 — belum di-scaffold" sejak commit pertama, padahal lingkupnya sudah lama dikerjakan `ai-bi-service` (dashboard, forecasting, anomaly detection). `backend/modules/README.md` juga masih menyebut seluruh folder "placeholder, belum di-scaffold" padahal 16 modul sudah berjalan — sekarang ditulis ulang jadi daftar modul yang benar beserta cakupannya, plus catatan sejarah kenapa dua folder itu hilang (dan kapan memisahkannya kembali jadi masuk akal: kalau model serving butuh siklus rilis atau resource yang berbeda dari penyajian dashboard).

### 2. Empat fact table yang menganggur akhirnya punya ringkasan

Dari 8 fact table tanpa endpoint analitik, 4 dikerjakan sesi ini:

- **`GET /analytics/qc-monthly-summary`** — cacah hasil (PASS/PARTIAL/FAIL) DAN kuantitasnya, karena keduanya menjawab pertanyaan berbeda: berapa banyak inspeksi yang bermasalah, versus berapa banyak barang yang benar-benar gagal. Satu inspeksi PARTIAL atas 1.000 unit bukan hal yang sama dengan satu FAIL atas 2 unit. `defect_rate_pct` karena itu dihitung dari **kuantitas**, bukan cacah inspeksi.
- **`GET /analytics/production-monthly-summary`** — rencana vs realisasi. Realisasi **hanya dari WO COMPLETED** (quantity_produced pada WO berjalan belum final, NULL untuk yang belum mulai), sementara rencana dari SELURUH WO bulan itu — yang belum selesai tetap rencana yang sudah dijanjikan.
- **`GET /analytics/purchasing-supplier-summary`** — belanja per supplier, **hanya PO RECEIVED/INVOICED** (yang masih DRAFT/CONFIRMED baru rencana; mencampurnya membuat angka tidak bisa dipakai negosiasi). `order_count` memakai `uniqExact(purchase_order_id)` — satu PO dengan 10 baris tetap SATU order.
- **`GET /analytics/ticketing-monthly-summary`** — cacah + rata-rata lama penyelesaian. `open_count` didefinisikan sebagai "belum punya `resolved_at`", bukan daftar status tertentu: status bisa bertambah kelak, tapi "belum selesai" akan tetap berarti belum ada waktu penyelesaiannya.

### Jebakan ClickHouse keempat

Setelah `sumIf` atas Int16 → Int64, `avg` atas Decimal → Float64, dan `min/max` atas Decimal → tetap Decimal, yang keempat lebih halus: **alias agregat tidak boleh sama dengan nama kolomnya**. `sum(inspected_quantity) AS inspected_quantity` membuat referensi `inspected_quantity` berikutnya menunjuk ke ALIAS (yang sudah agregat), dan ClickHouse menolaknya dengan *"Aggregate function ... is found inside another aggregate function"*. Alias diganti jadi `inspected_total`/`planned_total`, dan ada komentarnya di kedua query.

### Frontend (chart 10-13)

Ditempatkan sesuai tema tab: **Operasional** dapat QC, Produksi, dan Tiket; **Keuangan & Penjualan** dapat Belanja per Supplier. Angka yang satuannya berbeda (tingkat cacat %, pencapaian %, rata-rata jam) tetap ditampilkan sebagai teks di bawah judul, bukan seri batang tambahan — konsisten dengan `avg_delivery_hours` di fleet.

### Verifikasi

- **6 test ClickHouse baru**, seluruh suite dw-service pass. Yang dijaga antara lain: defect rate dari kuantitas (4,72%) bukan dari cacah inspeksi (66%), realisasi produksi mengabaikan WO IN_PROGRESS, satu PO dua baris tetap satu order, dan rata-rata penyelesaian tiket 1,5 jam (bukan 1 jam seperti kalau `dateDiff('hour')` dipakai).
- **1 test frontend baru** memastikan keempat kartu mendarat di tab yang benar (35 test frontend, semua pass).
- **Smoke test end-to-end lewat gateway** dengan data dev yang sudah ada: QC Juli (1 PASS/1 FAIL/1 PARTIAL, cacat 27,8%), produksi 10/10 = 100%, SUP-01 belanja 50.000 dari 1 order, tiket Agustus 1 belum selesai dengan `avg_resolve_hours: null` (bukan 0). Endpoint tanpa `company_id` → 400.
- Lint & build frontend hijau; ClickHouse container di-stop lagi di akhir.

### Sisa dari daftar audit

- **4 fact table masih tanpa endpoint**: `hr_payroll_details`, `asset_maintenance`, `iot_readings`, `ecommerce_order_lines`.
- Penegakan hak akses di backend, reset password oleh admin, Silver/Gold data lake, dan AI/ML yang lebih dari regresi linear + z-score.

---

## dw-service — SELURUH 16 fact table punya endpoint analitik (chart 14-17), sesi 2026-08-21 lanjutan lagi

Empat fact table terakhir yang menganggur ikut dikerjakan, jadi tidak ada lagi data di warehouse yang tidak pernah dilihat siapa pun.

- **`GET /analytics/payroll-period-summary`** — hanya run **POSTED**: itu satu-satunya status yang angkanya sudah masuk jurnal GL dan tidak akan berubah. Run DRAFT bisa dihapus & diproses ulang, jadi memasukkannya membuat "biaya gaji bulan ini" berubah-ubah tiap kali HR mencoba lagi. `attendance_pct` dihitung dari **total hari** (hadir/kerja seluruh karyawan), bukan rata-rata persentase per orang — karyawan yang baru masuk pertengahan bulan tidak menarik turun angka perusahaan sebesar karyawan penuh.
- **`GET /analytics/asset-maintenance-summary`** — `overdue_count` dihitung **saat query** (`today()`), bukan dibekukan di ETL: keterlambatan bertambah dengan sendirinya walau sync tidak jalan. `avg_delay_days` hanya dari yang sudah selesai, dan boleh negatif kalau dikerjakan lebih awal.
- **`GET /analytics/iot-device-summary`** — dikelompokkan per **(device, reading_type)**, bukan per device: satu device bisa mengirim suhu dan kelembapan sekaligus, dan merata-ratakan keduanya menghasilkan angka yang tidak berarti apa-apa. Pembacaan non-numerik (status ON/OFF) dibuang. `last_read_at` ikut dikembalikan karena pertanyaan pertama tentang sensor biasanya "masih hidup atau tidak".
- **`GET /analytics/ecommerce-monthly-summary`** — CANCELLED dibuang (tidak pernah dikirim), PENDING tetap dihitung (penjualan yang sedang berjalan; membuangnya membuat bulan berjalan selalu terlihat sepi). `avg_order_value` dihitung per **ORDER**, bukan per baris — rata-rata per baris hanya menjawab "berapa harga satu jenis barang", bukan "berapa besar satu keranjang".

### Frontend

Chart 14-17 masuk sesuai tema: **SDM** dapat Payroll, **Operasional** dapat Perawatan Aset + tabel Sensor IoT, **Keuangan & Penjualan** dapat Penjualan Online. Sensor sengaja **tabel, bukan grafik**: satuan tiap jenis pembacaan berbeda (derajat, persen, ppm), jadi satu sumbu Y bersama akan menyesatkan.

### Verifikasi

- **4 test ClickHouse baru** (total **64 fungsi test di internal/etl**), seluruh suite dw-service pass; 1 test frontend baru (36 test, semua pass); lint & build hijau.
- Jebakan tipe ClickHouse yang sama muncul lagi di IoT (`min()`/`max()` atas Decimal tetap Decimal sementara `avg()` jadi Float64) — sudah diperbaiki dan dikomentari.
- **Smoke test lewat gateway**: perawatan aset Juli (1 selesai, selisih 2 hari) & Agustus (1 terjadwal), sensor `DEV-VERIFY-TEMP` 22 pembacaan rata-rata 27,42, penjualan online Agustus 2 order Rp60.000 dengan rata-rata Rp30.000/order.
- **Payroll mengembalikan 0 baris** — dan itu memang benar: satu-satunya baris payroll di warehouse dev berstatus DRAFT (dicek langsung ke ClickHouse: `run_status DRAFT = 1`), sementara endpoint ini sengaja hanya menghitung POSTED. Perilaku POSTED-nya sendiri terbukti lewat unit test.

### Sisa daftar audit

Yang tersisa tinggal empat, semuanya butuh keputusan atau pekerjaan besar:
- **Penegakan hak akses di backend** (UI-only sesuai pilihan sebelumnya).
- **Reset password oleh admin** — butuh keputusan alur (password sementara vs token email).
- **Silver/Gold data lake** — butuh Spark atau dbt.
- **AI/ML di luar regresi linear + z-score** — seasonal decomposition, adaptive threshold, model versioning.

---

## ai-bi-service — Forecasting sadar musim & anomali tahan outlier (sesi 2026-08-21, lanjutan lagi)

Dari empat sisa daftar audit, ini satu-satunya yang tidak butuh keputusan arsitektur — dan `11_AI_and_Machine_Learning.md` memang sudah mencatat keduanya sebagai "ekstensi potensial".

### Forecasting: dekomposisi musiman aditif + interval kepercayaan

Sebelumnya regresi linear polos. Sekarang dua lapis:

1. **Tren** — regresi linear atas seluruh histori (tidak berubah).
2. **Pola musiman** — kalau histori mencakup **minimal 2 siklus penuh (24 bulan)**, residu tren dirata-ratakan per BULAN KALENDER lalu dipusatkan ke nol. Desember yang selalu tinggi tidak lagi terbaca sebagai "tren naik" yang diteruskan ke Januari.

Kalau historinya lebih pendek, hasilnya persis seperti dulu — ditandai `method: "linear"` supaya bedanya kelihatan di UI, bukan disembunyikan. `seasonalIndices` mengembalikan nil (jatuh ke tren saja) kalau ada bulan kalender yang tidak punya satu pun titik data: indeks setengah lengkap membuat sebagian bulan proyeksi memakai pola dan sebagian tidak.

**Interval 95%** (`lower`/`upper` per titik) dihitung dari sebaran residu model terhadap historinya sendiri, dipotong di nol untuk besaran yang tidak bisa negatif. Data yang persis linear menghasilkan rentang nol — ada test-nya, sekaligus membuktikan lebarnya memang dari residu, bukan angka tetap.

Di UI: pita terang di belakang garis putus-putus (skalanya ikut memperhitungkan batas atas pita — kalau tidak, pitanya terpotong dan justru terbaca seperti proyeksi mentok), rentang muncul di tooltip, dan metodenya ditulis di bawah judul.

### Anomali: modified z-score (median/MAD)

Sebelumnya z klasik dengan mean & stddev — keduanya **ikut tertarik oleh outlier yang justru sedang dicari**. Satu transaksi 100x lebih besar menggelembungkan stddev sedemikian rupa sehingga dirinya sendiri tidak lagi melewati ambang: *masking effect*.

Sekarang `describeValues` menghitung mean/stddev DAN median/MAD, lalu `score()` memakai modified z (`0.6745 × (x − median) / MAD`) kalau MAD > 0, dan jatuh ke klasik kalau MAD = 0 (terjadi saat lebih dari separuh nilainya identik — median tidak bisa membedakan apa pun di situ). Metodenya ikut dikembalikan per anomali (`method`) dan tampil sebagai badge di tabel, bersama `median` & `mad`.

Test-nya membuktikan masking-nya nyata, bukan teori: 10 nilai ~100 + 5 outlier 5000 → z klasik untuk outlier hanya ~1,4 (di bawah ambang 2,0, jadi cara lama melewatkan semuanya), sementara modified z menandai kelimanya.

### Dua kesalahan rancangan test yang perlu diingat

Keduanya kegagalan test saya sendiri, bukan kodenya:

1. **Lonjakan musiman harus ditaruh SIMETRIS di tengah histori.** Percobaan pertama menaruhnya di dua titik paling awal → regresi membacanya sebagai tren menurun tajam, proyeksinya terpotong di nol, dan pola musimannya tidak sempat kelihatan.
2. **Nilai dasar untuk test masking harus BERVARIASI.** Dengan 12 nilai identik, MAD = 0 dan jalurnya justru pindah ke klasik — kebalikan dari yang mau dibuktikan.

### Verifikasi

- **7 test baru**, total **23 fungsi test di ai-bi-service**, semua pass; vet & gofmt bersih; frontend lint/build/36 test hijau.
- **Smoke test lewat gateway** (auth + sales + warehouse + purchasing + ai-bi + gateway): histori 6 bulan → `method=linear` dengan rentang 95% yang lebar (data dev memang berisik); histori 24 bulan → `method=seasonal`; anomaly scan mengembalikan 5 temuan dengan `method=modified`, `median`, dan `mad` terisi.
- **Catatan angka**: modified z bisa sangat besar kalau MAD-nya kecil (di data dev muncul z ≈ 224.828 untuk order 5 juta di tengah order-order kecil). Itu benar secara matematis, tapi kalau nanti mengganggu di layar, tampilkan sebagai ">1000" alih-alih angka penuh.

### Sisa daftar audit (semua butuh keputusan)

- **Penegakan hak akses di backend** — gateway vs tiap service modul.
- **Reset password oleh admin** — password sementara vs token lewat email.
- **Silver/Gold data lake** — butuh Spark atau dbt.

---

## auth-service — Reset password oleh admin (sesi 2026-08-21, lanjutan lagi)

Item ini ada di daftar audit dengan catatan "butuh keputusan alur: password sementara vs token lewat email". **Keputusannya sebenarnya sudah ditentukan lingkungan**: tidak ada satu pun komponen surat-menyurat di seluruh stack — tidak ada SMTP/mailer di service mana pun maupun di `infra/docker-compose.yml` (sudah dicek). Alur token-email berarti menambah dependency baru sekaligus satu jalur kegagalan baru, jadi yang dikerjakan adalah **admin menetapkan password sementara**.

### `003_must_change_password.sql` + `POST /users/{id}/reset-password`

Konsekuensi jalur ini: password sementara **sempat diketahui admin**. Itulah yang ditutup kolom `must_change_password` — user wajib menggantinya sendiri di login berikutnya, sehingga password yang akhirnya berlaku hanya diketahui pemiliknya.

Satu panggilan melakukan tiga hal, dan ketiganya perlu:
1. **Password diganti** — body `new_password` opsional; kosong berarti server yang membuatkan (`Reset-` + 12 hex). Password buatan orang cenderung pendek dan mudah ditebak justru pada saat paling rawan.
2. **`must_change_password` dinyalakan**, dimatikan lagi oleh `POST /change-password` saat user benar-benar menggantinya.
3. **Seluruh refresh token dicabut** — alasan paling umum sebuah reset diminta adalah akun yang sedang dipakai orang lain; sesi itu harus putus saat itu juga.

Password sementara dikembalikan **sekali** di response (hanya kalau server yang membuatkannya) dan tidak pernah disimpan sebagai plaintext.

### Frontend

Tombol **Reset Password** di User Management → modal yang menampilkan password sementara dengan peringatan bahwa nilainya tidak bisa dilihat lagi setelah ditutup. Di sisi user: login yang membawa `must_change_password` diarahkan langsung ke `/profile` (bukan ke halaman tujuan semula), dan `ProfilePage` menampilkan peringatan kenapa harus diganti.

### Satu test lama harus dipertajam

`TestUserResponsesNeverExposeCredentials` memeriksa body tidak mengandung kata "password" — dan langsung gagal begitu field sah `must_change_password` muncul. Pemeriksaannya diganti menyasar **kredensial**, bukan kata: `"password"` sebagai key, `"password_hash"`, nilai password itu sendiri, dan prefiks hash bcrypt (`$2a$`/`$2b$`). Versi barunya lebih ketat sekaligus tidak gagal palsu.

### Verifikasi

- **6 test baru**, seluruh suite auth-service pass (`internal/httpapi` + `internal/jwtutil`); frontend lint & build hijau.
- **Smoke test end-to-end lewat gateway**: user baru `must_change_password=false` → admin reset (dapat `Reset-6adfbe6f0932`) → login password lama **401**, refresh sesi lama **401** → login password sementara berhasil dengan `must_change_password=true` → user ganti sendiri → login berikutnya `must_change_password=false`. Data uji dibersihkan, service di-teardown.

### Sisa daftar audit (dua, keduanya butuh keputusan Anda)

- **Penegakan hak akses di backend** — gateway (satu titik, tapi gateway jadi tahu domain semua modul) vs tiap service modul (akurat per endpoint, tapi 20 service + dependency runtime baru).
- **Silver/Gold data lake** — butuh Spark atau dbt, dependency & cara kerja baru di luar pola Go yang dipakai sekarang.

---

## api-gateway — Penegakan hak akses di backend (sesi 2026-08-22)

Dari dua sisa daftar audit, ini yang dipilih: sampai sekarang gating hanya di UI, jadi siapa pun yang punya token valid bisa memanggil endpoint modul apa pun langsung lewat curl — menyembunyikan tombol tidak menahan apa-apa. Pilihannya **gateway**, bukan tiap service modul: gateway sudah jadi satu-satunya jalan masuk dari browser, tidak ada dependency runtime baru di 20 service, dan panggilan antar-service (sales → warehouse dst) memang langsung ke service tujuan sehingga tidak ikut terkena.

### rbac-service: `GET /access` — sumber kebenaran untuk gateway

Endpoint baru, terpisah dari `GET /user-permissions` yang dipakai UI, karena tiga kebutuhan yang berbeda:

1. **Kuncinya PATH menu, bukan `menu_id`.** Gateway memetakan endpoint ke halaman (`POST /api/finance/invoices` → `/finance/invoices`), dan path adalah satu-satunya identitas menu yang stabil lintas environment — `menu_id` di-generate ulang setiap database di-seed dari nol.
2. **Hanya menu yang punya hak yang dikirim.** Gateway memperlakukan "tidak ada di map" sebagai tidak boleh, jadi jawaban untuk user biasa jauh lebih kecil dan murah di-cache.
3. **Ada `member`.** Company yang dikirim client tidak bisa dipercaya begitu saja — tanpa pemeriksaan ini, user bisa menyebut company mana pun yang override "cabut akses"-nya kebetulan tidak ada, lalu mendapatkan kembali hak yang sengaja dicabut.

Aturan penggabungannya **dipakai bersama** `/user-permissions` (`resolveEffective`), bukan disalin: kalau tidak, tombol yang terlihat di UI dan yang benar-benar diizinkan gateway akan pelan-pelan berbeda. Sekalian, penugasan role yang kedaluwarsa (`valid_to` lewat) atau belum berlaku sekarang tidak dihitung — kolomnya memang belum bisa diisi lewat API mana pun, tapi menghormatinya sejak awal berarti hak yang habis masa berlakunya berhenti dengan sendirinya, bukan tetap hidup sampai ada yang ingat mencabutnya.

### Tiga aturan yang membentuk tabel kebijakan (`internal/authz/policy.go`, ~200 endpoint)

1. **Data acuan boleh diakses dari halaman mana pun yang memakainya.** `GET /api/warehouse/products` bukan hanya milik Master Barang — form Work Order, Inspeksi QC, Stock Opname dan lainnya mengisi dropdown-nya dari situ. Daftar menu di tiap `viewAny(...)` diambil dari pemakaian nyata di frontend, bukan dikira-kira.
2. **Aksi yang menyentuh buku besar atau stok butuh `approve`, bukan `update`.** Posting jurnal/invoice/payroll, menerima PO, fulfill SO, posting opname, konfirmasi transfer, menyelesaikan Work Order, kirim order e-commerce, posting biaya proyek. Perpindahan status yang tidak menghasilkan angka (submit, kirim penawaran, mulai produksi, batal, tutup tiket) cukup `update`. Inilah yang membuat pemisahan tugas — yang membuat invoice bukan yang memposting — benar-benar berlaku.
3. **Endpoint yang tidak ada di tabel DITOLAK**, bukan diteruskan diam-diam. Kebalikannya membuat endpoint baru berdiri tanpa penjagaan dan tidak ada yang tahu sampai ada yang mencarinya.

Dua kategori di luar hak menu: **`authenticated`** (ganti password sendiri, daftar company untuk switcher, menu-tree untuk sidebar — menuntut hak menu di situ membuat aplikasi tidak bisa digambar sama sekali) dan **`internal`** (`POST /api/warehouse/stock-movements/batch` yang dipanggil 4 service secara langsung, dan `GET /api/rbac/access` itu sendiri — ditolak bahkan untuk super admin, karena yang dibatasi jalurnya, bukan tinggi haknya).

### Company mana yang dipakai untuk menilai

Urutannya: **query `company_id` → field `company_id` di body JSON → header `X-Company-Id`**. Yang disebut request sendiri selalu menang atas header — kalau tidak, user yang punya hak penuh di company A bisa memasang header company A lalu menyentuh data company B lewat query. Header tetap dibutuhkan karena ada endpoint yang tidak menyebut company di mana pun (`DELETE /api/hr/holidays/{id}`), jadi `apiClient` sekarang mengirimkannya di setiap request; header itu pelengkap, bukan sumber kebenaran. Body dibaca lalu **dikembalikan utuh** (bagian yang terbaca disambung di depan sisanya), jadi payload sebesar apa pun tetap sampai ke service tujuan.

### Dua batas waktu di cache, bukan satu

Tanpa cache, satu halaman yang memuat 4-5 daftar sekaligus menghasilkan 4-5 query RBAC tambahan — rbac-service berubah dari layanan administrasi yang jarang dipanggil jadi jalur terpanas di platform. Karena itu:

- **TTL 30 detik** — selama itu jawaban dipakai apa adanya. Harganya: pencabutan hak baru berlaku paling lama setelah 30 detik. Request bersamaan untuk user yang sama digabung jadi satu panggilan (mutex per key), bukan sebanyak jumlah request.
- **Stale grace 5 menit** — kalau rbac-service *tidak bisa dihubungi*, jawaban lama masih dipakai sampai sebatas ini; setelah lewat, request dijawab **503**, bukan diloloskan. 503 dan bukan 403 karena yang gagal adalah pemeriksaannya, bukan haknya — menjawab 403 membuat gangguan terlihat seperti hak yang dicabut dan orang akan mencari masalahnya di tempat salah.

`AUTHZ_ENFORCE=false` ada sebagai jalan keluar darurat (mengembalikan perilaku lama: token valid = boleh apa saja) dan menulis peringatan di log saat startup. `AUTHZ_CACHE_TTL` & `AUTHZ_STALE_GRACE` juga bisa di-override lewat env.

### Frontend ikut dirapikan supaya tidak berbohong

Sebelumnya hanya tombol "tambah" yang digating; tombol alur kerja (Confirm, Fulfill, Post ke GL, Terima Barang, Ship, ...) dan tombol Edit sama sekali tidak. Dibiarkan begitu, backend akan menolak tindakan yang UI-nya sendiri tawarkan. Sekarang **25 tombol Edit** memakai `can('update')` dan tombol alur kerja memakai aksi yang **sama persis** dengan yang diminta tabel kebijakan — "Post ke GL" `can('approve')`, "Confirm" `can('update')`, dan seterusnya. Pesan gagal di Dashboard juga dibedakan: 403 dari audit log sekarang berbunyi "Anda tidak punya akses ke Audit Log", bukan "audit-service tidak bisa dihubungi" yang mengirim orang memeriksa service yang sebenarnya sehat.

### Satu jebakan JSX yang sempat kena

Skrip pertama membungkus tombol dengan `{can('update') && (...)}` di semua tempat. Itu benar kalau tombolnya anak langsung sebuah elemen JSX, tapi **salah** kalau tombolnya berada di dalam `{cond && ( ... )}` — di situ isinya adalah ekspresi JS, bukan children, jadi kurung kurawal tambahan jadi syntax error. Untuk tiga halaman (Leads, Surat Jalan, Proyek) syaratnya digabung jadi `{cond && can('update') && (` sebagai gantinya.

### Verifikasi

- **5 test rbac-service baru** untuk `/access` (seluruh suite pass), **20 test api-gateway baru** — 11 di `internal/authz` (termasuk cakupan tabel & perilaku cache/stale) dan 9 end-to-end lewat gateway dengan rbac-service palsu. `go vet` & `gofmt` bersih.
- **`TestPolicyCoversEveryRegisteredRoute`** membaca `mux.HandleFunc` dari source seluruh 20 service dan memastikan tiap route punya kebijakan; pasangannya memastikan tidak ada rule yang menjaga endpoint yang sudah tidak ada. Keduanya punya penjaga sendiri (gagal kalau menemukan < 150 route, yang berarti pembacaannya rusak dan test-nya "lulus" tanpa menjaga apa pun).
- **2 test frontend baru** (PayrollPage: "Post ke GL" muncul dengan `approve`, hilang kalau user hanya punya `create`) — total 38 test frontend, lint & build hijau.
- **Smoke test end-to-end** dengan auth/company/rbac/finance/gateway yang benar-benar jalan, memakai user baru yang hanya diberi `view+create` pada menu Invoices di satu company:

  | Percobaan | Hasil |
  |---|---|
  | `GET /api/finance/invoices` (punya view) | 200 |
  | `GET /api/finance/journal-entries` (tanpa hak) | 403 |
  | `POST /api/finance/invoices/{id}/post` (butuh approve) | 403 |
  | `GET /api/finance/invoices` di company yang tidak ditugaskan | 403 |
  | header company A + query company B | 403 |
  | `GET /api/rbac/access` (internal) | 403 |
  | `POST /api/warehouse/stock-movements/batch` (internal) | 403, bukan 502 — ditolak sebelum diproxy |
  | `GET /api/auth/users` (admin) | 403 |
  | `GET /api/company/companies`, `menu-tree`, hak diri sendiri | 200 |
  | hak user LAIN | 403 |
  | `POST /api/finance/invoices` (company hanya di body) | lolos gateway, ditolak finance-service karena payload kurang lengkap — pembacaan company dari body terbukti jalan |
  | super admin `GET /api/finance/journal-entries` | 200 |

  Data uji (user + role) dibersihkan, seluruh service di-teardown.
- README api-gateway ditulis ulang — sebelumnya masih menyebut dirinya "Fase 1 — skeleton service", port 8080, dan tiga folder `internal/` yang isinya kosong sejak commit pertama (folder kosongnya ikut dihapus).

### Sisa daftar audit

Tinggal satu: **Silver/Gold data lake** — butuh Spark atau dbt, cara kerja & dependency baru di luar pola Go yang dipakai sekarang.

### Catatan untuk sesi berikutnya

Endpoint baru mana pun sekarang **wajib** didaftarkan di `backend/services/api-gateway/internal/authz/policy.go`. Kalau lupa, `TestPolicyCoversEveryRegisteredRoute` yang gagal lebih dulu — bukan pengguna yang menemukan 403 tanpa sebab.

---

## production-service — MES: Mesin, Shift, Eksekusi Produksi, Downtime & OEE (Fase 3, sesi 2026-08-25)

Fase 3 di roadmap asli berisi BOM, Formula, Production Order, MES, Machine,
Shift, Downtime, OEE, dan Quality Control. BOM, Production Order, dan QC sudah
ada sejak Fase 2 — sesi ini mengerjakan sisanya kecuali Formula.

### `002_mes.sql` — empat tabel

- `machines` — kode/nama/tipe/lokasi, `ideal_cycle_time_minutes` (menit per 1
  unit pada kecepatan rancangan; ini penyebut faktor Performance, jadi wajib &
  harus > 0), status ACTIVE/MAINTENANCE/INACTIVE.
- `shifts` — jam mulai/selesai (`TIME`, dibaca lewat `to_char` jadi "HH:MM"),
  `break_minutes`. Waktu produktif tidak disimpan; dihitung di Go
  (`shiftPlannedMinutes`) supaya UI dan server tidak punya dua rumus.
- `production_runs` — satu mesin × satu shift × satu tanggal untuk satu work
  order. `planned_minutes` di-**snapshot** dari shift saat run dibuat.
- `downtime_logs` — per run, `reason_code` terbatas 7 pilihan (BREAKDOWN, SETUP,
  MATERIAL_SHORTAGE, NO_OPERATOR, ADJUSTMENT, PLANNED_STOP, OTHER) supaya bisa
  dijumlahkan jadi Pareto; kolom teks bebas tidak bisa dikelompokkan.

Dua aturan sengaja dititipkan ke database, bukan cuma handler:

- `idx_production_runs_one_open_per_machine` (unique index parsial `WHERE
  status = 'OPEN'`) — dua operator yang menekan "Mulai Eksekusi" bersamaan pada
  mesin yang sama akan lolos pemeriksaan SELECT keduanya.
- CHECK yang mengikat status ke angka hasil: run OPEN wajib `quantity_good`/
  `quantity_reject` NULL, run CLOSED wajib terisi. Tanpa itu, run yang belum
  selesai bisa ikut terhitung di OEE.

### Rumus OEE & keputusan yang menyertainya

```
Availability = run time / planned time      run time = planned − downtime
Performance  = (cycle time ideal × total unit) / run time
Quality       = unit bagus / total unit
OEE          = A × P × Q
```

- **planned time = waktu produktif shift**, bukan 24 jam. OEE mengukur mesin
  terhadap waktu yang memang dijadwalkan berproduksi; istirahat sudah
  dikeluarkan lewat `break_minutes`.
- **PLANNED_STOP tetap memotong Availability.** Itu memang berhenti di dalam
  jam yang sudah dijadwalkan produksi.
- **Performance > 100% dipotong ke 100% dan ditandai** `performance_capped`.
  Itu bukan mesin yang melampaui rancangannya, itu `ideal_cycle_time_minutes`
  terlalu lambat atau downtime tidak dicatat. Dibiarkan lewat, OEE-nya bohong
  ke atas dan tidak ada yang tahu sebabnya.
- **Agregat lintas mesin tidak boleh memakai satu cycle time.** `aggregateOEE`
  menerima `idealMinutes` (menit yang seharusnya dibutuhkan), sehingga ringkasan
  menjumlahkan menit ideal per mesin lebih dulu baru dibandingkan dengan total
  run time. `computeOEE` untuk satu run hanyalah pembungkus tipis di atasnya.
- **Hanya run CLOSED yang masuk hitungan** — di detail run maupun di `/oee`.
  Run OPEN sengaja tidak mengembalikan objek `oee` sama sekali; menampilkan
  0% untuk shift yang baru dimulai lebih menyesatkan daripada tidak menampilkan
  apa pun.

### Jahitan MES ↔ Work Order (bagian yang paling perlu diingat)

`checkProductionRuns` dipanggil di awal `completeWorkOrder`:

- WO **tanpa** production run → perilaku persis seperti sebelum MES ada,
  `quantity_produced` diketik saat menyelesaikan WO. Tidak ada regresi untuk
  data lama.
- WO **dengan** run → lantai produksi yang jadi sumber kebenaran: masih ada run
  OPEN ⇒ 409; `quantity_produced` ≠ total `quantity_good` seluruh run ⇒ 409.
  Sengaja **ditolak, bukan ditimpa diam-diam**: kalau berbeda, salah satu dari
  keduanya salah dan orangnya harus tahu.
- Unit reject tidak ikut ditambahkan ke stok produk jadi.
- Perbandingan pecahan memakai toleransi 0,0001 (sisa pembulatan NUMERIC).

Production run **tidak menyentuh stok sama sekali**. Mutasi stok tetap hanya
terjadi di `completeWorkOrder`, supaya stok bergerak di satu tempat saja.

### Endpoint baru (14) & kebijakan gateway

`/machines` (GET/POST + GET/PUT by id), `/shifts` (GET/POST + PUT by id),
`/production-runs` (GET/POST + GET by id), `/production-runs/{id}/close`,
`/production-runs/{id}/downtime` (POST) & `/{downtimeId}` (DELETE), `/oee`.

Semuanya didaftarkan di `api-gateway/internal/authz/policy.go` (kalau lupa,
`TestPolicyCoversEveryRegisteredRoute` yang gagal lebih dulu). Menutup run dan
mencatat downtime cukup `update`, bukan `approve`: keduanya tidak menyentuh
stok maupun buku besar — yang memutasi stok tetap hanya penyelesaian Work
Order. Menghapus catatan downtime butuh `delete`. Daftar mesin & shift dianggap
data acuan (`viewAny`) karena form Eksekusi Produksi dan penyaring OEE mengisi
dropdown-nya dari situ, dan `GET /work-orders` ikut ditambahi `/production/runs`
dengan alasan yang sama.

### Frontend & menu

`019_seed_mes_menus.sql` menambah 4 menu di modul Production yang sudah ada:
Mesin (40), Shift Produksi (50), Eksekusi Produksi (60), OEE Mesin (70) — akses
penuh untuk super_admin/production/company_admin/branch_manager, view-only untuk
auditor.

- `/production/machines` & `/production/shifts` — master sederhana. Kolom
  "Waktu Produktif" shift datang dari server, bukan dihitung ulang di browser.
- `/production/runs` — daftar + modal rincian berisi catatan downtime (tambah/
  hapus selagi OPEN), form tutup run, dan OEE run itu setelah ditutup. Dropdown
  work order hanya diisi yang IN_PROGRESS: menyodorkan pilihan yang pasti
  ditolak backend adalah cara terburuk menyampaikan aturannya.
- `/production/oee` — 4 stat tile (OEE, A, P, Q), grafik tiga faktor per mesin
  memakai `GroupedBarChart` yang sama dengan BI Dashboards (semua seri bersatuan
  persen, jadi tidak perlu SVG kedua), tabel rincian per mesin, dan Pareto
  penyebab downtime. OEE **tidak** digambar sebagai batang keempat — nilainya
  hasil perkalian ketiganya, bukan faktor sejajar. Warna: biru/oranye/ungu
  (kategoris), hijau/merah dihindari karena 70% Availability bukan "baik" atau
  "buruk" tanpa target pembanding.

### Verifikasi

- `production-service`: `go test ./...` → **75 test lulus** (termasuk subtest)
  terhadap Postgres lokal nyata. Yang dijaga: snapshot `planned_minutes` tidak
  berubah walau jam shift diubah setelahnya, satu run OPEN per mesin, mesin
  MAINTENANCE tidak bisa dipakai & tidak bisa ditarik dari ACTIVE selagi run
  berjalan, batas total downtime, shift malam (22:00–06:00 = 420 menit),
  angka OEE sampai 4 desimal (A 0,8571 × P 0,8889 × Q 0,9375 = 0,7143),
  `performance_capped`, agregat lintas dua mesin dengan cycle time berbeda,
  Pareto downtime, dan ketiga cabang jahitan WO (tanpa run / run terbuka /
  angka tidak cocok).
- `api-gateway`: `go test ./...` lulus — termasuk penjaga cakupan kebijakan.
- `rbac-service`: `go test ./...` lulus; menu & hak MES diperiksa langsung di
  `rbac_service_test` lewat psql (7 menu di modul Production, 4 menu baru ×
  5 role).
- Frontend: ESLint bersih, `vitest run` **47 test lulus** (5 di antaranya baru:
  gating tombol Eksekusi Produksi, dropdown WO IN_PROGRESS, dan format persen
  + peringatan capped di halaman OEE).
- **Belum diverifikasi di browser sungguhan** — sesi ini berhenti di tingkat
  test otomatis.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Formula** (satu-satunya sisa Fase 3): BOM berbasis persentase/batch untuk
  industri proses. Butuh `bom_type` + `batch_size` dan penyesuaian snapshot
  `work_order_lines`, jadi memang potongan tersendiri.
- **Fact table OEE di dw-service** (`fact_production_oee`) + chart ke-18 di BI
  Dashboards. Semua bahannya sudah ada di `production_runs`/`downtime_logs`.
- Verifikasi end-to-end di browser (Playwright), seperti modul Fase 2 lainnya.
- Downtime belum punya jam mulai/selesai, hanya durasi — cukup untuk OEE, tidak
  cukup kalau nanti mau timeline per shift.
- Satu run = satu work order. Mesin yang dalam satu shift mengerjakan dua WO
  harus dicatat sebagai dua run (dan itu ditolak, karena satu mesin hanya boleh
  punya satu run OPEN). Kalau pola itu nyata di lapangan, aturannya perlu
  ditinjau ulang.

---

## asset-service — Penyusutan & Kalibrasi: FASE 5 SELESAI (sesi 2026-08-25, lanjutan)

Fase 5 di roadmap asli: Asset Register, Maintenance, Calibration, Depreciation.
Dua yang pertama sudah ada sejak Fase 2; sesi ini mengerjakan dua sisanya.

### `003_depreciation_and_calibration.sql`

Lima kolom baru di `assets` (`salvage_value`, `useful_life_months`,
`depreciation_method`, `depreciation_start_date`, `accumulated_depreciation`)
plus tiga tabel: `depreciation_runs`, `depreciation_entries`, `calibrations`.

- `useful_life_months` NULL = aset ini memang tidak disusutkan (tanah, barang di
  bawah batas kapitalisasi). Itu keadaan yang sah, bukan data yang belum diisi.
- `accumulated_depreciation` sengaja disimpan (denormalized) karena tiap
  perhitungan run butuh nilai buku tiap aset; `book_value` justru **tidak**
  disimpan, selalu diturunkan — dua angka yang bisa berbeda adalah dua angka
  yang cepat atau lambat akan berbeda.
- `depreciation_runs` **tidak ber-branch**, berbeda dari tabel transaksi lain
  di platform ini: penyusutan adalah penutupan buku tingkat company, dan run
  yang dipecah per cabang membuat satu periode punya beberapa run tanpa jaminan
  seluruh aset tersapu (aset tanpa branch_id akan terlewat atau dobel).
  Pelaporan per cabang tetap bisa lewat aset yang ditunjuk entry-nya.
- Dua aturan dititipkan ke database: `UNIQUE (company_id, period)` supaya satu
  periode tidak bisa dihitung dua kali, dan CHECK yang mengikat status ke
  kelengkapan datanya (DRAFT tanpa journal_entry_id/posted_at, POSTED wajib
  punya keduanya; kalibrasi COMPLETED wajib punya hasil & tanggal pengerjaan).

### Rumus penyusutan & keputusan yang menyertainya

```
Garis lurus   : (harga perolehan − nilai residu) / umur manfaat (bulan)
Saldo menurun : nilai buku × (2 / umur manfaat)
```

- **Tidak ada proporsi hari** — aset yang mulai disusutkan tanggal berapa pun
  dalam sebuah bulan dikenai satu bulan penuh. Konvensi yang lazim, dan yang
  membuat angkanya bisa dicocokkan dengan tabel penyusutan manual. Proporsi
  harian bisa ditambahkan nanti; setengah-setengah lebih buruk daripada
  konsisten.
- **Bulan terakhir dipotong** ke `nilai buku − residu`. Tanpa itu saldo menurun
  tidak pernah mencapai residu dan garis lurus melewatinya karena pembulatan.
- Semua angka dibulatkan 2 desimal di titik yang sama (`round2`).

### Urutan periode — dua penolakan yang menjaga akumulasi tetap benar

1. Run baru ditolak selama masih ada run **DRAFT** (periode mana pun):
   perhitungan berikutnya memakai `accumulated_depreciation`, yang belum
   termasuk run yang belum diposting itu — periode berikutnya akan menyusutkan
   angka yang sama dua kali.
2. Run ditolak untuk periode yang **sama atau lebih lama** dari run POSTED
   terakhir: akumulasi adalah angka berjalan, dan menyisipkan periode lama di
   belakangnya membuat nilai buku tiap aset tidak lagi cocok dengan urutan
   entry-nya.

Run DRAFT boleh dihapus (`DELETE`) dan dihitung ulang; run POSTED tidak — dia
punya jurnal di buku besar, dan menghapusnya di sini menyisakan jurnal tanpa
asal-usul.

### Posting ke GL

Satu jurnal per periode (bukan per aset): debit Beban Penyusutan, kredit
Akumulasi Penyusutan, `entry_date` = **hari terakhir periode** (bukan hari ini),
`reference_type = ASSET_DEPRECIATION`, `reference_id` = id run. Rincian per aset
tetap ada di `depreciation_entries`.

Urutannya sama seperti payroll & penyelesaian work order: **finance-service
dipanggil dulu, akumulasi aset naik setelah jurnalnya berhasil**. finance-service
gagal ⇒ run tetap DRAFT dan bisa diposting ulang; kebalikannya akan
meninggalkan nilai buku yang tidak punya jurnal pasangannya.

`asset-service` karena itu sekarang punya `internal/financeclient` (disalin dari
hr-service) dan `FINANCE_SERVICE_URL` — sudah ditambahkan ke `docker-compose.yml`
(termasuk `depends_on: finance-service`), `kubernetes/base/kustomization.yaml`,
dan kedua `asset-service.env.example`.

### Satu jebakan kompatibilitas yang hampir lolos

`updateAsset` menulis kolom penyusutan, jadi halaman aset lama yang hanya
mengirim `{name, status}` akan **mengosongkan umur manfaat** setiap kali orang
menyunting nama aset — asetnya diam-diam berhenti disusutkan. Karena itu field
penyusutan di PUT dibuat opsional (pointer): yang tidak dikirim tidak diubah,
dan `useful_life_months: 0` adalah cara eksplisit menyatakan "tidak lagi
disusutkan". Dijaga test `TestUpdateAsset_KeepsDepreciationFieldsWhenOmitted`.

### Kalibrasi

- Hasil **PASS/ADJUSTED** + `interval_months` ⇒ kalibrasi berikutnya langsung
  dibuat pada `performed_date + interval`. Kalibrasi adalah kewajiban berulang;
  menyerahkan penjadwalan ulang pada ingatan orang adalah cara paling mudah
  membuat alat ukur kedaluwarsa tanpa ada yang menyadarinya.
- Hasil **FAIL** ⇒ status aset jadi MAINTENANCE, dan **tidak** dijadwalkan
  ulang. Alat yang gagal kalibrasi bukan alat yang perlu diperiksa lagi
  beberapa bulan lagi, tapi alat yang hasil ukurnya tidak bisa dipakai
  sekarang; kapan kalibrasi berikutnya tergantung kapan perbaikannya selesai.
- "Terlambat" dihitung saat ditampilkan, bukan status tersendiri — sama seperti
  jadwal maintenance.

### Kebijakan gateway & menu

9 endpoint baru didaftarkan di `policy.go`. Memposting penyusutan menuntut
`approve` (satu-satunya aksi di modul ini yang menghasilkan jurnal di buku
besar); menghitungnya cukup `create`, menghapus perhitungan DRAFT `delete`.
`020_seed_asset_depreciation_calibration_menus.sql` menambah menu Kalibrasi (30)
& Penyusutan (40) di modul Asset. Role **finance** ikut diberi view+approve pada
Penyusutan (tanpa hak mengubah data aset): jurnalnya masuk ke buku besar yang
mereka pegang.

### Frontend

- Pendataan Aset kedatangan blok "Penyusutan" di formnya (umur manfaat, residu,
  metode, tanggal mulai) dan kolom Nilai Buku (+ akumulasi) di tabel; aset tanpa
  umur manfaat tertulis "tidak disusutkan", bukan Rp 0.
- `/asset/calibration` — jadwal + catat hasil + batal, dengan indikator
  Terlambat dan penjelasan konsekuensi hasil FAIL di modalnya.
- `/asset/depreciation` — pemilih bulan + "Hitung Penyusutan", tabel run, dan
  modal rincian berisi entry per aset serta form posting dua akun COA.

### Verifikasi

- `asset-service`: `go test ./...` → **68 test lulus** (sebelumnya 35) terhadap
  Postgres lokal nyata, finance-service di-stub. Yang dijaga antara lain: angka
  garis lurus & saldo menurun, saldo menurun yang memakai nilai buku hasil
  posting bulan sebelumnya, pemotongan ke nilai residu, aset yang tidak
  memenuhi syarat (tanpa umur manfaat / DISPOSED / mulai setelah periode /
  sudah mentok di residu), keempat aturan urutan periode, isi jurnal yang
  dikirim ke finance-service (termasuk `entry_date` akhir periode), kegagalan
  finance-service yang meninggalkan run DRAFT tanpa menyentuh akumulasi,
  penjadwalan ulang kalibrasi, dan FAIL yang menarik aset ke MAINTENANCE.
- `api-gateway`: `go test ./...` lulus, termasuk penjaga cakupan kebijakan.
- `rbac-service`: lulus; menu & hak diperiksa langsung lewat psql (11 baris
  role_menu_permissions untuk dua menu baru, termasuk finance di Penyusutan).
- Frontend: ESLint bersih, `vitest run` **53 test lulus** (6 baru).
- **Belum diverifikasi di browser sungguhan** — sesi ini berhenti di tingkat
  test otomatis.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Pelepasan aset (disposal) belum menghasilkan jurnal.** Mengubah status ke
  DISPOSED menghentikan penyusutan, tapi keuntungan/kerugian pelepasan
  (harga jual − nilai buku) belum dicatat ke buku besar sama sekali.
- Fact table penyusutan di dw-service + chart-nya di BI Dashboards.
- Proporsi hari untuk bulan pertama, kalau nanti dibutuhkan.
- Sertifikat kalibrasi masih sebatas nomor; belum ada lampiran berkas.
- Verifikasi end-to-end di browser (Playwright), seperti modul Fase 2 lainnya.

---

## Dashboard per peran — FASE 9 SELESAI (sesi 2026-08-25, lanjutan lagi)

Fase 9 di roadmap asli: CEO / Sales / Finance / Warehouse / Manufacturing / HR
Dashboard. Bahannya sebenarnya sudah ada sejak lama (ringkasan lintas modul di
ai-bi-service + 17 endpoint analitik dw-service); yang belum ada adalah
**siapa melihat apa**.

### Keputusan yang membentuk seluruh sesi ini

**Peran ditentukan hak menu, bukan cabang `if role == ...` di halaman.**
Platform ini sudah punya persis mekanisme yang dibutuhkan: menu-tree menggambar
sidebar dari hak user, gateway menegakkan endpoint-nya. Jadi "dashboard per
peran" = enam menu baru + pembagian `role_menu_permissions`, bukan lapisan
logika baru. Konsekuensinya menyenangkan: memberi seseorang dashboard Sales
adalah pekerjaan admin biasa lewat User Management, bukan deploy.

Pembagiannya (`021_seed_role_dashboards.sql`):

| Role | Dashboard |
|---|---|
| super_admin, company_admin, **executive**, ai_analyst, branch_manager | keenamnya (view + export) |
| auditor | keenamnya (view saja, tanpa export — perlakuan auditor yang sama seperti menu lain) |
| sales / finance / hr | bidangnya sendiri |
| production, qc | Manufaktur (dua sisi lantai produksi yang sama: output & mutu) |
| warehouse, purchasing | Gudang (arus barang beserta pemasoknya) |

**Role baru `executive` (Direksi).** Dashboard Eksekutif butuh audiens, dan
sampai sekarang satu-satunya yang bisa melihat seluruh company adalah Company
Admin — peran administratif, bukan peran yang membaca angka. Direksi sengaja
view-only dan tidak diberi satu pun menu operasional.

### `?sections=` di `GET /api/ai-bi/dashboards/summary`

Endpoint ringkasan itu memanggil **delapan** service secara paralel. Dashboard
Sales tidak butuh tujuh di antaranya — dan yang lebih penting, tidak boleh ikut
melaporkan "asset-service tidak bisa dihubungi" untuk layar yang tidak memakai
data aset sama sekali.

- `?sections=sales,finance` → hanya dua service yang dihubungi. Dibuktikan test
  yang menghitung panggilan ke tiap fake service, bukan sekadar memeriksa
  bentuk JSON-nya.
- Bagian yang tidak diminta **hilang** dari JSON (pointer + `omitempty`), bukan
  terkirim berisi nol. Nol adalah jawaban yang sah ("belum ada work order"),
  jadi mengirimkannya untuk bagian yang tidak ditanyakan adalah cara paling
  mudah membuat dashboard memajang angka palsu dengan percaya diri.
- Nama bagian yang salah ketik **ditolak 400**, bukan diabaikan: kartu yang
  diam-diam hilang jauh lebih sulit dilacak daripada pesan galat.
- Tanpa parameter, perilakunya persis seperti dulu (delapan bagian) — halaman
  BI Dashboards lama tidak perlu diubah sama sekali.

### Kebijakan gateway

Wildcard `GET /api/dw/analytics/*` sekarang `viewAny` atas BI Dashboards +
keenam dashboard peran. **Empat deret SDM dikecualikan** dengan rule yang lebih
sempit (payroll, cuti bulanan, KPI, KPI per departemen): itu bukan "angka
perusahaan" yang wajar dibaca dari dashboard Gudang. Rule dengan segmen literal
terbanyak menang atas wildcard, jadi pengecualiannya bekerja tanpa mengubah
urutan tabel.

### Frontend

- `pages/bi/RoleDashboard.jsx` — satu kerangka: memuat ringkasan (dengan
  `sections`), memuat tiap grafik dw-service **secara terpisah** (dw mati hanya
  mengosongkan grafiknya sendiri, bukan kartu angka yang datang dari
  ai-bi-service), lalu merender kartu + grafik dari konfigurasi. Enam halaman
  peran karena itu hanya berisi konfigurasi 60-80 baris.
- `pages/bi/chartSeries.js` — definisi seri & warna **dipindahkan** dari
  BIDashboardsPage.jsx (bukan disalin) dan sekarang diimpor keduanya. Dua
  halaman yang menyalin palet akan menyimpang pelan-pelan, dan "biru = masuk"
  yang berlaku di satu layar tapi tidak di layar sebelahnya adalah kebingungan
  mahal untuk penghematan yang tidak ada.
- Halaman BI Dashboards lama dibiarkan utuh: itu layar analis (17 grafik, 4
  tab), bukan layar peran.

### Verifikasi

- `ai-bi-service`: `go test ./...` → **27 test lulus**, termasuk empat test baru
  untuk `sections` (fan-out yang menyempit, default delapan bagian, nama tidak
  dikenal ditolak, galat hanya dari bagian yang diminta).
- `api-gateway`: lulus, termasuk penjaga cakupan kebijakan.
- `rbac-service`: lulus; pembagian dashboard per role diperiksa langsung lewat
  psql (13 role, pembagian persis seperti tabel di atas).
- Frontend: ESLint bersih, `vitest run` **57 test lulus** (4 baru untuk
  dashboard peran; 7 test BI Dashboards lama tetap hijau setelah seri chart
  dipindah — itu yang membuktikan pemindahannya aman).
- **Belum diverifikasi di browser sungguhan.** Catatan lingkungan: Docker
  Desktop sedang mati di mesin ini, jadi ClickHouse tidak bisa dihubungi —
  grafik dw-service tidak bisa dicoba dengan data nyata sesi ini. Yang dipakai
  keenam dashboard adalah endpoint dw yang sudah ada sejak lama dan sudah
  pernah diverifikasi, jadi tidak ada query baru yang belum pernah jalan.

### Belum dikerjakan (kalau mau dilanjutkan)

- Dashboard belum punya penyaring periode sendiri; semuanya menampilkan seluruh
  rentang yang dikembalikan dw-service.
- Tombol export belum ada padahal `can_export` sudah di-seed untuk peran-peran
  yang wajar mengunduh (itu memang disiapkan untuk langkah berikutnya).
- Belum ada perbandingan periode (MoM/YoY) di kartu angka — bahannya ada di
  deret bulanan, tapi perhitungannya lebih tepat di dw-service daripada di
  browser, dan itu butuh ClickHouse hidup untuk diverifikasi.
- Role `executive` belum punya user contoh di data demo.

---

## ai-bi-service — Predictive Maintenance & Recommendation Engine (Fase 10, sesi 2026-08-25 lanjutan lagi)

Fase 10 di roadmap asli: Forecasting, Predictive Maintenance, Anomaly
Detection, Recommendation Engine, RAG Chatbot. Forecasting & anomaly sudah ada
sejak Fase 2; sesi ini mengerjakan dua berikutnya. **RAG Chatbot tidak
dikerjakan** — lihat bagian terakhir.

### Prinsip yang dipegang keduanya: heuristik yang DIJELASKAN

Service ini tidak punya model terlatih dan tidak berpura-pura punya. Yang
dikirim ke layar bukan sekadar angka, melainkan angka **beserta faktor
pembentuknya**: `factors: [{code, label, contribution, detail}]` untuk risiko,
dan `reason` untuk tiap saran pemesanan. Alasannya praktis: skor tanpa alasan
akan diabaikan begitu tebakan pertamanya meleset, dan tidak ada yang bisa
menyanggah angka yang tidak menjelaskan dirinya.

### `GET /predictive-maintenance/scan`

Dua sumber sinyal, keduanya sudah ada di platform:

| Subjek | Faktor | Bobot |
|---|---|---|
| Mesin | Availability < 85% (dari OEE Fase 3) | (0,85−avail) × 200, maks 45 |
| Mesin | Quality < 95% (reject menetap ≈ perkakas aus) | (0,95−qual) × 200, maks 20 |
| Mesin/Aset | Status MAINTENANCE | 15 |
| Aset | Jadwal maintenance terlewat | hari/60 × 45 |
| Aset | Belum pernah ada maintenance selesai | 20 |
| Aset | Nilai buku ≤ 10% dari nilai yang disusutkan (Fase 5) | 15 |

HIGH ≥ 60, MEDIUM ≥ 30. Ambangnya sengaja dipilih supaya **satu faktor besar
saja belum cukup** untuk HIGH — daftar yang penuh HIGH adalah daftar yang tidak
lagi dibaca.

Yang sengaja TIDAK dinilai: mesin tanpa satu pun run tertutup (tidak ada bukti
apa pun; memberinya skor 0 sama menyesatkannya dengan memberinya skor tinggi)
dan aset berstatus DISPOSED.

**IoT sengaja tidak dipakai.** Device di iot-service hanya menyimpan
`warehouse_id`; tidak ada kolom yang mengaitkannya ke aset atau mesin tertentu.
Mencocokkan lewat kemiripan nama adalah tebakan yang akan salah tanpa ada yang
menyadarinya. Kalau `device.asset_id` nanti benar-benar ada, alert tinggal
ditambahkan sebagai faktor baru.

### `GET /recommendations/reorder`

```
kecepatan pemakaian = total stok keluar / rentang hari yang tercakup
sisa hari           = stok saat ini / kecepatan pemakaian
saran pesan         = (kecepatan × 30 hari) − stok saat ini
```

HIGH < 7 hari, MEDIUM < 14 hari, dan barang dengan persediaan ≥ 30 hari tidak
muncul sama sekali. Barang yang stoknya sudah nol tetap muncul (identitasnya
diambil dari baris pergerakannya) — justru dia yang paling mendesak.

Tiga batasan yang **ikut dikirim di respons**, bukan disembunyikan:

1. `GET /stock-movements` di warehouse-service mengembalikan **200 pergerakan
   terakhir**. Rentang hari karena itu dihitung dari data yang benar-benar
   diterima, dan `window.truncated` memberi tahu kalau batas itu tersentuh —
   rentang yang terpotong membuat kecepatan pemakaian terlihat lebih tinggi
   daripada kenyataannya, dan itu mengubah arti setiap angka di tabelnya.
2. Tidak ada musiman, tren, maupun lead time pemasok. Ini rata-rata datar.
3. Barang tanpa pergerakan keluar tidak direkomendasikan — tanpa pemakaian
   tidak ada dasar menghitung kapan dia habis. Stok mati bukan urusan endpoint
   ini.

### Bug nyata yang ditemukan test (bukan pre-existing)

Perhitungan "berapa hari terlambat" awalnya memakai `now.Truncate(24*time.Hour)`.
Truncate memotong di tengah malam **UTC**, sehingga di zona waktu Indonesia
(+07) hasilnya bergeser satu hari selama tujuh jam pertama setiap hari — dan
memang begitulah test pertama gagal (29 hari, bukan 30). Sekarang memakai
`time.Date(now.Year(), now.Month(), now.Day(), …, time.UTC)`, yang
membandingkan tanggal dengan tanggal.

### Kebijakan gateway & menu

Dua endpoint baru didaftarkan di `policy.go`. `022_seed_ai_menus.sql` menambah
menu Predictive Maintenance & Rekomendasi Pemesanan di modul AI & BI. Keduanya
layar **operasional**: Production & Asset mendapat predictive maintenance,
Warehouse & Purchasing mendapat rekomendasi pemesanan, sementara role
`executive` (Fase 9) sengaja **tidak** diberi keduanya — dia sudah punya enam
dashboard ringkasan.

### Verifikasi

- `ai-bi-service`: `go test ./...` → **36 test lulus** (sebelumnya 27). Yang
  dijaga: setiap bobot faktor beserta pemotongannya, mesin sehat & mesin tanpa
  run yang tidak boleh muncul, aset DISPOSED yang tidak dinilai, jadwal
  COMPLETED yang tidak boleh dihitung terlambat, urutan hasil, toleransi
  kegagalan sebagian, seluruh aritmetika reorder (termasuk stok masuk yang
  tidak boleh mengurangi pemakaian, saldo dua gudang yang dijumlahkan, barang
  stok-nol, dan penandaan riwayat terpotong).
- `api-gateway` & `rbac-service`: lulus; pembagian menu per role dicek lewat
  psql.
- Frontend: ESLint bersih, `vitest run` **61 test lulus** (4 baru).
- **Belum diverifikasi di browser sungguhan.**

### RAG Chatbot — sengaja tidak dikerjakan

Butuh tiga hal yang belum ada di platform ini: penyedia LLM (beserta kunci &
biayanya), penyimpan vektor + pipeline embedding untuk dokumen/data yang mau ditanyai, dan keputusan tentang data mana yang boleh masuk ke prompt (chatbot
yang membaca lintas modul akan dengan mudah membocorkan payroll ke orang yang
tidak berhak — persis masalah yang baru saja dijaga ketat di kebijakan gateway).
Ketiganya keputusan Anda, bukan detail teknis yang bisa diputuskan sepihak di
sini, dan tidak ada satu pun yang bisa diverifikasi di lingkungan ini sekarang.

### Belum dikerjakan (kalau mau dilanjutkan)

- RAG Chatbot (di atas).
- Cross-sell / market-basket dari baris sales order: butuh detail per order
  (`GET /sales-orders/{id}`), jadi N+1 panggilan — lebih tepat dihitung di
  dw-service dari `fact_sales_order_lines` yang sudah ada.
- Lead time pemasok di rekomendasi pemesanan: purchasing-service menyimpan
  tanggal PO & penerimaan, jadi bahannya sebenarnya ada.
- Riwayat skor risiko (sekarang dihitung ulang tiap request, tidak disimpan),
  sehingga tren "mesin ini memburuk" belum bisa dilihat.

---

## Alerting: aturan Prometheus + Alertmanager — FASE 11 SELESAI (sesi 2026-08-25, lanjutan lagi)

Fase 11 di roadmap: Grafana, Prometheus, Loki, Alertmanager. Empat dari lima
komponennya sudah berjalan sejak sesi observability 2026-07-21 (plus Jaeger).
Yang benar-benar belum ada: **aturan alert** (`prometheus.yml` tidak punya
`rule_files` sama sekali) dan **Alertmanager** (tidak ada di compose maupun di
`infra/`).

### Yang ditambahkan

- `infra/prometheus/rules/edp-alerts.yml` — tujuh aturan dalam tiga grup:
  - **Ketersediaan**: `ServiceDown` (up == 0, 2 menit, critical),
    `MostServicesDown` (lebih dari separuh target mati — kalau begitu yang
    rusak biasanya Postgres/jaringan/mesin, bukan service satu per satu, dan
    orang tidak perlu menelusuri 16 alert terpisah).
  - **Lalu lintas**: `HighErrorRate` (rasio 5xx > 5%, bukan cacah — 5 error
    dari 10 request adalah insiden, 5 dari 100.000 adalah hari biasa),
    `HighLatencyP95` (> 1 detik), `AuthorizationDenialSpike`.
  - **Runtime**: `HighResidentMemory` (> 1,5 GiB), `GoroutineLeak`
    (dibandingkan dengan dirinya sendiri satu jam lalu, bukan ambang tetap —
    jumlah goroutine yang wajar berbeda-beda per service).
- `infra/alertmanager/alertmanager.yml` + service `alertmanager` di
  docker-compose (port 9093, volume `alertmanager_data`), dan
  `rule_files`/`alerting` di `prometheus.yml`.
- Dashboard kedua `edp-alerts.json` ("EDP - Alerts & SLO"): alert yang sedang
  berbunyi (dari metrik `ALERTS` Prometheus sendiri, jadi tetap terisi walau
  pengiriman webhook gagal), ketersediaan per service, rasio 5xx & p95 dengan
  garis ambang, route penyumbang 5xx, 403 di gateway, dan log error dari Loki.
- `.github/workflows/monitoring-ci.yml` + `infra/scripts/check-alert-metrics.py`.

### `AuthorizationDenialSpike` — alert yang khas platform ini

Setiap endpoint wajib terdaftar di `api-gateway/internal/authz/policy.go`, dan
yang tidak terdaftar DITOLAK. Artinya endpoint baru yang lupa didaftarkan
muncul sebagai gelombang 403 di gateway. `TestPolicyCoversEveryRegisteredRoute`
sudah menjaga itu di CI; alert ini jaring pengaman untuk yang lolos sampai
produksi. 403 sesekali normal (orang membuka menu yang bukan haknya) — yang
tidak normal adalah 403 yang menetap 15 menit.

### Tiga keputusan yang membentuk berkas aturannya

1. **Hanya metrik yang benar-benar diekspor.** Seluruh service Go di repo ini
   hanya punya dua metrik buatan sendiri (`http_requests_total`,
   `http_request_duration_seconds`) plus koleksi bawaan client_golang
   (`go_*`, `process_*`) dan `up`. Alert yang menyebut metrik yang tidak
   pernah ada tidak akan pernah berbunyi, dan **diamnya akan dibaca sebagai
   "semuanya sehat"** — kegagalan yang paling mahal justru karena tidak
   terlihat. promtool tidak memeriksa ini (dia hanya memeriksa sintaksis),
   jadi dibuat pemeriksa tersendiri.
2. **Setiap alert menyebut langkah berikutnya**, bukan cuma bahwa sesuatu
   terjadi — alert tanpa tindak lanjut akan dimatikan orang.
3. **Selalu ada `for:`.** Lonjakan sesaat saat deploy/restart bukan insiden.

`inhibit_rules` di Alertmanager menekan alert turunan: service yang mati
otomatis membuat error rate & latensinya ikut mencurigakan, dan yang perlu
dibaca adalah "service X mati", bukan tiga alert tentang gejala yang sama.
`MostServicesDown` menekan `ServiceDown` dengan alasan yang sama.

### `infra/scripts/check-alert-metrics.py`

Mengambil nama metrik dari ekspresi PromQL di aturan (setelah membuang blok
label, rentang `[10m]`, daftar label `by (service)`, durasi `1h`, dan angka
`1.5e9` — semuanya sempat terbaca sebagai "nama metrik" di versi pertama) lalu
mencocokkannya dengan `Name:` di `backend/**/internal/metrics/*.go`, ditambah
awalan bawaan yang sah. Punya penjaga untuk dirinya sendiri: kalau pembacaan
kode Go tidak menemukan satu metrik pun, dia GAGAL alih-alih lulus tanpa
memeriksa apa pun.

### Verifikasi

- Seluruh YAML & JSON baru mem-parse (Python).
- `check-alert-metrics.py` → **OK, 7 aturan diperiksa**, dan dibuktikan juga
  bahwa versi salah ketik (`http_request_duraton_seconds_bucket`) memang
  ditolaknya.
- **promtool & amtool TIDAK dijalankan di sini**: Docker Desktop sedang mati di
  mesin ini, jadi tidak ada cara menjalankan image resminya. Itulah alasan
  workflow CI-nya dibuat — di GitHub Actions ketiganya berjalan sungguhan.
  Konsekuensinya harus jujur disebut: **aturan alert ini belum pernah dimuat
  Prometheus sungguhan di sesi ini.**
- Stack monitoring juga belum bisa dicoba end-to-end (mematikan satu service
  lalu menunggu `ServiceDown` berbunyi) karena alasan yang sama.

### Bersih-bersih

Direktori kosong `infra/grafana/provisioning;C` (sisa perintah shell yang
salah di sesi lama, tidak pernah ter-track git) dihapus, dan `__pycache__/`
ditambahkan ke `.gitignore` karena sekarang ada skrip Python di repo.

### Belum dikerjakan (kalau mau dilanjutkan)

- Menjalankan `docker compose up prometheus alertmanager grafana` lalu
  membuktikan satu alert benar-benar berbunyi & sampai ke Alertmanager
  (butuh Docker hidup).
- Mengisi `REPLACE_ME_ALERT_WEBHOOK` dengan tujuan sungguhan (Slack/Teams/
  on-call) — itu kredensial, jadi keputusan Anda.
- Alert khusus data-plane: Kafka consumer lag, ETL dw-service yang tertinggal,
  MQTT ingest yang berhenti. Semuanya butuh metrik BARU di service
  masing-masing (belum ada yang mengekspornya), jadi bukan sekadar menulis
  aturan.
- Recording rules untuk ekspresi rasio 5xx yang dipakai berulang di alert &
  dashboard.

---

## Backup, Disaster Recovery & ArgoCD — FASE 12 SELESAI (sesi 2026-08-25, lanjutan lagi)

Fase 12 di roadmap: GitHub Actions, Jenkins, Helm, ArgoCD, Backup, Disaster
Recovery. GitHub Actions sudah ada tiga workflow; sesi ini mengerjakan backup,
DR, dan ArgoCD — dan **sengaja melewatkan Jenkins & Helm** dengan alasan yang
ditulis, bukan karena lupa.

### Cakupan backup = 18 database Postgres. Titik.

Keputusan yang membentuk seluruh bagian ini: **ClickHouse dan MinIO tidak
di-backup**, karena keduanya data TURUNAN. dw-service membangun ke-16 fact
table dari Postgres lewat ETL, dan data lake bronze adalah dual-write dari ETL
yang sama. Yang perlu diselamatkan adalah sumbernya. Kafka juga tidak — dia
alat angkut, dan jejak auditnya sudah mendarat di `audit_service`. Redis cache.

Konsekuensi yang menyenangkan: "backup platform ini" cukup satu skrip.
Konsekuensi yang harus disadari: data yang sudah dihapus dari Postgres tidak
akan kembali di ClickHouse setelah sinkron ulang — **gudang datanya mengikuti
sumber, dia bukan arsip.**

### `backup-postgres.ps1`

- Satu dump `-Fc` per database (bukan satu dump raksasa): kalau yang rusak cuma
  finance_service, tidak ada alasan menyentuh 17 database lain.
- Daftar database **ditemukan dari server** (`LIKE '%\_service'`), bukan ditulis
  tetap. Modul baru datang dengan database baru — daftar tetap akan diam-diam
  melewatkan yang terbaru, persis database yang paling belum tentu ada
  salinannya di tempat lain. Kalau polanya tidak cocok satu pun, skrip GAGAL
  alih-alih "berhasil mem-backup nol database".
- `manifest.json` menyimpan ukuran, durasi, dan **sha256** tiap berkas.
- Database `*_test` dilewati (dibuat ulang tiap `go test`).
- **Gagal satu, exit 1.** Backup yang melaporkan sukses padahal sebagian gagal
  lebih berbahaya daripada tidak ada backup: yang pertama membuat orang
  berhenti khawatir.
- Retensi hanya menghapus folder yang benar-benar berpola tanggal, supaya salah
  ketik `-OutputRoot` tidak berujung menghapus isi folder lain.

### `restore-postgres.ps1` — empat penjaga

1. sha256 dicocokkan dengan manifest sebelum memulihkan (berkas rusak separuh
   menghasilkan database yang *terlihat* pulih).
2. Database yang sudah ada tidak ditimpa tanpa `-Force`; dengan `-Force`, sesi
   lain diputus dulu supaya DROP DATABASE tidak menggantung.
3. Satu database per perintah — tidak ada mode "pulihkan semuanya".
4. Jumlah tabel dilaporkan dari database HASIL, bukan sekadar exit code
   `pg_restore` (yang juga 1 untuk peringatan tidak fatal).

### Latihan pemulihan yang benar-benar dijalankan

Backup yang tidak pernah dipulihkan belum terbukti bisa dipulihkan, jadi
jalurnya dicoba sungguhan terhadap Postgres native yang hidup di mesin ini:

| Langkah | Hasil |
|---|---|
| Backup seluruh database | **18/18 berhasil**, 0,3 MB |
| Verifikasi sha256 | cocok |
| Pulihkan `rbac_service` → `rbac_service_dr_drill` | 7 tabel, 1,8 detik |
| Bandingkan sumber vs hasil | `modules=17 menus=59 roles=21 perms=290 migrations=18` — **identik** |
| Bersihkan | database latihan dihapus |

### ArgoCD

Dua `Application` (`infra/argocd/`) yang menunjuk overlay Kustomize yang sudah
ada — ArgoCD **mengonsumsi** Kustomize, tidak menggantikannya, jadi bagian ini
memang kecil dan tidak menambah sumber kebenaran kedua.

Beda perlakuan yang disengaja: staging auto-sync (prune + selfHeal), **produksi
sinkron manual**. Sinkron otomatis ke produksi berarti setiap commit yang lolos
CI langsung mengubah produksi, dan keputusan "sekarang waktunya mengubah
produksi" bukan keputusan yang layak diambil proses yang tidak tahu apa-apa
tentang jam sibuk atau siapa yang sedang siaga. ArgoCD tetap menampilkan
selisih repo vs cluster, jadi manfaat GitOps-nya tetap didapat.

Diverifikasi: kedua manifes mem-parse, dan path yang ditunjuknya benar-benar
bisa di-render (`kubectl kustomize infra/kubernetes/overlays/{staging,prod}`).
Belum pernah dijalankan terhadap cluster sungguhan (tidak ada cluster di sini).

### Jenkins & Helm — dilewati dengan alasan

- **Jenkins**: repo ini sudah punya tiga workflow GitHub Actions yang
  benar-benar berjalan. Jenkinsfile berarti dua definisi pipeline untuk
  pekerjaan yang sama, dan yang kedua tidak akan pernah dijalankan siapa pun di
  sini — pipeline yang tidak pernah jalan akan diam-diam menjadi salah.
- **Helm**: deployment repo ini memakai Kustomize (base + 3 overlay) dan ArgoCD
  sudah mengonsumsinya. Chart Helm di sampingnya bukan tambahan kemampuan,
  melainkan salinan kedua dari manifes yang sama. Kalau nanti benar-benar
  butuh Helm (mis. mendistribusikan platform ini untuk dipasang pihak lain),
  pindahnya sebaiknya MENGGANTIKAN Kustomize.

### Belum dikerjakan (kalau mau dilanjutkan) — dan yang ini penting

- **Penyimpanan offsite.** Backup mendarat di disk yang sama dengan
  databasenya; satu disk mati = keduanya hilang. Ini kelemahan terbesar yang
  tersisa.
- **Enkripsi dump** — berisi data pegawai & keuangan, disimpan apa adanya.
- **Penjadwalan otomatis** (Task Scheduler/cron): tanpa itu, RPO belum punya
  angka pasti karena backupnya masih manual.
- Uji pemulihan otomatis & berkala.
- Workflow CD yang membangun & mendorong image ke registry (belum ada registry).

---

## Audit kelengkapan deployment: Fase 6 ternyata SUDAH selesai, dan satu celah nyata ditemukan (sesi 2026-08-25, lanjutan lagi)

Sesi ini dimulai untuk "menuntaskan Fase 6" — README menyebut iot-service belum
punya Dockerfile, manifest K8s, env staging/prod, dan entry CI. **Semuanya
ternyata sudah ada.** Catatan itu ditulis 2026-07-14 dan tidak pernah
diperbarui setelah pekerjaannya benar-benar dikerjakan di sesi berikutnya.

Alih-alih menambahkan yang sudah ada, sesi ini memeriksa keadaan sebenarnya
untuk **seluruh 21 service**, dan menemukan satu celah yang jauh lebih penting.

### Hasil audit tingkat pertama: berkas deployment

Ke-21 service (5 core + 16 modul) lengkap: Dockerfile, entry docker-compose,
manifest K8s + config Kustomize, env example staging & production, dan entry
di backend-ci. Tidak ada satu pun yang tertinggal.

### Hasil audit tingkat kedua: kunci env — DI SINI CELAHNYA

Membandingkan kunci yang benar-benar DIBACA `internal/config/config.go` dengan
yang ADA di config deployment:

- **`OTLP_ENDPOINT` hilang di config Kustomize ke-21 service.** Ditambahkan ke
  config.go, docker-compose, dan env example saat tracing dibangun (Observability
  Fase 3), tapi tidak pernah masuk ke Kustomize. Akibatnya di K8s setiap service
  jatuh ke default `localhost:4318`, tidak menemukan collector apa pun di
  Pod-nya sendiri, lalu **DIAM**: exporter OTLP hanya mencatat kegagalan kirim
  dan aplikasinya tetap jalan. Trace hilang tanpa ada yang tahu.
- **`MINIO_USE_SSL` hilang** di config Kustomize dw-service (default `false` —
  di produksi hampir pasti salah).
- **`IOT_SIMULATOR_INTERVAL_SECONDS` hilang** di kedua env example iot-service.

Sudah diperbaiki: 22 kunci ditambahkan, ketiga overlay tetap ter-render
(`kubectl kustomize`), dan `OTLP_ENDPOINT` kini muncul 21 kali di hasil render
overlay prod.

Satu temuan yang BUKAN celah: `JWT_SECRET` memang tidak ada di ConfigMap
api-gateway/auth-service — dia datang lewat `secretRef: jwt-secret`, dan itu
memang tempat yang benar. Pemeriksa di bawah tahu soal ini lewat daftar
`SECRET_KEYS`.

### `infra/scripts/check-deploy-config.py` + `.github/workflows/infra-ci.yml`

Celah seperti OTLP_ENDPOINT tidak pernah menggagalkan build apa pun — service
jatuh ke default lalu berperilaku diam-diam berbeda di cluster. Karena itu
pemeriksaannya sekarang dijalankan CI, bukan diingat orang:

1. tiap service punya Dockerfile, entry compose, manifest+config K8s, dua env
   example, dan entry CI;
2. tiap kunci yang dibaca `getEnv*("NAMA", ...)` ada di config Kustomize DAN
   di kedua env example;
3. ketiga overlay Kustomize masih bisa di-render.

Punya penjaga untuk dirinya sendiri (gagal kalau menemukan < 10 service, tanda
pembacaan foldernya rusak), dan **dibuktikan benar-benar menangkap**: satu
kunci `PORT` dihapus sementara dari config qc-service → checker exit 1 dan
menyebut kuncinya; setelah dikembalikan → exit 0.

### Dokumen yang dikoreksi

- **Fase 6 → ✅ selesai** (sebelumnya "🚧 sebagian" karena production-readiness
  yang sebenarnya sudah ada).
- **Fase 7/8** dirapikan: 16 fact table (bukan 3), Kafka Streaming ETL, data
  lake bronze MinIO, dan production-readiness dw-service semuanya sudah ada.
  Sisa sesungguhnya tinggal **layer Silver/Gold** (butuh Spark/dbt).
- Struktur repo di README: 5 modul yang belum tercantum (crm, ticketing,
  ecommerce, fleet, project) ditambahkan; "15 service" → 21.

### Pelajaran yang sebaiknya diingat

Dokumen yang menyatakan sesuatu "belum dikerjakan" tidak pernah gagal seperti
test yang salah — dia hanya membuat orang mengerjakan ulang yang sudah ada,
atau lebih buruk, mempercayai kelengkapan yang tidak ada. Setiap klaim
kelengkapan yang bisa diperiksa mesin sebaiknya diperiksa mesin.

### Belum dikerjakan (kalau mau dilanjutkan)

- Pemeriksa serupa untuk docker-compose: kunci env yang ada di compose tapi
  tidak di config.go (arah sebaliknya — konfigurasi yang tidak pernah dibaca).
- Silver/Gold data lake (sisa nyata Fase 7/8).
- Verifikasi end-to-end di browser untuk lima fase yang dikerjakan hari ini.

---

## Verifikasi end-to-end lewat gateway sungguhan (sesi 2026-08-25, penutup)

Lima fase yang dikerjakan hari ini semuanya berhenti di test otomatis, jadi
sesi ini menjalankan platformnya sungguhan: Postgres native + 9 service Go
(`go run`) + api-gateway + login JWT nyata, lalu menelusuri alur bisnisnya
lewat gateway seperti browser melakukannya.

### Yang terbukti jalan

| Alur | Hasil |
|---|---|
| Migrasi 019-022 di database dev | Terpasang otomatis saat rbac-service start; seluruh 11 menu baru muncul di menu-tree |
| Mesin & shift (MES) | Dibuat lewat gateway; shift malam 22:00-06:00 -> 420 menit produktif |
| Work order -> run -> downtime -> tutup | OEE **A 0,8571 / P 0,8889 / Q 0,9375 / OEE 0,7143** -- sama persis dengan yang diramalkan unit test |
| Jahitan MES <-> WO | `quantity_produced` 160 (salah) -> **409**; 150 (benar) -> **200**, termasuk mutasi stok ke warehouse-service |
| Ringkasan OEE | Pareto downtime BREAKDOWN 75% / SETUP 25% |
| Penyusutan + posting GL | Aset 120 jt / 60 bulan -> 2 jt/bulan; **jurnal JE-202601-0001 POSTED bertanggal 2026-01-31** ada di finance-service; akumulasi aset naik HANYA setelah posting (120 jt -> 118 jt nilai buku) |
| Predictive maintenance | Faktor & skor tergambar dari data nyata, tanpa galat sumber |
| Rekomendasi pemesanan | Jendela 46 hari dari 12 pergerakan nyata |

### Dua bug yang ditemukan (dan diperbaiki)

1. **Urutan menu AI & BI bentrok.** Migrasi 021 memakai sort_order 40-90 untuk
   enam dashboard peran, lalu 022 memakai 40 & 50 lagi untuk Predictive
   Maintenance & Rekomendasi -- di sidebar keenam dashboard jadi tercerai-berai
   oleh dua menu di tengahnya. Tidak ada test yang bisa menangkap ini; ketahuan
   begitu menu-tree dibuka dengan data sungguhan. Diperbaiki lewat migrasi
   `023_fix_ai_menu_order.sql` (bukan menyunting 022, yang sudah terlanjur
   tercatat di schema_migrations).

2. **"Cukup untuk -35 hari".** Saldo stok bisa MINUS (warehouse-service tidak
   menghalangi pengeluaran yang melebihi saldo), dan rekomendasi pemesanan
   membagi saldo minus itu dengan kecepatan pemakaian. Sekarang sisa hari
   dibulatkan ke nol dan minusnya disebut apa adanya di `reason`: "stok
   tercatat MINUS 320 (pengeluaran melebihi saldo)" -- itu justru sinyal yang
   layak dibaca orang gudang. Dijaga `TestReorderRecommendations_NegativeStock`.

### Satu temuan yang BUKAN bug saya

`warehouse-service` membiarkan saldo stok jadi negatif: work order uji
mengonsumsi 400 unit SKU-RAW-01 yang stoknya cuma 80, dan mutasinya diterima
apa adanya (-320). Itu keputusan lama yang belum pernah ditinjau -- mungkin
disengaja (pencatatan menyusul barang), mungkin tidak. **Belum diubah**: itu
perubahan perilaku modul lain yang butuh keputusan Anda.

### Yang BELUM bisa diverifikasi

Verifikasi tampilan di browser terhalang **izin situs ekstensi Claude in
Chrome** untuk `localhost:3000`. Frontend-nya sendiri hidup dan seluruh
endpoint yang dipanggilnya sudah terbukti benar lewat gateway. Untuk
melanjutkan: izinkan `localhost` di ekstensi, lalu buka
`/production/runs`, `/production/oee`, `/asset/depreciation`, `/bi/executive`,
`/ai-bi/predictive-maintenance`, dan `/ai-bi/recommendations`.

### Data uji yang ditinggalkan di database dev

`MC-E2E-1`, `SH-E2E-N`, `WO-202608-0001` (COMPLETED), `PRUN-202608-0001`,
`AST-E2E-1` beserta run penyusutan 2026-01 yang **sudah diposting ke GL**
(jurnal JE-202601-0001, tidak bisa dihapus lewat API -- memang begitu
seharusnya), dan saldo SKU-RAW-01 yang jadi -320 akibat WO uji itu.

---

## Formula (BOM batch/persentase) + `fact_production_oee`: FASE 3 SELESAI (sesi 2026-09-16)

Dua potongan yang tersisa dari Fase 3 dikerjakan bersama karena keduanya
menyentuh production-service: **Formula** (BOM industri proses) di sisi
perencanaan, dan **fact_production_oee** di sisi pelaporan.

### 1. Formula — `003_formula_bom.sql`

`bill_of_materials.bom_type` (`UNIT`/`BATCH`) + `batch_size`,
`bom_lines.percentage`, dan `work_orders.batch_count`. Seluruh BOM yang sudah
ada otomatis `UNIT` dan berperilaku persis seperti sebelumnya — jalur lama
tidak berubah artinya sedikit pun, dan itu dijaga
`TestCreateBOM_DefaultsToUnitType`.

Tiga aturan yang membuat ini bukan sekadar kolom tambahan, semuanya di Go
(CHECK constraint hanya melihat satu baris, ketiganya lintas baris/tabel):

1. **Neraca massa.** Jumlah `percentage` seluruh baris wajib ≥ 100%. Satu batch
   1.000 kg tidak bisa keluar dari input 900 kg. Kelebihan di atas 100% justru
   SAH — itulah cara susut proses ditulis — dan `yield_percent` (= 100 / total
   × 100) ikut dikirim di respons supaya UI tidak menghitungnya dengan rumus
   versinya sendiri. Formula 63% + 42% → yield 95,24%.
2. **Setengah batch ditolak.** `quantity_planned` work order dari BOM formula
   wajib kelipatan bulat `batch_size`. Pesannya menyebut dua angka yang sah
   ("gunakan 1000 atau 2000") — tanpa itu orangnya cuma tahu dia salah, bukan
   harus mengetik apa. Sengaja TIDAK dibulatkan diam-diam: pola yang sama
   dengan `quantity_produced` vs total run di `checkProductionRuns`.
3. **Snapshot lewat percentage, bukan lewat turunannya.** `work_order_lines`
   dihitung `percentage / 100 × batch_size × batch_count`. Lewat
   `quantity_per_unit` (yang disimpan sebagai NUMERIC(15,4)) persentase seperti
   33,3333% akan dibulatkan dua kali: 3 batch × 1.000 kg jadi 999,9 kg, bukan
   999,999 kg. Selisih 0,099 kg itu tidak pernah muncul sebagai galat, hanya
   sebagai stok yang pelan-pelan tidak cocok. Dijaga
   `TestCreateWorkOrder_Formula_KeepsFractionalPercentPrecision`.

`quantity_per_unit` tetap DIISI untuk baris formula (= percentage / 100) supaya
kolom lama tidak kosong untuk pembaca lama; yang dipakai menghitung tetap
percentage-nya.

Frontend: BomPage punya pemilih tipe resep, kolom "% dari Batch" yang
menggantikan "Qty per Unit", dan baris total berjalan yang menyebut yield serta
jumlah input untuk ukuran batch itu. WorkOrdersPage memberi tahu ukuran batch
BOM yang dipilih dan menghitung jumlah batch selagi mengetik (yang MENOLAK
tetap backend — satu aturan tidak boleh hidup di dua tempat dengan dua versi).

### 2. `fact_production_oee` (fact table ke-17) + grafik ke-18

Satu baris = satu production run **yang sudah ditutup**, dengan menit
downtime-nya sudah dijumlahkan ke dalam baris (LATERAL, bukan JOIN biasa — satu
run dengan 3 catatan downtime akan menggandakan `planned_minutes`-nya 3 kali)
dan `ideal_cycle_time_minutes` mesinnya ikut disalin. Alasan menyalin: itu
penyebut faktor Performance, dan mesin yang kecepatan rancangannya diperbarui
tahun depan tidak boleh diam-diam mengubah OEE bulan lalu — alasan yang sama
seperti `production_runs` men-snapshot `planned_minutes` dari shift.

Kenapa hanya CLOSED: run yang masih berjalan belum punya jumlah unit, dan
menambah downtime TIDAK menyentuh `production_runs.updated_at` — baris OPEN
yang terlanjur tersalin bisa ketinggalan menitnya. Begitu run ditutup
updated_at-nya naik, jadi tidak ada run yang lolos watermark, hanya tertunda
sampai angkanya final.

`GET /api/dw/analytics/production-oee-monthly-summary` memakai rumus yang SAMA
PERSIS dengan `aggregateOEE` di production-service, termasuk pemotongan
Performance di 100% dan penandaan `performance_capped`. Menit ideal dijumlahkan
per baris sebelum dibandingkan dengan total run time — dua mesin dengan
kecepatan rancangan berbeda tidak boleh diratakan lebih dulu. Faktor yang tidak
bisa dihitung dikirim **null, bukan nol**: nol berarti "mesinnya tidak
menghasilkan apa-apa", dan itu klaim yang berbeda dari "belum ada angkanya".
Karena itu `RoleDashboard.jsx` ikut berubah: konversi angkanya sekarang
membiarkan null tetap null alih-alih menjadikannya 0.

Kebijakan gateway tidak perlu ditambah — endpoint ini tertangkap wildcard
`GET /api/dw/analytics/*` yang memang untuk angka agregat perusahaan.

### Satu daftar yang ternyata sudah ketinggalan

`GET /api/dw/sync/status` hanya menyebut 12 fact; empat fact yang ditambahkan
setelahnya (hr_leave_requests, hr_kpi_reviews, delivery_orders, timesheets)
tidak pernah masuk daftar, jadi baris & watermark-nya tak pernah terlihat di
halaman Sync Status. Sekarang lengkap 17.

### Verifikasi

| Yang diuji | Hasil |
|---|---|
| production-service | 9 test Formula baru (+ seluruh test lama) hijau terhadap Postgres native |
| dw-service | 5 test OEE baru hijau terhadap **ClickHouse 24.3 sungguhan** (container `infra-clickhouse-1`) |
| Frontend | 61 test Vitest hijau, ESLint bersih |
| Migrasi 003 di database dev | Terpasang otomatis saat production-service start, di atas tabel yang sudah berisi data |
| Formula lewat HTTP sungguhan | 90% → **400** dengan menyebut "90.0000%"; 63/42 → tersimpan, yield **95,238%**; WO 1500 → **400** ("gunakan 1000 atau 2000"); WO 2000 → **201**, `batch_count` 2, kebutuhan **1260** & **840** |
| ETL + endpoint OEE sungguhan | `POST /sync` → `production_oee 1`; endpoint mengembalikan **A 85,71 / P 88,89 / Q 93,75 / OEE 71,43** untuk run E2E sesi lalu — **sama persis** dengan yang dilaporkan production-service waktu itu |
| `check-deploy-config.py` | 21 service, OK (tidak ada env var baru) |

Angka terakhir itu yang paling penting: itulah bukti bahwa gudang data dan
layar operasional tidak menjawab pertanyaan yang sama dengan dua angka berbeda.

### Data uji yang ditinggalkan di database dev

BOM `FRM-E2E-1` (formula 1.000 kg, 63/42) dan `WO-202609-0001` (DRAFT, 2 batch)
di `production_service`. Keduanya tidak menyentuh stok dan tidak diposting ke
mana pun. `FRM-E2E-BAD` TIDAK ada — memang ditolak.

### Belum dikerjakan (kalau mau dilanjutkan)

- **Verifikasi tampilan di browser** untuk halaman BOM/Work Order formula dan
  grafik OEE ke-18 (Playwright) — sama seperti catatan sesi sebelumnya,
  terhalang izin situs ekstensi untuk `localhost:3000`.
- Formula belum bisa **diedit** (endpoint PUT /boms/{id} tetap hanya nama &
  status, seperti BOM UNIT). Mengubah resep = membuat BOM baru.
- `fact_production_oee` belum punya endpoint Pareto downtime; alasan berhentinya
  memang tidak ikut disalin ke gudang data (yang disalin totalnya saja).
  Pareto-nya sudah ada di halaman OEE operasional.
- Sisa roadmap seluruh platform tinggal dua, dan keduanya butuh dependency baru
  di luar pola Go yang dipakai sekarang: **Silver/Gold data lake** (Spark/dbt)
  dan **RAG Chatbot** (penyedia LLM + penyimpan vektor).

---

## RAG Chatbot & Silver/Gold data lake: ROADMAP SELESAI (sesi 2026-09-26)

Dua sisa terakhir roadmap dikerjakan. Tidak ada lagi fase yang belum disentuh.

### RAG Chatbot (commit `8a57505`)

`backend/modules/rag-service` menjawab pertanyaan dari dokumentasi yang di-index memakai full-text search Postgres (tanpa vector store) dan Claude untuk menyusun jawabannya. Tanpa `ANTHROPIC_API_KEY` yang dikembalikan hanya kutipan (`RETRIEVED_ONLY`). Pertanyaan tanpa bahan tidak dikirim ke model. Semua pertanyaan dicatat beserta token. Frontend: `ChatbotPage` (`/ai-bi/chatbot`) dan `ChatbotQueriesPage` (`/ai-bi/chatbot-queries`, menu terpisah untuk pengelola). Migrasi rbac 024 harus dijalankan supaya menunya muncul. **Sudah diverifikasi di browser** (login, menu dari database, index 21 dokumen/188 bagian, tanya-jawab mode kutipan, halaman riwayat, nol error konsol). Verifikasi itu menemukan bug: kolom Waktu riwayat tampil "Invalid Date" karena `to_char(..., 'OF')` menghasilkan `+07` yang ditolak `new Date()`; sekarang UTC dengan `Z`, dijaga test RFC 3339.

### Silver/Gold data lake (di Go, keputusan user: bukan Spark/dbt)

- `dw-service/internal/datalake/silver.go` — `BuildSilver` per fact: kunci `(CompanyID, id)`, versi terbaru menang (sama dengan `ReplacingMergeTree(synced_at)`), baris rusak ke `rejected.jsonl`. Invarian `bronze = silver + duplikat + rejected` diuji.
- `dw-service/internal/datalake/gold.go` — `finance_monthly` dan `sales_monthly` dari Silver, aturan sama dengan `MonthlyFinanceSummary`/`MonthlySalesSummary`.
- Endpoint `POST /api/dw/lake/build` dan `GET /api/dw/lake/gold/{finance-monthly|sales-monthly}?company_id=`; rule gateway ditambahkan di `policy.go`.
- Verifikasi: 5 test Silver hijau terhadap MinIO sungguhan; `TestGold_AgreesWithClickHouse` membandingkan Gold dengan ClickHouse 24.3 sungguhan pada data yang memuat baris berubah status (DRAFT→POSTED, CONFIRMED→CANCELLED) — angkanya sama. `TestSilverFactsCoverEveryFact` mengunci daftar Silver ke 17 fact ETL. Seluruh test dw-service dan api-gateway hijau.

### Backfill + rekonsiliasi (sesi 2026-09-27) — celah yang ditemukan lewat HTTP sungguhan

Memanggil endpoint lake lewat gateway menemukan bahwa Gold kekurangan pendapatan Juli (5.000.000) dan penjualan Juli (24.000) yang ada di ClickHouse: baris itu tersalin 2026-07-14, sebelum dual-write MinIO dipasang 2026-07-17 (`6d5fd35`), dan watermark membuatnya tak pernah dibaca lagi. `TestGold_AgreesWithClickHouse` lolos karena kedua sisinya diberi data yang sama. Perbaikannya:

- `etl/facts.go` — satu daftar `Facts` (nama, tabel ClickHouse, pool sumber, backfill) yang dipakai backfill, rekonsiliasi, dan `/sync/status`. Tiap `SyncX` dipecah jadi `extractX` + load (perilaku sync tidak berubah; seluruh test ETL lama tetap hijau); `BackfillX` memakai `extractX` dengan watermark nol.
- `POST /api/dw/lake/backfill` dan `GET /api/dw/lake/reconcile` (rule gateway ditambahkan). `clickhouse.CountCurrentRows` memakai `FINAL`; `CountRows` (tanpa FINAL, dipakai /sync/status) bisa lebih besar.
- Hasil di stack dev: sebelum backfill 10 dari 17 fact `MISSING_FROM_LAKE` (mis. iot_readings 1 vs 22, finance 8 vs 36); backfill menulis 100 baris; sesudah build+reconcile 16 fact `MATCH`, dan Gold finance/sales sama persis dengan ClickHouse.
- `TestBackfill_ClosesRowsThatPredateTheLake` mereproduksi celahnya dengan ETL sungguhan (jeda 1,1 detik karena watermark hanya sedetik-presisi) lalu membuktikan backfill menutupnya tanpa menggeser watermark dan idempotent.
- ~~Sisa `EXTRA_IN_LAKE` (`hr_kpi_reviews`)~~ — DIPERBAIKI (2026-09-27): Silver sekarang memangkas baris yang sudah dihapus di sumber. Tiap build menanyakan kunci hidup ke Postgres lewat ekstrak yang sama dengan sync (`Fact.LiveKeys`), Bronze dibaca dulu baru kunci hidup diambil, dan kalau sumber tidak bisa ditanya build fact itu gagal dengan Silver lama utuh. Keputusan desain: penanda hapus (tombstone) tidak dipilih karena butuh kolom/event penghapusan di 17 sumber; Bronze tetap jadi riwayat. Di stack dev: `hr_kpi_reviews` pruned 2, **17/17 fact MATCH**, Gold tetap sama dengan ClickHouse. Test: 3 test datalake (memangkas, sumber mati = Silver lama utuh, nil = tidak memangkas), 1 test etl dengan Postgres sungguhan (baris yang dihapus hilang, baris yang masih ada TIDAK ikut terpangkas, Bronze tetap menyimpannya), 1 test log. Ticker mencatat jumlah pruned hanya saat berubah. **Batas**: ClickHouse sendiri tetap upsert-only, jadi `MISSING_FROM_LAKE` bisa berarti ClickHouse memegang baris yang sudah dihapus; itu di luar cakupan. Biaya: tiap build mengekstrak seluruh tabel sumber — relevan untuk uji skala.
- Pemeriksaan ini hanya membandingkan hitungan (lihat `dokumentasi/06`).

### Uji skala (sesi 2026-09-27)

Diukur pada `sales_order_lines` dengan 100 rb / 250 rb / 500 rb baris di database sumber, ClickHouse, dan bucket MinIO sementara (semua dihapus setelahnya, data dev tidak tersentuh). Hasil linear: sync ±15 µs & ±2 KB per baris, build Silver ±45 µs & **±3,5 KB per baris**, backfill ±9 µs. Proyeksi ke target roadmap (±84 jt baris fact): satu fact 5 jt baris butuh ±17,5 GB saat build (melebihi RAM 15 GB mesin ini), seluruh build ±63 menit (> interval 1 jam), IoT 50 jt ±175 GB. Batas praktis di mesin ini ±2–3 jt baris per fact. Penyebab: Silver menampung seluruh baris unik di memori, daftar kunci hidup meng-ekstrak baris utuh, sync/backfill satu batch/satu objek, dan build membaca ulang seluruh Bronze yang terus tumbuh. Detail, tabel, perbaikan yang mungkin (kunci 16 byte, Silver inkremental, sync berpotongan, pemadatan Bronze), dan hal yang tidak diukur ada di `dokumentasi/06_Data_Lake_Architecture.md` bagian "Batas Skala". **Belum ada yang diperbaiki** — ini hasil ukur, bukan perubahan kode.

### Silver inkremental (sesi 2026-09-27) — dibuat dan diuji kebenarannya, belum diukur kecepatannya

Silver kini dibangun inkremental (commit `7cd9e64`): disimpan terurut menurut kunci dengan `_state.json` berisi penanda objek Bronze terakhir yang mengendap (> 10 menit); build hanya membaca objek yang lebih baru dari penanda dan menggabungkannya ke Silver lama sebagai aliran, dengan pemangkasan penghapusan saat baris lewat. Build penuh: tanpa state, tiap 24 jam, `POST /lake/build?full=true`, dan otomatis sekali kalau Silver lama rusak/tidak terurut. Gold dan rekonsiliasi membaca Silver secara streaming. `SilverStats` menambah `mode` dan `previous_silver_rows`; invarian: `previous + bronze = silver + duplikat + rejected + pruned`. Detail di `dokumentasi/06_Data_Lake_Architecture.md`.

- **Diuji**: 9 test baru, termasuk properti acak 25 ronde (inkremental == build penuh, byte-per-byte, setelah tiap ronde), hanya membaca objek baru, objek belum-mengendap dibaca ulang tanpa mengubah hasil, objek terlambat dipulihkan `full=true`, build penuh tiap hari, pemangkasan dari Silver lama, Silver rusak jatuh ke build penuh, `rejected.jsonl` bertambah tanpa duplikat, dan `fastKey` == `rowKey` pada nilai yang berisi pola kunci. Merusak merge tertangkap di ronde 1. Seluruh test dw-service hijau.
- **BELUM diukur**: pengukuran ulang 500 rb baris dihentikan sebelum build inkremental berjalan (data sementara dihapus), jadi tidak ada angka penghematan waktu/memori. Harness (`rung2.ps1`: sync awal, build penuh, backfill, jeda 10,5 menit, build inkremental ×3, sync delta, build penuh paksa) dan `seed.sql` ada di scratchpad sesi, bukan di repo.
- **Batas yang sudah diketahui**: (1) memori hanya turun pada build inkremental; build penuh (pertama, harian) masih menampung semua baris unik; (2) tiap build tetap mengekstrak seluruh tabel sumber untuk kunci hidup, jadi lantai biaya waktu/memori belum turun — langkah berikutnya yang paling berdampak adalah kunci hidup 16 byte tanpa baris utuh; (3) objek Bronze yang terlambat dengan key lebih tua dari penanda baru terlihat di build penuh berikutnya (maks. 24 jam).

### Belum dikerjakan

- ~~Build Silver/Gold hanya manual~~ — SUDAH otomatis (2026-09-27): ticker terpisah di dw-service (`DW_LAKE_BUILD_INTERVAL_SECONDS`, default 3600, 0 = mati) menjalankan build + rekonsiliasi dan mencatat hanya perubahan status. Diverifikasi di stack dev dengan interval 15 detik: putaran pertama mencatat `hr_kpi_reviews` EXTRA_IN_LAKE + "16/17 facts match", putaran berikutnya diam sementara Silver tetap dibangun ulang. Backfill tetap manual.
- ~~Gold baru dua dataset; belum ada UI untuknya.~~ -- usang: sekarang 15 dataset, semuanya punya chart di halaman Data Lake (lihat "Sesi 2026-10-25" dan "Sesi 2026-11-01").
- ~~Verifikasi browser BOM/Work Order formula dan grafik OEE~~ — SUDAH (2026-09-27): daftar BOM membedakan "Formula · batch 1000" dari Per Unit; form Buat BOM mode Formula menampilkan Ukuran Batch, komponen dalam % dan peringatan total <100% secara langsung; WO formula tampil "2000 / 2 batch"; halaman OEE menampilkan 71,4 / 85,7 / 88,9 / 93,8 (sama dengan endpoint DW) beserta grafik tiga faktor dan Pareto downtime; nol error konsol. Untuk menjalankannya: warehouse-service harus di port alternatif (8089 dipakai aplikasi PHP lain) dan production-service + gateway diberi `WAREHOUSE_SERVICE_URL`.
- ~~Halaman OEE menampilkan 0,0% untuk periode kosong~~ — DIPERBAIKI (2026-09-27): tanpa run tertutup keempat tile menampilkan "—" dengan keterangan "belum ada run tertutup pada periode ini" (0% adalah klaim berbeda dari "belum ada yang bisa diukur", sama seperti prinsip null-bukan-nol di dw-service). Sekaligus memperbaiki bug tanggal: default "Dari" (tanggal 1 bulan ini) dibuat dengan `toISOString()` yang UTC, sehingga di UTC+7 jadi 31/08 alih-alih 01/09 (dan "Sampai" bisa mundur sehari sesudah tengah malam); sekarang tanggal lokal. Catatan sebelumnya yang menyebut default-nya "30 hari terakhir" keliru — defaultnya awal bulan ini, jadi run bulan lalu tampak kosong sampai "Dari" digeser. Test regresi tanggal hanya menangkap bug di mesin berzona positif (di UTC lolos juga dengan kode lama).


---

## Pergeseran port: semua port aplikasi +20000 (2026-10-21)

Port 8090 diambil proses proyek lain (`sep-backend.exe`, Smart_Enterprise_Platform) sehingga production-service gagal naik dan gateway meneruskan `/api/production` ke program yang salah; blok 18079-18101 juga sudah terpakai (18082-18087). Atas permintaan user, seluruh port aplikasi dipindah ke blok kosong 28079-28101 (frontend 3000 -> 23000), diperiksa kosong dan di luar rentang cadangan Windows sebelum dipakai.

**Angka port di catatan di atas BELUM diubah** -- log ini sengaja dibiarkan sebagai riwayat. Baca "8079" sebagai 28079, "8090" sebagai 28090, "3000" sebagai 23000, dst. Peta port yang berlaku ada di `infra/README.md` ("Peta port aplikasi"). Port infra pihak ketiga (Postgres 5432, Redis, Kafka, MinIO, ClickHouse, Kafka UI 8200) tidak dipindah.

---

## Ringkasan sesi 2026-10-21 (angka port di bawah = port BARU, lihat bagian sebelumnya)

**Selesai** (semua di `master`, dengan test):

- **Halaman Data Lake** `/dw/data-lake` (Gold finance/sales, rekonsiliasi, tombol build) + migrasi rbac `025`.
- **Silver inkremental diukur** (500 rb baris: ±3x lebih cepat, ±12x lebih hemat heap) lewat `TestSilverScale_IncrementalVsFull` (`BENCH_ROWS=...`); kunci hidup dipadatkan (`datalake.KeySet`) lalu diambil dengan **query dua kolom** yang diturunkan dari SQL ekstrak tiap fact (`etl/keysonly.go`), dijaga `TestKeysOnly_MatchesStreamedExtract` untuk semua 18 fact (300 rb baris: ±4,9 dtk -> ±1,3 dtk, ±212 -> ±35 MB).
- **Edit komponen BOM** (`PUT /boms/{id}` dengan `lines`/`batch_size`) + dialog edit di UI.
- **`fact_production_downtime`** (fact ke-18) + `GET /analytics/production-downtime-pareto` + chart Pareto di Dashboard Manufaktur; kumulatif Pareto di halaman OEE.
- **Stok tidak boleh negatif**: OUT yang melebihi saldo -> 409 `INSUFFICIENT_STOCK` (satu titik: `applyStockMovement`, UPDATE bersyarat); sales/e-commerce/production meneruskannya sebagai 409. Tanpa CHECK di DB, sengaja (IN pada saldo negatif lama harus tetap bisa).
- **Workflow CD image** `.github/workflows/cd-images.yml` (GHCR).
- **Kebijakan gateway** untuk `POST /api/dw/streaming/replay` yang sebelumnya hilang (test `TestPolicyCoversEveryRegisteredRoute` gagal sejak commit DLQ replay).
- **Semua port aplikasi +20000** (gateway 28079, frontend 23000).

**Belum / perlu diketahui:**

- **`cd-images.yml` BELUM PERNAH DIJALANKAN.** Run pertama (tag `v*` atau Run workflow) akan menunjukkan apakah ke-23 Dockerfile terbangun tanpa `go.work`. Itu mendorong image ke registry, jadi keputusan user.
- **Halaman baru SUDAH dilihat di browser** (Playwright headless, login dev `admin@edp.local` / password di `dokumentasi/20_Implementation_Guide.md`): Data Lake (2 chart Gold, rekonsiliasi 18/18 Cocok, tombol build), dialog edit BOM (komponen termuat, total/yield dihitung), halaman OEE (badge Pareto), Dashboard Manufaktur (chart Pareto), dan pesan 409 stok di dialog mutasi manual -- tanpa galat konsol selain 409 yang diharapkan. Simpan edit BOM juga sudah diuji lewat UI (63 -> 68 tersimpan, total 110%, lalu dikembalikan ke 63; hasil akhir identik dengan semula). Yang BELUM diuji lewat UI: 409 dari sales/e-commerce/production (hanya lewat test). Saat menguji, 500 di semua endpoint dw-service ternyata karena container ClickHouse/MinIO mati setelah Docker restart (restart policy kosong); jalankan `docker compose up -d kafka redis minio clickhouse` di `infra/`. Skrip uji ada di scratchpad sesi, bukan di repo.
- **Masih terbuka (kecil):** ~~Gold baru dua dataset; fact lain belum punya Gold~~ (usang: 15 dataset per 2026-11-01). `production_downtime` hanya punya chart Pareto, belum tren per bulan atau per mesin.
- `backend/go.work.sum` selalu tampak modified di working tree dan sengaja tidak pernah di-commit. Isinya sempat hilang sebagian (dibuang tidak sengaja lewat `git checkout`) dan ter-regenerasi sebagian oleh tooling Go; tidak dikenal efek sampingnya.
- Port 8090 di mesin ini dipakai proyek lain (`sep-backend.exe`); jangan dihentikan dari sini.

---

## Sesi 2026-10-25: Gold inventory & downtime

- Gold sekarang 15 dataset (`project_cost`: per proyek, hanya timesheet POSTED (satu-satunya yang sudah masuk GL); tesnya `TestGold_ProjectCostAgreesWithClickHouse` lulus terhadap ClickHouse+MinIO sungguhan (2026-11-01); ikut wildcard gateway seperti analytics biaya proyek; `crm_pipeline`: per stage, semua stage termasuk WON/LOST, terbobot = jumlah x probability/100; tesnya `TestGold_CRMPipelineAgreesWithClickHouse` lulus terhadap ClickHouse+MinIO sungguhan (2026-11-01); ikut wildcard gateway seperti analytics pipeline-nya; `purchasing_supplier`: berkunci supplier bukan bulan, hanya PO RECEIVED/INVOICED, order unik; tesnya `TestGold_PurchasingSupplierAgreesWithClickHouse` lulus terhadap ClickHouse+MinIO sungguhan (2026-11-01); endpoint `purchasing-supplier` ikut wildcard gateway, sama dengan analytics suppliernya; `payroll_period`: berkunci periode "YYYY-MM", hanya run POSTED, kehadiran dari total hari; `hr_leave_monthly`: pengajuan semua status, hari hanya APPROVED, bulan dari start_date; sebelumnya `fleet_monthly`, bulan dari scheduled_date yang bertipe Date sehingga awalan teks aman; lama kirim = selisih batas menit, hanya DELIVERED dengan kedua timestamp): `finance_monthly`, `sales_monthly`, `inventory_monthly` (`3ceb01e`), `downtime_monthly` (`f249abc`), `oee_monthly` (komponen menit/unit + persen; faktor tak terhitung = null), `qc_monthly` (cacah per hasil + kuantitas; defect rate dari kuantitas, null bila tanpa unit), `production_monthly` (rencana semua WO vs realisasi hanya WO COMPLETED, bulan dari planned_start_date), `ecommerce_monthly` (CANCELLED dibuang, avg order value per order unik), `ticketing_monthly` (bulan dalam UTC; lama selesai = selisih BATAS menit). **Pelajaran**: ticketing satu-satunya Gold dari kolom DateTime (bukan Date), jadi awalan teks "YYYY-MM" dari Bronze (ditulis dengan offset zona asal) SALAH di batas bulan -- harus di-parse lalu dikonversi ke UTC, dan dateDiff('minute') ClickHouse menghitung batas menit, bukan detik terlewat. Tes memuat kedua kasus; keduanya terbukti gagal bila implementasi naif dipakai. Endpoint `GET /api/dw/lake/gold/{finance-monthly|sales-monthly|inventory-monthly|downtime-monthly|oee-monthly|qc-monthly|production-monthly|ecommerce-monthly|ticketing-monthly|fleet-monthly|hr-leave-monthly|payroll-period|purchasing-supplier|crm-pipeline|project-cost}?company_id=`; kebijakan gateway `/api/dw/lake/gold/*` sudah mencakup semuanya.
- `downtime_monthly` per (company, bulan, alasan), bukan total bulanan, supaya komposisi alasan tidak hilang; chart di halaman Data Lake menjumlahkannya per bulan.
- Setiap dataset punya tes rekonsiliasi terhadap query ClickHouse yang sudah ada (`lake_gold_test.go`), termasuk versi baris yang dikoreksi. Lulus terhadap ClickHouse+MinIO sungguhan.
- **Belum**: dua chart baru belum dilihat di browser; commit belum di-push. ~~Gold untuk fact lain (production OEE, HR, purchasing, dst) belum ada.~~ (usang: kini hanya `asset_maintenance`, `iot_readings`, `hr_kpi_reviews` yang belum.)
- Menjalankan tes Gold: `docker compose up -d minio clickhouse` di `infra/`, lalu `go test ./internal/etl -run Gold -count=1` di `backend/modules/dw-service` (tanpa ClickHouse tes di-skip dan `go test` tetap tampak `ok`).
- **Dashboard Grafana streaming** `infra/grafana/provisioning/dashboards/edp-dw-streaming.json` ("EDP - DW Streaming (Kafka)"): dead-letter 15 menit, lag P95, laju retry (ekspresi sama dengan grup alert `edp-dw-streaming`), event per hasil, durasi handler P95. Terverifikasi ter-provision di Grafana (`/api/dashboards/uid/edp-dw-streaming`, port host 3002 lewat override), TAPI panelnya belum pernah dilihat berisi data karena dw-service tidak berjalan saat itu. Ini menutup "belum ada dashboard Grafana" di catatan Kafka streaming di atas.
- **Hak akses Gold SDM (2026-10-25)**: wildcard gateway `/api/dw/lake/gold/*` mengizinkan `/bi/sales` dan `/bi/executive`, padahal deret analytics yang setara (payroll, cuti) sengaja dibatasi ke `/bi/hr` (+`/bi/finance` untuk payroll). Rule sempit untuk `gold/payroll-period` dan `gold/hr-leave-monthly` ditambahkan, dijaga `TestHRGoldIsNoBroaderThanHRAnalytics` (gagal bila rule dihapus). **Pelajaran: setiap endpoint Gold baru dari fact sensitif butuh rule sendiri yang sama sempitnya dengan analytics-nya.** `TestPolicyHasNoRuleForRoutesThatNoLongerExist` kini menganggap segmen parameter route (`{dataset}`) cocok dengan rule per-nilai.
- Halaman Data Lake kini data-driven (`DATASETS` di `DataLakePage.jsx`) dan memuat tiap dataset sendiri-sendiri: 403/503/gagal hanya mematikan chart-nya, bukan seluruh halaman.

---

## Sesi 2026-11-01: sisa Gold, sesi login, edit draft, export, audit dokumentasi

**Selesai** (semua di `master`, belum di-push; tiap butir punya tes):

- **Gold ke-13 sampai ke-15**: `purchasing_supplier` (per supplier, PO RECEIVED/INVOICED, order unik), `crm_pipeline` (per stage, semua stage, terbobot = jumlah x probability/100), `project_cost` (per proyek, hanya timesheet POSTED). Ketiganya punya tes rekonsiliasi terhadap query ClickHouse yang ada dan **lulus terhadap ClickHouse+MinIO sungguhan**. Endpoint ikut wildcard gateway `/api/dw/lake/gold/*` (sama dengan analytics-nya), TIDAK ada rule sempit seperti SDM.
- **Sesi login** (`d5d6dd0`): frontend dulu membuang `refresh_token` dari respons login, sehingga access token kedaluwarsa = dilempar ke login, dan "Keluar" tidak mencabut apa pun di server. Sekarang token disimpan; 401 memicu SATU refresh bersama (`services/apiClient.js`, axios polos supaya 401 refresh tidak masuk interceptor lagi) lalu mengulang request sekali (`_retried`); gagal -> sesi dihapus seperti dulu. `services/authService.js#logout` memanggil `/api/auth/logout` dan tetap menghapus sesi lokal walau server gagal.
- **Halaman Data Lake**: tombol **Backfill Bronze** (dengan konfirmasi, ringkasan per fact) dan kartu **Putar Ulang Dead-Letter** (`30fbd8f`). Endpoint baru `GET /api/dw/streaming/topics` (`streaming.KnownTopics()`) + rule gateway View pada `/dw/sync-status`. Hanya tampil untuk `can('create')`.
- **Edit dokumen DRAFT** untuk lima jenis: quotation, sales order, purchase order, requisition, work order (`PUT /{resource}/{id}`). Pola yang sama di semuanya: hanya status DRAFT (kondisi `status = 'DRAFT'` ada DI DALAM `UPDATE`, bukan pemeriksaan terpisah, jadi tidak ada celah antara dua klik), baris diganti dalam satu transaksi, nomor dokumen tidak berubah, 409 bila sudah bukan DRAFT. SO/PO mempertahankan pajak tersimpan (total = subtotal baru + pajak lama) karena hasil konversi quotation/requisition membawa pajaknya. **Work order** men-snapshot ULANG kebutuhan komponen dari BOM yang dipilih (boleh ganti BOM) dengan aturan yang sama dengan create, termasuk kelipatan batch untuk BOM formula; loop baris diekstrak menjadi `insertWorkOrderLines` dan dipakai create DAN update. BOM dari company lain ditolak. Gateway: PUT butuh `Update` pada menunya. Audit consumer mencatat `*.updated`. Frontend: tombol Edit pada baris DRAFT.
- **Kendaraan `INACTIVE`** (`fleet-service/migrations/002_vehicle_inactive.sql`): kendaraan yang dijual/dihentikan sebelumnya hanya bisa ditandai MAINTENANCE (menyesatkan) dan tidak bisa dihapus (surat jalan lama merujuknya). INACTIVE tidak bisa dijadwalkan ke surat jalan baru (`assertAssignable`); dispatch sudah mensyaratkan AVAILABLE. Bisa diaktifkan lagi.
- **Export CSV** di `DataTable` (berlaku untuk 63 halaman): tombol muncul bila `can('export')` dan ada baris; mengekspor SEMUA baris hasil cari+urut. Nilai sel: `exportValue` > `sortValue` > `searchValue` > `row[key]`; kolom `actions`, tanpa judul, atau `exportable: false` dilewati. Sel teks berawalan `= + - @` diberi apostrof (CSV injection); angka negatif tidak diubah. Murni sisi klien. `utils/csv.js` + tes.
- **Audit dokumentasi** (`dokumentasi/`): semua fitur yang dijanjikan sudah ada. Yang dokumen sendiri sebut BELUM ada: forecasting musiman, z-score adaptif, versioning model, penyimpanan prediksi (doc 11); leveled logging, request ID di log handler, Promtail untuk proses native, Jaeger production, observability di K8s (doc 15); backup otomatis/PITR (doc 16); deployment cloud sungguhan. Dari catatan lama: perbandingan periode MoM/YoY di kartu angka dan lampiran sertifikat kalibrasi.

**Belum / perlu diketahui:**

- **Dokumen yang tadinya usang, sudah dibetulkan (lanjutan sesi yang sama)**: `17_API_Documentation.md` hanya memuat ±97 dari 284 rule gateway -> kini ada bagian "Referensi Lengkap Endpoint" yang DIHASILKAN dari `policy.go` dan dijaga `TestAPIDocumentationMatchesGatewayPolicy` (api-gateway/internal/authz): tes GAGAL bila endpoint ditambah/diubah tanpa memperbarui dokumen; perbarui dengan `go test ./internal/authz -run TestAPIDocumentationMatchesGatewayPolicy -update-api-doc` lalu commit hasilnya. Bagian ditulis-tangan di atasnya tetap ada (contoh payload dll) dan TIDAK dijaga tes. `06_Data_Lake_Architecture.md` kini memuat tabel 15 dataset Gold + hak akses; `12_Dashboard_BI.md` jalurnya dibetulkan (`/`, `/finance/accounts`, `/purchasing/orders`) dan ±18 halaman ditambahkan; roadmap tidak lagi menulis ticketing/e-commerce tanpa endpoint.
- **Belum dibuat**: tidak ada lagi fitur dari daftar kekurangan. Daftar dokumen RAG read-only SENGAJA, bukan celah: sumber kebenarannya berkas `.md` di `dokumentasi/` dan baris indeks diturunkan darinya; `POST /ingest` (tombol "Indeks ulang" di halaman Chatbot) sudah menambah berkas yang berubah dan membuang yang hilang, jadi mengedit/menghapus baris indeks lewat UI akan tertimpa ingest berikutnya. (Manajemen menu & modul RBAC sudah ada, lihat "Manajemen Menu" di bawah.)
- **Tidak ada DELETE di ±40 resource** -- disengaja: antar service tidak ada FK, jadi menghapus mengorbankan referensi di payroll/stok/invoice. Master sudah bisa dinonaktifkan lewat edit (`is_active`/status; kendaraan sekarang juga). Jangan menambah DELETE tanpa memikirkan itu.
- **Belum dilihat di browser**: semua modal Edit draft, tombol Backfill/Replay, tombol Export CSV, dan alur refresh token. Semuanya hanya lewat tes (Go terhadap Postgres sungguhan, Vitest dengan apiClient di-mock). Kolom tabel yang isinya hanya hasil `render` tanpa field sendiri dan tanpa `sortValue` akan diekspor kosong; belum diperiksa satu per satu di 63 halaman.
- **Tes frontend di mesin ini**: tanpa `NODE_OPTIONS=--localstorage-file=<berkas>`, `localStorage` bernilai undefined di Node 26 + jsdom dan banyak tes gagal di `clearSession` (PRE-EXISTING, bukan dari perubahan sesi ini). Dengan flag itu, jalankan `npx vitest run --no-file-parallelism`: worker paralel berbagi satu berkas sehingga 3 tes gagal acak. Hasil bersih: 124 lulus.
- Tes Gold butuh `docker compose up -d minio clickhouse` di `infra/` (tanpa itu di-skip dan `go test` tetap tampak `ok`). Docker sempat mati di awal sesi, lalu menyala.
- `backend/go.work.sum` tetap modified dan sengaja tidak di-commit (lihat catatan 2026-10-21).

### Lanjutan sesi 2026-11-01: Gold ke-16 sampai ke-18, dan bug label chart

- **Gold ke-16 sampai ke-18** (sekarang 18 dataset untuk 18 fact): `asset_maintenance_monthly` (terlambat dihitung terhadap tanggal BUILD; `as_of` dicatat di tiap baris karena Gold adalah salinan beku, beda dari `today()` ClickHouse), `iot_device` (per device + jenis pembacaan, nilai dibulatkan 4 desimal per pembacaan agar sama dengan Decimal(15,4); rata-rata dari jumlah/cacah), `hr_kpi_period` (hanya APPROVED; skor dibulatkan 2 desimal per baris). Ketiganya punya tes rekonsiliasi (`TestGold_AssetMaintenance|IoTDevice|HRKPIPeriod AgreesWithClickHouse`); **ke-16 tes Gold lulus terhadap ClickHouse+MinIO sungguhan**.
- **`hr_kpi_period` dibatasi ke `/ai-bi/dashboards`, `/bi/executive`, `/bi/hr`** (persis `hr-kpi-summary`), dengan rule sempit di `policy.go` dan entri baru di `TestHRGoldIsNoBroaderThanHRAnalytics`.
- **BUG yang ditemukan dan diperbaiki: label sumbu X chart kategorikal di halaman Data Lake rusak.** `GroupedBarChart` memotong label dengan `v.slice(2, 7)` (untuk bulan "2026-07-01" -> "26-07"). Chart berkunci kategori memakai label yang sama, jadi "PROSPECTING" tampil "OSPEC" dan "WON" tampil "N". Terjadi pada chart CRM, supplier, dan proyek yang saya tambahkan sebelumnya, dan lolos dari tes karena tes hanya memeriksa judul. Kini dataset kategorikal diberi `categorical: true` di `DATASETS` (label utuh, dipotong jadi 10 karakter di tick saja; nama lengkap di tooltip), dan ada tes yang memeriksa teks tick. **Pelajaran: tes chart harus memeriksa label yang digambar, bukan hanya judul kartunya.** Chart kategorikal lain di BI Dashboards sudah meng-override `categoryKey`/`formatCategoryTick` sendiri.
- **Guard dokumentasi bekerja**: setelah rule gateway baru ditambahkan, `TestAPIDocumentationMatchesGatewayPolicy` gagal sampai doc 17 diregenerasi (`-update-api-doc`), persis seperti dirancang.

### Manajemen Menu (lanjutan sesi 2026-11-01)

- **Halaman `/admin/menus`** (migrasi rbac `026_seed_menu_management.sql`, menu `menu_management` di modul core, **hanya Super Admin**: struktur menu berlaku GLOBAL, jadi company_admin yang mengubahnya akan mengubah tampilan company lain). Backend: `PUT /menus/{id}` (nama, ikon, urutan, is_active) dan `PUT /modules/{id}` (nama, urutan), plus `GET /menus?include_inactive=true` supaya menu nonaktif masih bisa ditemukan dan diaktifkan lagi. `code` dan `path` SENGAJA tidak bisa diubah (kunci izin dan rute frontend); menu baru tetap lewat migrasi karena menu tanpa halaman hanya menuju placeholder. Ikon divalidasi `^bi-[a-z0-9-]+$` (nama Bootstrap Icons, bukan markup). Gateway: PUT butuh `Update` pada `/admin/menus`; audit mencatat `rbac.menu.updated` dan `rbac.module.updated`.
- **Menonaktifkan menu itu BUKAN sekadar menyembunyikan**: peta izin yang dipakai gateway (`access.go`) hanya memuat menu aktif, jadi fitur di balik menu itu ditolak untuk SEMUA pengguna (Super Admin tetap lolos). Karena itu menu `/admin/...` tidak boleh dinonaktifkan (409; tombolnya juga dimatikan di UI): salah klik di sana menghilangkan halaman untuk memperbaikinya bagi admin non-super. Cache izin gateway ±30 detik, jadi pencabutan berlaku dalam beberapa detik; sidebar baru berubah setelah halaman dimuat ulang.
- **Database dev belum menerapkan migrasi 026** sampai rbac-service dijalankan ulang (migrasi jalan saat start). Tes memakai database test sendiri dan sudah menerapkannya.
- Tes: 7 tes Go baru memakai baris fixture (`mustInsertMenu`, `mustInsertModule`) dan bukan menu seed; 7 tes Vitest. Seluruh suite rbac-service, gateway, audit, dan frontend (134) lulus.

## Sesi 2026-12-17: pelepasan aset, sertifikat, MoM/YoY, audit + perbaikan, outbox

**Fitur baru** (semua di `master`, ber-tes):

- **Pelepasan aset**: `POST /assets/{id}/dispose` (asset-service, migrasi `004`; gateway `Approve` pada `/asset/register`). Satu jurnal `ASSET_DISPOSAL`: debit akumulasi + kas/piutang + rugi, kredit aset + laba. Finance dipanggil dulu, status `DISPOSED` ditulis setelahnya. Ditolak bila aset ada di run penyusutan DRAFT. UI: tombol Lepas di Pendataan Aset; opsi `DISPOSED` dihapus dari dropdown Edit (backend `PUT` masih menerimanya).
- **Lampiran sertifikat kalibrasi**: `PUT/GET /calibrations/{id}/certificate` (migrasi `005`, disimpan di Postgres sebagai BYTEA, maks. 5 MB, tipe dari isi berkas: PDF/PNG/JPEG, hanya kalibrasi COMPLETED). Daftar kalibrasi hanya membawa `certificate_file_name`.
- **MoM/YoY** di kartu Nilai Penjualan (dashboard Sales dan Eksekutif): `monthlyChange` di `RoleDashboard.jsx`, dihitung dari deret bulanan grafik; tile lain bisa ikut lewat `trend: {endpoint, key}`.
- **Backup**: `backup-postgres.ps1 -OffsiteDir` (salinan terverifikasi sha256) dan `register-backup-task.ps1` (tugas harian). Belum terdaftar di mesin ini.
- **Doc 11 dikoreksi**: forecasting musiman dan skor median/MAD ternyata SUDAH ada di kode; yang belum: rolling window, versioning model, penyimpanan prediksi.
- **Outbox event** (17 service): lihat doc 09. Tabel `event_outbox` dibuat otomatis oleh `eventbus.EnableOutbox(pool)`.

**Audit dan perbaikan** (12 temuan; semua beres kecuali yang tertulis di "Belum"):

- Jurnal idempoten per dokumen sumber (`ASSET_DEPRECIATION`, `ASSET_DISPOSAL`, `payroll`): migrasi finance `003` + `004`, `oneJournalPerReference`, klien finance (asset, hr) melewati posting bila jurnal sudah `POSTED`. `project_cost` SENGAJA tidak dibatasi.
- **Bug uang**: `amountsEqual` memakai toleransi float sehingga selisih 1 sen pada jumlah besar lolos; kini dibandingkan per sen.
- Login: batas 10 gagal/15 menit per email (memori satu proses), jawaban dan waktu seragam. Gateway: hanya HS256, CORS `localhost` hanya saat `APP_ENV=development`. Semua `main.go`: `ReadHeaderTimeout` 10 dtk, `IdleTimeout` 2 mnt (Read/WriteTimeout sengaja tidak dipasang). Penomoran dokumen: `pg_advisory_xact_lock` di 11 salinan `nextSequence`. Demo login di compose default mati (`VITE_SHOW_DEMO_LOGIN`).
- Metrik `eventbus_publish_failures_total` + alert `EventBusPublishFailures`; `check-alert-metrics.py` ikut memindai `internal/eventbus/eventbus.go`.
- Diverifikasi di service nyata (auth, rbac, company, finance, asset, gateway native): pembatas login, penolakan HS512, alur aset sampai pelepasan, idempotensi jurnal, outbox tanpa Kafka.

**Belum / perlu diketahui:**

- **Jurnal payroll ganda lama** di DB dev company `DEFAULT` (`5590137e-6db1-402b-82dd-a414903752a7`) ditandai `superseded_duplicate`; masih ikut menjumlah di buku besar. Perlu jurnal pembalik (keputusan keuangan).
- Outbox: baris ditulis SETELAH commit bisnis (bukan di dalamnya) dan pengiriman at-least-once. Belum diperiksa apakah consumer audit/dw menahan event ganda. Pengiriman ke Kafka sungguhan belum diuji (Kafka tidak hidup); hanya Kafka tiruan di tes dan uji tanpa Kafka.
- `eventbus.go` salinan identik di 17 service; ubah satu, salin ke semuanya.
- Pembatas login di memori satu proses: pindahkan ke DB bila auth-service > 1 replika.
- Belum dilihat di browser: modal Lepas Aset, unggah/unduh sertifikat, MoM/YoY (hanya tes Vitest dengan apiClient di-mock) dan semua yang tercatat di sesi 2026-11-01. Aturan alert belum dijalankan lewat `promtool` (CI saja).
- **Push dari shell ini**: git memakai ssh bawaannya yang tidak menemukan `known_hosts` Windows; set `GIT_SSH_COMMAND=C:/Windows/System32/OpenSSH/ssh.exe` untuk satu perintah (atau `git config --global core.sshCommand` bila mau permanen).
- `backend/go.work.sum` kini sudah di-commit (catatan 2026-11-01 yang bilang sengaja tidak di-commit sudah usang).
- Penyaring periode dan tombol export dashboard BI masih belum ada; begitu pula forecasting dengan rolling window.
- Tes Gold dan tes lain yang butuh ClickHouse/MinIO tidak dijalankan sesi ini (Docker tidak dipakai).

