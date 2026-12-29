import { TamuManagerView } from '@/features/tamu/components/TamuManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function TamuPage() {
  usePageMeta({
    title: 'Buku Tamu — Askep',
    description: 'Catat kunjungan tamu asrama dan kelola jam keluar.',
  })

  return <TamuManagerView />
}
