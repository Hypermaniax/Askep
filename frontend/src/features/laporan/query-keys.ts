import type { LaporanFilterParams, LaporanJenis } from './api'

export const laporanKeys = {
  all: ['laporan'] as const,
  scope: (scope: string) => [...laporanKeys.all, scope] as const,
  report: (scope: string, jenis: LaporanJenis, filter: LaporanFilterParams) =>
    [...laporanKeys.scope(scope), jenis, filter] as const,
}
