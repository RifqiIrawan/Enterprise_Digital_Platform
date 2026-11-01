import apiClient from './apiClient.js'
import { clearSession, getRefreshToken } from '../utils/auth.js'

// Keluar: cabut refresh token di server (best effort) lalu hapus sesi lokal.
// Kalau server tidak terjangkau atau tokennya sudah kedaluwarsa, sesi lokal
// TETAP dihapus -- user yang menekan "Keluar" tidak boleh tertahan di sesi.
export async function logout() {
  const refreshToken = getRefreshToken()
  try {
    if (refreshToken) await apiClient.post('/api/auth/logout', { refresh_token: refreshToken })
  } catch {
    // diabaikan; lihat komentar di atas
  } finally {
    clearSession()
  }
}
