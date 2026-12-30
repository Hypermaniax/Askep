export const PENGGUNA_PER_PAGE = 20
export const PENGGUNA_Q_MAX_LENGTH = 100

export const PENGGUNA_FILTER_FIELDS = ['q', 'status', 'asrama_id'] as const
export type PenggunaFilterField = (typeof PENGGUNA_FILTER_FIELDS)[number]

export const PENGGUNA_STATUS_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'active', label: 'Aktif' },
  { value: 'inactive', label: 'Nonaktif' },
] as const

export const JENIS_KELAMIN_OPTIONS = [
  { value: '', label: 'Tidak diisi' },
  { value: 'L', label: 'Laki-laki' },
  { value: 'P', label: 'Perempuan' },
] as const

export const STATUS_PELAJAR_OPTIONS = [
  { value: 'pelajar', label: 'Pelajar' },
  { value: 'mahasiswa', label: 'Mahasiswa' },
  { value: 'lainnya', label: 'Lainnya' },
] as const

export const CREATE_PENGGUNA_FIELDS = [
  'nama',
  'email',
  'no_hp',
  'jenis_kelamin',
  'asal_daerah',
  'status_pelajar',
] as const
export type CreatePenggunaField = (typeof CREATE_PENGGUNA_FIELDS)[number]

export const JENIS_KELAMIN_LABEL: Record<string, string> = {
  L: 'Laki-laki',
  P: 'Perempuan',
}

export const STATUS_PELAJAR_LABEL: Record<string, string> = {
  pelajar: 'Pelajar',
  mahasiswa: 'Mahasiswa',
  lainnya: 'Lainnya',
}
