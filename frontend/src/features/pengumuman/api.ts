import { apiClient } from '@/lib/api-client'

export type Pengumuman = {
  id: string
  asrama_id: string
  asrama_nama: string
  judul: string
  isi: string
  is_published: boolean
  published_at: string | null
  created_by: string
  pembuat_nama: string
  created_at: string
  updated_at: string
}

export type PengumumanListMeta = {
  page: number
  per_page: number
  total: number
}

export type PengumumanListResponse = {
  items: Pengumuman[]
  meta: PengumumanListMeta
}

export type PengumumanListParams = {
  page?: number
  per_page?: number
}

export type PengumumanPayload = {
  judul: string
  isi: string
}

export async function listPengumuman(
  params: PengumumanListParams = {},
): Promise<PengumumanListResponse> {
  const search = new URLSearchParams()
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: PengumumanListResponse }>(
    `/pengumuman${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function createPengumuman(payload: PengumumanPayload): Promise<Pengumuman> {
  const response = await apiClient.post<{ data: Pengumuman }>('/pengumuman', payload)
  return response.data
}

export async function updatePengumuman(
  id: string,
  payload: Partial<PengumumanPayload>,
): Promise<Pengumuman> {
  const response = await apiClient.patch<{ data: Pengumuman }>(`/pengumuman/${id}`, payload)
  return response.data
}

export async function deletePengumuman(id: string): Promise<void> {
  await apiClient.request<{ data: { id: string; deleted: boolean } }>(`/pengumuman/${id}`, {
    method: 'DELETE',
  })
}

export async function publishPengumuman(id: string): Promise<Pengumuman> {
  const response = await apiClient.post<{ data: Pengumuman }>(`/pengumuman/${id}/publish`)
  return response.data
}

export async function unpublishPengumuman(id: string): Promise<Pengumuman> {
  const response = await apiClient.post<{ data: Pengumuman }>(`/pengumuman/${id}/unpublish`)
  return response.data
}
