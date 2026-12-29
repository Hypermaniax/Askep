import { ApiError } from '@/lib/api-client'

export { applyApiFieldErrors } from '@/lib/form-errors'

export function getApiErrorMessage(
  error: unknown,
  fallback: string,
  unauthorizedMessage = 'Sesi tidak valid atau telah berakhir.',
): string | null {
  if (!error) return null
  if (error instanceof ApiError) {
    if (error.status === 401) return unauthorizedMessage
    if (error.status === 409) return 'Email sudah terdaftar. Gunakan email lain.'
    if (error.status === 422) return null
    if (error.status === 429) return error.message
    if (error.status >= 500) return fallback
    return error.message || fallback
  }
  return fallback
}
