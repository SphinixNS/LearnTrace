import { createContext, useContext } from 'react'
import type { LoginResponse, User } from '../lib/types'

export type AuthStatus = 'loading' | 'authenticated' | 'anonymous'
export type AuthUser = Pick<User, 'id' | 'name' | 'email' | 'role'>

export type AuthContextValue = {
  status: AuthStatus
  user: AuthUser | null
  role: AuthUser['role'] | null
  mustChangePassword: boolean
  enter: (response: LoginResponse) => void
  logout: () => void
  finishPasswordChange: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth harus dipakai di dalam AuthProvider')
  return context
}
