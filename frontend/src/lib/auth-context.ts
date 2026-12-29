import { createContext, useContext } from 'react'

import type { MeAsramaItem, MeMenuItem, MenuActions, User } from '@/features/auth/api'

export type PermissionAction = keyof MenuActions

export type AuthContextValue = {
  user: User | null
  isLoading: boolean
  authError: unknown
  refetchAuth: () => void
  isSuperAdmin: boolean
  asramas: MeAsramaItem[]
  asramasLoading: boolean
  asramasError: unknown
  activeAsramaId: string | null
  activeAsrama: MeAsramaItem | null
  selectAsrama: (id: string | null) => void
  menus: MeMenuItem[]
  menusLoading: boolean
  menusError: unknown
  allAsrama: boolean
  can: (kode: string, action?: PermissionAction) => boolean
}

export const AuthContext = createContext<AuthContextValue | null>(null)

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth harus dipakai di dalam AuthProvider')
  }
  return context
}
