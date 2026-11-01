import { useCallback, useEffect, useState } from 'react'
import apiClient from '../../services/apiClient.js'
import GroupedBarChart from '../aibi/GroupedBarChart.jsx'
import {
  CRM_PIPELINE_SERIES,
  ECOMMERCE_SERIES,
  FINANCE_SERIES,
  FLEET_DELIVERY_SERIES,
  HR_LEAVE_SERIES,
  PAYROLL_SERIES,
  PRODUCTION_DOWNTIME_SERIES,
  PRODUCTION_OEE_SERIES,
  PRODUCTION_SERIES,
  PROJECT_COST_SERIES,
  PURCHASING_SERIES,
  QC_SERIES,
  SALES_SERIES,
  STOCK_SERIES,
  TICKETING_SERIES,
  formatPercent,
} from '../bi/chartSeries.js'
import { useCompany } from '../../store/CompanyContext.jsx'
import { usePagePermission } from '../../store/PermissionContext.jsx'

const STATUS_LABEL = {
  MATCH: { text: 'Cocok', cls: 'bg-success' },
  MISSING_FROM_LAKE: { text: 'Kurang di lake', cls: 'bg-warning text-dark' },
  EXTRA_IN_LAKE: { text: 'Lebih di lake', cls: 'bg-warning text-dark' },
  ERROR: { text: 'Error', cls: 'bg-danger' },
}

const number = (v) => new Intl.NumberFormat('id-ID').format(v)
const rupiah = (v) => `Rp ${number(Math.round(v))}`

// Gold mengirim desimal sebagai string ("5000000"); chart butuh angka. Kunci
// bulannya `month`, kecuali payroll yang berkunci `period` ("2026-08").
function toSeries(rows, keys) {
  return rows
    .map((r) => ({ month: r.month ?? r.period, ...Object.fromEntries(keys.map((k) => [k, Number(r[k])])) }))
    .sort((a, b) => a.month.localeCompare(b.month))
}

// Faktor OEE null = belum bisa dihitung; tetap null (bukan 0) seperti di BI Dashboards.
function oeeSeries(rows) {
  const keys = ['availability_pct', 'performance_pct', 'quality_pct', 'oee_pct']
  return rows
    .map((r) => ({ month: r.month, ...Object.fromEntries(keys.map((k) => [k, r[k] == null ? null : Number(r[k])])) }))
    .sort((a, b) => a.month.localeCompare(b.month))
}

// Gold downtime per (bulan, alasan); chart ini hanya total menit per bulan.
function sumByMonth(rows, key) {
  const byMonth = new Map()
  for (const r of rows) byMonth.set(r.month, (byMonth.get(r.month) ?? 0) + Number(r[key]))
  return [...byMonth].map(([month, v]) => ({ month, [key]: v })).sort((a, b) => a.month.localeCompare(b.month))
}

// Satu daftar untuk memuat DAN menggambar: tiap dataset dimuat sendiri-sendiri,
// jadi satu yang ditolak (mis. SDM tanpa akses /bi/hr) atau gagal hanya
// mematikan chart-nya, bukan seluruh halaman.
// Gold belanja berkunci supplier, bukan bulan: 10 supplier terbesar, label = nama.
function topSuppliers(rows) {
  return rows
    .map((r) => ({ month: r.supplier_name || r.supplier_code, total_spend: Number(r.total_spend) }))
    .sort((a, b) => b.total_spend - a.total_spend)
    .slice(0, 10)
}

// Gold pipeline sudah berurutan menurut tahap; toSeries akan mengurutkannya abjad.
function pipelineSeries(rows) {
  return rows.map((r) => ({ month: r.stage, total_amount: Number(r.total_amount), weighted_amount: Number(r.weighted_amount) }))
}

// Gold biaya proyek berkunci proyek: 10 terbesar menurut biaya diposting.
function topProjects(rows) {
  return rows
    .map((r) => ({ month: r.project_name || r.project_code, posted_amount: Number(r.posted_amount) }))
    .sort((a, b) => b.posted_amount - a.posted_amount)
    .slice(0, 10)
}

