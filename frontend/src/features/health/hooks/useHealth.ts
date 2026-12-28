import { useQuery } from '@tanstack/react-query'

import { getHealth } from '../api'
import { healthKeys } from '../query-keys'

export function useHealth() {
  return useQuery({
    queryKey: healthKeys.all(),
    queryFn: getHealth,
    retry: false,
    staleTime: 30_000,
  })
}
