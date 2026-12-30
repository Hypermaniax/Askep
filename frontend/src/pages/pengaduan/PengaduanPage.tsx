import { PengaduanManagerView } from '@/features/pengaduan/components/PengaduanManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function PengaduanPage() {
  usePageMeta({
    title: 'Pengaduan & Kerusakan — Askep',
    description: 'Catat dan kelola pengaduan kerusakan asrama beserta status penanganannya.',
  })

  return <PengaduanManagerView />
}
