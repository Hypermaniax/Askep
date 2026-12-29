import { apiClient } from '@/lib/api-client'

export type Asrama = {
  id: string
  nama: string
  jenis: 'putra' | 'putri'
  alamat: string
  aturan_keanggotaan: string
  iuran_nominal: number
  periode_tagihan: 'bulanan' | 'triwulanan' | 'semesteran' | 'tahunan'
  tanggal_jatuh_tempo: number
  syarat_asal_daerah: string | null
  wajib_status_pelajar: boolean
  dokumen_wajib: string[]
  pendaftaran_dibuka: boolean
  is_active: boolean
  created_at: string
  updated_at: string
}

export type AsramaPayload = {
  nama: string
  jenis: 'putra' | 'putri'
  alamat: string
  aturan_keanggotaan: string
  iuran_nominal: number
  periode_tagihan: 'bulanan' | 'triwulanan' | 'semesteran' | 'tahunan'
  tanggal_jatuh_tempo: number
  syarat_asal_daerah: string | null
  wajib_status_pelajar: boolean
  dokumen_wajib: string[]
  pendaftaran_dibuka: boolean
  is_active: boolean
}

export async function listAsramas(): Promise<Asrama[]> {
  const response = await apiClient.get<{ data: Asrama[] }>('/asramas')
  return response.data
}

export async function createAsrama(payload: AsramaPayload): Promise<Asrama> {
  const response = await apiClient.post<{ data: Asrama }>('/asramas', payload)
  return response.data
}

export async function updateAsrama(id: string, payload: AsramaPayload): Promise<Asrama> {
  const response = await apiClient.patch<{ data: Asrama }>(`/asramas/${id}`, payload)
  return response.data
}

export async function deleteAsrama(id: string): Promise<void> {
  await apiClient.request<{ data: { status: string } }>(`/asramas/${id}`, { method: 'DELETE' })
}
