import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { BeritaDetailPage } from './BeritaDetailPage'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderPage(slug = 'judul-aman') {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[`/berita/${slug}`]}>
        <Routes>
          <Route path="/berita/:slug" element={<BeritaDetailPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('BeritaDetailPage', () => {
  it('menampilkan detail dan isi teks aman tanpa merender HTML mentah', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({
          data: {
            id: 'b1',
            judul: 'Judul Aman',
            slug: 'judul-aman',
            ringkasan: 'Ringkasan aman.',
            isi: '<script>alert(1)</script> Paragraf isi.',
            kategori: 'Kegiatan',
            asrama_nama: 'Asrama Putra',
            asrama_jenis: 'putra',
            published_at: '2026-12-29T01:00:00Z',
            cover_url: null,
          },
        }),
      ),
    )
    const { container } = renderPage()

    expect(await screen.findByRole('heading', { level: 1, name: 'Judul Aman' })).toBeInTheDocument()
    expect(screen.getByText('<script>alert(1)</script> Paragraf isi.')).toBeInTheDocument()
    expect(container.querySelector('script')).toBeNull()
    expect(screen.getByText('Asrama Putra')).toBeInTheDocument()
    expect(screen.getByText('29 Des 2026')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Kembali ke daftar berita' })).toHaveAttribute(
      'href',
      '/berita',
    )
    expect(document.title).toBe('Judul Aman — Askep')
  })

  it('menampilkan state tidak ditemukan untuk respons 404', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse(
            { error: { code: 'NOT_FOUND', message: 'Berita tidak ditemukan.', details: null } },
            404,
          ),
        ),
    )
    renderPage('draft-rahasia')

    expect(await screen.findByText('Berita tidak ditemukan')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Kembali ke daftar berita' })).toHaveAttribute(
      'href',
      '/berita',
    )
  })
})
