import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { ApiError } from '@/lib/api-client'
import { AuthContext, type AuthContextValue } from '@/lib/auth-context'

import { buildInventarisExportQuery, buildWargaExportQuery } from './api'
import { ImporExportActions } from './components/ImporExportActions'
import { ImporImportDialog } from './components/ImporImportDialog'
import { MAX_IMPOR_FILE_BYTES } from './constants'
import { getImportFileError } from './schemas'
import {
  buildImporExportFilename,
  buildImporTemplateFilename,
  groupImporRowIssues,
  parseImporError,
} from './utils'

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

function blobResponse(body: string, contentType: string): Response {
  return new Response(body, {
    status: 200,
    headers: { 'Content-Type': contentType },
  })
}

function makeAuthValue({
  canImport = true,
  canExport = true,
  allAsrama = false,
}: {
  canImport?: boolean
  canExport?: boolean
  allAsrama?: boolean
} = {}): AuthContextValue {
  return {
    user: null,
    isLoading: false,
    authError: null,
    refetchAuth: vi.fn(),
    isSuperAdmin: false,
    asramas: [],
    asramasLoading: false,
    asramasError: null,
    activeAsramaId: allAsrama ? null : 'a1',
    activeAsrama: allAsrama
      ? null
      : {
          id: 'a1',
          nama: 'Asrama Putra',
          jenis: 'putra',
          role_id: 'r1',
          role_nama: 'Pengelola',
          role_slug: 'pengelola',
        },
    selectAsrama: vi.fn(),
    menus: [],
    menusLoading: false,
    menusError: null,
    allAsrama,
    can: (kode, action) => {
      if (kode !== 'data_warga' && kode !== 'inventaris') return false
      if (action === 'can_import') return canImport
      if (action === 'can_export') return canExport
      return true
    },
  }
}

function renderDialog(onOpenChange = vi.fn(), jenis: 'warga' | 'inventaris' = 'warga') {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <ImporImportDialog open onOpenChange={onOpenChange} jenis={jenis} scopeName="Asrama Putra" />
    </QueryClientProvider>,
  )
}

function renderActions(
  options: {
    canImport?: boolean
    canExport?: boolean
    allAsrama?: boolean
    filters?: { status?: string; kamarId?: string; q?: string }
  } = {},
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const authValue = makeAuthValue(options)
  return render(
    <QueryClientProvider client={queryClient}>
      <AuthContext.Provider value={authValue}>
        <ImporExportActions
          jenis="warga"
          menuKode="data_warga"
          filters={options.filters ?? { status: 'active', kamarId: 'k1', q: 'Budi' }}
        />
      </AuthContext.Provider>
    </QueryClientProvider>,
  )
}

const originalCreateObjectUrl = URL.createObjectURL
const originalRevokeObjectUrl = URL.revokeObjectURL

function stubBlobDownload() {
  vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {})
  URL.createObjectURL = vi.fn(() => 'blob:mock')
  URL.revokeObjectURL = vi.fn()
}

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  URL.createObjectURL = originalCreateObjectUrl
  URL.revokeObjectURL = originalRevokeObjectUrl
})

describe('schema impor', () => {
  it('memvalidasi file wajib, ekstensi, ukuran kosong, dan batas 5 MB', () => {
    expect(getImportFileError(null)).toBe('File wajib dipilih.')
    expect(getImportFileError(new File(['x'], 'data.txt'))).toBe(
      'Format file harus .xlsx atau .csv.',
    )
    expect(getImportFileError(new File([], 'kosong.csv'))).toBe('File kosong tidak dapat diimpor.')
    expect(
      getImportFileError(new File([new Uint8Array(MAX_IMPOR_FILE_BYTES + 1)], 'besar.xlsx')),
    ).toBe('Ukuran file maksimal 5 MB.')
    expect(getImportFileError(new File(['x'], 'warga.csv'))).toBeNull()
    expect(getImportFileError(new File(['x'], 'warga.XLSX'))).toBeNull()
  })
})

