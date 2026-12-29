import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Tamu } from './api'
import { TamuTable } from './components/TamuTable'
import { parseTanggalFilter } from './constants'
import { tamuCheckoutSchema, tamuFormSchema, tamuToCheckoutValues } from './schemas'
import {
  formatWargaOptionLabel,
  fromDateTimeLocalValue,
  isValidNoHP,
  toDateTimeLocalValue,
} from './utils'

afterEach(cleanup)

const tamu: Tamu = {
  id: 't1',
  asrama_id: 'a1',
  asrama_nama: 'Asrama Putra',
  nama: 'Andi',
  no_hp: '081234567890',
  asal: 'Batam',
  tujuan: 'Mengantar barang',
  warga_id: 'u1',
  warga_nama: 'Siti',
  waktu_masuk: '2026-12-30T02:00:00Z',
  waktu_keluar: null,
  catatan: 'Barang titipan',
  dicatat_oleh: 'u-pengelola',
  pencatat_nama: 'Pengelola Asrama',
  created_at: '2026-12-30T02:00:00Z',
  updated_at: '2026-12-30T02:00:00Z',
}

const baseFormValues = {
  nama: 'Rina',
  no_hp: '0812 3456 7890',
  asal: 'Tanjungpinang',
  tujuan: 'Menjenguk keluarga',
  warga_id: '',
  catatan: '',
}

describe('schema & util tamu', () => {
  it('memvalidasi form tamu dan nomor HP', () => {
    expect(tamuFormSchema.safeParse(baseFormValues).success).toBe(true)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, nama: '' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, asal: '' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, tujuan: '' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, no_hp: '' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, no_hp: 'abc12345' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, no_hp: '0812' }).success).toBe(false)
    expect(tamuFormSchema.safeParse({ ...baseFormValues, no_hp: '0812345678901234' }).success).toBe(
      false,
    )
    expect(tamuFormSchema.safeParse({ ...baseFormValues, catatan: 'x'.repeat(2001) }).success).toBe(
      false,
    )
    expect(isValidNoHP('+62 812-3456-7890')).toBe(true)
    expect(isValidNoHP('081234567890')).toBe(true)
    expect(isValidNoHP('0812abc3456')).toBe(false)
  })

  it('memvalidasi waktu keluar terhadap waktu masuk dan nilai awal dialog', () => {
    const schema = tamuCheckoutSchema(tamu.waktu_masuk)
    const masukLocal = toDateTimeLocalValue(new Date(tamu.waktu_masuk))
    const sebelumMasuk = toDateTimeLocalValue(
      new Date(new Date(tamu.waktu_masuk).getTime() - 60_000),
    )
    const setelahMasuk = toDateTimeLocalValue(
      new Date(new Date(tamu.waktu_masuk).getTime() + 60 * 60_000),
    )

    expect(schema.safeParse({ waktu_keluar: setelahMasuk, catatan: '' }).success).toBe(true)
    expect(schema.safeParse({ waktu_keluar: masukLocal, catatan: '' }).success).toBe(true)
    const invalid = schema.safeParse({ waktu_keluar: sebelumMasuk, catatan: '' })
    expect(invalid.success).toBe(false)
    if (!invalid.success) {
      expect(invalid.error.issues[0]?.message).toBe('Waktu keluar tidak boleh sebelum waktu masuk.')
    }
    expect(schema.safeParse({ waktu_keluar: '', catatan: '' }).success).toBe(false)

    const now = new Date('2026-12-30T05:00:00Z')
    expect(tamuToCheckoutValues(tamu, now)).toEqual({
      waktu_keluar: toDateTimeLocalValue(now),
      catatan: 'Barang titipan',
    })
    const nowBeforeMasuk = new Date('2026-12-29T05:00:00Z')
    expect(tamuToCheckoutValues(tamu, nowBeforeMasuk).waktu_keluar).toBe(
      toDateTimeLocalValue(new Date(tamu.waktu_masuk)),
    )
    const keluar = '2026-12-30T04:00:00Z'
    expect(tamuToCheckoutValues({ ...tamu, waktu_keluar: keluar }, now).waktu_keluar).toBe(
      toDateTimeLocalValue(new Date(keluar)),
    )
  })

  it('mengonversi datetime lokal dan format opsi warga', () => {
    const local = new Date(2026, 11, 30, 9, 5)
    expect(toDateTimeLocalValue(local)).toBe('2026-12-30T09:05')
    expect(new Date(fromDateTimeLocalValue('2026-12-30T09:05')).getTime()).toBe(local.getTime())
    expect(formatWargaOptionLabel({ nama: 'Siti', kamar_kode: 'A1', email: 's@x.com' })).toBe(
      'Siti — Kamar A1',
    )
    expect(formatWargaOptionLabel({ nama: 'Budi', kamar_kode: '', email: 'b@x.com' })).toBe(
      'Budi — b@x.com',
    )
    expect(parseTanggalFilter('2026-12-30')).toBe('2026-12-30')
    expect(parseTanggalFilter('30-12-2026')).toBe('')
    expect(parseTanggalFilter(null)).toBe('')
  })
})

describe('TamuTable', () => {
  it('menampilkan kolom tamu dan aksi jam keluar sesuai izin', async () => {
    const user = userEvent.setup()
    const onCheckOut = vi.fn()

    render(
      <TamuTable
        items={[
          tamu,
          {
            ...tamu,
            id: 't2',
            nama: 'Rina',
            no_hp: '081298765432',
            asal: 'Tanjungpinang',
            warga_id: null,
            warga_nama: '',
            waktu_keluar: '2026-12-30T04:00:00Z',
          },
        ]}
        meta={{ page: 1, per_page: 10, total: 2 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onCheckOut={onCheckOut}
      />,
    )

    expect(screen.getByText('Andi')).toBeInTheDocument()
    expect(screen.getAllByText('081234567890').length).toBeGreaterThan(0)
    expect(screen.getByText('Batam')).toBeInTheDocument()
    expect(screen.getAllByText('Mengantar barang').length).toBeGreaterThan(0)
    expect(screen.getByText('Siti')).toBeInTheDocument()
    expect(screen.getByText('Tidak ada')).toBeInTheDocument()
    expect(screen.getByText('Belum keluar')).toBeInTheDocument()
    expect(screen.getAllByText('30 Des 2026, 09.00 WIB').length).toBeGreaterThan(0)
    expect(screen.getByText('30 Des 2026, 11.00 WIB')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Isi jam keluar untuk Andi' }))
    expect(onCheckOut).toHaveBeenCalledWith(tamu)
    await user.click(screen.getByRole('button', { name: 'Ubah jam keluar untuk Rina' }))
    expect(onCheckOut).toHaveBeenCalledWith(expect.objectContaining({ id: 't2' }))
    cleanup()

    render(
      <TamuTable
        items={[tamu]}
        meta={{ page: 1, per_page: 10, total: 1 }}
        page={1}
        perPage={10}
        canWrite={false}
        onPageChange={vi.fn()}
        onCheckOut={vi.fn()}
      />,
    )
    expect(screen.getByText('Hanya lihat')).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Isi jam keluar untuk Andi' }),
    ).not.toBeInTheDocument()
  })

  it('menampilkan state kosong saat tidak ada tamu', () => {
    render(
      <TamuTable
        items={[]}
        meta={{ page: 1, per_page: 10, total: 0 }}
        page={1}
        perPage={10}
        canWrite
        onPageChange={vi.fn()}
        onCheckOut={vi.fn()}
      />,
    )
    expect(screen.getByText('Belum ada tamu')).toBeInTheDocument()
  })
})
