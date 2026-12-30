export const PELANGGARAN_PER_PAGE = 10

export const PELANGGARAN_FILTER_FIELDS = [
  'q',
  'jenis',
  'user_id',
  'tanggal_dari',
  'tanggal_sampai',
] as const
export type PelanggaranFilterField = (typeof PELANGGARAN_FILTER_FIELDS)[number]

export const PELANGGARAN_FORM_FIELDS = [
  'user_id',
  'jenis',
  'tanggal',
  'deskripsi',
  'sanksi',
] as const
export type PelanggaranFormField = (typeof PELANGGARAN_FORM_FIELDS)[number]

export const PELANGGARAN_SEARCH_MAX = 100
export const PELANGGARAN_JENIS_MAX = 120
export const PELANGGARAN_DESKRIPSI_MAX = 5000
export const PELANGGARAN_SANKSI_MAX = 5000
