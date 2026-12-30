import { z } from 'zod'

import type { Pengaduan } from './api'
import { PENGADUAN_FOTO_MAX_BYTES, isPengaduanStatus } from './constants'

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export const pengaduanFilterSchema = z
  .object({
    status: z.string().trim(),
    kategori: z.string().trim().max(60, 'Kategori maksimal 60 karakter.'),
    kamar_id: z.string().trim(),
  })
  .superRefine((values, ctx) => {
    if (values.status && !isPengaduanStatus(values.status)) {
      ctx.addIssue({
        code: 'custom',
        path: ['status'],
        message: 'Status pengaduan tidak valid.',
      })
    }
    if (values.kamar_id && !uuidPattern.test(values.kamar_id)) {
      ctx.addIssue({
        code: 'custom',
        path: ['kamar_id'],
        message: 'ID kamar harus berupa UUID yang valid.',
      })
    }
  })

export type PengaduanFilterValues = z.infer<typeof pengaduanFilterSchema>

const fotoSchema = z.custom<File | null | undefined>(
  (value) => value == null || value instanceof File,
  'File foto tidak valid.',
)

export const pengaduanFormSchema = z
  .object({
    judul: z.string().trim().min(1, 'Judul wajib diisi.').max(160, 'Judul maksimal 160 karakter.'),
    kategori: z
      .string()
      .trim()
      .min(1, 'Kategori wajib diisi.')
      .max(60, 'Kategori maksimal 60 karakter.'),
    deskripsi: z
      .string()
      .trim()
      .min(1, 'Deskripsi wajib diisi.')
      .max(5000, 'Deskripsi maksimal 5000 karakter.'),
    kamar_id: z.string().trim(),
    foto: fotoSchema,
  })
  .superRefine((values, ctx) => {
    if (values.kamar_id && !uuidPattern.test(values.kamar_id)) {
      ctx.addIssue({
        code: 'custom',
        path: ['kamar_id'],
        message: 'ID kamar tidak valid.',
      })
    }
    if (values.foto instanceof File) {
      if (values.foto.type !== 'image/jpeg' && values.foto.type !== 'image/png') {
        ctx.addIssue({
          code: 'custom',
          path: ['foto'],
          message: 'Format foto harus JPG atau PNG.',
        })
      }
      if (values.foto.size === 0) {
        ctx.addIssue({
          code: 'custom',
          path: ['foto'],
          message: 'File foto tidak boleh kosong.',
        })
      }
      if (values.foto.size > PENGADUAN_FOTO_MAX_BYTES) {
        ctx.addIssue({
          code: 'custom',
          path: ['foto'],
          message: 'Ukuran foto maksimal 5 MB.',
        })
      }
    }
  })

export type PengaduanFormValues = z.infer<typeof pengaduanFormSchema>

export const defaultPengaduanValues: PengaduanFormValues = {
  judul: '',
  kategori: '',
  deskripsi: '',
  kamar_id: '',
  foto: null,
}

export function pengaduanToFormValues(item: Pengaduan): PengaduanFormValues {
  return {
    judul: item.judul,
    kategori: item.kategori,
    deskripsi: item.deskripsi,
    kamar_id: item.kamar_id ?? '',
    foto: null,
  }
}

export const pengaduanStatusSchema = z.object({
  status: z.enum(['baru', 'diproses', 'selesai', 'ditolak']),
  tanggapan: z.string().trim().max(5000, 'Tanggapan maksimal 5000 karakter.'),
})

export type PengaduanStatusValues = z.infer<typeof pengaduanStatusSchema>

export function pengaduanToStatusValues(item: Pengaduan): PengaduanStatusValues {
  return {
    status: item.status,
    tanggapan: item.tanggapan ?? '',
  }
}
