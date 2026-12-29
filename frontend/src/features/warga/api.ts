import { apiClient } from '@/lib/api-client'

export const WARGA_STATUSES = ['active', 'moved_out'] as const
export type WargaStatus = (typeof WARGA_STATUSES)[number]

export type Warga = {
  id: string
  asrama_id: string
  user_id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: string
  asal_daerah: string
  status_pelajar: string
  is_active: boolean
  kamar_id: string | null
  kamar_kode: string
  status: WargaStatus
  check_in_at: string
  check_out_at: string | null
  created_at: string
  updated_at: string
}

export type MutasiKamar = {
  id: string
  penghuni_id: string
  kamar_asal_id: string
  kamar_asal_kode: string
  kamar_tujuan_id: string
  kamar_tujuan_kode: string
  alasan: string
  dipindahkan_oleh: string
  nama_pelaku: string
  created_at: string
}

export type WargaDetail = Warga & {
  riwayat_mutasi: MutasiKamar[]
}

export type WargaListMeta = {
  page: number
  per_page: number
  total: number
}

export type WargaListResponse = {
  items: Warga[]
  meta: WargaListMeta
}

export type WargaListParams = {
  status?: WargaStatus | ''
  kamarId?: string
  q?: string
  page?: number
  per_page?: number
}

export async function listWarga(params: WargaListParams = {}): Promise<WargaListResponse> {
  const search = new URLSearchParams()
  if (params.status) search.set('status', params.status)
  if (params.kamarId) search.set('kamar_id', params.kamarId)
  if (params.q) search.set('q', params.q)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: WargaListResponse }>(
    `/warga${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function getWarga(id: string): Promise<WargaDetail> {
  const response = await apiClient.get<{ data: WargaDetail }>(`/warga/${id}`)
  return response.data
}

export async function checkInWarga(id: string, kamarId: string): Promise<WargaDetail> {
  const response = await apiClient.post<{ data: WargaDetail }>(`/warga/${id}/check-in`, {
    kamar_id: kamarId,
  })
  return response.data
}

export async function checkOutWarga(id: string): Promise<WargaDetail> {
  const response = await apiClient.post<{ data: WargaDetail }>(`/warga/${id}/check-out`)
  return response.data
}

export async function pindahKamarWarga(
  id: string,
  kamarTujuanId: string,
  alasan: string,
): Promise<WargaDetail> {
  const response = await apiClient.post<{ data: WargaDetail }>(`/warga/${id}/pindah-kamar`, {
    kamar_tujuan_id: kamarTujuanId,
    alasan,
  })
  return response.data
}
