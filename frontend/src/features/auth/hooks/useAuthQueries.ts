import { useQuery } from '@tanstack/react-query'

import { getMe, getMeAsramas, getMeMenus } from '../api'
import { authKeys } from '../query-keys'

export function useMeQuery() {
  return useQuery({
    queryKey: authKeys.me(),
    queryFn: getMe,
    retry: false,
    staleTime: 30_000,
  })
}

export function useMeAsramasQuery(enabled: boolean) {
  return useQuery({
    queryKey: authKeys.asramas(),
    queryFn: getMeAsramas,
    enabled,
    retry: false,
    staleTime: 30_000,
  })
}

export function useMeMenusQuery(enabled: boolean, asramaId: string | null) {
  return useQuery({
    queryKey: authKeys.menus(asramaId),
    queryFn: getMeMenus,
    enabled,
    retry: false,
    staleTime: 30_000,
  })
}
