import { z } from 'zod'

import type { Pelanggaran } from './api'
import {
  PELANGGARAN_DESKRIPSI_MAX,
  PELANGGARAN_JENIS_MAX,
  PELANGGARAN_SANKSI_MAX,
  PELANGGARAN_SEARCH_MAX,
} from './constants'

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i
const tanggalPattern = /^\d{4}-\d{2}-\d{2}$/

export function isValidTanggal(value: string): boolean {
  const trimmed = value.trim()
  if (!tanggalPattern.test(trimmed)) return false
  const [year, month, day] = trimmed.split('-').map(Number)
  const date = new Date(Date.UTC(year, month - 1, day))
  return (
    date.getUTCFullYear() === year && date.getUTCMonth() === month - 1 && date.getUTCDate() === day
  )
}

export const pelanggaranFilterSchema = z
  .object({
    q: z
      .string()
      .trim()
      .max(PELANGGARAN_SEARCH_MAX, `Pencarian maksimal ${PELANGGARAN_SEARCH_MAX} karakter.`),
    jenis: z
      .string()
      .trim()
      .max(PELANGGARAN_JENIS_MAX, `Jenis maksimal ${PELANGGARAN_JENIS_MAX} karakter.`),
    user_id: z.string().trim(),
    tanggal_dari: z.string().trim(),
    tanggal_sampai: z.string().trim(),
  })
  .superRefine((values, ctx) => {
    if (values.user_id && !uuidPattern.test(values.user_id)) {
      ctx.addIssue({
        code: 'custom',
        path: ['user_id'],
        message: 'ID warga tidak valid.',
      })
    }
    if (values.tanggal_dari && !isValidTanggal(values.tanggal_dari)) {
      ctx.addIssue({
        code: 'custom',
        path: ['tanggal_dari'],
        message: 'Tanggal awal tidak valid (format YYYY-MM-DD).',
      })
    }
    if (values.tanggal_sampai && !isValidTanggal(values.tanggal_sampai)) {
      ctx.addIssue({
        code: 'custom',
        path: ['tanggal_sampai'],
        message: 'Tanggal akhir tidak valid (format YYYY-MM-DD).',
      })
    }
    if (
      values.tanggal_dari &&
      values.tanggal_sampai &&
      isValidTanggal(values.tanggal_dari) &&
      isValidTanggal(values.tanggal_sampai) &&
      values.tanggal_sampai < values.tanggal_dari
    ) {
      ctx.addIssue({
        code: 'custom',
        path: ['tanggal_sampai'],
        message: 'Tanggal akhir harus >= tanggal awal.',
      })
    }
  })

export type PelanggaranFilterValues = z.infer<typeof pelanggaranFilterSchema>

export const pelanggaranFormSchema = z.object({
  user_id: z
    .string()
    .trim()
    .min(1, 'Warga wajib dipilih.')
    .regex(uuidPattern, 'ID warga tidak valid.'),
  jenis: z
    .string()
    .trim()
    .min(1, 'Jenis pelanggaran wajib diisi.')
    .max(PELANGGARAN_JENIS_MAX, `Jenis pelanggaran maksimal ${PELANGGARAN_JENIS_MAX} karakter.`),
  tanggal: z
    .string()
    .trim()
    .min(1, 'Tanggal wajib diisi.')
    .refine(isValidTanggal, 'Tanggal tidak valid (format YYYY-MM-DD).'),
  deskripsi: z
    .string()
    .trim()
    .min(1, 'Deskripsi wajib diisi.')
    .max(PELANGGARAN_DESKRIPSI_MAX, `Deskripsi maksimal ${PELANGGARAN_DESKRIPSI_MAX} karakter.`),
  sanksi: z
    .string()
    .trim()
    .max(PELANGGARAN_SANKSI_MAX, `Sanksi maksimal ${PELANGGARAN_SANKSI_MAX} karakter.`),
})

export type PelanggaranFormValues = z.infer<typeof pelanggaranFormSchema>

export const defaultPelanggaranValues: PelanggaranFormValues = {
  user_id: '',
  jenis: '',
  tanggal: '',
  deskripsi: '',
  sanksi: '',
}

export function pelanggaranToFormValues(item: Pelanggaran): PelanggaranFormValues {
  return {
    user_id: item.user_id,
    jenis: item.jenis,
    tanggal: item.tanggal.slice(0, 10),
    deskripsi: item.deskripsi,
    sanksi: item.sanksi ?? '',
  }
}
