import { apiClient } from '@/lib/api-client'

export const TAGIHAN_STATUSES = ['unpaid', 'pending_verification', 'paid'] as const
export type TagihanStatus = (typeof TAGIHAN_STATUSES)[number]

export const PEMBAYARAN_STATUSES = ['pending', 'verified', 'rejected'] as const
export type PembayaranStatus = (typeof PEMBAYARAN_STATUSES)[number]

export type PembayaranSummary = {
  id: string
  nominal: number
  status: PembayaranStatus
  catatan: string
  catatan_verifikasi: string | null
  nama_asli: string
  mime: string
  ukuran_bytes: number
  verified_by: string | null
  verified_at: string | null
  created_at: string
  updated_at: string
  download_url: string
}

export type Tagihan = {
  id: string
  asrama_id: string
  asrama_nama: string
  penghuni_id: string
  user_id: string
  user_nama: string
  user_email: string
  kamar_kode: string
  periode: string
  nominal: number
  jatuh_tempo: string
  status: TagihanStatus
  created_at: string
  updated_at: string
  pembayaran: PembayaranSummary[]
}

export type Pembayaran = {
  id: string
  tagihan_id: string
  asrama_id: string
  asrama_nama: string
  penghuni_id: string
  user_id: string
  user_nama: string
  user_email: string
  kamar_kode: string
  periode: string
  nominal: number
  jatuh_tempo: string
  tagihan_status: TagihanStatus
  status: PembayaranStatus
  catatan: string
  catatan_verifikasi: string | null
  nama_asli: string
  mime: string
  ukuran_bytes: number
  verified_by: string | null
  verified_at: string | null
  created_at: string
  updated_at: string
  download_url: string
}

export type ListMeta = {
  page: number
  per_page: number
  total: number
}

export type TagihanListResponse = {
  items: Tagihan[]
  meta: ListMeta
}

export type PembayaranListResponse = {
  items: Pembayaran[]
  meta: ListMeta
}

export type TagihanListParams = {
  status?: TagihanStatus | ''
  periode?: string
  warga?: string
  page?: number
  per_page?: number
}

export type PembayaranListParams = {
  status?: PembayaranStatus | ''
  periode?: string
  warga?: string
  page?: number
  per_page?: number
}

export type UploadBuktiPayload = {
  file: File
  catatan: string
}

export async function listTagihan(params: TagihanListParams = {}): Promise<TagihanListResponse> {
  const search = new URLSearchParams()
  if (params.status) search.set('status', params.status)
  if (params.periode) search.set('periode', params.periode)
  if (params.warga) search.set('warga', params.warga)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: TagihanListResponse }>(
    `/tagihan${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function uploadPembayaran(
  tagihanId: string,
  payload: UploadBuktiPayload,
): Promise<Pembayaran> {
  const form = new FormData()
  form.append('file', payload.file, payload.file.name)
  form.append('catatan', payload.catatan)
  const response = await apiClient.request<{ data: Pembayaran }>(
    `/tagihan/${tagihanId}/pembayaran`,
    { method: 'POST', body: form },
  )
  return response.data
}

export async function listPembayaran(
  params: PembayaranListParams = {},
): Promise<PembayaranListResponse> {
  const search = new URLSearchParams()
  if (params.status) search.set('status', params.status)
  if (params.periode) search.set('periode', params.periode)
  if (params.warga) search.set('warga', params.warga)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: PembayaranListResponse }>(
    `/pembayaran${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function verifyPembayaran(id: string): Promise<Pembayaran> {
  const response = await apiClient.post<{ data: Pembayaran }>(`/pembayaran/${id}/verify`)
  return response.data
}

export async function rejectPembayaran(id: string, catatan: string): Promise<Pembayaran> {
  const response = await apiClient.post<{ data: Pembayaran }>(`/pembayaran/${id}/reject`, {
    catatan,
  })
  return response.data
}

export async function downloadBuktiPembayaran(id: string): Promise<Blob> {
  return apiClient.download(`/pembayaran/${id}/bukti`)
}