const DATASETS = [
  { path: 'finance-monthly', title: 'Revenue vs Expense per Bulan', hint: 'Dataset finance_monthly', series: FINANCE_SERIES, shape: (r) => toSeries(r, ['revenue', 'expense']) },
  { path: 'sales-monthly', title: 'Nilai Penjualan per Bulan', hint: 'Dataset sales_monthly', series: SALES_SERIES, shape: (r) => toSeries(r, ['sales_value']) },
  { path: 'inventory-monthly', title: 'Stok Masuk vs Keluar per Bulan', hint: 'Dataset inventory_monthly', series: STOCK_SERIES, format: number, shape: (r) => toSeries(r, ['stock_in', 'stock_out']) },
  { path: 'downtime-monthly', title: 'Downtime Produksi per Bulan', hint: 'Dataset downtime_monthly (total menit semua alasan)', series: PRODUCTION_DOWNTIME_SERIES, format: (v) => `${number(v)} menit`, shape: (r) => sumByMonth(r, 'minutes') },
  { path: 'oee-monthly', title: 'OEE per Bulan', hint: 'Dataset oee_monthly (hanya run yang sudah ditutup)', series: PRODUCTION_OEE_SERIES, format: formatPercent, shape: oeeSeries },
  { path: 'qc-monthly', title: 'Inspeksi QC per Bulan', hint: 'Dataset qc_monthly (cacah inspeksi per hasil)', series: QC_SERIES, format: number, shape: (r) => toSeries(r, ['pass_count', 'partial_count', 'fail_count']) },
  { path: 'production-monthly', title: 'Rencana vs Realisasi Produksi per Bulan', hint: 'Dataset production_monthly (realisasi hanya dari work order selesai)', series: PRODUCTION_SERIES, format: number, shape: (r) => toSeries(r, ['quantity_planned', 'quantity_produced']) },
  { path: 'ecommerce-monthly', title: 'Penjualan E-commerce per Bulan', hint: 'Dataset ecommerce_monthly (order CANCELLED tidak dihitung)', series: ECOMMERCE_SERIES, shape: (r) => toSeries(r, ['revenue']) },
  { path: 'ticketing-monthly', title: 'Tiket per Bulan Pembuatan', hint: 'Dataset ticketing_monthly (bulan menurut UTC, sama dengan data warehouse)', series: TICKETING_SERIES, format: number, shape: (r) => toSeries(r, ['resolved_count', 'open_count']) },
  { path: 'fleet-monthly', title: 'Pengiriman per Bulan Jadwal', hint: 'Dataset fleet_monthly (selesai vs dibatalkan, menurut scheduled_date)', series: FLEET_DELIVERY_SERIES, format: number, shape: (r) => toSeries(r, ['delivered_count', 'cancelled_count']) },
  { path: 'hr-leave-monthly', title: 'Hari Cuti Disetujui per Bulan', hint: 'Dataset hr_leave_monthly (hanya cuti APPROVED, menurut tanggal mulai)', series: HR_LEAVE_SERIES, format: (v) => `${number(v)} hari`, shape: (r) => toSeries(r, ['annual_days', 'sick_days', 'unpaid_days', 'other_days']) },
  { path: 'payroll-period', title: 'Payroll per Periode', hint: 'Dataset payroll_period (hanya run POSTED)', series: PAYROLL_SERIES, shape: (r) => toSeries(r, ['total_net', 'total_deduction']) },
  { path: 'purchasing-supplier', title: 'Belanja per Supplier', hint: 'Dataset purchasing_supplier (hanya PO diterima/ditagih, 10 terbesar)', series: PURCHASING_SERIES, shape: topSuppliers },
  { path: 'crm-pipeline', title: 'Pipeline CRM per Stage', hint: 'Dataset crm_pipeline (semua stage termasuk WON/LOST; terbobot = nilai x peluang)', series: CRM_PIPELINE_SERIES, shape: pipelineSeries },
  { path: 'project-cost', title: 'Biaya Proyek', hint: 'Dataset project_cost (hanya timesheet POSTED ke GL, 10 terbesar)', series: PROJECT_COST_SERIES, shape: topProjects },
]

const ERROR_TEXT = {
  denied: 'Akun ini tidak punya akses ke dataset ini.',
  unavailable: 'Data lake (MinIO) tidak tersedia.',
  failed: 'Gagal memuat dataset ini. Pastikan dw-service dan MinIO aktif.',
}

// state: undefined = memuat, { rows } = berhasil, { error } = ditolak/gagal.
function GoldChart({ dataset, state }) {
  const { title, hint, series, format = rupiah } = dataset
  return (
    <div className="card p-3">
      <div className="fw-semibold">{title}</div>
      <div className="text-secondary small mb-2">{hint}</div>
      {state === undefined ? (
        <div className="text-secondary small">Memuat...</div>
      ) : state.error ? (
        <div className="text-secondary small">{ERROR_TEXT[state.error]}</div>
      ) : state.rows.length === 0 ? (
        <div className="text-secondary small">Dataset Gold kosong untuk company ini. Jalankan build.</div>
      ) : (
        <GroupedBarChart data={state.rows} series={series} formatValue={format} />
      )}
    </div>
  )
}

