import { useQuery } from '@tanstack/react-query'

import { listBeritaPublik, type BeritaListParams } from '../api'
import { berandaKeys } from '../query-keys'

export function useBeritaPublikList(params: BeritaListParams) {
  return useQuery({
    queryKey: berandaKeys.beritaList(params),
    queryFn: () => listBeritaPublik(params),
    staleTime: 60_000,
  })
}
