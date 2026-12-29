import { z } from 'zod'

import type { Kamar } from './api'

export const kamarFormSchema = z.object({
  kode: z
    .string()
    .trim()
    .min(1, 'Kode kamar wajib diisi.')
    .max(40, 'Kode kamar maksimal 40 karakter.'),
  kapasitas: z
    .number({ error: 'Kapasitas wajib berupa angka.' })
    .int('Kapasitas harus bilangan bulat.')
    .min(1, 'Kapasitas minimal 1.')
    .max(100, 'Kapasitas maksimal 100.'),
  keterangan: z.string().trim().max(1000, 'Keterangan maksimal 1000 karakter.'),
  is_active: z.boolean(),
})

export type KamarFormValues = z.infer<typeof kamarFormSchema>

export const defaultKamarValues: KamarFormValues = {
  kode: '',
  kapasitas: 1,
  keterangan: '',
  is_active: true,
}

export function kamarToFormValues(item: Kamar): KamarFormValues {
  return {
    kode: item.kode,
    kapasitas: item.kapasitas,
    keterangan: item.keterangan,
    is_active: item.is_active,
  }
}
