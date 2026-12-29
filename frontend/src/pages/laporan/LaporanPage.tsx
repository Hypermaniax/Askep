import { LaporanManagerView } from '@/features/laporan/components/LaporanManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function LaporanPage() {
  usePageMeta({
    title: 'Laporan — Askep',
    description: 'Lihat dan unduh laporan asrama dalam format Excel, CSV, atau PDF.',
  })

  return <LaporanManagerView />
}
