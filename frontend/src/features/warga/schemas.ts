import { z } from 'zod'

export const tempatKamarSchema = z.object({
  kamar_id: z.string().trim().min(1, 'Kamar tujuan wajib dipilih.'),
})

export type TempatKamarValues = z.infer<typeof tempatKamarSchema>

export const pindahKamarSchema = z.object({
  kamar_tujuan_id: z.string().trim().min(1, 'Kamar tujuan wajib dipilih.'),
  alasan: z
    .string()
    .trim()
    .min(1, 'Alasan perpindahan wajib diisi.')
    .max(1000, 'Alasan perpindahan maksimal 1000 karakter.'),
})

export type PindahKamarValues = z.infer<typeof pindahKamarSchema>
