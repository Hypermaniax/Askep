import type { WargaStatus } from './api'

export const WARGA_STATUS_LABEL: Record<WargaStatus, string> = {
  active: 'Aktif',
  moved_out: 'Keluar',
}

export const WARGA_STATUS_BADGE: Record<WargaStatus, 'success' | 'neutral'> = {
  active: 'success',
  moved_out: 'neutral',
}

export const WARGA_FILTER_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'active', label: 'Aktif' },
  { value: 'moved_out', label: 'Keluar' },
] as const

export const JENIS_KELAMIN_LABEL: Record<string, string> = {
  L: 'Laki-laki',
  P: 'Perempuan',
}

export const STATUS_PELAJAR_LABEL: Record<string, string> = {
  pelajar: 'Pelajar',
  mahasiswa: 'Mahasiswa',
  lainnya: 'Lainnya',
}
