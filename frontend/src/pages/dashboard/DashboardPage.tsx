import { DashboardView } from '@/features/dashboard/components/DashboardView'
import { DashboardCalonView } from '@/features/dashboard/components/DashboardCalonView'
import { usePageMeta } from '@/hooks/usePageMeta'
import { LoadingState, QueryErrorState } from '@/components/ui/query-states'
import { useAuth } from '@/lib/auth-context'

export function DashboardPage() {
  usePageMeta({
    title: 'Dashboard — Askep',
    description: 'Ringkasan data asrama dan status pendaftaran.',
  })

  const { user, isSuperAdmin, asramas, asramasLoading, asramasError, refetchAuth } = useAuth()

  if (!user) return null
  if (asramasLoading) return <LoadingState label="Memuat dashboard…" />
  if (asramasError && asramas.length === 0) {
    return <QueryErrorState error={asramasError} onRetry={refetchAuth} />
  }

  const isCalonWarga = !isSuperAdmin && asramas.length === 0

  return isCalonWarga ? <DashboardCalonView /> : <DashboardView />
}
