import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

export function describePengumumanError(error: unknown, fallback: string): string {
  if (error instanceof ApiError) {
    if (error.status === 409) {
      return error.message || 'Status publikasi pengumuman sudah berubah.'
    }
    if (error.status === 422) {
      if (error.details?.length) return 'Periksa kembali data yang dikirim.'
      if (error.message) return error.message
      return 'Data yang dikirim tidak valid.'
    }
  }
  return describeApiError(error, fallback)
}
