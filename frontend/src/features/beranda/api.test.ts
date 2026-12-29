import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  getBeritaFilterOptions,
  getBeritaPublikBySlug,
  listBeritaPublik,
  listKegiatanPublik,
} from './api'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('beranda api', () => {
  it('memanggil endpoint publik berita dengan query yang terisi', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(
        jsonResponse({ data: { items: [], meta: { page: 1, per_page: 3, total: 0 } } }),
      )
    vi.stubGlobal('fetch', fetchMock)

    const result = await listBeritaPublik({
      page: 1,
      per_page: 3,
      kategori: ' Kegiatan ',
      asrama_id: '',
    })

    expect(result).toEqual({ items: [], meta: { page: 1, per_page: 3, total: 0 } })
    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/public/berita?page=1&per_page=3&kategori=Kegiatan',
      expect.objectContaining({ credentials: 'include' }),
    )
    const headers = fetchMock.mock.calls[0]?.[1]?.headers as Headers
    expect(headers.get('X-Asrama-Id')).toBeNull()
  })

  it('memanggil detail slug ter-encode dan endpoint kegiatan', async () => {
    const fetchMock = vi.fn().mockImplementation((url: string) => {
      if (url.includes('/public/kegiatan')) {
        return Promise.resolve(
          jsonResponse({ data: { items: [], meta: { page: 2, per_page: 6, total: 0 } } }),
        )
      }
      return Promise.resolve(
        jsonResponse({
          data: {
            id: '1',
            judul: 'Judul',
            slug: 'judul',
            ringkasan: null,
            isi: 'Isi',
            kategori: null,
            asrama_nama: 'Asrama Putra',
            asrama_jenis: 'putra',
            published_at: null,
            cover_url: null,
          },
        }),
      )
    })
    vi.stubGlobal('fetch', fetchMock)

    await getBeritaPublikBySlug('judul berita/luar')
    await listKegiatanPublik({ page: 2 })

    expect(fetchMock.mock.calls[0]?.[0]).toBe(
      'http://localhost:8080/api/v1/public/berita/judul%20berita%2Fluar',
    )
    expect(fetchMock.mock.calls[1]?.[0]).toBe('http://localhost:8080/api/v1/public/kegiatan?page=2')
  })

  it('mengambil opsi filter publik', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValue(jsonResponse({ data: { kategori: ['Kegiatan'], asrama: [] } }))
    vi.stubGlobal('fetch', fetchMock)

    await expect(getBeritaFilterOptions()).resolves.toEqual({ kategori: ['Kegiatan'], asrama: [] })
    expect(fetchMock.mock.calls[0]?.[0]).toBe(
      'http://localhost:8080/api/v1/public/berita/opsi-filter',
    )
  })
})
