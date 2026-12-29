import { apiClient } from '@/lib/api-client'

export type Role = {
  id: string
  asrama_id: string | null
  nama: string
  slug: string
  deskripsi: string
  is_locked: boolean
}

export type RolePayload = {
  nama: string
  slug: string
  deskripsi: string
}

export type RoleMenuAccess = {
  menu_id: string
  kode: string
  label: string
  path: string | null
  ikon: string | null
  urutan: number
  is_active: boolean
  can_view: boolean
  can_manage: boolean
  can_import: boolean
  can_export: boolean
}

export type RoleMenusResponse = {
  role: Role
  menus: RoleMenuAccess[]
}

export type RoleMenuGrant = {
  menu_id: string
  can_view: boolean
  can_manage: boolean
  can_import: boolean
  can_export: boolean
}

export type RoleMember = {
  id: string
  user_id: string
  nama: string
  email: string
  role_id: string
  role_nama: string
  role_slug: string
  created_at: string
}

export type MenuItem = {
  id: string
  parent_id: string | null
  kode: string
  label: string
  path: string | null
  ikon: string | null
  urutan: number
  is_active: boolean
}

export async function listRoles(asramaId: string): Promise<Role[]> {
  const response = await apiClient.get<{ data: Role[] }>(`/asramas/${asramaId}/roles`)
  return response.data
}

export async function createRole(asramaId: string, payload: RolePayload): Promise<Role> {
  const response = await apiClient.post<{ data: Role }>(`/asramas/${asramaId}/roles`, payload)
  return response.data
}

export async function updateRole(roleId: string, payload: RolePayload): Promise<Role> {
  const response = await apiClient.patch<{ data: Role }>(`/roles/${roleId}`, payload)
  return response.data
}

export async function deleteRole(roleId: string): Promise<void> {
  await apiClient.request<{ data: { status: string } }>(`/roles/${roleId}`, { method: 'DELETE' })
}

export async function getRoleMenus(roleId: string): Promise<RoleMenusResponse> {
  const response = await apiClient.get<{ data: RoleMenusResponse }>(`/roles/${roleId}/menus`)
  return response.data
}

export async function replaceRoleMenus(roleId: string, menus: RoleMenuGrant[]): Promise<void> {
  await apiClient.put<{ data: { status: string } }>(`/roles/${roleId}/menus`, { menus })
}

export async function listRoleMembers(roleId: string): Promise<RoleMember[]> {
  const response = await apiClient.get<{ data: RoleMember[] }>(`/roles/${roleId}/anggota`)
  return response.data
}

export async function assignRoleMember(roleId: string, userId: string): Promise<void> {
  await apiClient.post<{ data: { status: string } }>(`/roles/${roleId}/anggota`, {
    user_id: userId,
  })
}

export async function removeRoleMember(roleId: string, userId: string): Promise<void> {
  await apiClient.request<{ data: { status: string } }>(`/roles/${roleId}/anggota/${userId}`, {
    method: 'DELETE',
  })
}

export async function listMenus(): Promise<MenuItem[]> {
  const response = await apiClient.get<{ data: MenuItem[] }>('/menus')
  return response.data
}

export async function updateMenuActive(menuId: string, isActive: boolean): Promise<MenuItem> {
  const response = await apiClient.patch<{ data: MenuItem }>(`/menus/${menuId}`, {
    is_active: isActive,
  })
  return response.data
}
