import type { InventarisKondisi, InventarisLokasi } from './api'

export const KONDISI_LABEL: Record<InventarisKondisi, string> = {
  baik: 'Baik',
  rusak_ringan: 'Rusak ringan',
  rusak_berat: 'Rusak berat',
}

export const KONDISI_BADGE: Record<InventarisKondisi, 'success' | 'warning' | 'destructive'> = {
  baik: 'success',
  rusak_ringan: 'warning',
  rusak_berat: 'destructive',
}

export const KONDISI_OPTIONS = [
  { value: 'baik', label: KONDISI_LABEL.baik },
  { value: 'rusak_ringan', label: KONDISI_LABEL.rusak_ringan },
  { value: 'rusak_berat', label: KONDISI_LABEL.rusak_berat },
] as const

export const KONDISI_FILTER_OPTIONS = [
  { value: '', label: 'Semua kondisi' },
  ...KONDISI_OPTIONS,
] as const

export const LOKASI_LABEL: Record<InventarisLokasi, string> = {
  umum: 'Fasilitas umum',
  kamar: 'Kamar',
}

export const LOKASI_OPTIONS = [
  { value: 'umum', label: LOKASI_LABEL.umum },
  { value: 'kamar', label: LOKASI_LABEL.kamar },
] as const

export const LOKASI_FILTER_OPTIONS = [
  { value: '', label: 'Semua lokasi' },
  ...LOKASI_OPTIONS,
] as const

export const KATEGORI_SUGGESTIONS = [
  'Elektronik',
  'Perabot',
  'Fasilitas',
  'Kebersihan',
  'Lainnya',
] as const

export function parseKondisiFilter(value: string | null): InventarisKondisi | '' {
  return value && (Object.keys(KONDISI_LABEL) as string[]).includes(value)
    ? (value as InventarisKondisi)
    : ''
}

export function parseLokasiFilter(value: string | null): InventarisLokasi | '' {
  return value && (Object.keys(LOKASI_LABEL) as string[]).includes(value)
    ? (value as InventarisLokasi)
    : ''
}
