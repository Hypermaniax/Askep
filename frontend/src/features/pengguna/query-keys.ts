import type { PenggunaListParams } from './api'

export const penggunaKeys = {
  all: ['pengguna'] as const,
  lists: () => [...penggunaKeys.all, 'list'] as const,
  list: (scope: string, params: PenggunaListParams) =>
    [...penggunaKeys.lists(), scope, params] as const,
}
