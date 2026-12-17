import { useEffect, useState } from 'react'
import apiClient from '../../services/apiClient.js'
import Modal from '../../components/common/Modal.jsx'
import DataTable from '../../components/common/DataTable.jsx'
import { useCompany } from '../../store/CompanyContext.jsx'
import { usePagePermission } from '../../store/PermissionContext.jsx'

const emptyForm = {
  asset_code: '', name: '', category: '', warehouse_id: '', acquisition_date: '', acquisition_cost: '', notes: '',
  salvage_value: '', useful_life_months: '', depreciation_method: 'STRAIGHT_LINE', depreciation_start_date: '',
}

const emptyDispose = {
  disposal_date: '', proceeds: '', asset_account_id: '', accumulated_depreciation_account_id: '',
  proceeds_account_id: '', gain_loss_account_id: '',
}

function formatMoney(n) {
  return new Intl.NumberFormat('id-ID', { minimumFractionDigits: 0 }).format(n ?? 0)
}

const STATUS_BADGE = {
  ACTIVE: 'text-bg-success',
  MAINTENANCE: 'text-bg-warning',
  DISPOSED: 'text-bg-secondary',
}

function AssetRegisterPage() {
  const { companyId, branchId } = useCompany()
  const { can } = usePagePermission()
  const [warehouses, setWarehouses] = useState([])
  const [assets, setAssets] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const [editing, setEditing] = useState(false)
  const [editingId, setEditingId] = useState(null)
  const [form, setForm] = useState(emptyForm)
  const [status, setStatus] = useState('ACTIVE')
  const [formError, setFormError] = useState('')
  const [saving, setSaving] = useState(false)

  const [accounts, setAccounts] = useState([])
  const [disposing, setDisposing] = useState(null)
  const [disposeForm, setDisposeForm] = useState(emptyDispose)
  const [disposeError, setDisposeError] = useState('')
  const [disposeBusy, setDisposeBusy] = useState(false)

  function loadAssets(cid, bid) {
    setLoading(true)
    apiClient
      .get('/api/asset/assets', { params: { company_id: cid, branch_id: bid } })
      .then(({ data }) => setAssets(data))
      .catch(() => setError('Gagal memuat data aset. Pastikan asset-service aktif.'))
      .finally(() => setLoading(false))
  }

  useEffect(() => {
    if (!companyId) {
      setLoading(false)
      return
    }
    loadAssets(companyId, branchId)
    apiClient.get('/api/warehouse/warehouses', { params: { company_id: companyId } }).then(({ data }) => setWarehouses(data))
    apiClient.get('/api/finance/accounts', { params: { company_id: companyId } }).then(({ data }) => setAccounts(data)).catch(() => {})
  }, [companyId, branchId])

  const warehouseName = (id) => {
    if (!id) return '—'
    return warehouses.find((w) => w.id === id)?.name ?? id
  }

  function openCreate() {
    setEditingId(null)
    setForm(emptyForm)
    setStatus('ACTIVE')
    setFormError('')
    setEditing(true)
  }

  function openEdit(a) {
    setEditingId(a.id)
    setForm({
      asset_code: a.asset_code,
      name: a.name,
      category: a.category ?? '',
      warehouse_id: a.warehouse_id ?? '',
      acquisition_date: a.acquisition_date ? a.acquisition_date.slice(0, 10) : '',
      acquisition_cost: a.acquisition_cost ?? '',
      notes: a.notes ?? '',
      salvage_value: a.salvage_value ?? '',
      useful_life_months: a.useful_life_months ?? '',
      depreciation_method: a.depreciation_method ?? 'STRAIGHT_LINE',
      depreciation_start_date: a.depreciation_start_date ? a.depreciation_start_date.slice(0, 10) : '',
    })
    setStatus(a.status)
    setFormError('')
    setEditing(true)
  }

  function openDispose(a) {
    setDisposing(a)
    setDisposeForm({ ...emptyDispose, disposal_date: new Date().toISOString().slice(0, 10) })
    setDisposeError('')
  }

  // Sama dengan perhitungan server: laba bila hasil > nilai buku, rugi bila <.
  const disposeProceeds = Number(disposeForm.proceeds) || 0
  const disposeDiff = disposing ? Math.round((disposeProceeds - (disposing.book_value ?? 0)) * 100) / 100 : 0

  async function handleDispose(e) {
    e.preventDefault()
    setDisposeBusy(true)
    setDisposeError('')
    try {
      await apiClient.post(`/api/asset/assets/${disposing.id}/dispose`, { ...disposeForm, proceeds: disposeProceeds })
      setDisposing(null)
      loadAssets(companyId, branchId)
    } catch (err) {
      setDisposeError(err.response?.data?.error ?? 'Gagal melepas aset')
    } finally {
      setDisposeBusy(false)
    }
  }

  async function handleSubmit(e) {
    e.preventDefault()
    setSaving(true)
    setFormError('')
    try {
      // useful_life_months dikirim 0 saat dikosongkan -- itu cara eksplisit
      // memberi tahu server "aset ini tidak lagi disusutkan"; field yang tidak
      // dikirim sama sekali justru berarti "jangan diubah".
      const depreciation = {
        salvage_value: Number(form.salvage_value) || 0,
        useful_life_months: form.useful_life_months === '' ? 0 : Number(form.useful_life_months),
        depreciation_method: form.depreciation_method,
        depreciation_start_date: form.depreciation_start_date || null,
      }
      if (editingId) {
        await apiClient.put(`/api/asset/assets/${editingId}`, {
          warehouse_id: form.warehouse_id || null,
          name: form.name,
          category: form.category,
          status,
          notes: form.notes,
          ...depreciation,
        })
      } else {
        await apiClient.post('/api/asset/assets', {
          company_id: companyId,
          branch_id: branchId || null,
          warehouse_id: form.warehouse_id || null,
          asset_code: form.asset_code,
          name: form.name,
          category: form.category,
          acquisition_date: form.acquisition_date || null,
          acquisition_cost: Number(form.acquisition_cost) || 0,
          notes: form.notes,
          ...depreciation,
          useful_life_months: form.useful_life_months === '' ? null : Number(form.useful_life_months),
        })
      }
      setEditing(false)
      loadAssets(companyId, branchId)
    } catch (err) {
      setFormError(err.response?.data?.error ?? 'Gagal menyimpan data aset')
    } finally {
      setSaving(false)
    }
  }

  const columns = [
    { key: 'asset_code', label: 'Kode', render: (a) => <code>{a.asset_code}</code> },
    {
      key: 'name',
      label: 'Nama',
      render: (a) => (
        <div>
          <div>{a.name}</div>
          <div className="text-secondary small">{a.category}</div>
        </div>
      ),
    },
    { key: 'warehouse_id', label: 'Lokasi', render: (a) => warehouseName(a.warehouse_id), sortValue: (a) => warehouseName(a.warehouse_id) },
    {
      key: 'acquisition_cost',
      label: 'Harga Perolehan',
      className: 'text-end',
      cellClassName: 'text-end',
      render: (a) => formatMoney(a.acquisition_cost),
    },
    {
      key: 'book_value',
      label: 'Nilai Buku',
      className: 'text-end',
      cellClassName: 'text-end',
      render: (a) =>
        a.useful_life_months ? (
          <div>
            <div>{formatMoney(a.book_value)}</div>
            <div className="text-secondary small">akum. {formatMoney(a.accumulated_depreciation)}</div>
          </div>
        ) : (
          <span className="text-secondary small">tidak disusutkan</span>
        ),
      sortValue: (a) => a.book_value ?? 0,
    },
    {
      key: 'status',
      label: 'Status',
      render: (a) => <span className={`badge ${STATUS_BADGE[a.status] ?? 'text-bg-secondary'}`}>{a.status}</span>,
    },
    {
      key: 'actions',
      label: 'Aksi',
      sortable: false,
      className: 'text-end',
      cellClassName: 'text-end',
      render: (a) => (
        <div className="d-flex gap-1 justify-content-end">
          {can('update') && (
            <button type="button" className="btn btn-sm btn-outline-secondary" onClick={() => openEdit(a)}>
              <i className="bi bi-pencil" />
            </button>
          )}
          {can('approve') && a.status !== 'DISPOSED' && (
            <button type="button" className="btn btn-sm btn-outline-danger" title="Lepas aset" onClick={() => openDispose(a)}>
              <i className="bi bi-box-arrow-right" />
            </button>
          )}
        </div>
      ),
    },
  ]

  return (
    <div className="d-flex flex-column gap-3">
      <div className="d-flex align-items-center justify-content-between">
        <div>
          <h2 className="edp-page-title">Pendataan Aset</h2>
          <div className="text-secondary small">Daftar aset fisik perusahaan (mesin, kendaraan, peralatan, dst).</div>
        </div>
        {can('create') && (
          <button type="button" className="btn btn-primary btn-sm" disabled={!companyId} onClick={openCreate}>
            <i className="bi bi-plus-lg me-1" />
            Tambah Aset
          </button>
        )}
      </div>

      {error && <div className="alert alert-danger py-2 small">{error}</div>}

      <div className="card p-3">
        <DataTable columns={columns} data={assets} loading={loading} searchPlaceholder="Cari kode atau nama aset..." emptyMessage="Belum ada aset." />
      </div>

      {editing && (
        <Modal
          title={editingId ? 'Edit Aset' : 'Tambah Aset'}
          onClose={() => setEditing(false)}
          footer={
            <>
              <button type="button" className="btn btn-outline-secondary" onClick={() => setEditing(false)}>
                Batal
              </button>
              <button type="submit" form="asset-form" className="btn btn-primary" disabled={saving}>
                {saving ? 'Menyimpan...' : 'Simpan'}
              </button>
            </>
          }
        >
          <form id="asset-form" onSubmit={handleSubmit} className="d-flex flex-column gap-3">
            {formError && <div className="alert alert-danger py-2 small mb-0">{formError}</div>}
            <div className="row g-3">
              <div className="col-6">
                <label className="form-label">Kode Aset</label>
                <input
                  type="text"
                  className="form-control"
                  value={form.asset_code}
                  onChange={(e) => setForm({ ...form, asset_code: e.target.value })}
                  disabled={!!editingId}
                  required
                />
              </div>
              <div className="col-6">
                <label className="form-label">Nama</label>
                <input
                  type="text"
                  className="form-control"
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                  required
                />
              </div>
              <div className="col-6">
                <label className="form-label">Kategori</label>
                <input
                  type="text"
                  className="form-control"
                  value={form.category}
                  onChange={(e) => setForm({ ...form, category: e.target.value })}
                  placeholder="Mesin, Kendaraan, Elektronik, ..."
                />
              </div>
              <div className="col-6">
                <label className="form-label">Lokasi Gudang (opsional)</label>
                <select
                  className="form-select"
                  value={form.warehouse_id}
                  onChange={(e) => setForm({ ...form, warehouse_id: e.target.value })}
                >
                  <option value="">Tidak ditentukan</option>
                  {warehouses.map((wh) => (
                    <option key={wh.id} value={wh.id}>{wh.code} - {wh.name}</option>
                  ))}
                </select>
              </div>
              {!editingId && (
                <>
                  <div className="col-6">
                    <label className="form-label">Tanggal Perolehan</label>
                    <input
                      type="date"
                      className="form-control"
                      value={form.acquisition_date}
                      onChange={(e) => setForm({ ...form, acquisition_date: e.target.value })}
                    />
                  </div>
                  <div className="col-6">
                    <label className="form-label">Harga Perolehan</label>
                    <input
                      type="number"
                      className="form-control"
                      value={form.acquisition_cost}
                      onChange={(e) => setForm({ ...form, acquisition_cost: e.target.value })}
                      min="0"
                    />
                  </div>
                </>
              )}
              {editingId && (
                <div className="col-6">
                  <label className="form-label">Status</label>
                  <select className="form-select" value={status} onChange={(e) => setStatus(e.target.value)}>
                    <option value="ACTIVE">Aktif</option>
                    <option value="MAINTENANCE">Maintenance</option>
                    {status === 'DISPOSED' && <option value="DISPOSED">Dilepas/Dijual</option>}
                  </select>
                </div>
              )}
              <div className="col-12">
                <hr className="my-1" />
                <div className="fw-semibold small">Penyusutan</div>
                <div className="text-secondary small">
                  Kosongkan umur manfaat kalau aset ini memang tidak disusutkan (tanah, barang di bawah batas kapitalisasi).
                </div>
              </div>
              <div className="col-4">
                <label className="form-label">Umur Manfaat (bulan)</label>
                <input
                  type="number"
                  className="form-control"
                  value={form.useful_life_months}
                  onChange={(e) => setForm({ ...form, useful_life_months: e.target.value })}
                  min="1"
                  placeholder="mis. 60"
                />
              </div>
              <div className="col-4">
                <label className="form-label">Nilai Residu</label>
                <input
                  type="number"
                  className="form-control"
                  value={form.salvage_value}
                  onChange={(e) => setForm({ ...form, salvage_value: e.target.value })}
                  min="0"
                />
              </div>
              <div className="col-4">
                <label className="form-label">Metode</label>
                <select
                  className="form-select"
                  value={form.depreciation_method}
                  onChange={(e) => setForm({ ...form, depreciation_method: e.target.value })}
                >
                  <option value="STRAIGHT_LINE">Garis Lurus</option>
                  <option value="DECLINING_BALANCE">Saldo Menurun Ganda</option>
                </select>
              </div>
              <div className="col-6">
                <label className="form-label">Mulai Disusutkan</label>
                <input
                  type="date"
                  className="form-control"
                  value={form.depreciation_start_date}
                  onChange={(e) => setForm({ ...form, depreciation_start_date: e.target.value })}
                />
                <div className="form-text">Kosong = mengikuti tanggal perolehan.</div>
              </div>
              <div className="col-12">
                <label className="form-label">Catatan</label>
                <input
                  type="text"
                  className="form-control"
                  value={form.notes}
                  onChange={(e) => setForm({ ...form, notes: e.target.value })}
                />
              </div>
            </div>
          </form>
        </Modal>
      )}

      {disposing && (
        <Modal
          title={`Lepas Aset ${disposing.asset_code}`}
          onClose={() => setDisposing(null)}
          footer={
            <>
              <button type="button" className="btn btn-outline-secondary" onClick={() => setDisposing(null)}>
                Batal
              </button>
              <button type="submit" form="dispose-form" className="btn btn-danger" disabled={disposeBusy}>
                {disposeBusy ? 'Memposting...' : 'Lepas & Posting Jurnal'}
              </button>
            </>
          }
        >
          <form id="dispose-form" onSubmit={handleDispose} className="d-flex flex-column gap-3">
            {disposeError && <div className="alert alert-danger py-2 small mb-0">{disposeError}</div>}
            <div className="text-secondary small">
              Harga perolehan {formatMoney(disposing.acquisition_cost)}, akumulasi penyusutan {formatMoney(disposing.accumulated_depreciation)}, nilai buku {formatMoney(disposing.book_value)}. Pelepasan memposting satu jurnal dan tidak bisa dibatalkan dari sini.
            </div>
            <div className="row g-3">
              <div className="col-6">
                <label className="form-label">Tanggal Pelepasan</label>
                <input type="date" className="form-control" value={disposeForm.disposal_date} onChange={(e) => setDisposeForm({ ...disposeForm, disposal_date: e.target.value })} required />
              </div>
              <div className="col-6">
                <label className="form-label">Hasil Penjualan (0 bila dibuang)</label>
                <input type="number" className="form-control" min="0" value={disposeForm.proceeds} onChange={(e) => setDisposeForm({ ...disposeForm, proceeds: e.target.value })} />
              </div>
            </div>
              <div>
                <label className="form-label">Akun Aset (Kredit)</label>
                <select className="form-select" value={disposeForm.asset_account_id} onChange={(e) => setDisposeForm({ ...disposeForm, asset_account_id: e.target.value })} required>
                  <option value="">Pilih account...</option>
                  {accounts.map((ac) => (
                    <option key={ac.id} value={ac.id}>{ac.account_code} - {ac.account_name}</option>
                  ))}
                </select>
              </div>
            {disposing.accumulated_depreciation > 0 && (
              <div>
                <label className="form-label">Akun Akumulasi Penyusutan (Debit)</label>
                <select className="form-select" value={disposeForm.accumulated_depreciation_account_id} onChange={(e) => setDisposeForm({ ...disposeForm, accumulated_depreciation_account_id: e.target.value })} required>
                  <option value="">Pilih account...</option>
                  {accounts.map((ac) => (
                    <option key={ac.id} value={ac.id}>{ac.account_code} - {ac.account_name}</option>
                  ))}
                </select>
              </div>
            )}
            {disposeProceeds > 0 && (
              <div>
                <label className="form-label">Akun Kas/Piutang (Debit)</label>
                <select className="form-select" value={disposeForm.proceeds_account_id} onChange={(e) => setDisposeForm({ ...disposeForm, proceeds_account_id: e.target.value })} required>
                  <option value="">Pilih account...</option>
                  {accounts.map((ac) => (
                    <option key={ac.id} value={ac.id}>{ac.account_code} - {ac.account_name}</option>
                  ))}
                </select>
              </div>
            )}
            {disposeDiff !== 0 && (
              <div>
                <label className="form-label">{disposeDiff > 0 ? 'Akun Laba Pelepasan (Kredit)' : 'Akun Rugi Pelepasan (Debit)'}</label>
                <select className="form-select" value={disposeForm.gain_loss_account_id} onChange={(e) => setDisposeForm({ ...disposeForm, gain_loss_account_id: e.target.value })} required>
                  <option value="">Pilih account...</option>
                  {accounts.map((ac) => (
                    <option key={ac.id} value={ac.id}>{ac.account_code} - {ac.account_name}</option>
                  ))}
                </select>
              </div>
            )}
            <div className="small">
              {disposeDiff > 0 && <span className="text-success">Laba pelepasan {formatMoney(disposeDiff)}</span>}
              {disposeDiff < 0 && <span className="text-danger">Rugi pelepasan {formatMoney(-disposeDiff)}</span>}
              {disposeDiff === 0 && <span className="text-secondary">Tanpa laba/rugi.</span>}
            </div>
          </form>
        </Modal>
      )}
    </div>
  )
}

export default AssetRegisterPage
