import type { WargaListParams } from './api'

export const wargaKeys = {
  all: ['warga'] as const,
  listScope: (scope: string) => [...wargaKeys.all, 'list', scope] as const,
  list: (scope: string, params: WargaListParams) =>
    [...wargaKeys.listScope(scope), params] as const,
  detail: (scope: string, id: string) => [...wargaKeys.all, 'detail', scope, id] as const,
}
