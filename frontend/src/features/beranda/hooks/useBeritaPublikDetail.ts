import { useQuery } from '@tanstack/react-query'

import { getBeritaPublikBySlug } from '../api'
import { berandaKeys } from '../query-keys'

export function useBeritaPublikDetail(slug: string | undefined) {
  return useQuery({
    queryKey: berandaKeys.beritaDetail(slug ?? ''),
    queryFn: () => getBeritaPublikBySlug(slug ?? ''),
    enabled: Boolean(slug),
    staleTime: 60_000,
  })
}
