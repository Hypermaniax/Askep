import { z } from 'zod'

import { IMPOR_FILE_EXTENSIONS, MAX_IMPOR_FILE_BYTES } from './constants'

function fileExtension(name: string): string {
  const dotIndex = name.lastIndexOf('.')
  return dotIndex >= 0 ? name.slice(dotIndex).toLowerCase() : ''
}

export const importFileSchema = z.object({
  file: z
    .custom<File>((value) => typeof File !== 'undefined' && value instanceof File, {
      message: 'File wajib dipilih.',
    })
    .superRefine((file, ctx) => {
      if (!(IMPOR_FILE_EXTENSIONS as readonly string[]).includes(fileExtension(file.name))) {
        ctx.addIssue({
          code: 'custom',
          message: 'Format file harus .xlsx atau .csv.',
        })
        return
      }
      if (file.size === 0) {
        ctx.addIssue({ code: 'custom', message: 'File kosong tidak dapat diimpor.' })
        return
      }
      if (file.size > MAX_IMPOR_FILE_BYTES) {
        ctx.addIssue({ code: 'custom', message: 'Ukuran file maksimal 5 MB.' })
      }
    }),
})

export type ImportFileValues = z.infer<typeof importFileSchema>

export function getImportFileError(file: File | null): string | null {
  if (!file) return 'File wajib dipilih.'
  const result = importFileSchema.safeParse({ file })
  return result.success ? null : (result.error.issues[0]?.message ?? 'File tidak valid.')
}
