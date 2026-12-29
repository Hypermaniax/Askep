import { apiClient, ApiError } from '@/lib/api-client'

export type User = {
  id: string
  nama: string
  email: string
  no_hp: string
  jenis_kelamin: '' | 'L' | 'P'
  asal_daerah: string
  status_pelajar: 'pelajar' | 'mahasiswa' | 'lainnya'
  is_active: boolean
  is_super_admin: boolean
  created_at: string
  updated_at: string
}

export type RegisterPayload = {
  nama: string
  email: string
  password: string
  no_hp?: string
  jenis_kelamin?: 'L' | 'P'
  asal_daerah?: string
  status_pelajar?: 'pelajar' | 'mahasiswa' | 'lainnya'
}

export type LoginPayload = {
  email: string
  password: string
}

export type UpdateProfilePayload = {
  nama?: string
  no_hp?: string
  jenis_kelamin?: 'L' | 'P'
  asal_daerah?: string
  status_pelajar?: 'pelajar' | 'mahasiswa' | 'lainnya'
}

export type ChangePasswordPayload = {
  current_password: string
  new_password: string
}

export type MeAsramaItem = {
  id: string
  nama: string
  jenis: string
  role_id: string | null
  role_nama: string | null
  role_slug: string | null
}

export type MeAsramasResponse = {
  is_super_admin: boolean
  asramas: MeAsramaItem[]
}

export type MenuActions = {
  can_view: boolean
  can_manage: boolean
  can_import: boolean
  can_export: boolean
}

export type MeMenuItem = {
  id: string
  kode: string
  label: string
  path: string | null
  ikon: string | null
  urutan: number
  aksi?: MenuActions
  children?: MeMenuItem[]
}

export type MeMenusResponse = {
  asrama_id: string | null
  all_asrama: boolean
  menus: MeMenuItem[]
}

export function isUnauthorizedError(error: unknown): boolean {
  return error instanceof ApiError && error.status === 401
}

export async function registerAccount(payload: RegisterPayload): Promise<User> {
  const response = await apiClient.post<{ data: User }>('/auth/register', payload)
  return response.data
}

export async function login(payload: LoginPayload): Promise<User> {
  const response = await apiClient.post<{ data: User }>('/auth/login', payload)
  return response.data
}

export async function logout(): Promise<void> {
  await apiClient.post<{ data: { status: string } }>('/auth/logout')
}

export async function getMe(): Promise<User> {
  const response = await apiClient.get<{ data: User }>('/me')
  return response.data
}

export async function updateMe(payload: UpdateProfilePayload): Promise<User> {
  const response = await apiClient.patch<{ data: User }>('/me', payload)
  return response.data
}

export async function changePassword(payload: ChangePasswordPayload): Promise<void> {
  await apiClient.post<{ data: { status: string } }>('/me/password', payload)
}

export async function getMeAsramas(): Promise<MeAsramasResponse> {
  const response = await apiClient.get<{ data: MeAsramasResponse }>('/me/asramas')
  return response.data
}

export async function getMeMenus(): Promise<MeMenusResponse> {
  const response = await apiClient.get<{ data: MeMenusResponse }>('/me/menus')
  return response.data
}