describe('util impor', () => {
  it('mem-parse error per baris dan file dari detail 422', () => {
    const error = new ApiError(
      422,
      'VALIDATION_ERROR',
      'Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.',
      [
        { field: 'baris_5.kamar_kode', message: 'Kamar A9 penuh.' },
        { field: 'baris_3.email', message: 'Email sudah terdaftar.' },
        { field: 'baris_3.nama', message: 'Nama wajib diisi.' },
        { field: 'file', message: 'Format file harus .xlsx atau .csv.' },
      ],
    )
    const parsed = parseImporError(error, 'fallback')
    expect(parsed.summary).toBe('Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.')
    expect(parsed.fileError).toBe('Format file harus .xlsx atau .csv.')
    expect(parsed.rows).toEqual([
      {
        baris: 3,
        field: 'email',
        fieldLabel: 'Email',
        message: 'Email sudah terdaftar.',
      },
      {
        baris: 3,
        field: 'nama',
        fieldLabel: 'Nama',
        message: 'Nama wajib diisi.',
      },
      {
        baris: 5,
        field: 'kamar_kode',
        fieldLabel: 'Kamar',
        message: 'Kamar A9 penuh.',
      },
    ])
    expect(groupImporRowIssues(parsed.rows)).toEqual([
      {
        baris: 3,
        issues: [parsed.rows[0], parsed.rows[1]],
      },
      {
        baris: 5,
        issues: [parsed.rows[2]],
      },
    ])
  })

  it('menangani 403, detail umum, dan error jaringan', () => {
    expect(
      parseImporError(new ApiError(403, 'FORBIDDEN', 'Ditolak.'), 'fallback').summary,
    ).toContain('tidak memiliki izin')
    const general = parseImporError(
      new ApiError(422, 'VALIDATION_ERROR', 'File impor tidak valid.', [
        { field: 'asrama', message: 'Asrama tidak aktif.' },
      ]),
      'fallback',
    )
    expect(general.generalMessages).toEqual(['Asrama tidak aktif.'])
    expect(general.rows).toEqual([])
    expect(parseImporError(new Error('jaringan'), 'Coba lagi.').summary).toBe('Coba lagi.')
  })

  it('membangun query export aktif dan nama berkas', () => {
    const wargaQuery = new URLSearchParams(
      buildWargaExportQuery({ status: 'active', kamarId: 'k1', q: ' Budi ' }),
    )
    expect(Object.fromEntries(wargaQuery)).toEqual({
      status: 'active',
      kamar_id: 'k1',
      q: 'Budi',
      format: 'xlsx',
    })
    const inventarisQuery = new URLSearchParams(
      buildInventarisExportQuery({
        lokasi: 'umum',
        kategori: 'Elektronik',
        kondisi: 'rusak_berat',
        q: 'AC',
      }),
    )
    expect(Object.fromEntries(inventarisQuery)).toEqual({
      lokasi: 'umum',
      kategori: 'Elektronik',
      kondisi: 'rusak_berat',
      q: 'AC',
      format: 'xlsx',
    })
    expect(buildImporTemplateFilename('inventaris')).toBe('template-impor-inventaris.xlsx')
    expect(buildImporExportFilename('warga', new Date('2026-12-30T23:00:00Z'))).toBe(
      'data-warga-20261230.xlsx',
    )
  })
})

