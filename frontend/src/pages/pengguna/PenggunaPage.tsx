import { PenggunaManagerView } from '@/features/pengguna/components/PenggunaManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function PenggunaPage() {
  usePageMeta({
    title: 'Manajemen Pengguna — Askep',
    description: 'Kelola akun pengguna, password sementara, sesi, dan status aktif lintas asrama.',
  })

  return <PenggunaManagerView />
}
