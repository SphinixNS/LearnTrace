import { useMemo, useState, type ReactNode } from 'react'
import type { Role } from '../app/types'
import { clearSession } from '../lib/session'
import { AuthContext, type AuthContextValue } from './auth-context'

export function AuthProvider({ children }: { children: ReactNode }) {
  const [role, setRole] = useState<Role | null>(null)
  const [mustChangePassword, setMustChangePassword] = useState(false)
  const [changedRoles, setChangedRoles] = useState<Role[]>([])

  const value = useMemo<AuthContextValue>(
    () => ({
      role,
      mustChangePassword,
      enter: (nextRole, firstLogin) => {
        setRole(nextRole)
        setMustChangePassword(firstLogin && !changedRoles.includes(nextRole))
      },
      logout: () => {
        clearSession()
        setRole(null)
        setMustChangePassword(false)
      },
      finishPasswordChange: () => {
        setMustChangePassword(false)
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
