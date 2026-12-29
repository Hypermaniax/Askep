import type { KegiatanListParams } from './api'

export const kegiatanKeys = {
  all: ['kegiatan'] as const,
  listScope: (scope: string) => [...kegiatanKeys.all, 'list', scope] as const,
  list: (scope: string, params: KegiatanListParams) =>
    [...kegiatanKeys.listScope(scope), params] as const,
  detail: (scope: string, id: string) => [...kegiatanKeys.all, 'detail', scope, id] as const,
  cover: (scope: string, id: string) => [...kegiatanKeys.all, 'cover', scope, id] as const,
}
