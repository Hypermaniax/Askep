import type { ImporJenis } from './api'

export const MAX_IMPOR_FILE_BYTES = 5 * 1024 * 1024
export const MAX_IMPOR_ROWS = 2000

export const IMPOR_FILE_EXTENSIONS = ['.xlsx', '.csv'] as const
export const IMPOR_FILE_ACCEPT = IMPOR_FILE_EXTENSIONS.join(',')

export const IMPOR_JENIS_LABEL: Record<ImporJenis, string> = {
  warga: 'Data Warga',
  inventaris: 'Inventaris & Fasilitas',
}

export const IMPOR_JENIS_NOUN: Record<ImporJenis, string> = {
  warga: 'warga',
  inventaris: 'inventaris',
}

export const IMPOR_FIELD_LABEL: Record<string, string> = {
  nama: 'Nama',
  email: 'Email',
  no_hp: 'No HP',
  jenis_kelamin: 'Jenis kelamin',
  asal_daerah: 'Asal daerah',
  status_pelajar: 'Status pelajar',
  kamar_kode: 'Kamar',
  kategori: 'Kategori',
  jumlah: 'Jumlah',
  kondisi: 'Kondisi',
  catatan: 'Catatan',
  file: 'File',
  asrama: 'Asrama',
  jenis: 'Jenis',
}
