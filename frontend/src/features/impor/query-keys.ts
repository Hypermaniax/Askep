import type { ImporJenis } from './api'

export const imporKeys = {
  all: ['impor'] as const,
  invalidations: (jenis: ImporJenis) =>
    jenis === 'warga'
      ? [['warga'], ['kamar'], ['dashboard'], ['laporan']]
      : [['inventaris'], ['dashboard'], ['laporan']],
} as const
