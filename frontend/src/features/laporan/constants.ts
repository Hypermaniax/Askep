import type { LaporanFormat, LaporanJenis } from './api'

export const DEFAULT_LAPORAN_JENIS: LaporanJenis = 'penghuni'

export const LAPORAN_OPTIONS: ReadonlyArray<{
  value: LaporanJenis
  label: string
  description: string
}> = [
  {
    value: 'penghuni',
    label: 'Penghuni',
    description: 'Daftar penghuni, kamar, dan status keanggotaan.',
  },
  {
    value: 'keuangan',
    label: 'Keuangan',
    description: 'Rekap tagihan, pembayaran, dan status verifikasi.',
  },
  {
    value: 'inventaris',
    label: 'Inventaris',
    description: 'Barang inventaris per kamar/fasilitas dan kondisinya.',
  },
  {
    value: 'absensi',
    label: 'Absensi Kegiatan',
    description: 'Rekap kehadiran dan daftar hadir kegiatan.',
  },
  {
    value: 'tamu',
    label: 'Tamu',
    description: 'Daftar kunjungan tamu per rentang tanggal.',
  },
]

export const LAPORAN_FILTER_FIELDS = {
  penghuni: ['periode', 'status'],
  keuangan: ['periode'],
  inventaris: ['kondisi'],
  absensi: ['tanggal_dari', 'tanggal_sampai'],
  tamu: ['tanggal_dari', 'tanggal_sampai'],
} as const satisfies Record<LaporanJenis, readonly LaporanFilterField[]>

export type LaporanFilterField =
  'periode' | 'status' | 'tanggal_dari' | 'tanggal_sampai' | 'kondisi'

export const LAPORAN_FILTER_FIELD_LIST: readonly LaporanFilterField[] = [
  'periode',
  'status',
  'tanggal_dari',
  'tanggal_sampai',
  'kondisi',
]

export const STATUS_PENGHUNI_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'active', label: 'Aktif' },
  { value: 'moved_out', label: 'Pindah keluar' },
] as const

export const KONDISI_INVENTARIS_OPTIONS = [
  { value: '', label: 'Semua kondisi' },
  { value: 'baik', label: 'Baik' },
  { value: 'rusak_ringan', label: 'Rusak ringan' },
  { value: 'rusak_berat', label: 'Rusak berat' },
] as const

export const LAPORAN_FORMAT_OPTIONS: ReadonlyArray<{
  value: LaporanFormat
  label: string
  description: string
}> = [
  { value: 'xlsx', label: 'Excel (.xlsx)', description: 'Rekap dan tabel per sheet.' },
  { value: 'csv', label: 'CSV (.csv)', description: 'Teks tabel untuk diolah kembali.' },
  { value: 'pdf', label: 'PDF (.pdf)', description: 'Dokumen siap cetak.' },
]

export const STATUS_PENGHUNI_LABEL: Record<string, string> = {
  active: 'Aktif',
  moved_out: 'Pindah keluar',
}

export const STATUS_TAGIHAN_LABEL: Record<string, string> = {
  unpaid: 'Belum lunas',
  pending_verification: 'Menunggu verifikasi',
  paid: 'Lunas',
}

export const STATUS_PEMBAYARAN_LABEL: Record<string, string> = {
  pending: 'Menunggu verifikasi',
  verified: 'Diterima',
  rejected: 'Ditolak',
}

export const KONDISI_LABEL: Record<string, string> = {
  baik: 'Baik',
  rusak_ringan: 'Rusak ringan',
  rusak_berat: 'Rusak berat',
}

export const STATUS_ABSENSI_LABEL: Record<string, string> = {
  hadir: 'Hadir',
  izin: 'Izin',
  sakit: 'Sakit',
  alpa: 'Alpa',
}

export const JENIS_KELAMIN_LABEL: Record<string, string> = {
  L: 'Laki-laki',
  P: 'Perempuan',
}

export const STATUS_PELAJAR_LABEL: Record<string, string> = {
  mahasiswa: 'Mahasiswa',
  pelajar: 'Pelajar',
  lainnya: 'Lainnya',
}
