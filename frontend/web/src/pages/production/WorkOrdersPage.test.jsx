import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, cleanup, waitFor, fireEvent } from '@testing-library/react'

import WorkOrdersPage from './WorkOrdersPage.jsx'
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

const wo = (id, status) => ({
  id, wo_number: `WO-${id}`, bom_id: 'bom-1', product_id: 'prod-1', warehouse_id: 'wh-1',
  quantity_planned: '5.00', planned_start_date: '2026-08-01T00:00:00Z', planned_end_date: null, notes: 'awal', status,
})

function mockApi(list) {
  apiClient.get.mockImplementation((url) => {
    if (url === '/api/production/work-orders') return Promise.resolve({ data: list })
    if (url === '/api/production/boms')
      return Promise.resolve({ data: [{ id: 'bom-1', bom_code: 'B1', name: 'BOM Satu', product_id: 'prod-1', bom_type: 'UNIT', is_active: true }] })
    if (url === '/api/warehouse/warehouses') return Promise.resolve({ data: [{ id: 'wh-1', name: 'Gudang A', is_active: true }] })
    return Promise.resolve({ data: [] })
  })
}

describe('WorkOrdersPage — edit draft', () => {
  beforeEach(() => {
    apiClient.put.mockReset()
    apiClient.post.mockReset()
  })
  afterEach(cleanup)

  it('tombol Edit hanya muncul untuk work order DRAFT', async () => {
    mockApi([wo('d1', 'DRAFT'), wo('p1', 'IN_PROGRESS')])
    render(<WorkOrdersPage />)
    await screen.findByText('WO-d1')
    expect(screen.getAllByText('Edit')).toHaveLength(1)
  })

  it('menyimpan perubahan dengan PUT tanpa company_id', async () => {
    mockApi([wo('d1', 'DRAFT')])
    apiClient.put.mockResolvedValue({ data: {} })
    render(<WorkOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    expect(await screen.findByText('Edit Work Order')).toBeTruthy()
    fireEvent.change(await screen.findByDisplayValue('5.00'), { target: { value: '8' } })
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    await waitFor(() => expect(apiClient.put).toHaveBeenCalled())
    const [url, body] = apiClient.put.mock.calls[0]
    expect(url).toBe('/api/production/work-orders/d1')
    expect(body).toEqual({
      bom_id: 'bom-1', warehouse_id: 'wh-1', quantity_planned: 8,
      planned_start_date: '2026-08-01', planned_end_date: null, notes: 'awal',
    })
    expect(apiClient.post).not.toHaveBeenCalled()
  })

  it('menampilkan pesan server bila work order sudah tidak DRAFT', async () => {
    mockApi([wo('d1', 'DRAFT')])
    apiClient.put.mockRejectedValue({ response: { data: { error: 'sudah tidak berstatus DRAFT' } } })
    render(<WorkOrdersPage />)
    fireEvent.click(await screen.findByText('Edit'))
    await screen.findByDisplayValue('5.00')
    fireEvent.click(screen.getByText('Simpan Perubahan'))
    expect(await screen.findByText('sudah tidak berstatus DRAFT')).toBeTruthy()
  })
})
