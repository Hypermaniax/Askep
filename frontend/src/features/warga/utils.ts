import { ApiError, type ApiErrorDetail } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

export function extractWargaFieldErrors(error: unknown): Record<string, string> {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details) {
    return {}
  }
  const result: Record<string, string> = {}
  for (const detail of error.details as ApiErrorDetail[]) {
    result[detail.field] = detail.message
  }
  return result
}

const GENERIC_CONFLICT = 'Status kamar atau penghuni tidak mengizinkan aksi ini.'
const GENERIC_VALIDATION = 'Data kamar atau penghuni tidak valid.'

export function describeWargaError(
  error: unknown,
  fallback: string,
  action: 'check-in' | 'pindah' | 'check-out',
): string {
  if (error instanceof ApiError) {
    if (error.status === 409) {
      if (error.message && error.message !== GENERIC_CONFLICT) return error.message
      if (action === 'check-in') {
        return 'Kamar tujuan tidak dapat ditempati. Kemungkinan kamar sudah penuh atau warga sudah menempati kamar.'
      }
      if (action === 'pindah') {
        return 'Kamar tujuan tidak dapat dipilih. Kemungkinan kamar sudah penuh atau warga tidak aktif.'
      }
      return 'Warga tidak dapat di-check-out karena status penghuni tidak aktif.'
    }
    if (error.status === 422) {
      if (error.message && error.message !== GENERIC_VALIDATION) return error.message
      if (action === 'pindah') {
        return 'Kamar tujuan atau alasan perpindahan tidak valid.'
      }
      return 'Data kamar atau penghuni tidak valid.'
    }
  }
  return describeApiError(error, fallback)
}
