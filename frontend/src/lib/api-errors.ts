import { ApiError } from './api-client'

export function describeApiError(error: unknown, fallback: string): string {
  if (!(error instanceof ApiError)) {
    return fallback
  }
  if (error.status === 403) {
    return 'Anda tidak memiliki izin untuk melakukan aksi ini di asrama aktif.'
  }
  if (error.status === 404) {
    return error.message || 'Data tidak ditemukan.'
  }
  if (error.status === 409) {
    return error.message || 'Data bertentangan dengan data lain.'
  }
  if (error.status === 422) {
    return 'Periksa kembali data yang dikirim.'
  }
  if (error.status >= 500) {
    return fallback
  }
  return error.message || fallback
}
