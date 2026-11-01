import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import QuotationsPage from './QuotationsPage.jsx'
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

const quotation = (id, status) => ({
  id, quotation_number: `QUO-${id}`, customer_id: 'cust-1', quotation_date: '2026-08-01T00:00:00Z',
  status, total_amount: 1100,
})

function mockApi(list) {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/sales/quotations') return Promise.resolve({ data: list })
    if (url === '/api/sales/customers') return Promise.resolve({ data: [{ id: 'cust-1', customer_code: 'C1', name: 'PT Maju' }] })
    if (url.startsWith('/api/sales/quotations/'))
      return Promise.resolve({
        data: {
          ...quotation('d1', 'DRAFT'), valid_until: null, tax_amount: 100, notes: 'awal',
          lines: [{ product_name: 'Jasa Lama', description: '', quantity: 2, unit_price: 500 }],
        },
      })
    return Promise.resolve({ data: [] })
  })
}

describe('QuotationsPage — edit draft', () => {
  beforeEach(() => {
    apiClient.put.mockReset()
    apiClient.post.mockReset()
  })
  afterEach(cleanup)

  it('tombol Edit hanya muncul untuk quotation DRAFT', async () => {
    mockApi([quotation('d1', 'DRAFT'), quotation('s1', 'SENT')])
    render(<QuotationsPage />)
    await screen.findByText('QUO-d1')
    expect(screen.getAllByText('Edit')).toHaveLength(1)
  })

  it('memuat baris dari detail lalu menyimpan dengan PUT, bukan POST', async () => {
    mockApi([quotation('d1', 'DRAFT')])
    apiClient.put.mockResolvedValue({ data: {} })
    render(<QuotationsPage />)
    fireEvent.click(await screen.findByText('Edit'))
    expect(await screen.findByText('Edit Quotation')).toBeTruthy()
    const nameInput = await screen.findByDisplayValue('Jasa Lama')
    fireEvent.change(nameInput, { target: { value: 'Jasa Baru' } })
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    const [url, body] = apiClient.put.mock.calls[0]
    expect(url).toBe('/api/sales/quotations/d1')
    expect(body.lines).toEqual([{ product_name: 'Jasa Baru', description: '', quantity: 2, unit_price: 500 }])
    expect(body.quotation_date).toBe('2026-08-01')
    expect(body.company_id).toBeUndefined()
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('menampilkan pesan server bila quotation sudah tidak DRAFT', async () => {
    mockApi([quotation('d1', 'DRAFT')])
    apiClient.put.mockRejectedValue({ response: { data: { error: 'sudah tidak berstatus DRAFT' } } })
    render(<QuotationsPage />)
    fireEvent.click(await screen.findByText('Edit'))
    await screen.findByDisplayValue('Jasa Lama')
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    expect(await screen.findByText('sudah tidak berstatus DRAFT')).toBeTruthy()
  })
})
