import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { BeritaPublikPage } from './BeritaPublikPage'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const berita = {
  id: 'b1',
  judul: 'Berita Pilihan',
  slug: 'berita-pilihan',
  ringkasan: 'Ringkasan berita.',
  isi: 'Isi berita.',
  kategori: 'Kegiatan',
  asrama_nama: 'Asrama Putra',
  asrama_jenis: 'putra',
  published_at: '2026-12-29T01:00:00Z',
  cover_url: null,
}

function renderPage(initialEntry = '/berita') {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialEntry]}>
        <Routes>
          <Route path="/berita" element={<BeritaPublikPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

function mockFetch(listItems: unknown[] = [berita], total = 20) {
  const fetchMock = vi.fn((input: RequestInfo | URL) => {
    const url = String(input)
    if (url.includes('/public/berita/opsi-filter')) {
      return Promise.resolve(
        jsonResponse({
          data: {
            kategori: ['Kegiatan', 'Prestasi'],
            asrama: [{ id: 'a1', nama: 'Asrama Putra', jenis: 'putra' }],
          },
        }),
      )
    }
    return Promise.resolve(
      jsonResponse({
        data: {
          items: listItems,
          meta: { page: 1, per_page: 9, total },
        },
      }),
    )
  })
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('BeritaPublikPage', () => {
  it('menampilkan filter dari endpoint opsi dan menerapkan filter ke API', async () => {
    const fetchMock = mockFetch()
    const user = userEvent.setup()
    renderPage()

    expect(await screen.findByText('Berita Pilihan')).toBeInTheDocument()
    expect(screen.getByText('Menampilkan 1 dari 20 berita')).toBeInTheDocument()

    const kategoriSelect = screen.getByLabelText('Kategori')
    const asramaSelect = screen.getByLabelText('Asrama')
    await waitFor(() => expect(kategoriSelect).toBeEnabled())
    await user.selectOptions(kategoriSelect, 'Kegiatan')
    await waitFor(() =>
      expect(fetchMock.mock.calls.some(([url]) => String(url).includes('kategori=Kegiatan'))).toBe(
        true,
      ),
    )

    await user.selectOptions(asramaSelect, 'a1')
    await waitFor(() =>
      expect(fetchMock.mock.calls.some(([url]) => String(url).includes('asrama_id=a1'))).toBe(true),
    )
    expect(screen.getByRole('link', { name: 'Halaman berikutnya' })).toHaveAttribute(
      'href',
      '/berita?kategori=Kegiatan&asrama_id=a1&page=2',
    )
  })

  it('menampilkan empty state saat filter tidak menemukan berita', async () => {
    mockFetch([], 0)
    renderPage('/berita?kategori=TidakAda')

    expect(await screen.findByText('Tidak ada berita yang cocok')).toBeInTheDocument()
    expect(screen.getAllByRole('button', { name: 'Reset filter' })[0]).toBeEnabled()
  })

  it('menampilkan error state dan tombol coba lagi', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))
    renderPage()

    expect(
      await screen.findByText('Gagal memuat data', { selector: '[data-slot="alert-title"]' }),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Coba lagi' })).toBeInTheDocument()
  })
})
