import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { Kegiatan } from './api'
import { AbsensiRekap } from './components/AbsensiRekap'
import { DaftarHadir } from './components/DaftarHadir'
import { KegiatanTable } from './components/KegiatanTable'
import { KehadiranStatusBadge } from './components/KehadiranStatusBadge'
import { parsePublikasiFilter } from './constants'
import { kegiatanFormSchema, kegiatanToFormValues } from './schemas'

afterEach(cleanup)

const kegiatan: Kegiatan = {
  id: 'k1',
  asrama_id: 'a1',
  asrama_nama: 'Asrama Putra',
  nama: 'Yasinan',
  deskripsi: 'Yasinan rutin',
  tanggal: '2026-12-31',
  waktu_mulai: '19:00',
  waktu_selesai: '20:30',
  lokasi: 'Masjid asrama',
  tampil_di_publik: true,
  cover_url: '/api/v1/kegiatan/k1/cover',
  created_at: '2026-12-29T10:00:00Z',
  updated_at: '2026-12-29T10:00:00Z',
}

describe('schema & constants kegiatan', () => {
  it('memvalidasi form kegiatan dan cover', () => {
    expect(
      kegiatanFormSchema.safeParse({
        nama: 'Yasinan',
        deskripsi: '',
        tanggal: '2026-12-31',
        waktu_mulai: '19:00',
        waktu_selesai: '20:30',
        lokasi: 'Masjid',
        tampil_di_publik: false,
        cover: null,
      }).success,
    ).toBe(true)
    expect(
      kegiatanFormSchema.safeParse({
        nama: 'Yasinan',
        deskripsi: '',
        tanggal: '2026-12-31',
        waktu_mulai: '20:00',
        waktu_selesai: '19:00',
        lokasi: '',
        tampil_di_publik: false,
        cover: null,
      }).success,
    ).toBe(false)
    expect(
      kegiatanFormSchema.safeParse({
        nama: 'Yasinan',
        deskripsi: '',
        tanggal: '31-12-2026',
        waktu_mulai: '19:00',
        waktu_selesai: '',
        lokasi: '',
        tampil_di_publik: false,
        cover: null,
      }).success,
    ).toBe(false)
    expect(
      kegiatanFormSchema.safeParse({
        nama: 'Yasinan',
        deskripsi: '',
        tanggal: '2026-12-31',
        waktu_mulai: '19:00',
        waktu_selesai: '',
        lokasi: '',
        tampil_di_publik: false,
        cover: new File(['x'], 'cover.txt', { type: 'text/plain' }),
      }).success,
    ).toBe(false)
    expect(
      kegiatanFormSchema.safeParse({
        nama: '',
        deskripsi: '',
        tanggal: '2026-12-31',
        waktu_mulai: '19:00',
        waktu_selesai: '',
        lokasi: '',
        tampil_di_publik: false,
        cover: null,
      }).success,
    ).toBe(false)
  })

  it('memetakan form, default publikasi nonaktif, dan filter publikasi', () => {
    expect(kegiatanToFormValues(kegiatan)).toMatchObject({
      nama: 'Yasinan',
      waktu_mulai: '19:00',
      waktu_selesai: '20:30',
      tampil_di_publik: true,
      cover: null,
    })
    expect(kegiatanToFormValues({ ...kegiatan, waktu_selesai: null }).waktu_selesai).toBe('')
    expect(
      kegiatanFormSchema.parse({
        nama: 'Internal',
        deskripsi: '',
        tanggal: '2026-12-31',
        waktu_mulai: '19:00',
        waktu_selesai: '',
        lokasi: '',
        tampil_di_publik: false,
        cover: null,
      }).tampil_di_publik,
    ).toBe(false)
    expect(parsePublikasiFilter('true')).toBe(true)
    expect(parsePublikasiFilter('false')).toBe(false)
    expect(parsePublikasiFilter('')).toBeUndefined()
  })
})

describe('KegiatanTable & komponen status', () => {
  it('menampilkan badge publikasi, waktu, dan aksi sesuai izin', async () => {
    const user = userEvent.setup()
    const onEdit = vi.fn()
    const onDelete = vi.fn()

    render(
      <MemoryRouter>
        <KegiatanTable
          items={[kegiatan]}
          meta={{ page: 1, per_page: 10, total: 1 }}
          page={1}
          perPage={10}
          canWrite
          onPageChange={vi.fn()}
          onEdit={onEdit}
          onDelete={onDelete}
        />
      </MemoryRouter>,
    )

    expect(screen.getByText('Yasinan')).toBeInTheDocument()
    expect(screen.getByText('Masjid asrama')).toBeInTheDocument()
    expect(screen.getByText('Tampil di publik')).toBeInTheDocument()
    expect(screen.getByText('31 Des 2026')).toBeInTheDocument()
    expect(screen.getByText('19:00–20:30 WIB')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Lihat detail kegiatan Yasinan/i })).toHaveAttribute(
      'href',
      '/activity-attendance/k1',
    )
    await user.click(screen.getByRole('button', { name: /Ubah kegiatan Yasinan/i }))
    expect(onEdit).toHaveBeenCalledWith(kegiatan)
    await user.click(screen.getByRole('button', { name: /Hapus kegiatan Yasinan/i }))
    expect(onDelete).toHaveBeenCalledWith(kegiatan)
    cleanup()

    render(
      <MemoryRouter>
        <KegiatanTable
          items={[{ ...kegiatan, tampil_di_publik: false, waktu_selesai: null }]}
          meta={{ page: 1, per_page: 10, total: 1 }}
          page={1}
          perPage={10}
          canWrite={false}
          onPageChange={vi.fn()}
          onEdit={vi.fn()}
          onDelete={vi.fn()}
        />
      </MemoryRouter>,
    )
    expect(screen.getByText('Internal')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: /Lihat detail kegiatan Yasinan/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Ubah kegiatan Yasinan/i })).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: /Hapus kegiatan Yasinan/i }),
    ).not.toBeInTheDocument()
  })

  it('menampilkan badge kehadiran dan rekap server', () => {
    render(
      <div>
        <KehadiranStatusBadge status={null} />
        <KehadiranStatusBadge status="hadir" />
        <AbsensiRekap
          rekap={{
            total_warga: 2,
            hadir: 1,
            izin: 1,
            sakit: 0,
            alpa: 0,
            jumlah_belum_ditandai: 0,
            belum_ditandai: [],
          }}
        />
      </div>,
    )
    expect(screen.getAllByText('Belum ditandai').length).toBeGreaterThan(0)
    expect(screen.getAllByText('Hadir').length).toBeGreaterThan(0)
    expect(screen.getByRole('region', { name: 'Rekap kehadiran' })).toBeInTheDocument()
    expect(screen.getByText('Total warga')).toBeInTheDocument()
  })

  it('menyembunyikan aksi tandai kehadiran saat mode baca', () => {
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    render(
      <QueryClientProvider client={queryClient}>
        <DaftarHadir
          kegiatanId="k1"
          canWrite={false}
          warga={[
            {
              user_id: 'u1',
              nama: 'Budi',
              email: 'budi@contoh.com',
              kamar_kode: 'A1',
              status: 'hadir',
              dicatat_at: '2026-12-31T10:00:00Z',
            },
          ]}
        />
      </QueryClientProvider>,
    )
    expect(screen.getByText('Budi')).toBeInTheDocument()
    expect(screen.getByText(/Mode baca/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /Tandai Budi/i })).not.toBeInTheDocument()
  })
})
