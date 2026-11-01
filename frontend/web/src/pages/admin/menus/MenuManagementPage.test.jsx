import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent, within } from '@testing-library/react'

import MenuManagementPage from './MenuManagementPage.jsx'
import apiClient from '../../../services/apiClient.js'

vi.mock('../../../services/apiClient.js', () => ({
  default: { get: vi.fn(), put: vi.fn() },
}))
let canUpdate = true
vi.mock('../../../store/PermissionContext.jsx', () => ({
  usePagePermission: () => ({ can: (a) => (a === 'update' ? canUpdate : true) }),
}))

const modules = [
  { id: 'm-hr', code: 'hr', name: 'HR', sort_order: 20 },
  { id: 'm-core', code: 'core', name: 'Core', sort_order: 10 },
]
const menus = [
  { id: 'mn-leave', module_id: 'm-hr', code: 'leave', name: 'Cuti', path: '/hr/leave', icon: 'bi-calendar', sort_order: 5, is_active: true },
  { id: 'mn-audit', module_id: 'm-core', code: 'audit_log', name: 'Audit Log', path: '/admin/audit-logs', icon: 'bi-journal', sort_order: 60, is_active: true },
  { id: 'mn-old', module_id: 'm-hr', code: 'old', name: 'Menu Lama', path: '/hr/old', icon: '', sort_order: 9, is_active: false },
]

function mockApi() {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/rbac/modules') return Promise.resolve({ data: modules })
    if (url === '/api/rbac/menus') return Promise.resolve({ data: menus })
    return Promise.resolve({ data: [] })
  })
}

describe('MenuManagementPage', () => {
  beforeEach(() => {
    canUpdate = true
    apiClient.put.mockReset()
    mockApi()
  })
  afterEach(cleanup)

  it('memuat menu nonaktif juga dan menyebutnya Nonaktif', async () => {
    render(<MenuManagementPage />)
    expect(await screen.findByText('Menu Lama')).toBeTruthy()
    expect(apiClient.get).toHaveBeenCalledWith('/api/rbac/menus', { params: { include_inactive: true } })
    expect(screen.getByText('Nonaktif')).toBeTruthy()
  })

  it('menyimpan perubahan menu dengan PUT dan menampilkan catatan sidebar', async () => {
    apiClient.put.mockResolvedValue({ data: {} })
    render(<MenuManagementPage />)
    await screen.findByText('Cuti')
    const row = screen.getByText('Cuti').closest('tr')
    fireEvent.click(within(row).getByText('Edit'))
    fireEvent.change(await screen.findByLabelText('Nama'), { target: { value: 'Cuti Karyawan' } })
    fireEvent.change(screen.getByLabelText('Urutan'), { target: { value: '7' } })
    fireEvent.click(screen.getByText('Simpan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    expect(apiClient.put).toHaveBeenCalledWith('/api/rbac/menus/mn-leave', {
      name: 'Cuti Karyawan', icon: 'bi-calendar', sort_order: 7, is_active: true,
    })
    expect(await screen.findByText(/dimuat ulang/)).toBeTruthy()
  })

  it('menu administrasi tidak bisa dinonaktifkan dari form', async () => {
    render(<MenuManagementPage />)
    await screen.findByText('Audit Log')
    fireEvent.click(within(screen.getByText('Audit Log').closest('tr')).getByText('Edit'))
    expect((await screen.findByLabelText('Aktif')).disabled).toBe(true)
    expect(screen.getByText('Menu administrasi tidak boleh dinonaktifkan.')).toBeTruthy()
  })

  it('menu biasa menampilkan peringatan bahwa menonaktifkan mencabut akses', async () => {
    render(<MenuManagementPage />)
    await screen.findByText('Cuti')
    fireEvent.click(within(screen.getByText('Cuti').closest('tr')).getByText('Edit'))
    expect((await screen.findByLabelText('Aktif')).disabled).toBe(false)
    expect(screen.getByText(/mencabut aksesnya untuk semua pengguna/)).toBeTruthy()
  })

  it('mengedit module memakai endpoint module', async () => {
    apiClient.put.mockResolvedValue({ data: {} })
    render(<MenuManagementPage />)
    // 'Core' juga muncul di kolom Module tabel menu; tabel module ada lebih dulu.
    const row = (await screen.findAllByText('Core'))[0].closest('tr')
    fireEvent.click(within(row).getByText('Edit'))
    fireEvent.change(await screen.findByLabelText('Urutan'), { target: { value: '3' } })
    fireEvent.click(screen.getByText('Simpan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalledWith('/api/rbac/modules/m-core', { name: 'Core', sort_order: 3 }))
  })

  it('menampilkan pesan server bila ditolak', async () => {
    apiClient.put.mockRejectedValue({ response: { data: { error: 'Menu administrasi tidak boleh dinonaktifkan' } } })
    render(<MenuManagementPage />)
    await screen.findByText('Cuti')
    fireEvent.click(within(screen.getByText('Cuti').closest('tr')).getByText('Edit'))
    await screen.findByLabelText('Nama')
    fireEvent.click(screen.getByText('Simpan'))
    expect(await screen.findByText('Menu administrasi tidak boleh dinonaktifkan', { selector: '.alert *, .alert' })).toBeTruthy()
  })

  it('tanpa hak update tombol Edit tidak tampil', async () => {
    canUpdate = false
    render(<MenuManagementPage />)
    await screen.findByText('Cuti')
    expect(screen.queryByText('Edit')).toBeNull()
  })
})
