import { useEffect, useMemo, useState, type ReactNode } from 'react'
import { api } from '../lib/api'
import { endpoints } from '../lib/endpoints'
import type { User } from '../lib/types'
import { clearSession, getToken, setToken } from '../lib/session'
import {
  AuthContext,
  type AuthContextValue,
  type AuthStatus,
  type AuthUser,
} from './auth-context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [status, setStatus] = useState<AuthStatus>(() =>
    getToken() ? 'loading' : 'anonymous',
  )
  const [user, setUser] = useState<AuthUser | null>(null)
  const [mustChangePassword, setMustChangePassword] = useState(false)

  useEffect(() => {
    if (!getToken()) {
      clearSession()
      return
    }

    let active = true
    void api
      .get<User>(endpoints.auth.me, { redirectOn401: false })
      .then((currentUser) => {
        if (!active) return
        setUser(currentUser)
        setMustChangePassword(currentUser.must_change_password)
        setStatus('authenticated')
      })
      .catch(() => {
        if (!active) return
        clearSession()
        setUser(null)
        setMustChangePassword(false)
        setStatus('anonymous')
      })

    return () => {
      active = false
    }
  }, [])

  const value = useMemo<AuthContextValue>(
    () => ({
      status,
      user,
      role: user?.role ?? null,
      mustChangePassword,
      enter: (response) => {
        setToken(response.token)
        setUser(response.user)
        setMustChangePassword(response.must_change_password)
        setStatus('authenticated')
      },
      logout: () => {
        clearSession()
        setUser(null)
        setMustChangePassword(false)
        setStatus('anonymous')
      },
      finishPasswordChange: () => {
        clearSession()
        setUser(null)
        setMustChangePassword(false)
        setStatus('anonymous')
      },
    }),
    [mustChangePassword, status, user],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
