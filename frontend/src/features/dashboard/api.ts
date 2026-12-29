import { apiClient } from '@/lib/api-client'

export type DashboardMode = 'asrama' | 'semua_asrama' | 'calon_warga'

export type DashboardAsrama = {
  id: string
  nama: string
  jenis: string
}

export type DashboardRingkasan = {
  pendaftaran_pending?: number
  penghuni_aktif?: number
  kamar_aktif?: number
  kamar_terpakai?: number
  kapasitas_kamar?: number
  penghuni_berkamar?: number
  tagihan_belum_lunas?: number
  cakupan_tagihan?: 'asrama' | 'pribadi'
  pembayaran_pending?: number
  inventaris_rusak?: number
  kegiatan_terdekat?: number
}

export type DashboardPerAsrama = {
  asrama: DashboardAsrama
  ringkasan: DashboardRingkasan
}

export type DashboardPendaftaranStatus = {
  id: string
  asrama_id: string
  asrama_nama: string
  status: 'pending' | 'approved' | 'rejected'
  catatan: string
  alasan_penolakan: string | null
  reviewed_at: string | null
  created_at: string
  updated_at: string
}

export type DashboardResponse = {
  mode: DashboardMode
  asrama?: DashboardAsrama
  ringkasan?: DashboardRingkasan
  per_asrama?: DashboardPerAsrama[]
  pendaftaran?: DashboardPendaftaranStatus
}

export async function getDashboard(): Promise<DashboardResponse> {
  const response = await apiClient.get<{ data: DashboardResponse }>('/dashboard')
  return response.data
}
