import { apiClient } from '@/lib/api-client'

export type InventarisKondisi = 'baik' | 'rusak_ringan' | 'rusak_berat'
export type InventarisLokasi = 'umum' | 'kamar'
export type InventarisSort = 'nama_asc' | 'nama_desc' | 'terbaru' | 'terlama'

export type Inventaris = {
  id: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  nama: string
  kategori: string
  jumlah: number
  kondisi: InventarisKondisi
  catatan: string
  created_at: string
  updated_at: string
}

export type InventarisListMeta = {
  page: number
  per_page: number
  total: number
}

export type InventarisListResponse = {
  items: Inventaris[]
  meta: InventarisListMeta
}

export type InventarisListParams = {
  kamarId?: string
  lokasi?: InventarisLokasi
  kategori?: string
  kondisi?: InventarisKondisi
  q?: string
  sort?: InventarisSort
  page?: number
  per_page?: number
}

export type InventarisPayload = {
  kamar_id: string | null
  nama: string
  kategori: string
  jumlah: number
  kondisi: InventarisKondisi
  catatan: string
}

export type KamarOption = {
  id: string
  asrama_id: string
  asrama_nama: string
  kode: string
  kapasitas: number
}

export async function listInventaris(
  params: InventarisListParams = {},
): Promise<InventarisListResponse> {
  const search = new URLSearchParams()
  if (params.kamarId) search.set('kamar_id', params.kamarId)
  if (params.lokasi) search.set('lokasi', params.lokasi)
  if (params.kategori) search.set('kategori', params.kategori)
  if (params.kondisi) search.set('kondisi', params.kondisi)
  if (params.q) search.set('q', params.q)
  if (params.sort) search.set('sort', params.sort)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: InventarisListResponse }>(
    `/inventaris${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function listKamarOptions(): Promise<KamarOption[]> {
  const response = await apiClient.get<{ data: { items: KamarOption[] } }>('/inventaris/kamars')
  return response.data.items
}

export async function createInventaris(payload: InventarisPayload): Promise<Inventaris> {
  const response = await apiClient.post<{ data: Inventaris }>('/inventaris', payload)
  return response.data
}

export async function updateInventaris(
  id: string,
  payload: Partial<InventarisPayload>,
): Promise<Inventaris> {
  const response = await apiClient.patch<{ data: Inventaris }>(`/inventaris/${id}`, payload)
  return response.data
}

export async function deleteInventaris(id: string): Promise<void> {
  await apiClient.request<{ data: { id: string; deleted: boolean } }>(`/inventaris/${id}`, {
    method: 'DELETE',
  })
}
