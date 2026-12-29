import { z } from 'zod'

import type { Tamu } from './api'
import { isValidNoHP, toDateTimeLocalValue } from './utils'

const localDateTimePattern = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}$/

export const tamuFormSchema = z.object({
  nama: z
    .string()
    .trim()
    .min(1, 'Nama tamu wajib diisi.')
    .max(120, 'Nama tamu maksimal 120 karakter.'),
  no_hp: z
    .string()
    .trim()
    .min(1, 'Nomor HP wajib diisi.')
    .max(30, 'Nomor HP maksimal 30 karakter.')
    .refine(isValidNoHP, 'Format nomor HP tidak valid.'),
  asal: z.string().trim().min(1, 'Asal wajib diisi.').max(120, 'Asal maksimal 120 karakter.'),
  tujuan: z
    .string()
    .trim()
    .min(1, 'Tujuan wajib diisi.')
    .max(2000, 'Tujuan maksimal 2000 karakter.'),
  warga_id: z.string(),
  catatan: z.string().trim().max(2000, 'Catatan maksimal 2000 karakter.'),
})

export type TamuFormValues = z.infer<typeof tamuFormSchema>

export const defaultTamuValues: TamuFormValues = {
  nama: '',
  no_hp: '',
  asal: '',
  tujuan: '',
  warga_id: '',
  catatan: '',
}

export function tamuCheckoutSchema(waktuMasuk: string) {
  return z
    .object({
      waktu_keluar: z
        .string()
        .trim()
        .min(1, 'Waktu keluar wajib diisi.')
        .regex(localDateTimePattern, 'Waktu keluar tidak valid.')
        .refine((value) => !Number.isNaN(new Date(value).getTime()), 'Waktu keluar tidak valid.'),
      catatan: z.string().trim().max(2000, 'Catatan maksimal 2000 karakter.'),
    })
    .superRefine((values, ctx) => {
      const keluar = new Date(values.waktu_keluar)
      const masuk = new Date(waktuMasuk)
      if (
        !Number.isNaN(keluar.getTime()) &&
        !Number.isNaN(masuk.getTime()) &&
        keluar.getTime() < masuk.getTime()
      ) {
        ctx.addIssue({
          code: 'custom',
          path: ['waktu_keluar'],
          message: 'Waktu keluar tidak boleh sebelum waktu masuk.',
        })
      }
    })
}

export type TamuCheckoutValues = z.infer<ReturnType<typeof tamuCheckoutSchema>>

export function tamuToCheckoutValues(tamu: Tamu, now: Date = new Date()): TamuCheckoutValues {
  const masuk = new Date(tamu.waktu_masuk)
  const keluar = tamu.waktu_keluar ? new Date(tamu.waktu_keluar) : null
  let initial = keluar ?? now
  if (!keluar && !Number.isNaN(masuk.getTime()) && initial.getTime() < masuk.getTime()) {
    initial = masuk
  }
  return {
    waktu_keluar: toDateTimeLocalValue(initial),
    catatan: tamu.catatan,
  }
}
