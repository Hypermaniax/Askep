import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { PendaftaranCalonView } from '@/features/pendaftaran/components/PendaftaranCalonView'
import { PendaftaranManagerView } from '@/features/pendaftaran/components/PendaftaranManagerView'
import { usePageMeta } from '@/hooks/usePageMeta'
import { useAuth } from '@/lib/auth-context'

export function PendaftaranPage() {
  usePageMeta({
    title: 'Pendaftaran Warga — Askep',
    description: 'Pendaftaran calon warga dan persetujuan pengelola asrama.',
  })

  const { user, isSuperAdmin, asramas, asramasLoading, asramasError, refetchAuth } = useAuth()

  if (!user) return null
  if (asramasLoading) return <LoadingState label="Memeriksa akses pendaftaran…" />
  if (asramasError && asramas.length === 0) {
    return <QueryErrorState error={asramasError} onRetry={refetchAuth} />
  }

  const isCalonWarga = !isSuperAdmin && asramas.length === 0
  return isCalonWarga ? <PendaftaranCalonView /> : <PendaftaranManagerView />
}
