import { z } from 'zod'

const emailField = z
  .string()
  .trim()
  .min(1, 'Email wajib diisi.')
  .email('Format email tidak valid.')
  .max(160, 'Email maksimal 160 karakter.')

export const penggunaFilterSchema = z
  .object({
    q: z.string().trim().max(100, 'Pencarian maksimal 100 karakter.'),
    status: z.string().trim(),
    asrama_id: z.string().trim(),
  })
  .superRefine((values, ctx) => {
    if (values.status && values.status !== 'active' && values.status !== 'inactive') {
      ctx.addIssue({
        code: 'custom',
        path: ['status'],
        message: 'Status harus active atau inactive.',
      })
    }
    if (
      values.asrama_id &&
      !/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(values.asrama_id)
    ) {
      ctx.addIssue({
        code: 'custom',
        path: ['asrama_id'],
        message: 'Asrama ID harus berupa UUID yang valid.',
      })
    }
  })

export type PenggunaFilterValues = z.infer<typeof penggunaFilterSchema>

export function emptyPenggunaFilterValues(): PenggunaFilterValues {
  return { q: '', status: '', asrama_id: '' }
}

export const createPenggunaSchema = z.object({
  nama: z.string().trim().min(1, 'Nama wajib diisi.').max(120, 'Nama maksimal 120 karakter.'),
  email: emailField,
  no_hp: z.string().trim().max(30, 'Nomor HP maksimal 30 karakter.'),
  jenis_kelamin: z.enum(['', 'L', 'P']),
  asal_daerah: z.string().trim().max(100, 'Asal daerah maksimal 100 karakter.'),
  status_pelajar: z.enum(['pelajar', 'mahasiswa', 'lainnya']),
})

export type CreatePenggunaValues = z.infer<typeof createPenggunaSchema>

export const defaultCreatePenggunaValues: CreatePenggunaValues = {
  nama: '',
  email: '',
  no_hp: '',
  jenis_kelamin: '',
  asal_daerah: '',
  status_pelajar: 'lainnya',
}
