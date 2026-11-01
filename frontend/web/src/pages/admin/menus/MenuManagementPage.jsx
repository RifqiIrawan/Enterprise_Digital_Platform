import { useCallback, useEffect, useState } from 'react'
import apiClient from '../../../services/apiClient.js'
import Modal from '../../../components/common/Modal.jsx'
import DataTable from '../../../components/common/DataTable.jsx'
import { usePagePermission } from '../../../store/PermissionContext.jsx'

// Hanya tampilan: code dan path adalah kunci izin dan rute frontend, jadi tidak
// bisa diubah dari sini. Menu baru tetap lewat migrasi (menu tanpa halaman
// hanya mengarah ke placeholder).
function MenuManagementPage() {
  const { can } = usePagePermission()
  const [modules, setModules] = useState([])
  const [menus, setMenus] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  // editing: { kind: 'module' | 'menu', id, ...bidang form }
  const [editing, setEditing] = useState(null)
  const [formError, setFormError] = useState('')
  const [saving, setSaving] = useState(false)

  const load = useCallback(() => {
    setLoading(true)
    setError('')
    return Promise.all([
      apiClient.get('/api/rbac/modules'),
      apiClient.get('/api/rbac/menus', { params: { include_inactive: true } }),
    ])
      .then(([m, mn]) => {
        setModules(m.data)
        setMenus(mn.data)
      })
      .catch(() => setError('Gagal memuat module dan menu. Pastikan rbac-service aktif.'))
      .finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const moduleOf = (id) => modules.find((m) => m.id === id)
  const moduleOrder = (id) => moduleOf(id)?.sort_order ?? 0

  // Urut seperti sidebar: module dulu, lalu menu di dalamnya.
  const orderedMenus = [...menus].sort(
    (a, b) => moduleOrder(a.module_id) - moduleOrder(b.module_id) || a.sort_order - b.sort_order
  )

  function editModule(m) {
    setFormError('')
    setEditing({ kind: 'module', id: m.id, code: m.code, name: m.name, sort_order: m.sort_order })
  }

  function editMenu(m) {
    setFormError('')
    setEditing({
      kind: 'menu', id: m.id, code: m.code, path: m.path,
      name: m.name, icon: m.icon ?? '', sort_order: m.sort_order, is_active: m.is_active,
    })
  }

  async function handleSave(e) {
    e.preventDefault()
    setSaving(true)
    setFormError('')
    try {
      if (editing.kind === 'module') {
        await apiClient.put(`/api/rbac/modules/${editing.id}`, { name: editing.name, sort_order: Number(editing.sort_order) })
      } else {
        await apiClient.put(`/api/rbac/menus/${editing.id}`, {
          name: editing.name, icon: editing.icon, sort_order: Number(editing.sort_order), is_active: editing.is_active,
        })
      }
      setEditing(null)
      setNotice('Tersimpan. Sidebar memakai perubahan ini setelah halaman dimuat ulang; pencabutan akses oleh menu nonaktif berlaku dalam beberapa detik.')
      load()
    } catch (err) {
      setFormError(err.response?.data?.error ?? 'Gagal menyimpan perubahan')
    } finally {
      setSaving(false)
    }
  }

  const moduleColumns = [
    { key: 'name', label: 'Module' },
    { key: 'code', label: 'Kode', render: (m) => <code>{m.code}</code> },
    { key: 'sort_order', label: 'Urutan', className: 'text-end', cellClassName: 'text-end' },
    {
      key: 'actions', label: 'Aksi', sortable: false, className: 'text-end', cellClassName: 'text-end',
      render: (m) =>
        can('update') && (
          <button type="button" className="btn btn-sm btn-outline-secondary" onClick={() => editModule(m)}>
            Edit
          </button>
        ),
    },
  ]

  const menuColumns = [
    { key: 'module_id', label: 'Module', render: (m) => moduleOf(m.module_id)?.name ?? '—', sortValue: (m) => moduleOf(m.module_id)?.name ?? '' },
    {
      key: 'name', label: 'Menu',
      render: (m) => (
        <span>
          {m.icon && <i className={`bi ${m.icon} me-2`} />}
          {m.name}
        </span>
      ),
      exportValue: (m) => m.name,
      searchValue: (m) => m.name,
    },
    { key: 'path', label: 'Rute', render: (m) => <code>{m.path}</code>, searchValue: (m) => m.path },
    { key: 'code', label: 'Kode', render: (m) => <code>{m.code}</code>, searchValue: (m) => m.code },
    { key: 'sort_order', label: 'Urutan', className: 'text-end', cellClassName: 'text-end' },
    {
      key: 'is_active', label: 'Status',
      render: (m) => <span className={`badge ${m.is_active ? 'text-bg-success' : 'text-bg-secondary'}`}>{m.is_active ? 'Aktif' : 'Nonaktif'}</span>,
      sortValue: (m) => (m.is_active ? 0 : 1),
      exportValue: (m) => (m.is_active ? 'Aktif' : 'Nonaktif'),
    },
    {
      key: 'actions', label: 'Aksi', sortable: false, className: 'text-end', cellClassName: 'text-end',
      render: (m) =>
        can('update') && (
          <button type="button" className="btn btn-sm btn-outline-secondary" onClick={() => editMenu(m)}>
            Edit
          </button>
        ),
    },
  ]

  const isAdminMenu = editing?.kind === 'menu' && String(editing.path ?? '').startsWith('/admin/')

  return (
    <div className="d-flex flex-column gap-3">
      <div>
        <h2 className="edp-page-title">Manajemen Menu</h2>
        <div className="text-secondary small">
          Ubah nama, ikon, urutan, dan status menu serta module. Struktur ini berlaku untuk semua company. Kode dan rute tidak bisa diubah
          (itu kunci izin dan rute halaman); menu baru lewat migrasi.
        </div>
      </div>

      {error && <div className="alert alert-danger py-2 small mb-0">{error}</div>}
      {notice && <div className="alert alert-success py-2 small mb-0">{notice}</div>}

      <div className="card p-3">
        <div className="fw-semibold mb-2">Module</div>
        <DataTable columns={moduleColumns} data={modules} loading={loading} searchable={false} pageSize={50} exportable={false} emptyMessage="Belum ada module." />
      </div>

      <div className="card p-3">
        <div className="fw-semibold mb-2">Menu</div>
        <DataTable
          columns={menuColumns}
          data={orderedMenus}
          loading={loading}
          searchPlaceholder="Cari nama, rute, atau kode..."
          pageSize={25}
          exportName="menu"
          emptyMessage="Belum ada menu."
        />
      </div>

      {editing && (
        <Modal
          title={editing.kind === 'module' ? `Edit Module: ${editing.code}` : `Edit Menu: ${editing.code}`}
          onClose={() => setEditing(null)}
          footer={
            <>
              <button type="button" className="btn btn-outline-secondary" onClick={() => setEditing(null)}>
                Batal
              </button>
              <button type="submit" form="menu-admin-form" className="btn btn-primary" disabled={saving}>
                {saving ? 'Menyimpan...' : 'Simpan'}
              </button>
            </>
          }
        >
          <form id="menu-admin-form" onSubmit={handleSave} className="d-flex flex-column gap-3">
            {formError && <div className="alert alert-danger py-2 small mb-0">{formError}</div>}
            <div>
              <label className="form-label" htmlFor="menu-name">Nama</label>
              <input id="menu-name" className="form-control" value={editing.name} maxLength={255} required onChange={(e) => setEditing({ ...editing, name: e.target.value })} />
            </div>
            {editing.kind === 'menu' && (
              <div>
                <label className="form-label" htmlFor="menu-icon">Ikon (Bootstrap Icons)</label>
                <div className="input-group">
                  <span className="input-group-text" style={{ minWidth: 42 }}>
                    {editing.icon && /^bi-[a-z0-9-]+$/.test(editing.icon) ? <i className={`bi ${editing.icon}`} /> : ''}
                  </span>
                  <input id="menu-icon" className="form-control" placeholder="bi-cart3" value={editing.icon} onChange={(e) => setEditing({ ...editing, icon: e.target.value })} />
                </div>
              </div>
            )}
            <div>
              <label className="form-label" htmlFor="menu-sort">Urutan</label>
              <input id="menu-sort" type="number" min="0" max="100000" className="form-control" value={editing.sort_order} required onChange={(e) => setEditing({ ...editing, sort_order: e.target.value })} />
            </div>
            {editing.kind === 'menu' && (
              <div className="form-check form-switch">
                <input
                  id="menu-active" type="checkbox" className="form-check-input"
                  checked={editing.is_active} disabled={isAdminMenu}
                  onChange={(e) => setEditing({ ...editing, is_active: e.target.checked })}
                />
                <label className="form-check-label" htmlFor="menu-active">Aktif</label>
                <div className="text-secondary small">
                  {isAdminMenu
                    ? 'Menu administrasi tidak boleh dinonaktifkan.'
                    : 'Menonaktifkan menu mencabut aksesnya untuk semua pengguna (kecuali Super Admin), bukan hanya menyembunyikannya dari sidebar.'}
                </div>
              </div>
            )}
          </form>
        </Modal>
      )}
    </div>
  )
}

export default MenuManagementPage
