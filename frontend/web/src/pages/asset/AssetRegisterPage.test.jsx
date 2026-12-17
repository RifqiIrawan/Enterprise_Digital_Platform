import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, waitFor, cleanup } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'

import AssetRegisterPage from './AssetRegisterPage.jsx'
import { PermissionProvider } from '../../store/PermissionContext.jsx'
import apiClient from '../../services/apiClient.js'
import { setSession, clearSession } from '../../utils/auth.js'

vi.mock('../../services/apiClient.js', () => ({
  default: { get: vi.fn(), post: vi.fn(), put: vi.fn(), delete: vi.fn() },
}))
vi.mock('../../store/CompanyContext.jsx', () => ({
  useCompany: () => ({ companyId: 'company-1', branchId: null }),
}))

const permission = (approve) => ({
  menu_id: 'm', menu_name: 'Aset', menu_path: '/asset/register', module_id: 'mod', module_name: 'Asset',
  can_view: true, can_create: false, can_update: false, can_delete: false, can_approve: approve, can_export: false,
  source: 'override', role_actions: {},
})

const assets = [
  { id: 'a1', asset_code: 'AST-1', name: 'Mesin', category: '', status: 'ACTIVE', acquisition_cost: 12000000, accumulated_depreciation: 1000000, book_value: 11000000, useful_life_months: 12 },
  { id: 'a2', asset_code: 'AST-2', name: 'Lama', category: '', status: 'DISPOSED', acquisition_cost: 1000, accumulated_depreciation: 0, book_value: 1000, useful_life_months: null },
]

function mockApi(approve) {
  apiClient.get.mockImplementation((url) => {
    if (url.includes('/user-permissions')) return Promise.resolve({ data: [permission(approve)] })
    if (url.includes('/asset/assets')) return Promise.resolve({ data: assets })
    if (url.includes('/finance/accounts')) return Promise.resolve({ data: [{ id: 'acc-1', account_code: '1', account_name: 'Akun' }] })
    return Promise.resolve({ data: [] })
  })
}

function renderPage() {
  return render(
    <MemoryRouter initialEntries={['/asset/register']}>
      <PermissionProvider>
        <AssetRegisterPage />
      </PermissionProvider>
    </MemoryRouter>
  )
}

beforeEach(() => {
  clearSession()
  setSession('token-uji', { id: 'user-1', email: 'u@edp.test', full_name: 'U', is_super_admin: false })
  apiClient.get.mockReset()
  apiClient.post.mockReset()
})
afterEach(() => {
  cleanup()
  clearSession()
})

describe('AssetRegisterPage — pelepasan aset', () => {
  it('tombol Lepas hanya untuk hak approve dan aset yang belum dilepas', async () => {
    mockApi(true)
    renderPage()
    await screen.findByText('AST-1')
    expect(screen.getAllByTitle('Lepas aset')).toHaveLength(1)
  })

  it('tanpa hak approve tombol Lepas tidak ada', async () => {
    mockApi(false)
    renderPage()
    await screen.findByText('AST-1')
    expect(screen.queryByTitle('Lepas aset')).toBeNull()
  })

  it('menampilkan laba dari hasil > nilai buku dan mengirim ke endpoint dispose', async () => {
    mockApi(true)
    apiClient.post.mockResolvedValue({ data: {} })
    const user = userEvent.setup()
    renderPage()
    await user.click(await screen.findByTitle('Lepas aset'))

    await user.type(screen.getByRole('spinbutton'), '12000000')
    expect(screen.getByText(/Laba pelepasan 1\.000\.000/)).toBeTruthy()

    const selects = screen.getAllByRole('combobox')
    for (const s of selects) await user.selectOptions(s, 'acc-1')
    await user.click(screen.getByRole('button', { name: /Lepas & Posting Jurnal/i }))

    await waitFor(() => expect(apiClient.post).toHaveBeenCalled())
    const [url, body] = apiClient.post.mock.calls[0]
    expect(url).toBe('/api/asset/assets/a1/dispose')
    expect(body.proceeds).toBe(12000000)
    expect(body.gain_loss_account_id).toBe('acc-1')
  })
})
