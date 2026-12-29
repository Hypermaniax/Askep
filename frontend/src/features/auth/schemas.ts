import { z } from 'zod'

const emailField = z
  .string()
  .trim()
  .min(1, 'Email wajib diisi.')
  .email('Format email tidak valid.')
  .max(160, 'Email maksimal 160 karakter.')

export const loginSchema = z.object({
  email: emailField,
  password: z.string().min(1, 'Password wajib diisi.').max(128, 'Password maksimal 128 karakter.'),
})

export type LoginValues = z.infer<typeof loginSchema>

export const registerSchema = z.object({
  nama: z.string().trim().min(1, 'Nama wajib diisi.').max(120, 'Nama maksimal 120 karakter.'),
  email: emailField,
  password: z
    .string()
    .min(8, 'Password minimal 8 karakter.')
    .max(128, 'Password maksimal 128 karakter.'),
  no_hp: z.string().trim().max(30, 'Nomor HP maksimal 30 karakter.'),
  jenis_kelamin: z.enum(['', 'L', 'P']),
  asal_daerah: z.string().trim().max(100, 'Asal daerah maksimal 100 karakter.'),
  status_pelajar: z.enum(['', 'pelajar', 'mahasiswa', 'lainnya']),
})

export type RegisterValues = z.infer<typeof registerSchema>

export const profileSchema = z.object({
  nama: z.string().trim().min(1, 'Nama wajib diisi.').max(120, 'Nama maksimal 120 karakter.'),
  no_hp: z.string().trim().max(30, 'Nomor HP maksimal 30 karakter.'),
  jenis_kelamin: z.enum(['', 'L', 'P']),
  asal_daerah: z.string().trim().max(100, 'Asal daerah maksimal 100 karakter.'),
  status_pelajar: z.enum(['', 'pelajar', 'mahasiswa', 'lainnya']),
})

export type ProfileValues = z.infer<typeof profileSchema>

export const changePasswordSchema = z
  .object({
    current_password: z
      .string()
      .min(1, 'Password saat ini wajib diisi.')
      .max(128, 'Password maksimal 128 karakter.'),
    new_password: z
      .string()
      .min(8, 'Password baru minimal 8 karakter.')
      .max(128, 'Password baru maksimal 128 karakter.'),
    confirm_password: z.string().min(1, 'Konfirmasi password baru wajib diisi.'),
  })
  .refine((values) => values.new_password === values.confirm_password, {
    path: ['confirm_password'],
    message: 'Konfirmasi password baru tidak sama.',
  })
  .refine((values) => values.new_password !== values.current_password, {
    path: ['new_password'],
    message: 'Password baru harus berbeda dari password saat ini.',
  })

export type ChangePasswordValues = z.infer<typeof changePasswordSchema>
