import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import SalesOrdersPage from './SalesOrdersPage.jsx'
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
  id, so_number: `SO-${id}`, customer_id: 'cust-1', order_date: '2026-08-01T00:00:00Z', status, total_amount: 1000,
})

function mockApi(list) {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/sales/sales-orders') return Promise.resolve({ data: list })
    if (url === '/api/sales/customers') return Promise.resolve({ data: [{ id: 'cust-1', customer_code: 'C1', name: 'PT Maju' }] })
    if (url.startsWith('/api/sales/sales-orders/'))
      return Promise.resolve({
        data: { ...order('d1', 'DRAFT'), lines: [{ product_name: 'Barang Lama', description: '', quantity: 2, unit_price: 500 }] },
      })
    return Promise.resolve({ data: [] })
  })
}

describe('SalesOrdersPage — edit draft', () => {
  beforeEach(() => {
    apiClient.put.mockReset()
    apiClient.post.mockReset()
  })
  afterEach(cleanup)

  it('tombol Edit hanya muncul untuk sales order DRAFT', async () => {
    mockApi([order('d1', 'DRAFT'), order('c1', 'CONFIRMED')])
    render(<SalesOrdersPage />)
    await screen.findByText('SO-d1')
    expect(screen.getAllByText('Edit')).toHaveLength(1)
  })

  it('menyimpan perubahan dengan PUT tanpa company_id', async () => {
    mockApi([order('d1', 'DRAFT')])
    apiClient.put.mockResolvedValue({ data: {} })
    render(<SalesOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    expect(await screen.findByText('Edit Sales Order')).toBeTruthy()
    fireEvent.change(await screen.findByDisplayValue('Barang Lama'), { target: { value: 'Barang Baru' } })
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    const [url, body] = apiClient.put.mock.calls[0]
    expect(url).toBe('/api/sales/sales-orders/d1')
    expect(body.lines).toEqual([{ product_name: 'Barang Baru', description: '', quantity: 2, unit_price: 500 }])
    expect(body.order_date).toBe('2026-08-01')
    expect(body.company_id).toBeUndefined()
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('menampilkan pesan server bila order sudah tidak DRAFT', async () => {
    mockApi([order('d1', 'DRAFT')])
    apiClient.put.mockRejectedValue({ response: { data: { error: 'sudah tidak berstatus DRAFT' } } })
    render(<SalesOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    await screen.findByDisplayValue('Barang Lama')
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    expect(await screen.findByText('sudah tidak berstatus DRAFT')).toBeTruthy()
  })
})
