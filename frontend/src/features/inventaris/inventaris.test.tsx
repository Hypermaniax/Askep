import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Inventaris } from './api'
import { InventarisTable } from './components/InventarisTable'
import { parseKondisiFilter, parseLokasiFilter } from './constants'
import { inventarisFormSchema, inventarisToFormValues } from './schemas'

afterEach(cleanup)

const inventaris: Inventaris = {
  id: 'i1',
  asrama_id: 'a1',
  asrama_nama: 'Asrama Putra',
  kamar_id: 'k1',
  kamar_kode: 'A1',
  nama: 'AC',
  kategori: 'Elektronik',
  jumlah: 2,
  kondisi: 'rusak_ringan',
  catatan: 'Remote hilang',
  created_at: '2026-12-29T10:00:00Z',
  updated_at: '2026-12-29T10:00:00Z',
}

describe('schema & constants inventaris', () => {
  it('memvalidasi form inventaris per kamar dan fasilitas umum', () => {
    expect(
      inventarisFormSchema.safeParse({
        lokasi: 'umum',
        kamar_id: '',
        nama: 'Lemari',
        kategori: 'Perabot',
        jumlah: 1,
        kondisi: 'baik',
        catatan: '',
      }).success,
    ).toBe(true)
    expect(
      inventarisFormSchema.safeParse({
        lokasi: 'kamar',
        kamar_id: '',
        nama: 'AC',
        kategori: 'Elektronik',
        jumlah: 1,
        kondisi: 'baik',
        catatan: '',
      }).success,
    ).toBe(false)
    expect(
      inventarisFormSchema.safeParse({
        lokasi: 'kamar',
        kamar_id: 'k1',
        nama: 'AC',
        kategori: 'Elektronik',
        jumlah: 0,
        kondisi: 'baik',
        catatan: '',
      }).success,
    ).toBe(false)
    expect(
      inventarisFormSchema.safeParse({
        lokasi: 'umum',
        kamar_id: '',
        nama: '',
        kategori: '',
        jumlah: 1,
        kondisi: 'rusak_berat',
        catatan: '',
      }).success,
    ).toBe(false)
  })

  it('memetakan inventaris ke nilai form dan mem-parse filter', () => {
    expect(inventarisToFormValues(inventaris)).toMatchObject({
      lokasi: 'kamar',
      kamar_id: 'k1',
      nama: 'AC',
      kondisi: 'rusak_ringan',
    })
    expect(inventarisToFormValues({ ...inventaris, kamar_id: null, kamar_kode: '' })).toMatchObject(
      {
        lokasi: 'umum',
        kamar_id: '',
      },
    )
    expect(parseLokasiFilter('kamar')).toBe('kamar')
    expect(parseLokasiFilter('lain')).toBe('')
    expect(parseKondisiFilter('rusak_berat')).toBe('rusak_berat')
    expect(parseKondisiFilter('')).toBe('')
  })
})

describe('InventarisTable', () => {
  it('menampilkan lokasi, kondisi, dan aksi sesuai izin', async () => {
    const user = userEvent.setup()
    const onEdit = vi.fn()
    const onDelete = vi.fn()

    render(
      <InventarisTable
        items={[inventaris]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onEdit={onEdit}
        onDelete={onDelete}
      />,
    )

    expect(screen.getByText('AC')).toBeInTheDocument()
    expect(screen.getByText('Kamar A1')).toBeInTheDocument()
    expect(screen.getByText('2 unit')).toBeInTheDocument()
    expect(screen.getByText('Rusak ringan')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Ubah inventaris AC/i }))
    expect(onEdit).toHaveBeenCalledWith(inventaris)
    await user.click(screen.getByRole('button', { name: /Hapus inventaris AC/i }))
    expect(onDelete).toHaveBeenCalledWith(inventaris)
    cleanup()

    render(
      <InventarisTable
        items={[{ ...inventaris, kamar_id: null, kamar_kode: '', kondisi: 'baik' }]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        canWrite={false}
        onPageChange={vi.fn()}
        onEdit={vi.fn()}
        onDelete={vi.fn()}
      />,
    )
    expect(screen.getByText('Fasilitas umum')).toBeInTheDocument()
    expect(screen.getByText('Baik')).toBeInTheDocument()
    expect(screen.getByText('Hanya lihat')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah inventaris AC/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Hapus inventaris AC/i })).not.toBeInTheDocument()
  })
})
