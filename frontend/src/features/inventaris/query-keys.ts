import type { InventarisListParams } from './api'

export const inventarisKeys = {
  all: ['inventaris'] as const,
  listScope: (scope: string) => [...inventarisKeys.all, 'list', scope] as const,
  list: (scope: string, params: InventarisListParams) =>
    [...inventarisKeys.listScope(scope), params] as const,
  kamarOptions: (scope: string) => [...inventarisKeys.all, 'kamar-options', scope] as const,
}