function DataLakePage() {
  const { companyId } = useCompany()
  const { can } = usePagePermission()
  const [gold, setGold] = useState({})
  const [reconcile, setReconcile] = useState(null)
  const [reconcileError, setReconcileError] = useState('')
  const [building, setBuilding] = useState(false)
  const [buildResult, setBuildResult] = useState(null)

  const loadGold = useCallback(() => {
    if (!companyId) return
    setGold({})
    const params = { company_id: companyId }
    for (const d of DATASETS) {
      apiClient
        .get(`/api/dw/lake/gold/${d.path}`, { params })
        .then(({ data }) => setGold((g) => ({ ...g, [d.path]: { rows: d.shape(data) } })))
        .catch((err) => {
          const status = err.response?.status
          const error = status === 403 ? 'denied' : status === 503 ? 'unavailable' : 'failed'
          setGold((g) => ({ ...g, [d.path]: { error } }))
        })
    }
  }, [companyId])

  const loadReconcile = useCallback(() => {
    setReconcileError('')
    apiClient
      .get('/api/dw/lake/reconcile')
      .then(({ data }) => setReconcile(data))
      .catch((err) =>
        setReconcileError(
          err.response?.status === 403
            ? 'Akun ini tidak punya akses ke status rekonsiliasi.'
            : 'Gagal memuat rekonsiliasi. Pastikan ClickHouse dan MinIO aktif.'
        )
      )
  }, [])

  useEffect(() => {
    loadGold()
    loadReconcile()
  }, [loadGold, loadReconcile])

  async function handleBuild() {
    setBuilding(true)
    setBuildResult(null)
    try {
      const { data } = await apiClient.post('/api/dw/lake/build')
      setBuildResult({ errors: data.errors ?? [] })
    } catch (err) {
      setBuildResult({ errors: err.response?.data?.errors ?? [err.response?.data?.error ?? 'Gagal membangun data lake'] })
    } finally {
      setBuilding(false)
      loadGold()
      loadReconcile()
    }
  }

  return (
    <div className="d-flex flex-column gap-3">
      <div className="d-flex align-items-center justify-content-between">
        <div>
          <h2 className="edp-page-title">Data Lake — Gold</h2>
          <div className="text-secondary small">
            Agregat bulanan siap-pakai yang dihitung dari Silver (Bronze → Silver → Gold di MinIO). Angka hanya sesegar build terakhir.
          </div>
        </div>
        {can('create') && (
          <button type="button" className="btn btn-primary btn-sm" disabled={building} onClick={handleBuild}>
            <i className="bi bi-hammer me-1" />
            {building ? 'Membangun...' : 'Build Silver + Gold'}
          </button>
        )}
      </div>

      {buildResult &&
        (buildResult.errors.length === 0 ? (
          <div className="alert alert-success py-2 small mb-0">Build selesai tanpa error.</div>
        ) : (
          <div className="alert alert-warning py-2 small mb-0">
            Build selesai sebagian — Gold dihitung dari Silver yang ada, jangan dipercaya penuh:
            {buildResult.errors.map((e) => (
              <div key={e}>{e}</div>
            ))}
          </div>
        ))}

      {Object.values(gold).some((s) => s.error === 'unavailable') && (
        <div className="alert alert-danger py-2 small mb-0">{ERROR_TEXT.unavailable}</div>
      )}

      {DATASETS.map((d) => (
        <GoldChart key={d.path} dataset={d} state={gold[d.path]} />
      ))}

      <div className="card p-3">
        <div className="d-flex align-items-center justify-content-between mb-1">
          <div className="fw-semibold">Rekonsiliasi Lake vs ClickHouse</div>
          {reconcile && (
            <span className={`badge ${reconcile.consistent ? 'bg-success' : 'bg-warning text-dark'}`}>
              {reconcile.consistent ? 'Konsisten' : 'Ada selisih'}
            </span>
          )}
        </div>
        <div className="text-secondary small mb-2">
          Hanya membandingkan JUMLAH baris, bukan isinya. Silver yang usang (belum di-build sejak sync terakhir) juga terbaca sebagai selisih.
        </div>
        {reconcileError && <div className="alert alert-danger py-2 small mb-0">{reconcileError}</div>}
        {reconcile && (
          <div className="table-responsive">
            <table className="table table-sm align-middle mb-0">
              <thead>
                <tr>
                  <th>Fact</th>
                  <th className="text-end">Silver</th>
                  <th className="text-end">ClickHouse</th>
                  <th className="text-end">Selisih</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {reconcile.facts.map((f) => {
                  const s = STATUS_LABEL[f.status] ?? { text: f.status, cls: 'bg-secondary' }
                  return (
                    <tr key={f.fact}>
                      <td><code>{f.fact}</code></td>
                      <td className="text-end">{number(f.silver_rows)}</td>
                      <td className="text-end">{number(f.clickhouse_rows)}</td>
                      <td className="text-end">{number(f.difference)}</td>
                      <td>
                        <span className={`badge ${s.cls}`}>{s.text}</span>
                        {f.error && <span className="text-danger small ms-2">{f.error}</span>}
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  )
}

export default DataLakePage
