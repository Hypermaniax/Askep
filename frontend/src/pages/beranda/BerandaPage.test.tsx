import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { PublicLayout } from '@/components/layout/PublicLayout'
import { AuthProvider } from '@/lib/AuthProvider'

import { BerandaPage } from './BerandaPage'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const beritaItems = [
  {
    id: 'b1',
    judul: 'Kegiatan Bakti Sosial',
    slug: 'kegiatan-bakti-sosial',
    ringkasan: 'Ringkasan kegiatan bakti sosial.',
    isi: 'Isi lengkap.',
    kategori: 'Kegiatan',
    asrama_nama: 'Asrama Putra',
    asrama_jenis: 'putra',
    published_at: '2026-12-29T01:00:00Z',
    cover_url: '/api/v1/public/berita/kegiatan-bakti-sosial/cover',
  },
  {
    id: 'b2',
    judul: 'Prestasi Penghuni',
    slug: 'prestasi-penghuni',
    ringkasan: null,
    isi: 'Isi prestasi.',
    kategori: 'Prestasi',
    asrama_nama: 'Asrama Putri',
    asrama_jenis: 'putri',
    published_at: '2026-12-28T03:00:00Z',
    cover_url: null,
  },
]

const kegiatanItems = [
  {
    id: 'k1',
    asrama_nama: 'Asrama Putra',
    nama: 'Yasinan Rutin',
    deskripsi: 'Kegiatan rutin.',
    tanggal: '2026-12-30',
    waktu_mulai: '19:30',
    waktu_selesai: '21:00',
    lokasi: 'Musala Asrama',
    cover_url: null,
  },
]

function renderLanding() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <AuthProvider>
        <MemoryRouter initialEntries={['/']}>
          <Routes>
            <Route element={<PublicLayout />}>
              <Route index element={<BerandaPage />} />
            </Route>
          </Routes>
        </MemoryRouter>
      </AuthProvider>
    </QueryClientProvider>,
  )
}

function mockPublicFetch(
  options: {
    berita?: unknown[]
    kegiatan?: unknown[]
    reject?: boolean
    calls?: ReturnType<typeof vi.fn>
  } = {},
) {
  const fetchMock = vi.fn((input: RequestInfo | URL) => {
    if (options.reject) {
      return Promise.reject(new Error('network down'))
    }
    const url = String(input)
    if (url.includes('/public/berita')) {
      return Promise.resolve(
        jsonResponse({
          data: {
            items: options.berita ?? beritaItems,
            meta: { page: 1, per_page: 3, total: (options.berita ?? beritaItems).length },
          },
        }),
      )
    }
    if (url.includes('/public/kegiatan')) {
      return Promise.resolve(
        jsonResponse({
          data: {
            items: options.kegiatan ?? kegiatanItems,
            meta: { page: 1, per_page: 3, total: (options.kegiatan ?? kegiatanItems).length },
          },
        }),
      )
    }
    return Promise.resolve(jsonResponse({ data: null }))
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('BerandaPage', () => {
  it('menampilkan hero, marquee, berita terbaru, kegiatan mendatang, dan tautan auth', async () => {
    mockPublicFetch()
    const { container } = renderLanding()

    expect(screen.getByRole('heading', { level: 1, name: 'ASKEP' })).toBeInTheDocument()
    expect(screen.getByRole('banner')).toHaveClass('sticky')
    expect(
      screen.getByRole('heading', { level: 2, name: 'Kenapa memilih asrama?' }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('heading', { level: 2, name: 'Pengurus, visi & misi' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 3, name: 'Ketua Asrama' })).toBeInTheDocument()
    expect(
      screen.getByText(/Menjadi lingkungan asrama yang aman, tertib, dan suportif/),
    ).toBeInTheDocument()
    for (const link of screen.getAllByRole('link', { name: 'Masuk' })) {
      expect(link).toHaveAttribute('href', '/login')
    }
    for (const link of screen.getAllByRole('link', { name: 'Daftar' })) {
      expect(link).toHaveAttribute('href', '/register')
    }
    expect(screen.queryByRole('button', { name: 'Jeda teks berjalan' })).not.toBeInTheDocument()
    expect(screen.getByText('BERITA', { selector: '.sr-only li' })).toBeInTheDocument()

    expect(await screen.findByText('Kegiatan Bakti Sosial')).toBeInTheDocument()
    expect(screen.getByText('Prestasi Penghuni')).toBeInTheDocument()
    expect(
      screen
        .getAllByRole('link')
        .find((link) => link.getAttribute('href') === '/news/kegiatan-bakti-sosial'),
    ).toBeInTheDocument()
    const cover = screen.getByRole('img', { name: 'Cover berita: Kegiatan Bakti Sosial' })
    expect(cover).toHaveAttribute(
      'src',
      'http://localhost:8080/api/v1/public/berita/kegiatan-bakti-sosial/cover',
    )
    expect(screen.getAllByText('Asrama Putra').length).toBeGreaterThan(0)
    expect(screen.getByText('29 Des 2026')).toBeInTheDocument()

    expect(await screen.findByText('Yasinan Rutin')).toBeInTheDocument()
    expect(screen.getByText('19:30–21:00 WIB')).toBeInTheDocument()
    expect(screen.getByText('Musala Asrama')).toBeInTheDocument()

    expect(document.title).toBe('Askep — Manajemen Asrama Kepulauan Riau')
    expect(
      document.head.querySelector('meta[name="description"]')?.getAttribute('content'),
    ).toContain('berita terbaru')
    expect(container.querySelector('script')).toBeNull()
  })

  it('menampilkan empty state saat belum ada konten terbit', async () => {
    mockPublicFetch({ berita: [], kegiatan: [] })
    renderLanding()

    expect(await screen.findByText('Belum ada berita terbit')).toBeInTheDocument()
    expect(await screen.findByText('Belum ada kegiatan mendatang')).toBeInTheDocument()
  })

  it('menampilkan error state dan dapat mencoba lagi', async () => {
    const fetchMock = mockPublicFetch({ reject: true })
    const user = userEvent.setup()
    renderLanding()

    expect(
      await screen.findByText('Gagal memuat data', { selector: '[data-slot="alert-title"]' }),
    ).toBeInTheDocument()
    const retryButtons = screen.getAllByRole('button', { name: 'Coba lagi' })
    const callsBefore = fetchMock.mock.calls.length
    await user.click(retryButtons[0]!)
    expect(fetchMock.mock.calls.length).toBeGreaterThan(callsBefore)
  })
})
