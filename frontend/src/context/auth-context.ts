import { createContext, useContext } from 'react'
import type { Role } from '../app/types'

export type AuthContextValue = {
  role: Role | null
  mustChangePassword: boolean
  enter: (role: Role, firstLogin: boolean) => void
  logout: () => void
  finishPasswordChange: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth harus dipakai di dalam AuthProvider')
  return context
}
