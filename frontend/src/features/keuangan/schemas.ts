import { z } from 'zod'

import { ALLOWED_BUKTI_MIME, MAX_BUKTI_BYTES } from './constants'

const buktiFileSchema = z.custom<File | null | undefined>(
  (value) => value == null || value instanceof File,
  'File bukti tidak valid.',
)

export const uploadBuktiSchema = z
  .object({
    file: buktiFileSchema,
    catatan: z.string().trim().max(1000, 'Catatan maksimal 1000 karakter.'),
  })
  .superRefine((values, ctx) => {
    if (!(values.file instanceof File)) {
      ctx.addIssue({
        code: 'custom',
        path: ['file'],
        message: 'Bukti pembayaran wajib diunggah.',
      })
      return
    }
    if (values.file.size > MAX_BUKTI_BYTES) {
      ctx.addIssue({
        code: 'custom',
        path: ['file'],
        message: 'Ukuran file maksimal 5 MB.',
      })
    }
    if (!(ALLOWED_BUKTI_MIME as readonly string[]).includes(values.file.type)) {
      ctx.addIssue({
        code: 'custom',
        path: ['file'],
        message: 'Format file harus JPG, PNG, atau PDF.',
      })
    }
  })

export type UploadBuktiValues = z.infer<typeof uploadBuktiSchema>

export const defaultUploadBuktiValues: UploadBuktiValues = {
  file: null,
  catatan: '',
}

export const rejectPembayaranSchema = z.object({
  catatan: z
    .string()
    .trim()
    .min(1, 'Catatan penolakan wajib diisi.')
    .max(1000, 'Catatan penolakan maksimal 1000 karakter.'),
})

export type RejectPembayaranValues = z.infer<typeof rejectPembayaranSchema>
