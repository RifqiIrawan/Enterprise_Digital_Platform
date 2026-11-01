import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, fireEvent } from '@testing-library/react'

import DataTable from './DataTable.jsx'
import * as csv from '../../utils/csv.js'

let canExport = true
vi.mock('../../store/PermissionContext.jsx', () => ({
  usePagePermission: () => ({ can: (a) => (a === 'export' ? canExport : true) }),
}))

const columns = [
  { key: 'code', label: 'Kode' },
  { key: 'status', label: 'Status', render: (r) => <span className="badge">{r.status}</span> },
  { key: 'actions', label: 'Aksi', sortable: false, render: () => <button type="button">Edit</button> },
]
const data = Array.from({ length: 25 }, (_, i) => ({ id: `r${i}`, code: `C${String(i).padStart(2, '0')}`, status: i % 2 ? 'DRAFT' : 'SENT' }))

describe('DataTable — export CSV', () => {
  let download
  beforeEach(() => {
    canExport = true
    download = vi.spyOn(csv, 'downloadCsv').mockImplementation(() => {})
  })
  afterEach(() => {
    cleanup()
    vi.restoreAllMocks()
  })

  it('mengekspor SEMUA baris, bukan hanya halaman yang tampil', () => {
    render(<DataTable columns={columns} data={data} pageSize={10} exportName="Sales Orders" />)
    fireEvent.click(screen.getByText('Export CSV'))
    expect(download).toHaveBeenCalledTimes(1)
    const [filename, content] = download.mock.calls[0]
    expect(filename).toMatch(/^Sales-Orders-\d{4}-\d{2}-\d{2}\.csv$/)
    const lines = content.replace('﻿', '').trim().split('\r\n')
    expect(lines[0]).toBe('Kode,Status')
    expect(lines).toHaveLength(26)
  })

  it('hanya mengekspor baris yang lolos pencarian', () => {
    render(<DataTable columns={columns} data={data} />)
    fireEvent.change(screen.getByPlaceholderText('Cari...'), { target: { value: 'C03' } })
    fireEvent.click(screen.getByText('Export CSV'))
    const lines = download.mock.calls[0][1].replace('﻿', '').trim().split('\r\n')
    expect(lines).toEqual(['Kode,Status', 'C03,DRAFT'])
  })

  it('tombol tidak muncul tanpa hak export', () => {
    canExport = false
    render(<DataTable columns={columns} data={data} />)
    expect(screen.queryByText('Export CSV')).toBeNull()
  })

  it('tombol tidak muncul saat tabel kosong atau sedang memuat', () => {
    const { rerender } = render(<DataTable columns={columns} data={[]} />)
    expect(screen.queryByText('Export CSV')).toBeNull()
    rerender(<DataTable columns={columns} data={data} loading />)
    expect(screen.queryByText('Export CSV')).toBeNull()
  })

  it('exportable={false} mematikan tombol', () => {
    render(<DataTable columns={columns} data={data} exportable={false} />)
    expect(screen.queryByText('Export CSV')).toBeNull()
  })

  it('toolbar kustom tetap tampil di samping tombol export', () => {
    render(<DataTable columns={columns} data={data} toolbar={<span>filter-saya</span>} />)
    expect(screen.getByText('filter-saya')).toBeTruthy()
    expect(screen.getByText('Export CSV')).toBeTruthy()
  })
})
