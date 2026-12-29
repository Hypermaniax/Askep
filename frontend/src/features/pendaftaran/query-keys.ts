import type { PendaftaranStatus } from './api'

export type PendaftaranListKeyParams = {
  status: PendaftaranStatus | ''
  page: number
  perPage: number
}

export const pendaftaranKeys = {
  all: ['pendaftaran'] as const,
  saya: () => [...pendaftaranKeys.all, 'saya'] as const,
  listScope: (scope: string) => [...pendaftaranKeys.all, 'list', scope] as const,
  list: (scope: string, params: PendaftaranListKeyParams) =>
    [...pendaftaranKeys.listScope(scope), params] as const,
}
