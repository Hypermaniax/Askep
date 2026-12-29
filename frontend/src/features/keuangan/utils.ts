import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

export function extractKeuanganFieldErrors(error: unknown): Record<string, string> {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details) {
    return {}
  }
  const result: Record<string, string> = {}
  for (const detail of error.details) {
    if (!(detail.field in result)) {
      result[detail.field] = detail.message
    }
  }
  return result
}

const GENERIC_CONFLICT = 'Status pembayaran atau tagihan tidak mengizinkan aksi ini.'

export function describeKeuanganError(
  error: unknown,
  fallback: string,
  action: 'upload' | 'verify' | 'reject',
): string {
  if (error instanceof ApiError) {
    if (error.status === 409) {
      if (error.message && error.message !== GENERIC_CONFLICT) return error.message
      if (action === 'upload') {
        return 'Tagihan belum dapat dibayar. Kemungkinan sudah lunas atau masih ada bukti yang menunggu verifikasi.'
      }
      return 'Pembayaran tidak dapat diproses karena statusnya sudah berubah.'
    }
    if (error.status === 422) {
      if (!error.details?.length && error.message) return error.message
      if (action === 'upload') return 'Periksa format atau ukuran bukti pembayaran.'
      if (action === 'reject') return 'Catatan penolakan tidak valid.'
      return 'Data pembayaran tidak valid.'
    }
  }
  return describeApiError(error, fallback)
}
