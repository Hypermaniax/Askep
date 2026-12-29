import { apiClient } from '@/lib/api-client'

export type Kamar = {
  id: string
  asrama_id: string
  kode: string
  kapasitas: number
  keterangan: string
  is_active: boolean
  jumlah_penghuni: number
  created_at: string
  updated_at: string
}

export type KamarListMeta = {
  page: number
  per_page: number
  total: number
}

export type KamarListResponse = {
  items: Kamar[]
  meta: KamarListMeta
}

export type KamarListParams = {
  aktif?: boolean
  q?: string
  page?: number
  per_page?: number
}

export type KamarPayload = {
  kode: string
  kapasitas: number
  keterangan: string
  is_active: boolean
}

export type KamarUpdatePayload = Partial<KamarPayload>

export async function listKamars(params: KamarListParams = {}): Promise<KamarListResponse> {
  const search = new URLSearchParams()
  if (params.aktif !== undefined) search.set('is_active', String(params.aktif))
  if (params.q) search.set('q', params.q)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: KamarListResponse }>(
    `/kamars${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function getKamar(id: string): Promise<Kamar> {
  const response = await apiClient.get<{ data: Kamar }>(`/kamars/${id}`)
  return response.data
}

export async function createKamar(payload: KamarPayload): Promise<Kamar> {
  const response = await apiClient.post<{ data: Kamar }>('/kamars', payload)
  return response.data
}

export async function updateKamar(id: string, payload: KamarUpdatePayload): Promise<Kamar> {
  const response = await apiClient.patch<{ data: Kamar }>(`/kamars/${id}`, payload)
  return response.data
}
