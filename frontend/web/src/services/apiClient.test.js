import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import axios from 'axios'
import apiClient from './apiClient.js'
import { clearSession, getToken, setSession } from '../utils/auth.js'
import { logout } from './authService.js'

const user = { id: 'u1', email: 'u@edp.test', full_name: 'U', is_super_admin: false }

function unauthorized(config) {
  return Promise.reject({ config, response: { status: 401 } })
}

describe('apiClient: sesi', () => {
  beforeEach(() => {
    clearSession()
    setSession('lama', user, 'refresh-1')
    vi.spyOn(window, 'location', 'get').mockReturnValue({ href: '' })
  })
  afterEach(() => {
    vi.restoreAllMocks()
    clearSession()
  })

  it('memperbarui access token saat 401 lalu mengulang request sekali', async () => {
    const refresh = vi.spyOn(axios, 'post').mockResolvedValue({ data: { access_token: 'baru' } })
    const calls = []
    apiClient.defaults.adapter = (config) => {
      calls.push(config.headers.Authorization)
      return config.headers.Authorization === 'Bearer baru'
        ? Promise.resolve({ data: { ok: true }, status: 200, statusText: 'OK', headers: {}, config })
        : unauthorized(config)
    }
    const res = await apiClient.get('/api/hr/employees')
    expect(res.data.ok).toBe(true)
    expect(calls).toEqual(['Bearer lama', 'Bearer baru'])
    expect(refresh).toHaveBeenCalledTimes(1)
    expect(getToken()).toBe('baru')
  })

  it('401 bersamaan hanya memicu satu refresh', async () => {
    const refresh = vi.spyOn(axios, 'post').mockResolvedValue({ data: { access_token: 'baru' } })
    apiClient.defaults.adapter = (config) =>
      config.headers.Authorization === 'Bearer baru'
        ? Promise.resolve({ data: {}, status: 200, statusText: 'OK', headers: {}, config })
        : unauthorized(config)
    await Promise.all([apiClient.get('/a'), apiClient.get('/b'), apiClient.get('/c')])
    expect(refresh).toHaveBeenCalledTimes(1)
  })

  it('menghapus sesi bila refresh token ditolak', async () => {
    vi.spyOn(axios, 'post').mockRejectedValue({ response: { status: 401 } })
    apiClient.defaults.adapter = (config) => unauthorized(config)
    await expect(apiClient.get('/api/hr/employees')).rejects.toBeTruthy()
    expect(getToken()).toBeNull()
  })

  it('tanpa refresh token langsung mengusir (perilaku lama)', async () => {
    clearSession()
    setSession('lama', user)
    const refresh = vi.spyOn(axios, 'post')
    apiClient.defaults.adapter = (config) => unauthorized(config)
    await expect(apiClient.get('/x')).rejects.toBeTruthy()
    expect(refresh).not.toHaveBeenCalled()
    expect(getToken()).toBeNull()
  })

  it('logout mencabut refresh token di server dan tetap menghapus sesi walau gagal', async () => {
    const seen = []
    apiClient.defaults.adapter = (config) => {
      seen.push([config.url, config.data])
      return Promise.reject({ config, response: { status: 500 } })
    }
    await logout()
    expect(seen[0][0]).toBe('/api/auth/logout')
    expect(JSON.parse(seen[0][1])).toEqual({ refresh_token: 'refresh-1' })
    expect(getToken()).toBeNull()
  })
})
