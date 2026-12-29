import { z } from 'zod'

import { ALLOWED_DOKUMEN_MIME, MAX_DOKUMEN_BYTES, labelDokumen } from './constants'

const dokumenFileSchema = z.custom<File | null | undefined>(
  (value) => value == null || value instanceof File,
  'File dokumen tidak valid.',
)

export const pendaftaranFormSchema = z
  .object({
    asrama_id: z.string().trim().min(1, 'Asrama tujuan wajib dipilih.'),
    alamat: z.string().trim().max(1000, 'Alamat maksimal 1000 karakter.'),
    catatan: z.string().trim().max(1000, 'Catatan maksimal 1000 karakter.'),
    dokumen: z.record(z.string(), dokumenFileSchema),
  })
  .superRefine((values, ctx) => {
    for (const [jenis, file] of Object.entries(values.dokumen)) {
      if (!file) continue
      if (file.size > MAX_DOKUMEN_BYTES) {
        ctx.addIssue({
          code: 'custom',
          path: ['dokumen', jenis],
          message: 'Ukuran file maksimal 5 MB.',
        })
      }
      if (!(ALLOWED_DOKUMEN_MIME as readonly string[]).includes(file.type)) {
        ctx.addIssue({
          code: 'custom',
          path: ['dokumen', jenis],
          message: `Format ${labelDokumen(jenis)} harus JPG, PNG, atau PDF.`,
        })
      }
    }
  })

export type PendaftaranFormValues = z.infer<typeof pendaftaranFormSchema>

export const defaultPendaftaranValues: PendaftaranFormValues = {
  asrama_id: '',
  alamat: '',
  catatan: '',
  dokumen: {},
}

export const changeAsramaSchema = z.object({
  asrama_id: z.string().trim().min(1, 'Asrama tujuan wajib dipilih.'),
})

export type ChangeAsramaValues = z.infer<typeof changeAsramaSchema>

export const rejectPendaftaranSchema = z.object({
  alasan_penolakan: z
    .string()
    .trim()
    .min(1, 'Alasan penolakan wajib diisi.')
    .max(1000, 'Alasan penolakan maksimal 1000 karakter.'),
})

export type RejectPendaftaranValues = z.infer<typeof rejectPendaftaranSchema>
