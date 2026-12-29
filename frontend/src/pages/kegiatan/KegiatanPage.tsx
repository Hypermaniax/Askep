import { KegiatanManagerView } from '@/features/kegiatan/components/KegiatanManagerView'
import { KegiatanWargaView } from '@/features/kegiatan/components/KegiatanWargaView'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

export function KegiatanPage() {
  usePageMeta({
    title: 'Kegiatan — Askep',
    description: 'Kelola kegiatan asrama, publikasi agenda, dan absensi warga.',
  })

  const { isSuperAdmin } = useAuth()
  const { canManage } = usePermissions()
  const isManager = isSuperAdmin || canManage('absensi_kegiatan')

  return isManager ? <KegiatanManagerView /> : <KegiatanWargaView />
}
