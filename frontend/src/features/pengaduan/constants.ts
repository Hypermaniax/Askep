export const PENGADUAN_PER_PAGE = 10

export const PENGADUAN_FILTER_FIELDS = ['status', 'kategori', 'kamar_id'] as const
export type PengaduanFilterField = (typeof PENGADUAN_FILTER_FIELDS)[number]

export const PENGADUAN_FORM_FIELDS = ['judul', 'kategori', 'deskripsi', 'kamar_id', 'foto'] as const
export type PengaduanFormField = (typeof PENGADUAN_FORM_FIELDS)[number]

export const PENGADUAN_STATUS_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'baru', label: 'Baru' },
  { value: 'diproses', label: 'Diproses' },
  { value: 'selesai', label: 'Selesai' },
  { value: 'ditolak', label: 'Ditolak' },
] as const

export const PENGADUAN_STATUS_FORM_OPTIONS = [
  { value: 'baru', label: 'Baru' },
  { value: 'diproses', label: 'Diproses' },
  { value: 'selesai', label: 'Selesai' },
  { value: 'ditolak', label: 'Ditolak' },
] as const

export const PENGADUAN_STATUS_LABEL: Record<string, string> = {
  baru: 'Baru',
  diproses: 'Diproses',
  selesai: 'Selesai',
  ditolak: 'Ditolak',
}

export const PENGADUAN_FOTO_ACCEPT = 'image/jpeg,image/png'
export const PENGADUAN_FOTO_MAX_BYTES = 5 * 1024 * 1024

export function isPengaduanStatus(
  value: string,
): value is 'baru' | 'diproses' | 'selesai' | 'ditolak' {
  return value === 'baru' || value === 'diproses' || value === 'selesai' || value === 'ditolak'
}
