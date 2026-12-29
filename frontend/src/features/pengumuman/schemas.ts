import { z } from 'zod'

import type { Pengumuman } from './api'

export const pengumumanFormSchema = z.object({
  judul: z.string().trim().min(1, 'Judul wajib diisi.').max(160, 'Judul maksimal 160 karakter.'),
  isi: z
    .string()
    .trim()
    .min(1, 'Isi pengumuman wajib diisi.')
    .max(10000, 'Isi pengumuman maksimal 10000 karakter.'),
})

export type PengumumanFormValues = z.infer<typeof pengumumanFormSchema>

export const defaultPengumumanValues: PengumumanFormValues = {
  judul: '',
  isi: '',
}

export function pengumumanToFormValues(item: Pengumuman): PengumumanFormValues {
  return {
    judul: item.judul,
    isi: item.isi,
  }
}