describe('ImporImportDialog', () => {
  it('mengunduh template, memvalidasi file di klien, dan menampilkan error per baris', async () => {
    const user = userEvent.setup({ applyAccept: false })
    const requests: Array<{ url: string; method: string; body: BodyInit | null | undefined }> = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL, init?: RequestInit) => {
        const url = String(input)
        const method = init?.method ?? 'GET'
        requests.push({ url, method, body: init?.body })
        if (url.includes('/impor/template')) {
          return blobResponse(
            'template',
            'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
          )
        }
        if (url.endsWith('/impor/warga') && method === 'POST') {
          return jsonResponse(
            {
              error: {
                code: 'VALIDATION_ERROR',
                message: 'Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.',
                details: [
                  { field: 'baris_2.email', message: 'Email sudah terdaftar.' },
                  { field: 'baris_3.kamar_kode', message: 'Kamar A9 penuh.' },
                ],
              },
            },
            422,
          )
        }
        return jsonResponse({ data: null })
      }),
    )
    stubBlobDownload()
    renderDialog()

    await user.click(screen.getByRole('button', { name: 'Unduh template' }))
    expect(await screen.findByText('Template Data Warga berhasil diunduh.')).toBeInTheDocument()
    expect(requests[0]?.url).toContain('/impor/template?jenis=warga')
    expect(requests[0]?.method).toBe('GET')

    const fileInput = screen.getByLabelText('File data')
    await user.upload(fileInput, new File(['x'], 'data.txt', { type: 'text/plain' }))
    expect(screen.getByText('Format file harus .xlsx atau .csv.')).toBeInTheDocument()
    const submitButton = screen.getByRole('button', { name: 'Import data' })
    expect(submitButton).toBeDisabled()

    await user.upload(fileInput, new File(['nama,email\n'], 'warga.csv', { type: 'text/csv' }))
    expect(submitButton).toBeEnabled()
    await user.click(submitButton)

    expect(await screen.findByText('Import gagal')).toBeInTheDocument()
    expect(
      screen.getByText('Import gagal: 2 baris tidak valid. Tidak ada data yang disimpan.'),
    ).toBeInTheDocument()
    expect(screen.getByText('Tidak ada data yang disimpan dari file ini.')).toBeInTheDocument()
    expect(screen.getByText('Baris 2')).toBeInTheDocument()
    expect(screen.getByText('Baris 3')).toBeInTheDocument()
    expect(screen.getByText('Email sudah terdaftar.')).toBeInTheDocument()
    expect(screen.getByText('Kamar A9 penuh.')).toBeInTheDocument()
    expect(screen.queryByText('Import berhasil')).not.toBeInTheDocument()
    const importRequest = requests.find((request) => request.url.endsWith('/impor/warga'))
    expect(importRequest?.method).toBe('POST')
    expect(importRequest?.body).toBeInstanceOf(FormData)
    const uploaded = (importRequest?.body as FormData).get('file') as File
    expect(uploaded.name).toBe('warga.csv')
  })

  it('menampilkan ringkasan sukses setelah import valid', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    vi.stubGlobal(
      'fetch',
      vi.fn(async () =>
        jsonResponse({
          data: { jenis: 'warga', jumlah_baris: 2, sukses: 2, gagal: 0, errors: [] },
        }),
      ),
    )
    renderDialog(onOpenChange)

    await user.upload(
      screen.getByLabelText('File data'),
      new File(['nama,email\n'], 'warga.csv', { type: 'text/csv' }),
    )
    await user.click(screen.getByRole('button', { name: 'Import data' }))

    expect(await screen.findByText('Import berhasil')).toBeInTheDocument()
    expect(screen.getByText('Jumlah baris')).toBeInTheDocument()
    expect(screen.getByText('Berhasil')).toBeInTheDocument()
    expect(screen.getByText('Gagal')).toBeInTheDocument()
    expect(screen.getAllByText('2')).toHaveLength(2)
    expect(screen.getByText('0')).toBeInTheDocument()
    expect(screen.getByText('Data warga berhasil diimpor ke Asrama Putra.')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Tutup' }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })
})

describe('ImporExportActions', () => {
  it('mengunduh export Excel warga memakai filter aktif', async () => {
    const user = userEvent.setup()
    const requests: string[] = []
    vi.stubGlobal(
      'fetch',
      vi.fn(async (input: RequestInfo | URL) => {
        requests.push(String(input))
        return blobResponse(
          'xlsx',
          'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        )
      }),
    )
    stubBlobDownload()
    renderActions()

    await user.click(screen.getByRole('button', { name: 'Export Excel' }))
    expect(
      await screen.findByText(/Berkas data-warga-\d{8}\.xlsx berhasil diunduh\./),
    ).toBeInTheDocument()
    await waitFor(() => expect(requests).toHaveLength(1))
    const exportedUrl = new URL(requests[0])
    expect(exportedUrl.pathname).toBe('/api/v1/export/warga')
    expect(Object.fromEntries(exportedUrl.searchParams)).toEqual({
      status: 'active',
      kamar_id: 'k1',
      q: 'Budi',
      format: 'xlsx',
    })
  })

  it('menyembunyikan tombol sesuai izin dan mode Semua Asrama', async () => {
    const first = renderActions({ canImport: false, canExport: false })
    expect(screen.queryByRole('button', { name: 'Import Excel' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Export Excel' })).not.toBeInTheDocument()
    first.unmount()

    const second = renderActions({ canImport: true, canExport: false })
    expect(screen.getByRole('button', { name: 'Import Excel' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Export Excel' })).not.toBeInTheDocument()
    second.unmount()

    renderActions({ canImport: true, canExport: true, allAsrama: true })
    expect(screen.queryByRole('button', { name: 'Import Excel' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Export Excel' })).not.toBeInTheDocument()
  })
})
