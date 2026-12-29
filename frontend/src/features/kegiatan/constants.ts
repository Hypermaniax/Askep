import type { StatusKehadiran } from './api'

export const STATUS_KEHADIRAN_LABEL: Record<StatusKehadiran, string> = {
  hadir: 'Hadir',
  izin: 'Izin',
  sakit: 'Sakit',
  alpa: 'Alpa',
}

export const STATUS_KEHADIRAN_BADGE: Record<
  StatusKehadiran,
  'success' | 'warning' | 'secondary' | 'destructive'
> = {
  hadir: 'success',
  izin: 'warning',
  sakit: 'secondary',
  alpa: 'destructive',
}

export const STATUS_KEHADIRAN_OPTIONS: Array<{ value: StatusKehadiran; label: string }> = [
  { value: 'hadir', label: STATUS_KEHADIRAN_LABEL.hadir },
  { value: 'izin', label: STATUS_KEHADIRAN_LABEL.izin },
  { value: 'sakit', label: STATUS_KEHADIRAN_LABEL.sakit },
  { value: 'alpa', label: STATUS_KEHADIRAN_LABEL.alpa },
]

export const PUBLIKASI_FILTER_OPTIONS = [
  { value: '', label: 'Semua status publikasi' },
  { value: 'true', label: 'Tampil di publik' },
  { value: 'false', label: 'Internal saja' },
] as const

export const MAX_COVER_BYTES = 5 * 1024 * 1024

export const ALLOWED_COVER_MIME = ['image/jpeg', 'image/png', 'application/pdf'] as const

export const COVER_ACCEPT = '.jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf'

export function parsePublikasiFilter(value: string | null): boolean | undefined {
  if (value === 'true') return true
  if (value === 'false') return false
  return undefined
}
