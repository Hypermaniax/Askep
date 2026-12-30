import { PelanggaranManagerView } from '@/features/pelanggaran/components/PelanggaranManagerView'
import { PelanggaranWargaView } from '@/features/pelanggaran/components/PelanggaranWargaView'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

export function PelanggaranPage() {
  usePageMeta({
    title: 'Pelanggaran — Askep',
    description: 'Catatan pelanggaran warga dan tata tertib asrama.',
  })

  const { isSuperAdmin } = useAuth()
  const { canManage } = usePermissions()
  const isManager = isSuperAdmin || canManage('pelanggaran')

  return isManager ? <PelanggaranManagerView /> : <PelanggaranWargaView />
}
