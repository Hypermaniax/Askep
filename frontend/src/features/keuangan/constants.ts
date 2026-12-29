import type { PembayaranStatus, TagihanStatus } from './api'

export const TAGIHAN_STATUS_LABEL: Record<TagihanStatus, string> = {
  unpaid: 'Belum lunas',
  pending_verification: 'Menunggu verifikasi',
  paid: 'Lunas',
}

export const TAGIHAN_STATUS_BADGE: Record<TagihanStatus, 'warning' | 'secondary' | 'success'> = {
  unpaid: 'warning',
  pending_verification: 'secondary',
  paid: 'success',
}

export const PEMBAYARAN_STATUS_LABEL: Record<PembayaranStatus, string> = {
  pending: 'Menunggu verifikasi',
  verified: 'Diterima',
  rejected: 'Ditolak',
}

export const PEMBAYARAN_STATUS_BADGE: Record<
  PembayaranStatus,
  'warning' | 'success' | 'destructive'
> = {
  pending: 'warning',
  verified: 'success',
  rejected: 'destructive',
}

export const TAGIHAN_FILTER_OPTIONS = [
  { value: '', label: 'Semua status' },
  { value: 'unpaid', label: 'Belum lunas' },
  { value: 'pending_verification', label: 'Menunggu verifikasi' },
  { value: 'paid', label: 'Lunas' },
] as const

export const PEMBAYARAN_FILTER_OPTIONS = [
  { value: 'pending', label: 'Menunggu verifikasi' },
  { value: 'verified', label: 'Diterima' },
  { value: 'rejected', label: 'Ditolak' },
] as const

export const ALLOWED_BUKTI_MIME = ['image/jpeg', 'image/png', 'application/pdf'] as const

export const MAX_BUKTI_BYTES = 5 * 1024 * 1024
