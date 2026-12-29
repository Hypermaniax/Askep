import { useQuery } from '@tanstack/react-query'

import { getBeritaFilterOptions } from '../api'
import { berandaKeys } from '../query-keys'

export function useBeritaFilterOptions() {
  return useQuery({
    queryKey: berandaKeys.filterOptions(),
    queryFn: getBeritaFilterOptions,
    staleTime: 300_000,
  })
}
