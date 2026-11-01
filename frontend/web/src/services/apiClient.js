import axios from 'axios'
import { clearSession, getRefreshToken, setAccessToken } from '../utils/auth.js'

const baseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:28079'
const apiClient = axios.create({ baseURL })

// Satu refresh yang sedang berjalan dipakai bersama: beberapa request yang
// 401 bersamaan tidak boleh memicu beberapa refresh. Memakai axios polos (bukan
// apiClient) supaya 401 dari refresh sendiri tidak masuk interceptor ini lagi.
let refreshing = null
function refreshAccessToken() {
  if (!refreshing) {
    const refreshToken = getRefreshToken()
    refreshing = axios
      .post(`${baseURL}/api/auth/refresh`, { refresh_token: refreshToken })
      .then(({ data }) => {
        setAccessToken(data.access_token)
        return data.access_token
      })
      .finally(() => {
        refreshing = null
      })
  }
  return refreshing
}

apiClient.interceptors.request.use((config) => {
  const token = localStorage.getItem('access_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  // Company yang sedang dipilih ikut dikirim di setiap request karena gateway
  // memakainya untuk menentukan hak akses pada endpoint yang TIDAK menyebut
  // company di query maupun body -- mis. DELETE /api/hr/holidays/{id}. Kalau
  // request menyebutnya sendiri, gateway memakai yang di request, bukan header
  // ini (lihat authz.companyID di api-gateway): header ini pelengkap, bukan
  // sumber kebenaran. Dibaca langsung dari localStorage, bukan dari
  // CompanyContext, karena interceptor bukan komponen React.
  const companyId = localStorage.getItem('current_company_id')
  if (companyId) {
    config.headers['X-Company-Id'] = companyId
  }
  return config
})

apiClient.interceptors.response.use(
  (response) => response,
  async (error) => {
    const url = error.config?.url ?? ''
    const isLoginCall = url.includes('/auth/login')
    // 401 dari /auth/change-password berarti "password lama salah", BUKAN sesi
    // kedaluwarsa -- mengusir user ke halaman login di situ membuat kesalahan
    // ketik terasa seperti logout mendadak tanpa penjelasan.
    const isChangePasswordCall = url.includes('/auth/change-password')
    const isLogoutCall = url.includes('/auth/logout')
    if (error.response?.status !== 401 || isLoginCall || isChangePasswordCall || isLogoutCall) {
      return Promise.reject(error)
    }

    // Access token kedaluwarsa tapi refresh token masih ada: perbarui diam-diam
    // dan ulangi request SEKALI (_retried mencegah loop kalau tetap 401).
    if (getRefreshToken() && !error.config._retried) {
      try {
        const token = await refreshAccessToken()
        error.config._retried = true
        error.config.headers.Authorization = `Bearer ${token}`
        return apiClient(error.config)
      } catch {
        // refresh token ditolak/kedaluwarsa: jatuh ke pengusiran di bawah
      }
    }
    clearSession()
    window.location.href = '/login'
    return Promise.reject(error)
  }
)

export default apiClient
