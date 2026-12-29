import { apiClient } from '@/lib/api-client'

export type StatusKehadiran = 'hadir' | 'izin' | 'sakit' | 'alpa'

export type WargaOption = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
}

export type AbsensiWargaItem = {
  user_id: string
  nama: string
  email: string
  kamar_kode: string
  status: StatusKehadiran | null
  dicatat_at: string | null
}

export type RekapKehadiran = {
  total_warga: number
  hadir: number
  izin: number
  sakit: number
  alpa: number
  jumlah_belum_ditandai: number
  belum_ditandai: WargaOption[]
}

export type AbsensiResponse = {
  id: string
  kegiatan_id: string
  user_id: string
  user_nama: string
  user_email: string
  status: StatusKehadiran
  dicatat_oleh: string
  pencatat_nama: string
  dicatat_at: string
  updated_at: string
}

export type Kegiatan = {
  id: string
  asrama_id: string
  asrama_nama: string
  nama: string
  deskripsi: string
  tanggal: string
  waktu_mulai: string
  waktu_selesai: string | null
  lokasi: string | null
  tampil_di_publik: boolean
  cover_url: string | null
  created_at: string
  updated_at: string
  kehadiran_saya?: StatusKehadiran
  rekap?: RekapKehadiran
  warga?: AbsensiWargaItem[]
  absensi?: AbsensiResponse[]
}

export type KegiatanListMeta = {
  page: number
  per_page: number
  total: number
}

export type KegiatanListResponse = {
  items: Kegiatan[]
  meta: KegiatanListMeta
}

export type KegiatanListParams = {
  tanggal_dari?: string
  tanggal_sampai?: string
  q?: string
  tampil_di_publik?: boolean
  page?: number
  per_page?: number
}

export type KegiatanPayload = {
  nama: string
  deskripsi: string
  tanggal: string
  waktu_mulai: string
  waktu_selesai: string
  lokasi: string
  tampil_di_publik: boolean
}

export async function listKegiatan(params: KegiatanListParams = {}): Promise<KegiatanListResponse> {
  const search = new URLSearchParams()
  if (params.tanggal_dari) search.set('tanggal_dari', params.tanggal_dari)
  if (params.tanggal_sampai) search.set('tanggal_sampai', params.tanggal_sampai)
  if (params.q) search.set('q', params.q)
  if (params.tampil_di_publik !== undefined) {
    search.set('tampil_di_publik', String(params.tampil_di_publik))
  }
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: KegiatanListResponse }>(
    `/kegiatan${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function getKegiatan(id: string): Promise<Kegiatan> {
  const response = await apiClient.get<{ data: Kegiatan }>(`/kegiatan/${id}`)
  return response.data
}

export async function createKegiatan(payload: KegiatanPayload): Promise<Kegiatan> {
  const response = await apiClient.post<{ data: Kegiatan }>('/kegiatan', payload)
  return response.data
}

export async function updateKegiatan(
  id: string,
  payload: Partial<KegiatanPayload>,
): Promise<Kegiatan> {
  const response = await apiClient.patch<{ data: Kegiatan }>(`/kegiatan/${id}`, payload)
  return response.data
}

export async function deleteKegiatan(id: string): Promise<void> {
  await apiClient.request<{ data: { id: string; deleted: boolean } }>(`/kegiatan/${id}`, {
    method: 'DELETE',
  })
}

export async function uploadKegiatanCover(id: string, file: File): Promise<Kegiatan> {
  const formData = new FormData()
  formData.append('file', file)
  const response = await apiClient.post<{ data: Kegiatan }>(`/kegiatan/${id}/cover`, formData)
  return response.data
}

export async function deleteKegiatanCover(id: string): Promise<Kegiatan> {
  const response = await apiClient.request<{ data: Kegiatan }>(`/kegiatan/${id}/cover`, {
    method: 'DELETE',
  })
  return response.data
}

export async function downloadKegiatanCover(id: string): Promise<Blob> {
  return apiClient.download(`/kegiatan/${id}/cover`)
}

export async function upsertAbsensi(
  kegiatanId: string,
  userId: string,
  status: StatusKehadiran,
): Promise<AbsensiResponse> {
  const response = await apiClient.put<{ data: AbsensiResponse }>(
    `/kegiatan/${kegiatanId}/absensi/${userId}`,
    { status },
  )
  return response.data
}
