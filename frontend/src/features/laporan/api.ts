import { apiClient } from '@/lib/api-client'

export const LAPORAN_JENIS = ['penghuni', 'keuangan', 'inventaris', 'absensi', 'tamu'] as const

export type LaporanJenis = (typeof LAPORAN_JENIS)[number]
export type LaporanLingkup = 'asrama' | 'semua_asrama'
export type LaporanFormat = 'xlsx' | 'csv' | 'pdf'

export type LaporanFilterParams = {
  periode?: string
  status?: string
  tanggal_dari?: string
  tanggal_sampai?: string
  kondisi?: string
}

export type LaporanFilterResponse = LaporanFilterParams & {
  kegiatan_id?: string
}

export type LaporanAsrama = {
  id: string
  nama: string
}

type LaporanBase = {
  jenis: LaporanJenis
  lingkup: LaporanLingkup
  asrama?: LaporanAsrama
  filter: LaporanFilterResponse
  dibuat_pada: string
}

export type PenghuniRow = {
  user_id: string
  nama: string
  email: string
  no_hp: string
  asal_daerah: string
  jenis_kelamin: string
  status_pelajar: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  status: string
  check_in_at: string
  check_out_at: string | null
}

export type PenghuniReport = LaporanBase & {
  jenis: 'penghuni'
  ringkasan: {
    total: number
    aktif: number
    moved_out: number
  }
  daftar: PenghuniRow[]
}

export type StatusVerifikasi = {
  status: string
  jumlah: number
  nominal: number
}

export type KeuanganTagihanRow = {
  tagihan_id: string
  asrama_id: string
  asrama_nama: string
  penghuni_id: string
  nama_penghuni: string
  kamar_kode: string
  periode: string
  nominal: number
  jatuh_tempo: string
  status: string
}

export type KeuanganPembayaranRow = {
  pembayaran_id: string
  tagihan_id: string
  asrama_id: string
  asrama_nama: string
  nama_penghuni: string
  periode: string
  nominal: number
  status: string
  catatan_verifikasi: string
  dibuat_pada: string
  diverifikasi_pada: string | null
}

export type KeuanganReport = LaporanBase & {
  jenis: 'keuangan'
  ringkasan: {
    total_tagihan: number
    total_terbayar: number
    total_belum_lunas: number
    jumlah_tagihan: number
    jumlah_tagihan_lunas: number
    jumlah_tagihan_belum_lunas: number
    status_verifikasi: StatusVerifikasi[]
  }
  daftar_tagihan: KeuanganTagihanRow[]
  daftar_pembayaran: KeuanganPembayaranRow[]
}

export type InventarisRow = {
  id: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  lokasi: string
  nama: string
  kategori: string
  jumlah: number
  kondisi: string
  catatan: string
}

export type InventarisReport = LaporanBase & {
  jenis: 'inventaris'
  ringkasan: {
    total_item: number
    baik: number
    rusak_ringan: number
    rusak_berat: number
    jumlah_baris: number
  }
  daftar: InventarisRow[]
}

export type AbsensiRekapRow = {
  kegiatan_id: string
  kegiatan_nama: string
  asrama_id: string
  asrama_nama: string
  tanggal: string
  waktu_mulai: string
  hadir: number
  izin: number
  sakit: number
  alpa: number
  total: number
}

export type AbsensiHadirRow = {
  kegiatan_id: string
  kegiatan_nama: string
  asrama_id: string
  asrama_nama: string
  tanggal: string
  user_id: string
  nama: string
  status: string
  dicatat_at: string
}

export type AbsensiReport = LaporanBase & {
  jenis: 'absensi'
  ringkasan: {
    jumlah_kegiatan: number
    total_hadir: number
    total_izin: number
    total_sakit: number
    total_alpa: number
    total_absensi: number
  }
  rekap: AbsensiRekapRow[]
  daftar_hadir: AbsensiHadirRow[]
}

export type TamuRow = {
  id: string
  asrama_id: string
  asrama_nama: string
  nama: string
  no_hp: string
  asal: string
  tujuan: string
  warga_dituju: string
  waktu_masuk: string
  waktu_keluar: string | null
  catatan: string
}

export type TamuReport = LaporanBase & {
  jenis: 'tamu'
  ringkasan: {
    total_tamu: number
    masih_di_dalam: number
    sudah_keluar: number
  }
  daftar: TamuRow[]
}

export type LaporanReport =
  PenghuniReport | KeuanganReport | InventarisReport | AbsensiReport | TamuReport

const FILTER_QUERY_KEYS = [
  'periode',
  'status',
  'tanggal_dari',
  'tanggal_sampai',
  'kondisi',
] as const

export function buildLaporanQuery(params: LaporanFilterParams): string {
  const search = new URLSearchParams()
  for (const key of FILTER_QUERY_KEYS) {
    const value = params[key]?.trim()
    if (value) search.set(key, value)
  }
  const query = search.toString()
  return query ? `?${query}` : ''
}

export async function getLaporan(
  jenis: LaporanJenis,
  filter: LaporanFilterParams = {},
): Promise<LaporanReport> {
  const response = await apiClient.get<{ data: LaporanReport }>(
    `/laporan/${jenis}${buildLaporanQuery(filter)}`,
  )
  return response.data
}

export async function exportLaporan(
  jenis: LaporanJenis,
  format: LaporanFormat,
  filter: LaporanFilterParams = {},
): Promise<Blob> {
  const query = buildLaporanQuery({ ...filter })
  const separator = query ? '&' : '?'
  return apiClient.download(`/laporan/${jenis}/export${query}${separator}format=${format}`)
}
