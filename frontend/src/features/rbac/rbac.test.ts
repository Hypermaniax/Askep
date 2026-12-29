import { describe, expect, it } from 'vitest'

import type { MenuItem } from './api'
import { memberFormSchema, roleFormSchema } from './schemas'
import { buildMenuRows } from './utils'

describe('schema role & anggota', () => {
  it('memvalidasi slug role dan UUID anggota', () => {
    expect(
      roleFormSchema.safeParse({ nama: 'Pengelola', slug: 'pengelola', deskripsi: '' }).success,
    ).toBe(true)
    expect(
      roleFormSchema.safeParse({ nama: 'Pengelola', slug: 'Pengelola Baru', deskripsi: '' })
        .success,
    ).toBe(false)
    expect(
      memberFormSchema.safeParse({ user_id: '11111111-1111-1111-1111-111111111111' }).success,
    ).toBe(true)
    expect(memberFormSchema.safeParse({ user_id: 'bukan-uuid' }).success).toBe(false)
  })
})

describe('buildMenuRows', () => {
  it('menyusun grup, menu daun, dan root leaf sesuai urutan', () => {
    const menus: MenuItem[] = [
      {
        id: 'g1',
        parent_id: null,
        kode: 'grup.layanan',
        label: 'Layanan',
        path: null,
        ikon: null,
        urutan: 2,
        is_active: true,
      },
      {
        id: 'm1',
        parent_id: 'g1',
        kode: 'berita',
        label: 'Berita',
        path: '/manage/news',
        ikon: null,
        urutan: 2,
        is_active: true,
      },
      {
        id: 'd1',
        parent_id: null,
        kode: 'dashboard',
        label: 'Dashboard',
        path: '/dashboard',
        ikon: null,
        urutan: 1,
        is_active: true,
      },
    ]

    expect(buildMenuRows(menus).map((row) => [row.kind, row.label, row.groupLabel])).toEqual([
      ['leaf', 'Dashboard', 'Umum'],
      ['group', 'Layanan', 'Layanan'],
      ['leaf', 'Berita', 'Layanan'],
    ])
  })
})
