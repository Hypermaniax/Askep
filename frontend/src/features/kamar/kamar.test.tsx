import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { formatKapasitasKamar, isKamarPenuh, kamarSisa } from '@/lib/kamar'

import type { Kamar } from './api'
import { KamarTable } from './components/KamarTable'
import { kamarFormSchema, kamarToFormValues } from './schemas'

afterEach(cleanup)

const kamar: Kamar = {
  id: 'k1',
  asrama_id: 'a1',
  kode: 'A1',
  kapasitas: 2,
  keterangan: 'Dekat pintu',
  is_active: true,
  jumlah_penghuni: 1,
  created_at: '2026-12-29T10:00:00Z',
  updated_at: '2026-12-29T10:00:00Z',
}

describe('schema & util kamar', () => {
  it('memvalidasi form kamar', () => {
    expect(
      kamarFormSchema.safeParse({
        kode: 'A1',
        kapasitas: 2,
        keterangan: '',
        is_active: true,
      }).success,
    ).toBe(true)
    expect(
      kamarFormSchema.safeParse({
        kode: '  ',
        kapasitas: 0,
        keterangan: '',
        is_active: true,
      }).success,
    ).toBe(false)
    expect(
      kamarFormSchema.safeParse({
        kode: 'A1',
        kapasitas: 101,
        keterangan: '',
        is_active: true,
      }).success,
    ).toBe(false)
    expect(kamarToFormValues(kamar)).toMatchObject({ kode: 'A1', kapasitas: 2 })
  })

  it('menghitung kapasitas tersisa', () => {
    expect(kamarSisa(kamar)).toBe(1)
    expect(isKamarPenuh(kamar)).toBe(false)
    expect(formatKapasitasKamar(kamar)).toBe('1 / 2 terisi')
    expect(kamarSisa({ kapasitas: 2, jumlah_penghuni: 3 })).toBe(0)
    expect(isKamarPenuh({ kapasitas: 2, jumlah_penghuni: 2 })).toBe(true)
  })
})

describe('KamarTable', () => {
  it('menampilkan kapasitas, status, dan aksi sesuai izin', async () => {
    const user = userEvent.setup()
    const onOpenDetail = vi.fn()
    const onEdit = vi.fn()
    const onToggleActive = vi.fn()

    render(
      <KamarTable
        items={[kamar]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onOpenDetail={onOpenDetail}
        onEdit={onEdit}
        onToggleActive={onToggleActive}
      />,
    )

    expect(screen.getByText('A1')).toBeInTheDocument()
    expect(screen.getByText('1 / 2 terisi')).toBeInTheDocument()
    expect(screen.getByText('Sisa 1 tempat')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Lihat detail kamar A1/i }))
    expect(onOpenDetail).toHaveBeenCalledWith(kamar)
    await user.click(screen.getByRole('button', { name: /Ubah kamar A1/i }))
    expect(onEdit).toHaveBeenCalledWith(kamar)
    await user.click(screen.getByRole('button', { name: /Nonaktifkan kamar A1/i }))
    expect(onToggleActive).toHaveBeenCalledWith(kamar)
    cleanup()

    render(
      <KamarTable
        items={[kamar]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        canWrite={false}
        onPageChange={vi.fn()}
        onOpenDetail={vi.fn()}
        onEdit={vi.fn()}
        onToggleActive={vi.fn()}
      />,
    )
    expect(screen.getByRole('button', { name: /Lihat detail kamar A1/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah kamar A1/i })).not.toBeInTheDocument()
  })
})
