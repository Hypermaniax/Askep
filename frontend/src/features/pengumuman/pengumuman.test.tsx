import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Pengumuman } from './api'
import { PengumumanCard } from './components/PengumumanCard'
import { pengumumanFormSchema, pengumumanToFormValues } from './schemas'

afterEach(cleanup)

const pengumuman: Pengumuman = {
  id: 'p1',
  asrama_id: 'a1',
  asrama_nama: 'Asrama Putra',
  judul: 'Yasinan rutin',
  isi: 'Yasinan akan dilaksanakan malam Jumat.',
  is_published: false,
  published_at: null,
  created_by: 'u1',
  pembuat_nama: 'Pengelola Asrama',
  created_at: '2026-12-29T10:00:00Z',
  updated_at: '2026-12-29T10:00:00Z',
}

describe('schema pengumuman', () => {
  it('memvalidasi judul dan isi wajib serta batas panjang', () => {
    expect(
      pengumumanFormSchema.safeParse({ judul: 'Yasinan', isi: 'Isi pengumuman' }).success,
    ).toBe(true)
    expect(pengumumanFormSchema.safeParse({ judul: '', isi: 'Isi' }).success).toBe(false)
    expect(pengumumanFormSchema.safeParse({ judul: 'Judul', isi: '' }).success).toBe(false)
    expect(pengumumanFormSchema.safeParse({ judul: 'x'.repeat(161), isi: 'Isi' }).success).toBe(
      false,
    )
    expect(pengumumanFormSchema.safeParse({ judul: 'Judul', isi: 'x'.repeat(10001) }).success).toBe(
      false,
    )
    expect(pengumumanToFormValues(pengumuman)).toEqual({
      judul: 'Yasinan rutin',
      isi: 'Yasinan akan dilaksanakan malam Jumat.',
    })
  })
})

describe('PengumumanCard', () => {
  it('menampilkan konten sebagai teks dan aksi sesuai izin', async () => {
    const user = userEvent.setup()
    const onEdit = vi.fn()
    const onTogglePublish = vi.fn()
    const onDelete = vi.fn()
    const { container } = render(
      <PengumumanCard
        item={{ ...pengumuman, isi: '<b>teks</b><script>alert(1)</script>' }}
        canWrite
        onEdit={onEdit}
        onTogglePublish={onTogglePublish}
        onDelete={onDelete}
      />,
    )

    expect(screen.getByRole('heading', { name: 'Yasinan rutin' })).toBeInTheDocument()
    expect(screen.getByText('Draf')).toBeInTheDocument()
    expect(screen.getByText('<b>teks</b><script>alert(1)</script>')).toBeInTheDocument()
    expect(container.querySelector('b')).toBeNull()
    expect(container.querySelector('script')).toBeNull()
    expect(screen.getByText(/Oleh Pengelola Asrama/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Terbitkan pengumuman Yasinan rutin' }))
    expect(onTogglePublish).toHaveBeenCalledWith(expect.objectContaining({ id: 'p1' }))
    await user.click(screen.getByRole('button', { name: 'Ubah pengumuman Yasinan rutin' }))
    expect(onEdit).toHaveBeenCalledWith(expect.objectContaining({ id: 'p1' }))
    await user.click(screen.getByRole('button', { name: 'Hapus pengumuman Yasinan rutin' }))
    expect(onDelete).toHaveBeenCalledWith(expect.objectContaining({ id: 'p1' }))
    cleanup()

    render(
      <PengumumanCard
        item={{
          ...pengumuman,
          is_published: true,
          published_at: '2026-12-30T02:00:00Z',
        }}
        canWrite
        showAsrama
        onEdit={vi.fn()}
        onTogglePublish={vi.fn()}
        onDelete={vi.fn()}
      />,
    )
    expect(screen.getByText('Terbit')).toBeInTheDocument()
    expect(screen.getByText(/Asrama Putra · Oleh/)).toBeInTheDocument()
    expect(
      screen.getByRole('button', { name: 'Jadikan draf pengumuman Yasinan rutin' }),
    ).toBeVisible()
    cleanup()

    render(
      <PengumumanCard
        item={{ ...pengumuman, is_published: true, published_at: '2026-12-30T02:00:00Z' }}
        canWrite={false}
        onEdit={vi.fn()}
        onTogglePublish={vi.fn()}
        onDelete={vi.fn()}
      />,
    )
    expect(screen.getByText('Terbit')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
  })
})
