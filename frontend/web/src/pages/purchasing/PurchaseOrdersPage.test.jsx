import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import PurchaseOrdersPage from './PurchaseOrdersPage.jsx'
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

const order = (id, status) => ({
  id, po_number: `PO-${id}`, supplier_id: 'sup-1', order_date: '2026-08-01T00:00:00Z', status, total_amount: 1000,
})

function mockApi(list) {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/purchasing/purchase-orders') return Promise.resolve({ data: list })
    if (url === '/api/purchasing/suppliers') return Promise.resolve({ data: [{ id: 'sup-1', supplier_code: 'S1', name: 'CV Sumber' }] })
    if (url.startsWith('/api/purchasing/purchase-orders/'))
      return Promise.resolve({
        data: { ...order('d1', 'DRAFT'), lines: [{ product_name: 'Bahan Lama', description: '', quantity: 2, unit_price: 500 }] },
      })
    return Promise.resolve({ data: [] })
  })
}

describe('PurchaseOrdersPage — edit draft', () => {
  beforeEach(() => {
    apiClient.put.mockReset()
    apiClient.post.mockReset()
  })
  afterEach(cleanup)

  it('tombol Edit hanya muncul untuk PO DRAFT', async () => {
    mockApi([order('d1', 'DRAFT'), order('c1', 'CONFIRMED')])
    render(<PurchaseOrdersPage />)
    await screen.findByText('PO-d1')
    expect(screen.getAllByText('Edit')).toHaveLength(1)
  })

  it('menyimpan perubahan dengan PUT tanpa company_id', async () => {
    mockApi([order('d1', 'DRAFT')])
    apiClient.put.mockResolvedValue({ data: {} })
    render(<PurchaseOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    expect(await screen.findByText('Edit Purchase Order')).toBeTruthy()
    fireEvent.change(await screen.findByDisplayValue('Bahan Lama'), { target: { value: 'Bahan Baru' } })
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    const [url, body] = apiClient.put.mock.calls[0]
    expect(url).toBe('/api/purchasing/purchase-orders/d1')
    expect(body.lines).toEqual([{ product_name: 'Bahan Baru', description: '', quantity: 2, unit_price: 500 }])
    expect(body.order_date).toBe('2026-08-01')
    expect(body.company_id).toBeUndefined()
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('menampilkan pesan server bila PO sudah tidak DRAFT', async () => {
    mockApi([order('d1', 'DRAFT')])
    apiClient.put.mockRejectedValue({ response: { data: { error: 'sudah tidak berstatus DRAFT' } } })
    render(<PurchaseOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    await screen.findByDisplayValue('Bahan Lama')
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    expect(await screen.findByText('sudah tidak berstatus DRAFT')).toBeTruthy()
  })
})
