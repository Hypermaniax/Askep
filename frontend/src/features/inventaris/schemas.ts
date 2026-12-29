import { z } from 'zod'

import type { Inventaris } from './api'

export const inventarisFormSchema = z
  .object({
    lokasi: z.enum(['umum', 'kamar']),
    kamar_id: z.string().trim(),
    nama: z
      .string()
      .trim()
      .min(1, 'Nama barang wajib diisi.')
      .max(120, 'Nama barang maksimal 120 karakter.'),
    kategori: z
      .string()
      .trim()
      .min(1, 'Kategori wajib diisi.')
      .max(80, 'Kategori maksimal 80 karakter.'),
    jumlah: z
      .number({ error: 'Jumlah wajib berupa angka.' })
      .int('Jumlah harus bilangan bulat.')
      .min(1, 'Jumlah minimal 1.'),
    kondisi: z.enum(['baik', 'rusak_ringan', 'rusak_berat']),
    catatan: z.string().trim().max(2000, 'Catatan maksimal 2000 karakter.'),
  })
  .superRefine((values, ctx) => {
    if (values.lokasi === 'kamar' && !values.kamar_id) {
      ctx.addIssue({
        code: 'custom',
        path: ['kamar_id'],
        message: 'Kamar wajib dipilih untuk inventaris per kamar.',
      })
    }
  })

export type InventarisFormValues = z.infer<typeof inventarisFormSchema>

export const defaultInventarisValues: InventarisFormValues = {
  lokasi: 'umum',
  kamar_id: '',
  nama: '',
  kategori: '',
  jumlah: 1,
  kondisi: 'baik',
  catatan: '',
}

export function inventarisToFormValues(item: Inventaris): InventarisFormValues {
  return {
    lokasi: item.kamar_id ? 'kamar' : 'umum',
    kamar_id: item.kamar_id ?? '',
    nama: item.nama,
    kategori: item.kategori,
    jumlah: item.jumlah,
    kondisi: item.kondisi,
    catatan: item.catatan,
  }
}
