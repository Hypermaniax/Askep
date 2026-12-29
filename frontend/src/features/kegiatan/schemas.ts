import { z } from 'zod'

import type { Kegiatan } from './api'
import { ALLOWED_COVER_MIME, MAX_COVER_BYTES } from './constants'

const coverFileSchema = z.custom<File | null | undefined>(
  (value) => value == null || value instanceof File,
  'File cover tidak valid.',
)

export const kegiatanFormSchema = z
  .object({
    nama: z
      .string()
      .trim()
      .min(1, 'Nama kegiatan wajib diisi.')
      .max(120, 'Nama kegiatan maksimal 120 karakter.'),
    deskripsi: z.string().trim().max(5000, 'Deskripsi maksimal 5000 karakter.'),
    tanggal: z
      .string()
      .trim()
      .regex(/^\d{4}-\d{2}-\d{2}$/, 'Tanggal wajib diisi dengan format YYYY-MM-DD.'),
    waktu_mulai: z
      .string()
      .trim()
      .regex(/^\d{2}:\d{2}$/, 'Waktu mulai wajib diisi dengan format HH:MM.'),
    waktu_selesai: z
      .string()
      .trim()
      .regex(/^$|^\d{2}:\d{2}$/, 'Waktu selesai harus berformat HH:MM.'),
    lokasi: z.string().trim().max(160, 'Lokasi maksimal 160 karakter.'),
    tampil_di_publik: z.boolean(),
    cover: coverFileSchema,
  })
  .superRefine((values, ctx) => {
    if (values.waktu_selesai && values.waktu_selesai < values.waktu_mulai) {
      ctx.addIssue({
        code: 'custom',
        path: ['waktu_selesai'],
        message: 'Waktu selesai harus sama atau setelah waktu mulai.',
      })
    }
    if (values.cover instanceof File) {
      if (values.cover.size > MAX_COVER_BYTES) {
        ctx.addIssue({
          code: 'custom',
          path: ['cover'],
          message: 'Ukuran cover maksimal 5 MB.',
        })
      }
      if (!(ALLOWED_COVER_MIME as readonly string[]).includes(values.cover.type)) {
        ctx.addIssue({
          code: 'custom',
          path: ['cover'],
          message: 'Format cover harus JPG, PNG, atau PDF.',
        })
      }
    }
  })

export type KegiatanFormValues = z.infer<typeof kegiatanFormSchema>

export const defaultKegiatanValues: KegiatanFormValues = {
  nama: '',
  deskripsi: '',
  tanggal: '',
  waktu_mulai: '',
  waktu_selesai: '',
  lokasi: '',
  tampil_di_publik: false,
  cover: null,
}

export function kegiatanToFormValues(item: Kegiatan): KegiatanFormValues {
  return {
    nama: item.nama,
    deskripsi: item.deskripsi,
    tanggal: item.tanggal,
    waktu_mulai: item.waktu_mulai.slice(0, 5),
    waktu_selesai: item.waktu_selesai?.slice(0, 5) ?? '',
    lokasi: item.lokasi ?? '',
    tampil_di_publik: item.tampil_di_publik,
    cover: null,
  }
}
