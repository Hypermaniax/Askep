import { useKegiatanPublikList } from './useKegiatanPublikList'

export function useKegiatanMendatang(limit = 3) {
  return useKegiatanPublikList({ page: 1, per_page: limit })
}
