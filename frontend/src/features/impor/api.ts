import { apiClient } from '@/lib/api-client'

export const IMPOR_JENIS = ['warga', 'inventaris'] as const
export type ImporJenis = (typeof IMPOR_JENIS)[number]

export const IMPOR_EXPORT_FORMAT = 'xlsx'

export type ImporRowError = {
  baris: number
  field: string
  message: string
}

export type ImportResult = {
  jenis: ImporJenis
  jumlah_baris: number
  sukses: number
  gagal: number
  errors: ImporRowError[]
}

export type WargaExportFilters = {
  status?: string
  kamarId?: string
  q?: string
}

export type InventarisExportFilters = {
  lokasi?: string
  kategori?: string
  kondisi?: string
  q?: string
}

export type ImporExportFilterMap = {
  warga: WargaExportFilters
  inventaris: InventarisExportFilters
}

function appendFilter(search: URLSearchParams, key: string, value: string | undefined) {
  const trimmed = value?.trim()
  if (trimmed) search.set(key, trimmed)
}

export function buildWargaExportQuery(filters: WargaExportFilters): string {
  const search = new URLSearchParams()
  appendFilter(search, 'status', filters.status)
  appendFilter(search, 'kamar_id', filters.kamarId)
  appendFilter(search, 'q', filters.q)
  search.set('format', IMPOR_EXPORT_FORMAT)
  return search.toString()
}

export function buildInventarisExportQuery(filters: InventarisExportFilters): string {
  const search = new URLSearchParams()
  appendFilter(search, 'lokasi', filters.lokasi)
  appendFilter(search, 'kategori', filters.kategori)
  appendFilter(search, 'kondisi', filters.kondisi)
  appendFilter(search, 'q', filters.q)
  search.set('format', IMPOR_EXPORT_FORMAT)
  return search.toString()
}

export async function downloadImporTemplate(jenis: ImporJenis): Promise<Blob> {
  return apiClient.download(`/impor/template?jenis=${encodeURIComponent(jenis)}`)
}

export async function importImporFile(jenis: ImporJenis, file: File): Promise<ImportResult> {
  const body = new FormData()
  body.append('file', file, file.name)
  const response = await apiClient.request<{ data: ImportResult }>(`/impor/${jenis}`, {
    method: 'POST',
    body,
  })
  return response.data
}

export async function exportWargaExcel(filters: WargaExportFilters): Promise<Blob> {
  return apiClient.download(`/export/warga?${buildWargaExportQuery(filters)}`)
}

export async function exportInventarisExcel(filters: InventarisExportFilters): Promise<Blob> {
  return apiClient.download(`/export/inventaris?${buildInventarisExportQuery(filters)}`)
}
