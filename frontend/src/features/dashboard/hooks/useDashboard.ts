import { useQuery } from '@tanstack/react-query'

import { useAuth } from '@/lib/auth-context'

import { getDashboard } from '../api'
import { dashboardKeys } from '../query-keys'

export function useDashboard() {
  const { activeAsramaId } = useAuth()
  const scope = activeAsramaId ?? 'all'
  const query = useQuery({
    queryKey: dashboardKeys.detail(scope),
    queryFn: getDashboard,
    staleTime: 15_000,
  })

  return {
    ...query,
    activeAsramaId,
  }
}
