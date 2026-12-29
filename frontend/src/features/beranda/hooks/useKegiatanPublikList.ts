import { useQuery } from '@tanstack/react-query'

import { listKegiatanPublik, type KegiatanListParams } from '../api'
import { berandaKeys } from '../query-keys'

export function useKegiatanPublikList(params: KegiatanListParams) {
  return useQuery({
    queryKey: berandaKeys.kegiatanList(params),
    queryFn: () => listKegiatanPublik(params),
    staleTime: 60_000,
  })
}
