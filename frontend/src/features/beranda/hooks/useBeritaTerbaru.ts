import { useBeritaPublikList } from './useBeritaPublikList'

export function useBeritaTerbaru(limit = 3) {
  return useBeritaPublikList({ page: 1, per_page: limit })
}
