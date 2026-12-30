import { apiClient } from '@/lib/api-client'

export type PenggunaKeanggotaan = {
  asrama_id: string | null
  asrama_nama: string
  role_id: string
  role_nama: string
  role_slug: string
}

export type Pengguna = {
  id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: '' | 'L' | 'P'
  asal_daerah: string
  status_pelajar: 'pelajar' | 'mahasiswa' | 'lainnya'
  is_active: boolean
  is_super_admin: boolean
  keanggotaan: PenggunaKeanggotaan[]
  created_at: string
  updated_at: string
}

export type PenggunaListMeta = {
  page: number
  per_page: number
  total: number
}

export type PenggunaListResponse = {
  items: Pengguna[]
  meta: PenggunaListMeta
}

export type PenggunaListParams = {
  q?: string
  status?: 'active' | 'inactive'
  asrama_id?: string
  page?: number
  per_page?: number
}

export type CreatePenggunaPayload = {
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: '' | 'L' | 'P'
  asal_daerah: string
  status_pelajar: 'pelajar' | 'mahasiswa' | 'lainnya'
}

export type CreatePenggunaResponse = Pengguna & {
  password_sementara: string
}

export type ResetPasswordResponse = {
  id: string
  password_sementara: string
  revoked_sessions: number
}

export type RevokeSessionsResponse = {
  id: string
  revoked_sessions: number
}

export async function listPengguna(params: PenggunaListParams = {}): Promise<PenggunaListResponse> {
  const search = new URLSearchParams()
  if (params.q) search.set('q', params.q)
  if (params.status) search.set('status', params.status)
  if (params.asrama_id) search.set('asrama_id', params.asrama_id)
  if (params.page) search.set('page', String(params.page))
  if (params.per_page) search.set('per_page', String(params.per_page))
  const query = search.toString()
  const response = await apiClient.get<{ data: PenggunaListResponse }>(
    `/pengguna${query ? `?${query}` : ''}`,
  )
  return response.data
}

export async function createPengguna(
  payload: CreatePenggunaPayload,
): Promise<CreatePenggunaResponse> {
  const response = await apiClient.post<{ data: CreatePenggunaResponse }>('/pengguna', payload)
  return response.data
}

export async function resetPasswordPengguna(id: string): Promise<ResetPasswordResponse> {
  const response = await apiClient.post<{ data: ResetPasswordResponse }>(
    `/pengguna/${id}/reset-password`,
  )
  return response.data
}

export async function setPenggunaActive(id: string, active: boolean): Promise<Pengguna> {
  const response = await apiClient.post<{ data: Pengguna }>(
    `/pengguna/${id}/${active ? 'aktif' : 'nonaktif'}`,
  )
  return response.data
}

export async function revokePenggunaSessions(id: string): Promise<RevokeSessionsResponse> {
  const response = await apiClient.post<{ data: RevokeSessionsResponse }>(
    `/pengguna/${id}/revoke-sessions`,
  )
  return response.data
}
