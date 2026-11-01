import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import DataLakePage from './DataLakePage.jsx'
import apiClient from '../../services/apiClient.js'

vi.mock('../../services/apiClient.js', () => ({
  default: { get: vi.fn(), post: vi.fn() },
}))

vi.mock('../../store/CompanyContext.jsx', () => ({
  useCompany: () => ({ companyId: 'company-1', branchId: null }),
}))

let canCreate = true
vi.mock('../../store/PermissionContext.jsx', () => ({
  usePagePermission: () => ({ can: (a) => (a === 'create' ? canCreate : true) }),
}))

const reconcile = {
  consistent: false,
  facts: [
    { fact: 'finance_journal_lines', silver_rows: 36, clickhouse_rows: 36, difference: 0, status: 'MATCH' },
    { fact: 'iot_readings', silver_rows: 1, clickhouse_rows: 22, difference: 21, status: 'MISSING_FROM_LAKE' },
  ],
}

function mockApi({ gold = {}, rec = reconcile } = {}) {
  apiClient.get.mockImplementation((url) => {
    if (url.includes('finance-monthly'))
      return Promise.resolve({ data: gold.finance ?? [{ company_id: 'company-1', month: '2026-07-01', revenue: '5000000', expense: '2000000' }] })
    if (url.includes('sales-monthly'))
      return Promise.resolve({ data: gold.sales ?? [{ company_id: 'company-1', month: '2026-07-01', sales_value: '24000' }] })
    if (url.includes('inventory-monthly'))
      return Promise.resolve({ data: gold.inventory ?? [{ company_id: 'company-1', month: '2026-07-01', stock_in: '120.5', stock_out: '30.25' }] })
    if (url.includes('downtime-monthly'))
      return Promise.resolve({
        data: gold.downtime ?? [
          { company_id: 'company-1', month: '2026-07-01', reason_code: 'BREAKDOWN', minutes: 40 },
          { company_id: 'company-1', month: '2026-07-01', reason_code: 'SETUP', minutes: 30 },
        ],
      })
    if (url.includes('oee-monthly'))
      return Promise.resolve({
        data: gold.oee ?? [
          { company_id: 'company-1', month: '2026-07-01', availability_pct: 85.71, performance_pct: 88.89, quality_pct: 93.75, oee_pct: 71.43 },
          { company_id: 'company-1', month: '2026-08-01', availability_pct: 90, performance_pct: null, quality_pct: null, oee_pct: null },
        ],
      })
    if (url.includes('qc-monthly'))
      return Promise.resolve({
        data: gold.qc ?? [{ company_id: 'company-1', month: '2026-07-01', pass_count: 4, partial_count: 1, fail_count: 2, defect_rate_pct: 3.5 }],
      })
    if (url.includes('production-monthly'))
      return Promise.resolve({
        data: gold.production ?? [{ company_id: 'company-1', month: '2026-07-01', quantity_planned: '170', quantity_produced: '80' }],
      })
    if (url.includes('ecommerce-monthly'))
      return Promise.resolve({
        data: gold.ecommerce ?? [{ company_id: 'company-1', month: '2026-07-01', order_count: 2, line_count: 3, items_sold: '5', revenue: '150500', avg_order_value: 75250 }],
      })
    if (url.includes('ticketing-monthly'))
      return Promise.resolve({
        data: gold.ticketing ?? [{ company_id: 'company-1', month: '2026-07-01', ticket_count: 5, resolved_count: 3, open_count: 2, urgent_count: 1, avg_resolve_hours: 1.5 }],
      })
    if (url.includes('fleet-monthly'))
      return Promise.resolve({
        data: gold.fleet ?? [{ company_id: 'company-1', month: '2026-07-01', total_deliveries: 6, delivered_count: 4, cancelled_count: 1, avg_delivery_hours: 2.5 }],
      })
    if (url.includes('hr-leave-monthly'))
      return Promise.resolve({
        data: gold.hrLeave ?? [{ company_id: 'company-1', month: '2026-07-01', total_requests: 5, approved_count: 4, annual_days: 5, sick_days: 2, unpaid_days: 1, other_days: 0 }],
      })
    if (url.includes('payroll-period'))
      return Promise.resolve({
        data: gold.payroll ?? [{ company_id: 'company-1', period: '2026-07', employee_count: 3, total_gross: '5000000', total_deduction: '500000', total_net: '4500000' }],
      })
    if (url.includes('purchasing-supplier'))
      return Promise.resolve({
        data: gold.purchasing ?? [{ company_id: 'company-1', supplier_code: 'SUP-A', supplier_name: 'Supplier A', order_count: 2, line_count: 3, total_spend: '1750' }],
      })
    if (url.includes('crm-pipeline'))
      return Promise.resolve({
        data: gold.crm ?? [{ company_id: 'company-1', stage: 'PROSPECTING', opportunity_count: 2, total_amount: '300', weighted_amount: '30' }],
      })
    if (url.includes('project-cost'))
      return Promise.resolve({
        data: gold.project ?? [{ company_id: 'company-1', project_code: 'PRJ-A', project_name: 'Proyek A', project_status: 'ACTIVE', timesheet_count: 2, posted_hours: '10', posted_amount: '1000' }],
      })
    if (url.includes('asset-maintenance-monthly'))
      return Promise.resolve({
        data: gold.asset ?? [{ company_id: 'company-1', month: '2026-08-01', scheduled_count: 4, completed_count: 3, cancelled_count: 1, overdue_count: 0, avg_delay_days: 1.7 }],
      })
    if (url.includes('hr-kpi-period'))
      return Promise.resolve({
        data: gold.kpi ?? [{ company_id: 'company-1', period: '2026-07', review_count: 4, approved_count: 3, avg_score: 77.6, sangat_baik_count: 1, baik_count: 1, cukup_count: 1, perlu_perbaikan_count: 0 }],
      })
    if (url.includes('iot-device'))
      return Promise.resolve({
        data: gold.iot ?? [
          { company_id: 'company-1', device_code: 'DEV-A', reading_type: 'TEMPERATURE', reading_count: 3 },
          { company_id: 'company-1', device_code: 'DEV-A', reading_type: 'HUMIDITY', reading_count: 9 },
        ],
      })
    if (url.includes('streaming/topics')) return Promise.resolve({ data: ['finance.journal.posted', 'sales.order.fulfilled'] })
    if (url.includes('reconcile')) return Promise.resolve({ data: rec })
    return Promise.resolve({ data: [] })
  })
}

