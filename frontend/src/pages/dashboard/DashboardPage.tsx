import { CalonDashboardView } from '@/features/pendaftaran/components/CalonDashboardView'
import { useAuth } from '@/lib/auth-context'

import { ModulePlaceholderPage } from '@/pages/ModulePlaceholderPage'

export function DashboardPage() {
  const { user, isSuperAdmin, asramas, asramasLoading } = useAuth()
  const isCalonWarga = Boolean(user) && !isSuperAdmin && !asramasLoading && asramas.length === 0

  if (isCalonWarga) return <CalonDashboardView />

  return (
    <ModulePlaceholderPage
      title="Dashboard"
      description="Dashboard sedang dalam pengembangan. Ringkasan data dan aktivitas akan tersedia setelah modul dashboard diimplementasikan."
    />
  )
}
