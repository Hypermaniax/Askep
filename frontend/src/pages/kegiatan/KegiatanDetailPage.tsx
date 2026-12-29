import { useParams } from 'react-router-dom'

import { KegiatanDetailManager } from '@/features/kegiatan/components/KegiatanDetailManager'
import { KegiatanDetailWarga } from '@/features/kegiatan/components/KegiatanDetailWarga'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

export function KegiatanDetailPage() {
  usePageMeta({
    title: 'Detail Kegiatan — Askep',
    description: 'Detail kegiatan asrama dan status kehadiran.',
  })

  const { id } = useParams()
  const { isSuperAdmin } = useAuth()
  const { canManage } = usePermissions()
  const isManager = isSuperAdmin || canManage('absensi_kegiatan')

  if (!id) {
    return null
  }

  return isManager ? <KegiatanDetailManager id={id} /> : <KegiatanDetailWarga id={id} />
}