beforeEach(() => {
  apiClient.get.mockReset()
  apiClient.post.mockReset()
  canCreate = true
})

afterEach(cleanup)

describe('DataLakePage', () => {
  it('menampilkan tabel rekonsiliasi dengan status per fact', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Ada selisih')).toBeTruthy()
    expect(screen.getByText('Cocok')).toBeTruthy()
    expect(screen.getByText('Kurang di lake')).toBeTruthy()
    expect(screen.getByText('iot_readings')).toBeTruthy()
  })

  it('meminta Gold untuk company aktif', async () => {
    mockApi()
    render(<DataLakePage />)
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/finance-monthly', { params: { company_id: 'company-1' } })
    )
  })

  it('menjelaskan dataset kosong alih-alih menggambar chart kosong', async () => {
    mockApi({ gold: { finance: [], sales: [], inventory: [] } })
    render(<DataLakePage />)
    expect((await screen.findAllByText(/Dataset Gold kosong/)).length).toBe(3)
  })

  it('meminta Gold OEE dan menggambar chartnya (bulan dengan faktor null tidak membuat halaman gagal)', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('OEE per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/oee-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold QC dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Inspeksi QC per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/qc-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold produksi dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Rencana vs Realisasi Produksi per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/production-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold e-commerce dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Penjualan E-commerce per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/ecommerce-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold tiket dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Tiket per Bulan Pembuatan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/ticketing-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold pengiriman dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Pengiriman per Bulan Jadwal')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/fleet-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold cuti dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Hari Cuti Disetujui per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/hr-leave-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('memuat setiap dataset sendiri-sendiri: 403 di satu dataset tidak mematikan chart lain', async () => {
    mockApi()
    const base = apiClient.get.getMockImplementation()
    apiClient.get.mockImplementation((url, ...rest) =>
      url.includes('payroll-period') || url.includes('hr-leave-monthly')
        ? Promise.reject({ response: { status: 403 } })
        : base(url, ...rest)
    )
    render(<DataLakePage />)
    expect((await screen.findAllByText('Akun ini tidak punya akses ke dataset ini.')).length).toBe(2)
    expect(screen.getByText('Revenue vs Expense per Bulan')).toBeTruthy()
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
    expect(screen.queryByText('Gagal memuat dataset ini. Pastikan dw-service dan MinIO aktif.')).toBeNull()
  })

  it('meminta Gold payroll per periode dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Payroll per Periode')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/payroll-period', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold belanja per supplier dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Belanja per Supplier')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/purchasing-supplier', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold pipeline CRM dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Pipeline CRM per Stage')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/crm-pipeline', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('meminta Gold biaya proyek dan menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Biaya Proyek')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/project-cost', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('Backfill menampilkan ringkasan dan fact yang gagal', async () => {
    mockApi()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    apiClient.post.mockResolvedValue({
      data: [
        { fact: 'sales_order_lines', rows_written: 10 },
        { fact: 'iot_readings', rows_written: 0, error: 'koneksi ditolak' },
      ],
    })
    render(<DataLakePage />)
    fireEvent.click(await screen.findByText('Backfill Bronze'))
    expect(await screen.findByText(/Backfill selesai sebagian/)).toBeTruthy()
    expect(screen.getByText(/koneksi ditolak/)).toBeTruthy()
    expect(apiClient.post).toHaveBeenCalledWith('/api/dw/lake/backfill')
  })

  it('Backfill dibatalkan bila konfirmasi ditolak', async () => {
    mockApi()
    apiClient.post.mockClear()
    vi.spyOn(window, 'confirm').mockReturnValue(false)
    render(<DataLakePage />)
    fireEvent.click(await screen.findByText('Backfill Bronze'))
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('memutar ulang dead-letter untuk topic terpilih', async () => {
    mockApi()
    apiClient.post.mockResolvedValue({ data: { topic: 'sales.order.fulfilled', replayed: 7 } })
    render(<DataLakePage />)
    await screen.findByRole('option', { name: 'sales.order.fulfilled' })
    fireEvent.change(screen.getByLabelText('Topic'), { target: { value: 'sales.order.fulfilled' } })
    fireEvent.change(screen.getByLabelText('Jumlah maks.'), { target: { value: '50' } })
    fireEvent.click(screen.getByText('Putar Ulang'))
    expect(await screen.findByText(/7 event dikembalikan/)).toBeTruthy()
    expect(apiClient.post).toHaveBeenCalledWith('/api/dw/streaming/replay', null, { params: { topic: 'sales.order.fulfilled', limit: 50 } })
  })

  it('tanpa hak create, tombol operasi dan kartu replay tidak tampil', async () => {
    canCreate = false
    mockApi()
    render(<DataLakePage />)
    await screen.findByText('Revenue vs Expense per Bulan')
    expect(screen.queryByText('Backfill Bronze')).toBeNull()
    expect(screen.queryByText('Putar Ulang Dead-Letter')).toBeNull()
    canCreate = true
  })

  it('meminta Gold perawatan aset, rating KPI, dan sensor lalu menggambar chartnya', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Perawatan Aset per Bulan Jadwal')).toBeTruthy()
    expect(screen.getByText('Sebaran Rating KPI per Periode')).toBeTruthy()
    expect(screen.getByText('Pembacaan Sensor per Device')).toBeTruthy()
    for (const path of ['asset-maintenance-monthly', 'hr-kpi-period', 'iot-device']) {
      await waitFor(() =>
        expect(apiClient.get).toHaveBeenCalledWith(`/api/dw/lake/gold/${path}`, { params: { company_id: 'company-1' } })
      )
    }
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  // GroupedBarChart memotong label sumbu X jadi bentuk bulan ("26-07") kecuali
  // dioverride; dataset berkunci kategori harus tampil dengan labelnya sendiri.
  it('chart sensor diurutkan menurut jumlah pembacaan dan memakai label device · jenis', async () => {
    mockApi()
    const { container } = render(<DataLakePage />)
    await screen.findByText('DEV-A · H…')
    const ticks = [...container.querySelectorAll('text')].map((n) => n.textContent)
    // HUMIDITY (9 pembacaan) mendahului TEMPERATURE (3), labelnya dipotong di tick.
    expect(ticks.indexOf('DEV-A · H…')).toBeGreaterThanOrEqual(0)
    expect(ticks.indexOf('DEV-A · H…')).toBeLessThan(ticks.indexOf('DEV-A · T…'))
  })

  it('label stage CRM tampil utuh, tidak terpotong seperti label bulan', async () => {
    mockApi({
      gold: { crm: [{ company_id: 'company-1', stage: 'WON', opportunity_count: 1, total_amount: '500', weighted_amount: '500' }] },
    })
    const { container } = render(<DataLakePage />)
    await screen.findByText('Pipeline CRM per Stage')
    await waitFor(() => {
      const ticks = [...container.querySelectorAll('text')].map((n) => n.textContent)
      expect(ticks).toContain('WON')
    })
  })

  it('meminta Gold inventory dan menggambar chart stok', async () => {
    mockApi()
    render(<DataLakePage />)
    expect(await screen.findByText('Stok Masuk vs Keluar per Bulan')).toBeTruthy()
    await waitFor(() =>
      expect(apiClient.get).toHaveBeenCalledWith('/api/dw/lake/gold/inventory-monthly', { params: { company_id: 'company-1' } })
    )
    expect(screen.queryAllByText(/Dataset Gold kosong/).length).toBe(0)
  })

  it('menampilkan error build per fact dan memuat ulang Gold', async () => {
    mockApi()
    apiClient.post.mockRejectedValue({ response: { status: 207, data: { errors: ['silver iot_readings: boom'] } } })
    render(<DataLakePage />)
    fireEvent.click(await screen.findByText('Build Silver + Gold'))
    expect(await screen.findByText('silver iot_readings: boom')).toBeTruthy()
    const goldCalls = apiClient.get.mock.calls.filter(([u]) => u.includes('finance-monthly'))
    expect(goldCalls.length).toBe(2)
  })

  it('menyembunyikan tombol build tanpa izin create', async () => {
    canCreate = false
    mockApi()
    render(<DataLakePage />)
    await screen.findByText('Ada selisih')
    expect(screen.queryByText('Build Silver + Gold')).toBeNull()
  })
})
