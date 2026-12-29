import { useAuth } from '@/lib/auth-context'
import type { PermissionAction } from '@/lib/auth-context'

export function usePermissions() {
  const { can } = useAuth()

  return {
    can,
    canView: (kode: string) => can(kode, 'can_view'),
    canManage: (kode: string) => can(kode, 'can_manage'),
    canImport: (kode: string) => can(kode, 'can_import'),
    canExport: (kode: string) => can(kode, 'can_export'),
  }
}

export type { PermissionAction }
