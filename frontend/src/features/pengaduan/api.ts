import { apiClient } from '@/lib/api-client'

export type StatusPengaduan = 'baru' | 'diproses' | 'selesai' | 'ditolak'

export type Pengaduan = {
  id: string
  asrama_id: string
  asrama_nama: string
  kamar_id: string | null
  kamar_kode: string
  judul: string
  kategori: string
  deskripsi: string
  status: StatusPengaduan
  tanggapan: string | null
  foto_url: string | null
  dilaporkan_oleh: string
  dilaporkan_oleh_nama: string
  ditangani_oleh: string | null
  ditangani_oleh_nama: string
  created_at: string
  updated_at: string
}

export type PengaduanListMeta = {
  page: number
  per_page: number
  total: number
}

export type PengaduanListResponse = {
  items: Pengaduan[]
  meta: PengaduanListMeta
}

export type PengaduanListParams = {
  status?: StatusPengaduan
  kategori?: string
  kamar_id?: string
  q?: string
  tanggal_dari?: string
  tanggal_sampai?: string
  page?: number
  per_page?: number
}

export type PengaduanPayload = {
  judul: string
  kategori: string
  deskripsi: string
  kamar_id: string | null
}

export type PengaduanStatusPayload = {
  status: StatusPengaduan
  tanggapan: string
}

export type KamarOption = {
  id: string
  asrama_id: string
  kode: string
  is_active: boolean
  asrama_nama?: string
}

export async function listPengaduan(
  params: PengaduanListParams = {},
): Promise<PengaduanListResponse> {
  const search = new URLSearchParams()
  if (params.status) search.set('status', params.status)
  if (params.kategori) search.set('kategori', params.kategori)
  if (params.kamar_id) search.set('kamar_id', params.kamar_id)
  if (params.q) search.set('q', params.q)
  if (params.tanggal_dari) search.set('tanggal_dari', params.tanggal_dari)
  if (params.tanggal_sampai) search.set('tanggal_sampai', params.tanggal_sampai)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: PengaduanListResponse }>(
    `/pengaduan${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function getPengaduan(id: string): Promise<Pengaduan> {
  const response = await apiClient.get<{ data: Pengaduan }>(`/pengaduan/${id}`)
  return response.data
}

function buildPengaduanFormData(payload: PengaduanPayload, foto: File): FormData {
  const formData = new FormData()
  formData.append('judul', payload.judul)
  formData.append('kategori', payload.kategori)
  formData.append('deskripsi', payload.deskripsi)
  if (payload.kamar_id) formData.append('kamar_id', payload.kamar_id)
  formData.append('foto', foto)
  return formData
}

export async function createPengaduan(
  payload: PengaduanPayload,
  foto?: File | null,
): Promise<Pengaduan> {
  if (foto) {
    const response = await apiClient.request<{ data: Pengaduan }>('/pengaduan', {
      method: 'POST',
      body: buildPengaduanFormData(payload, foto),
    })
    return response.data
  }
  const response = await apiClient.post<{ data: Pengaduan }>('/pengaduan', payload)
  return response.data
}

export async function updatePengaduan(id: string, payload: PengaduanPayload): Promise<Pengaduan> {
  const response = await apiClient.patch<{ data: Pengaduan }>(`/pengaduan/${id}`, payload)
  return response.data
}

export async function updatePengaduanStatus(
  id: string,
  payload: PengaduanStatusPayload,
): Promise<Pengaduan> {
  const response = await apiClient.patch<{ data: Pengaduan }>(`/pengaduan/${id}/status`, payload)
  return response.data
}

export async function uploadPengaduanFoto(id: string, file: File): Promise<Pengaduan> {
  const formData = new FormData()
  formData.append('foto', file)
  const response = await apiClient.request<{ data: Pengaduan }>(`/pengaduan/${id}/foto`, {
    method: 'POST',
    body: formData,
  })
  return response.data
}

export async function downloadPengaduanFoto(id: string): Promise<Blob> {
  return apiClient.download(`/pengaduan/${id}/foto`)
}

export async function listPengaduanKamarOptions(): Promise<KamarOption[]> {
  const response = await apiClient.get<{ data: { items: KamarOption[] } }>(
    '/kamars?page=1&per_page=100',
  )
  return response.data.items
}
