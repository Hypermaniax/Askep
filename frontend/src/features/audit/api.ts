import { apiClient } from '@/lib/api-client'

export type AuditLog = {
  id: string
  asrama_id: string | null
  asrama_nama: string
  user_id: string | null
  user_nama: string
  aksi: string
  entitas: string
  entitas_id: string | null
  detail: Record<string, unknown> | null
  created_at: string
}

export type AuditLogListMeta = {
  page: number
  page_size: number
  total: number
}

export type AuditLogListResponse = {
  items: AuditLog[]
  meta: AuditLogListMeta
}

export type AuditLogListParams = {
  from?: string
  to?: string
  user_id?: string
  aksi?: string
  entitas?: string
  asrama_id?: string
  page?: number
  page_size?: number
}

export async function listAuditLogs(
  params: AuditLogListParams = {},
): Promise<AuditLogListResponse> {
  const search = new URLSearchParams()
  if (params.from) search.set('from', params.from)
  if (params.to) search.set('to', params.to)
  if (params.user_id) search.set('user_id', params.user_id)
  if (params.aksi) search.set('aksi', params.aksi)
  if (params.entitas) search.set('entitas', params.entitas)
  if (params.asrama_id) search.set('asrama_id', params.asrama_id)
  if (params.page) search.set('page', String(params.page))
  if (params.page_size) search.set('page_size', String(params.page_size))
  const query = search.toString()
  const response = await apiClient.get<{ data: AuditLogListResponse }>(
    `/audit-logs${query ? `?${query}` : ''}`,
  )
  return response.data
}
