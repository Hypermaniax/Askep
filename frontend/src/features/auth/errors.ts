import type { FieldValues, Path, UseFormSetError } from 'react-hook-form'

import { ApiError } from '@/lib/api-client'

export function applyApiFieldErrors<T extends FieldValues>(
  error: unknown,
  setError: UseFormSetError<T>,
  fields: readonly string[],
): boolean {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
    return false
  }
  let applied = false
  for (const detail of error.details) {
    if (fields.includes(detail.field)) {
      setError(detail.field as Path<T>, { type: 'server', message: detail.message })
      applied = true
    }
  }
  return applied
}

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
