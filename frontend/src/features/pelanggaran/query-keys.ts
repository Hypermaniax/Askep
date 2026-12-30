export type PelanggaranListKeyParams = {
  user_id?: string
  jenis?: string
  q?: string
  tanggal_dari?: string
  tanggal_sampai?: string
  page: number
  perPage: number
}

export const pelanggaranKeys = {
  all: ['pelanggaran'] as const,
  lists: () => [...pelanggaranKeys.all, 'list'] as const,
  list: (scope: string, mode: 'manager' | 'self', params: PelanggaranListKeyParams) =>
    [...pelanggaranKeys.lists(), scope, mode, params] as const,
  detail: (scope: string, id: string) => [...pelanggaranKeys.all, 'detail', scope, id] as const,
  wargaOptions: (scope: string) => [...pelanggaranKeys.all, 'warga-options', scope] as const,
}
