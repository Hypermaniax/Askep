import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { describe, expect, it } from 'vitest'

import type { MeMenuItem } from '@/features/auth/api'

import { InternalSidebarNav } from './InternalSidebarNav'

const menus: MeMenuItem[] = [
  {
    id: 'dashboard',
    kode: 'dashboard',
    label: 'Dashboard',
    path: '/dashboard',
    ikon: null,
    urutan: 1,
  },
  {
    id: 'grup-layanan',
    kode: 'grup.layanan_kegiatan',
    label: 'Layanan & Kegiatan',
    path: null,
    ikon: null,
    urutan: 2,
    children: [
      {
        id: 'berita',
        kode: 'berita',
        label: 'Berita',
        path: '/manage/news',
        ikon: null,
        urutan: 2,
      },
    ],
  },
  {
    id: 'grup-kosong',
    kode: 'grup.kosong',
    label: 'Grup Kosong',
    path: null,
    ikon: null,
    urutan: 3,
    children: [],
  },
  {
    id: 'profil',
    kode: 'profil',
    label: 'Profil',
    path: '/profile',
    ikon: null,
    urutan: 4,
  },
]

describe('InternalSidebarNav', () => {
  it('menutup grup nonaktif, membuka grup yang memuat route aktif, dan menyembunyikan grup kosong', () => {
    const { unmount } = render(
      <MemoryRouter initialEntries={['/dashboard']}>
        <InternalSidebarNav menus={menus} />
      </MemoryRouter>,
    )

    const group = screen.getByText('Layanan & Kegiatan').closest('details')
    expect(group).not.toHaveAttribute('open')
    expect(screen.queryByText('Grup Kosong')).not.toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Dashboard' })).toHaveAttribute('aria-current', 'page')
    expect(screen.getByRole('link', { name: 'Berita' })).toHaveAttribute('href', '/manage/news')
    unmount()

    render(
      <MemoryRouter initialEntries={['/manage/news']}>
        <InternalSidebarNav menus={menus} />
      </MemoryRouter>,
    )

    expect(screen.getByText('Layanan & Kegiatan').closest('details')).toHaveAttribute('open')
    expect(screen.getByRole('link', { name: 'Berita' })).toHaveAttribute('aria-current', 'page')
  })
})
