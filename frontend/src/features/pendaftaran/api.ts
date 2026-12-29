import { apiClient } from '@/lib/api-client'

export const PENDAFTARAN_STATUSES = ['pending', 'approved', 'rejected'] as const
export type PendaftaranStatus = (typeof PENDAFTARAN_STATUSES)[number]

export type DokumenPendaftaran = {
  id: string
  jenis: string
  nama_asli: string
  mime: string
  ukuran_bytes: number
  uploaded_at: string
  download_url: string
}

export type Pendaftaran = {
  id: string
  asrama_id: string
  asrama_nama: string
  asrama_jenis: string
  user_id: string
  user_nama: string
  user_email: string
  user_no_hp: string
  user_jenis_kelamin: string
  user_asal_daerah: string
  user_status_pelajar: string
  alamat: string
  catatan: string
  status: PendaftaranStatus
  alasan_penolakan: string | null
  reviewed_by: string | null
  reviewed_at: string | null
  created_at: string
  updated_at: string
  dokumen: DokumenPendaftaran[]
}

export type AsramaOption = {
  id: string
  nama: string
  jenis: string
  alamat: string
  aturan_keanggotaan: string
  iuran_nominal: number
  periode_tagihan: string
  syarat_asal_daerah: string | null
  wajib_status_pelajar: boolean
  dokumen_wajib: string[]
  pendaftaran_dibuka: boolean
}

export type PendaftaranSayaResponse = {
  pendaftaran: Pendaftaran | null
  riwayat: Pendaftaran[]
  asramas: AsramaOption[]
}

export type PendaftaranListMeta = {
  page: number
  per_page: number
  total: number
}

export type PendaftaranListResponse = {
  items: Pendaftaran[]
  meta: PendaftaranListMeta
}

export type PendaftaranListParams = {
  status?: PendaftaranStatus | ''
  page?: number
  per_page?: number
}

export type DokumenUpload = {
  jenis: string
  file: File
}

export type SubmitPendaftaranPayload = {
  asrama_id: string
  alamat: string
  catatan: string
  dokumen: DokumenUpload[]
}

export async function getPendaftaranSaya(): Promise<PendaftaranSayaResponse> {
  const response = await apiClient.get<{ data: PendaftaranSayaResponse }>('/pendaftaran/saya')
  return response.data
}

export async function submitPendaftaran(payload: SubmitPendaftaranPayload): Promise<Pendaftaran> {
  const form = new FormData()
  form.append('asrama_id', payload.asrama_id)
  form.append('alamat', payload.alamat)
  form.append('catatan', payload.catatan)
  for (const dokumen of payload.dokumen) {
    form.append(dokumen.jenis, dokumen.file, dokumen.file.name)
  }
  const response = await apiClient.request<{ data: Pendaftaran }>('/pendaftaran', {
    method: 'POST',
    body: form,
  })
  return response.data
}

export async function changePendaftaranAsrama(asramaId: string): Promise<Pendaftaran> {
  const response = await apiClient.patch<{ data: Pendaftaran }>('/pendaftaran/saya/asrama', {
    asrama_id: asramaId,
  })
  return response.data
}

export async function listPendaftaran(
  params: PendaftaranListParams = {},
): Promise<PendaftaranListResponse> {
  const search = new URLSearchParams()
  if (params.status) search.set('status', params.status)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: PendaftaranListResponse }>(
    `/pendaftaran${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function approvePendaftaran(id: string): Promise<Pendaftaran> {
  const response = await apiClient.post<{ data: Pendaftaran }>(`/pendaftaran/${id}/approve`)
  return response.data
}

export async function rejectPendaftaran(id: string, alasanPenolakan: string): Promise<Pendaftaran> {
  const response = await apiClient.post<{ data: Pendaftaran }>(`/pendaftaran/${id}/reject`, {
    alasan_penolakan: alasanPenolakan,
  })
  return response.data
}

export async function downloadPendaftaranDokumen(id: string): Promise<Blob> {
  return apiClient.download(`/pendaftaran/dokumen/${id}`)
}
