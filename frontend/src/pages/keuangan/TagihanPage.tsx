import { TagihanManagerView } from '@/features/keuangan/components/TagihanManagerView'
import { WargaTagihanView } from '@/features/keuangan/components/WargaTagihanView'
import { usePageMeta } from '@/hooks/usePageMeta'
import { usePermissions } from '@/hooks/usePermissions'
import { useAuth } from '@/lib/auth-context'

export function TagihanPage() {
  usePageMeta({
    title: 'Tagihan — Askep',
    description: 'Lihat dan kelola tagihan iuran asrama serta bukti pembayaran.',
  })

  const { isSuperAdmin } = useAuth()
  const { canView, canManage } = usePermissions()
  const isManager =
    isSuperAdmin || canView('keuangan.pembayaran') || canManage('keuangan.pembayaran')

  return isManager ? <TagihanManagerView /> : <WargaTagihanView />
}
