const TOKEN_KEY = 'access_token'
const USER_KEY = 'current_user'
const REFRESH_KEY = 'refresh_token'

export function getToken() {
  return localStorage.getItem(TOKEN_KEY)
}

export function getCurrentUser() {
  const raw = localStorage.getItem(USER_KEY)
  return raw ? JSON.parse(raw) : null
}

export function getRefreshToken() {
  return localStorage.getItem(REFRESH_KEY)
}

export function setAccessToken(accessToken) {
  localStorage.setItem(TOKEN_KEY, accessToken)
}

export function setSession(accessToken, user, refreshToken) {
  localStorage.setItem(TOKEN_KEY, accessToken)
  if (refreshToken) localStorage.setItem(REFRESH_KEY, refreshToken)
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function clearSession() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
  localStorage.removeItem(REFRESH_KEY)
}

export function isAuthenticated() {
  return Boolean(getToken() && getCurrentUser())
}
