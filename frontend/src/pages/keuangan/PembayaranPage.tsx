import { PembayaranManagerView } from '@/features/keuangan/components/PembayaranManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'

export function PembayaranPage() {
  usePageMeta({
    title: 'Pembayaran — Askep',
    description: 'Verifikasi bukti pembayaran tagihan warga asrama.',
  })

  return <PembayaranManagerView />
}
