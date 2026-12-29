import type { PendaftaranStatus } from './api'

export const PENDAFTARAN_STATUS_LABEL: Record<PendaftaranStatus, string> = {
  pending: 'Menunggu persetujuan',
  approved: 'Disetujui',
  rejected: 'Ditolak',
}

export const PENDAFTARAN_STATUS_BADGE: Record<
  PendaftaranStatus,
  'warning' | 'success' | 'destructive'
> = {
  pending: 'warning',
  approved: 'success',
  rejected: 'destructive',
}

export const PENDAFTARAN_FILTER_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'pending', label: 'Menunggu persetujuan' },
  { value: 'approved', label: 'Disetujui' },
  { value: 'rejected', label: 'Ditolak' },
] as const

export const DOKUMEN_LABELS: Record<string, string> = {
  ktp: 'KTP',
  kk: 'Kartu Keluarga (KK)',
  kartu_pelajar: 'Kartu Pelajar/Mahasiswa',
}

export const ALLOWED_DOKUMEN_MIME = ['image/jpeg', 'image/png', 'application/pdf'] as const

export const MAX_DOKUMEN_BYTES = 5 * 1024 * 1024

export const JENIS_ASRAMA_LABEL: Record<string, string> = {
  putra: 'Putra',
  putri: 'Putri',
}

export const STATUS_PELAJAR_LABEL: Record<string, string> = {
  pelajar: 'Pelajar',
  mahasiswa: 'Mahasiswa',
  lainnya: 'Lainnya',
}

export const JENIS_KELAMIN_LABEL: Record<string, string> = {
  L: 'Laki-laki',
  P: 'Perempuan',
}

export function labelDokumen(jenis: string): string {
  return DOKUMEN_LABELS[jenis] ?? jenis
}
