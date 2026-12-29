import { z } from 'zod'

import type { Role } from './api'

export const roleFormSchema = z.object({
  nama: z.string().trim().min(1, 'Nama role wajib diisi.').max(80, 'Nama maksimal 80 karakter.'),
  slug: z
    .string()
    .trim()
    .min(2, 'Slug minimal 2 karakter.')
    .max(80, 'Slug maksimal 80 karakter.')
    .regex(/^[a-z0-9_]+$/, 'Slug hanya boleh berisi huruf kecil, angka, dan garis bawah.'),
  deskripsi: z.string().trim().max(1000, 'Deskripsi maksimal 1000 karakter.'),
})

export type RoleFormValues = z.infer<typeof roleFormSchema>

export const defaultRoleValues: RoleFormValues = {
  nama: '',
  slug: '',
  deskripsi: '',
}

export function roleToFormValues(role: Role): RoleFormValues {
  return { nama: role.nama, slug: role.slug, deskripsi: role.deskripsi }
}

const uuidPattern = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i

export const memberFormSchema = z.object({
  user_id: z
    .string()
    .trim()
    .min(1, 'ID pengguna wajib diisi.')
    .regex(uuidPattern, 'ID pengguna harus berupa UUID yang valid.'),
})

export type MemberFormValues = z.infer<typeof memberFormSchema>
