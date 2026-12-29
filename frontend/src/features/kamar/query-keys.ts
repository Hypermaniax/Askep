import type { KamarListParams } from './api'

export const kamarKeys = {
  all: ['kamar'] as const,
  listScope: (scope: string) => [...kamarKeys.all, 'list', scope] as const,
  list: (scope: string, params: KamarListParams) =>
    [...kamarKeys.listScope(scope), params] as const,
  detail: (scope: string, id: string) => [...kamarKeys.all, 'detail', scope, id] as const,
}
