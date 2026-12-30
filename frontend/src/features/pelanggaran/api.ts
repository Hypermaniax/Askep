import { apiClient } from '@/lib/api-client'

export type Pelanggaran = {
  id: string
  asrama_id: string
  asrama_nama: string
  user_id: string
  warga_nama: string
  jenis: string
  tanggal: string
  deskripsi: string
  sanksi: string | null
  dicatat_oleh: string
  dicatat_oleh_nama: string
  created_at: string
  updated_at: string
}

export type PelanggaranListMeta = {
  page: number
  per_page: number
  total: number
}

export type PelanggaranListResponse = {
  items: Pelanggaran[]
  meta: PelanggaranListMeta
}

export type PelanggaranListParams = {
  user_id?: string
  jenis?: string
  q?: string
  tanggal_dari?: string
  tanggal_sampai?: string
  page?: number
  per_page?: number
}

export type PelanggaranPayload = {
  user_id: string
  jenis: string
  tanggal: string
  deskripsi: string
  sanksi: string | null
}

export type PelanggaranWargaOption = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
  is_active?: boolean
}

type WargaPageResponse = {
  items: PelanggaranWargaOption[]
  meta: PelanggaranListMeta
}

function buildListQuery(params: PelanggaranListParams, includeUser: boolean): URLSearchParams {
  const search = new URLSearchParams()
  if (includeUser && params.user_id) search.set('user_id', params.user_id)
  if (params.jenis) search.set('jenis', params.jenis)
  if (params.q) search.set('q', params.q)
  if (params.tanggal_dari) search.set('tanggal_dari', params.tanggal_dari)
  if (params.tanggal_sampai) search.set('tanggal_sampai', params.tanggal_sampai)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  return search
}

export async function listPelanggaran(
  params: PelanggaranListParams = {},
): Promise<PelanggaranListResponse> {
  const query = buildListQuery(params, true).toString()
  const response = await apiClient.get<{ data: PelanggaranListResponse }>(
    `/pelanggaran${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function listPelanggaranSaya(
  params: PelanggaranListParams = {},
): Promise<PelanggaranListResponse> {
  const query = buildListQuery(params, false).toString()
  const response = await apiClient.get<{ data: PelanggaranListResponse }>(
    `/pelanggaran/saya${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function getPelanggaran(id: string): Promise<Pelanggaran> {
  const response = await apiClient.get<{ data: Pelanggaran }>(`/pelanggaran/${id}`)
  return response.data
}

export async function createPelanggaran(payload: PelanggaranPayload): Promise<Pelanggaran> {
  const response = await apiClient.post<{ data: Pelanggaran }>('/pelanggaran', payload)
  return response.data
}

export async function updatePelanggaran(
  id: string,
  payload: PelanggaranPayload,
): Promise<Pelanggaran> {
  const response = await apiClient.patch<{ data: Pelanggaran }>(`/pelanggaran/${id}`, payload)
  return response.data
}

export async function deletePelanggaran(id: string): Promise<void> {
  await apiClient.request<{ data: { id: string; deleted: boolean } }>(`/pelanggaran/${id}`, {
    method: 'DELETE',
  })
}

async function listWargaPage(page: number): Promise<WargaPageResponse> {
  const response = await apiClient.get<{ data: WargaPageResponse }>(
    `/warga?status=active&page=${page}&per_page=100`,
  )
  return response.data
}

export async function listPelanggaranWargaOptions(): Promise<PelanggaranWargaOption[]> {
  const first = await listWargaPage(1)
  const totalPages = Math.max(1, Math.ceil(first.meta.total / 100))
  const rest = await Promise.all(
    Array.from({ length: totalPages - 1 }, (_, index) => listWargaPage(index + 2)),
  )
  const byId = new Map<string, PelanggaranWargaOption>()
  for (const page of [first, ...rest]) {
    for (const item of page.items) {
      if (item.is_active === false) continue
      if (!byId.has(item.user_id)) byId.set(item.user_id, item)
    }
  }
  return Array.from(byId.values())
}
