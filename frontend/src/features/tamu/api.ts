import { apiClient } from '@/lib/api-client'

export type Tamu = {
  id: string
  asrama_id: string
  asrama_nama: string
  nama: string
  no_hp: string
  asal: string
  tujuan: string
  warga_id: string | null
  warga_nama: string
  waktu_masuk: string
  waktu_keluar: string | null
  catatan: string
  dicatat_oleh: string
  pencatat_nama: string
  created_at: string
  updated_at: string
}

export type TamuWargaOption = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
  asrama_id: string
  asrama_nama: string
}

export type TamuListMeta = {
  page: number
  per_page: number
  total: number
}

export type TamuListResponse = {
  items: Tamu[]
  meta: TamuListMeta
}

export type TamuListParams = {
  tanggal_dari?: string
  tanggal_sampai?: string
  page?: number
  per_page?: number
}

export type TamuPayload = {
  nama: string
  no_hp: string
  asal: string
  tujuan: string
  warga_id: string | null
  catatan: string
}

export type TamuCheckOutPayload = {
  waktu_keluar: string
  catatan: string
}

export async function listTamu(params: TamuListParams = {}): Promise<TamuListResponse> {
  const search = new URLSearchParams()
  if (params.tanggal_dari) search.set('tanggal_dari', params.tanggal_dari)
  if (params.tanggal_sampai) search.set('tanggal_sampai', params.tanggal_sampai)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: TamuListResponse }>(
    `/tamu${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function listTamuWargaOptions(): Promise<TamuWargaOption[]> {
  const response = await apiClient.get<{ data: { items: TamuWargaOption[] } }>('/tamu/warga')
  return response.data.items
}

export async function createTamu(payload: TamuPayload): Promise<Tamu> {
  const response = await apiClient.post<{ data: Tamu }>('/tamu', payload)
  return response.data
}

export async function updateTamu(
  id: string,
  payload: Partial<TamuPayload> & Partial<TamuCheckOutPayload>,
): Promise<Tamu> {
  const response = await apiClient.patch<{ data: Tamu }>(`/tamu/${id}`, payload)
  return response.data
}
