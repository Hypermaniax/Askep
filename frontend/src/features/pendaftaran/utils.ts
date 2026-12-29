import { ApiError } from '@/lib/api-client'

import { formatUkuranBerkas } from '@/lib/format'

import type { DokumenUpload } from './api'

export function extractFieldErrors(error: unknown): Record<string, string> {
  if (!(error instanceof ApiError) || error.status !== 422 || !error.details?.length) {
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

export { formatUkuranBerkas }

export function collectDokumenUploads(
  dokumen: Record<string, File | null | undefined>,
  required: readonly string[],
): DokumenUpload[] {
  const uploads: DokumenUpload[] = []
  for (const jenis of required) {
    const file = dokumen[jenis]
    if (file instanceof File) {
      uploads.push({ jenis, file })
    }
  }
  return uploads
}
