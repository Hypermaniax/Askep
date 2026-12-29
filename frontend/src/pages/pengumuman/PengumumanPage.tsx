import { PengumumanManagerView } from '@/features/pengumuman/components/PengumumanManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function PengumumanPage() {
  usePageMeta({
    title: 'Pengumuman — Askep',
    description: 'Kelola dan baca pengumuman asrama.',
  })

  return <PengumumanManagerView />
}
