import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import RequisitionsPage from './RequisitionsPage.jsx'
import apiClient from '../../services/apiClient.js'

vi.mock('../../services/apiClient.js', () => ({
  default: { get: vi.fn(), post: vi.fn(), put: vi.fn() },
}))
vi.mock('../../store/CompanyContext.jsx', () => ({
  useCompany: () => ({ companyId: 'company-1', branchId: null }),
}))
vi.mock('../../store/PermissionContext.jsx', () => ({
  usePagePermission: () => ({ can: () => true }),
}))

const pr = (id, status) => ({
  id, pr_number: `PR-${id}`, requested_by: 'Gudang', pr_date: '2026-08-01T00:00:00Z', status, subtotal_amount: 1000,
})

function mockApi(list) {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/purchasing/requisitions') return Promise.resolve({ data: list })
    if (url.startsWith('/api/purchasing/requisitions/'))
      return Promise.resolve({
        data: {
          ...pr('d1', 'DRAFT'), notes: 'awal',
          lines: [{ product_name: 'Bahan Lama', description: '', quantity: 2, estimated_price: 500 }],
        },
      })
    return Promise.resolve({ data: [] })
  })
}

describe('RequisitionsPage — edit draft', () => {
  beforeEach(() => {
    apiClient.put.mockReset()
    apiClient.post.mockReset()
  })
  afterEach(cleanup)

  it('tombol Edit hanya muncul untuk requisition DRAFT', async () => {
    mockApi([pr('d1', 'DRAFT'), pr('s1', 'SUBMITTED')])
    render(<RequisitionsPage />)
    await screen.findByText('PR-d1')
    expect(screen.getAllByText('Edit')).toHaveLength(1)
  })

  it('menyimpan perubahan dengan PUT tanpa company_id', async () => {
    mockApi([pr('d1', 'DRAFT')])
    apiClient.put.mockResolvedValue({ data: {} })
    render(<RequisitionsPage />)
    fireEvent.click(await screen.findByText('Edit'))
    expect(await screen.findByText('Edit Purchase Requisition')).toBeTruthy()
    fireEvent.change(await screen.findByDisplayValue('Bahan Lama'), { target: { value: 'Bahan Baru' } })
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    const [url, body] = apiClient.put.mock.calls[0]
    expect(url).toBe('/api/purchasing/requisitions/d1')
    expect(body.lines).toEqual([{ product_name: 'Bahan Baru', description: '', quantity: 2, estimated_price: 500 }])
    expect(body.pr_date).toBe('2026-08-01')
    expect(body.notes).toBe('awal')
    expect(body.company_id).toBeUndefined()
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('menampilkan pesan server bila requisition sudah tidak DRAFT', async () => {
    mockApi([pr('d1', 'DRAFT')])
    apiClient.put.mockRejectedValue({ response: { data: { error: 'sudah tidak berstatus DRAFT' } } })
    render(<RequisitionsPage />)
    fireEvent.click(await screen.findByText('Edit'))
    await screen.findByDisplayValue('Bahan Lama')
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    expect(await screen.findByText('sudah tidak berstatus DRAFT')).toBeTruthy()
  })
})
