import { useMemo, useState, type ReactNode } from 'react'
import type { Role } from '../app/types'
import { AUTH_STATE_KEY, clearSession } from '../lib/session'
import { AuthContext, type AuthContextValue } from './auth-context'

type StoredAuthState = {
  role: Role
  mustChangePassword: boolean
}

function readAuthState(): StoredAuthState | null {
  try {
    const raw = window.localStorage.getItem(AUTH_STATE_KEY)
    if (!raw) return null
    const value: unknown = JSON.parse(raw)
    if (
      !value ||
      typeof value !== 'object' ||
      !('role' in value) ||
      !('mustChangePassword' in value)
    ) {
      return null
    }
    const role = value.role
    const mustChangePassword = value.mustChangePassword
    if (
      (role !== 'admin' && role !== 'teacher' && role !== 'student') ||
      typeof mustChangePassword !== 'boolean'
    ) {
      return null
    }
    return { role, mustChangePassword }
  } catch {
    return null
  }
}

function writeAuthState(state: StoredAuthState | null) {
  try {
    if (state) {
      window.localStorage.setItem(AUTH_STATE_KEY, JSON.stringify(state))
    } else {
      window.localStorage.removeItem(AUTH_STATE_KEY)
    }
  } catch {
    // Login remains usable when browser storage is unavailable.
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [initialAuth] = useState(readAuthState)
  const [role, setRole] = useState<Role | null>(initialAuth?.role ?? null)
  const [mustChangePassword, setMustChangePassword] = useState(
    initialAuth?.mustChangePassword ?? false,
  )
  const [changedRoles, setChangedRoles] = useState<Role[]>([])

  const value = useMemo<AuthContextValue>(
    () => ({
      role,
      mustChangePassword,
      enter: (nextRole, firstLogin) => {
        setRole(nextRole)
        const nextMustChangePassword =
          firstLogin && !changedRoles.includes(nextRole)
        setMustChangePassword(nextMustChangePassword)
        writeAuthState({
          role: nextRole,
          mustChangePassword: nextMustChangePassword,
        })
      },
      logout: () => {
        clearSession()
        writeAuthState(null)
        setRole(null)
        setMustChangePassword(false)
      },
      finishPasswordChange: () => {
        setMustChangePassword(false)
        if (role) writeAuthState({ role, mustChangePassword: false })
        if (role) {
          setChangedRoles((current) =>
            current.includes(role) ? current : [...current, role],
          )
        }
      },
    }),
    [changedRoles, mustChangePassword, role],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
