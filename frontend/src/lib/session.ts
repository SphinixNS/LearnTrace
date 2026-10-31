// Penyimpanan token dan status UI login. Data pribadi dan jawaban tidak disimpan.

const TOKEN_KEY = 'learntrace.token'
export const AUTH_STATE_KEY = 'learntrace.auth-state'
const LOGIN_PATH = '/login'

export const sessionExpiredMessage = 'Sesi berakhir, silakan masuk lagi'

function storage(): Storage | null {
  try {
    return window.localStorage
  } catch {
    // localStorage bisa diblokir (mode privat/kebijakan browser).
    return null
  }
}

export function getToken(): string | null {
  try {
    return storage()?.getItem(TOKEN_KEY) ?? null
  } catch {
    return null
  }
}

export function setToken(token: string): void {
  try {
    storage()?.setItem(TOKEN_KEY, token)
  } catch {
    // Abaikan: login tetap berjalan, hanya sesi tidak bertahan setelah refresh.
  }
}

export function clearSession(): void {
  try {
    storage()?.removeItem(TOKEN_KEY)
    storage()?.removeItem(AUTH_STATE_KEY)
  } catch {
    // Tidak ada yang bisa dilakukan kalau penyimpanan diblokir.
  }
}

export function hasSession(): boolean {
  return Boolean(getToken())
}

// Dipakai saat server membalas 401: hapus tanda login lalu buka halaman login
// dengan pesan sesi berakhir. Halaman login tidak diarahkan ulang agar tidak
// berputar saat permintaan login sendiri gagal.
export function redirectToLogin(): void {
  clearSession()

  if (typeof window === 'undefined') return
  if (window.location.pathname === LOGIN_PATH) return

  window.location.assign(`${LOGIN_PATH}?sesi=berakhir`)
}
