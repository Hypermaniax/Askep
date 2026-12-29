import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { KegiatanPublikPage } from './KegiatanPublikPage'

function jsonResponse(body: unknown): Response {
  return new Response(JSON.stringify(body), {
    status: 200,
    headers: { 'Content-Type': 'application/json' },
  })
}

function renderPage(initialEntry = '/activities') {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={[initialEntry]}>
        <Routes>
          <Route path="/activities" element={<KegiatanPublikPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
})

describe('KegiatanPublikPage', () => {
  it('menampilkan agenda publik tanpa data absensi', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue(
        jsonResponse({
          data: {
            items: [
              {
                id: 'k1',
                asrama_nama: 'Asrama Putri',
                nama: 'Kajian Mingguan',
                deskripsi: 'Kajian rutin.',
                tanggal: '2026-12-31',
                waktu_mulai: '16:00',
                waktu_selesai: null,
                lokasi: 'Aula Utama',
                cover_url: null,
              },
            ],
            meta: { page: 1, per_page: 6, total: 1 },
          },
        }),
      ),
    )
    renderPage()

    expect(await screen.findByText('Kajian Mingguan')).toBeInTheDocument()
    expect(screen.getByText('31 Des 2026')).toBeInTheDocument()
    expect(screen.getByText('16:00 WIB')).toBeInTheDocument()
    expect(screen.getByText('Aula Utama')).toBeInTheDocument()
    expect(screen.getByText('Asrama Putri')).toBeInTheDocument()
    expect(screen.queryByText(/absen/i)).not.toBeInTheDocument()
  })

  it('menampilkan empty state saat tidak ada kegiatan', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValue(
          jsonResponse({ data: { items: [], meta: { page: 1, per_page: 6, total: 0 } } }),
        ),
    )
    renderPage()

    expect(await screen.findByText('Belum ada kegiatan mendatang')).toBeInTheDocument()
  })
})
