import { ApiError } from '@/lib/api-client'
import { describeApiError } from '@/lib/api-errors'

const noHPPattern = /^\+?[0-9][0-9\s-]*$/

export function isValidNoHP(value: string): boolean {
  const trimmed = value.trim()
  const digits = trimmed.replace(/\D/g, '').length
  return noHPPattern.test(trimmed) && digits >= 8 && digits <= 15
}

export function describeTamuError(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status === 422) {
    if (error.details?.length) return 'Periksa kembali data yang dikirim.'
    if (error.message) return error.message
    return 'Data yang dikirim tidak valid.'
  }
  return describeApiError(error, fallback)
}

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

export function toDateTimeLocalValue(value: Date): string {
  return `${value.getFullYear()}-${pad(value.getMonth() + 1)}-${pad(value.getDate())}T${pad(value.getHours())}:${pad(value.getMinutes())}`
}

export function fromDateTimeLocalValue(value: string): string {
  return new Date(value).toISOString()
}

export function formatWargaOptionLabel(option: {
  nama: string
  kamar_kode: string
  email: string
}): string {
  if (option.kamar_kode) {
    return `${option.nama} — Kamar ${option.kamar_kode}`
  }
  return `${option.nama} — ${option.email}`
}
