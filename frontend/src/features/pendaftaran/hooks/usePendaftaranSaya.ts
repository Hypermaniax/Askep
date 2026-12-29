import { useQuery } from '@tanstack/react-query'

import { getPendaftaranSaya } from '../api'
import { pendaftaranKeys } from '../query-keys'

export function usePendaftaranSaya(enabled = true) {
  const query = useQuery({
    queryKey: pendaftaranKeys.saya(),
    queryFn: getPendaftaranSaya,
    enabled,
    staleTime: 15_000,
  })

  return {
    ...query,
    data: query.data,
    pendaftaran: query.data?.pendaftaran ?? null,
    riwayat: query.data?.riwayat ?? [],
    asramas: query.data?.asramas ?? [],
  }
}
