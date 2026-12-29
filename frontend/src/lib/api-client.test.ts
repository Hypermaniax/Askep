import { afterEach, describe, expect, it, vi } from 'vitest'

import {
  AUTH_UNAUTHORIZED_EVENT,
  ApiError,
  apiDownload,
  apiRequest,
  resolveApiAssetUrl,
  setActiveAsramaId,
} from './api-client'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

afterEach(() => {
  vi.unstubAllGlobals()
  setActiveAsramaId(null)
})

describe('apiRequest', () => {
  it('mengembalikan payload sukses', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ status: 'ok' }))
    vi.stubGlobal('fetch', fetchMock)

    const result = await apiRequest<{ status: string }>('/healthz')

    expect(result).toEqual({ status: 'ok' })
    expect(fetchMock).toHaveBeenCalledWith(
      'http://localhost:8080/api/v1/healthz',
      expect.objectContaining({ credentials: 'include' }),
    )
  })

  it('melempar ApiError dengan envelope validasi 422', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse(
        {
          error: {
            code: 'VALIDATION_ERROR',
            message: 'Data tidak valid',
            details: [{ field: 'email', message: 'Email wajib diisi' }],
          },
        },
        422,
      ),
    )
    vi.stubGlobal('fetch', fetchMock)

    const error = await apiRequest('/contoh').catch((caught: unknown) => caught)

    expect(error).toBeInstanceOf(ApiError)
    if (error instanceof ApiError) {
      expect(error.status).toBe(422)
      expect(error.code).toBe('VALIDATION_ERROR')
      expect(error.details).toEqual([{ field: 'email', message: 'Email wajib diisi' }])
    }
  })

  it('mengembalikan undefined untuk respons 204', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(null, { status: 204 })))

    await expect(apiRequest('/contoh', { method: 'DELETE' })).resolves.toBeUndefined()
  })

  it('mengirim header X-Asrama-Id dari asrama aktif', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: null }))
    vi.stubGlobal('fetch', fetchMock)
    setActiveAsramaId('asrama-1')

    await apiRequest('/me/menus')

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(new Headers(init.headers).get('X-Asrama-Id')).toBe('asrama-1')
  })

  it('memancarkan event unauthorized untuk 401 non-login', async () => {
    const listener = vi.fn()
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, listener)
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockImplementation(() =>
          Promise.resolve(
            jsonResponse({ error: { code: 'UNAUTHORIZED', message: 'Sesi berakhir.' } }, 401),
          ),
        ),
    )

    await expect(apiRequest('/me')).rejects.toBeInstanceOf(ApiError)
    expect(listener).toHaveBeenCalledTimes(1)

    await expect(
      apiRequest('/auth/login', { method: 'POST', body: JSON.stringify({}) }),
    ).rejects.toBeInstanceOf(ApiError)
    expect(listener).toHaveBeenCalledTimes(1)
    window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, listener)
  })
})

describe('resolveApiAssetUrl', () => {
  it('mengubah path cover relatif menjadi URL origin API', () => {
    expect(resolveApiAssetUrl('/api/v1/public/berita/judul/cover')).toBe(
      'http://localhost:8080/api/v1/public/berita/judul/cover',
    )
    expect(resolveApiAssetUrl('https://cdn.example.com/cover.png')).toBe(
      'https://cdn.example.com/cover.png',
    )
    expect(resolveApiAssetUrl(null)).toBeNull()
  })
})

describe('apiDownload', () => {
  it('mengunduh blob dengan cookie dan memetakan error envelope', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        new Response(new Blob(['dokumen']), {
          status: 200,
          headers: { 'Content-Type': 'application/pdf' },
        }),
      )
      .mockResolvedValueOnce(
        jsonResponse({ error: { code: 'FORBIDDEN', message: 'Tidak boleh.' } }, 403),
      )
    vi.stubGlobal('fetch', fetchMock)

    const blob = await apiDownload('/pendaftaran/dokumen/d1')

    expect(blob).toBeInstanceOf(Blob)
    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(new Headers(init.headers).get('Accept')).toBe('*/*')
    expect(init.credentials).toBe('include')

    const error = await apiDownload('/pendaftaran/dokumen/d2').catch((caught: unknown) => caught)
    expect(error).toBeInstanceOf(ApiError)
    if (error instanceof ApiError) {
      expect(error.status).toBe(403)
      expect(error.message).toBe('Tidak boleh.')
    }
  })
})
