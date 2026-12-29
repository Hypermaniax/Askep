import type { QueryClient } from '@tanstack/react-query'

import { AUTH_SESSION_CLEARED_EVENT, setActiveAsramaId } from '@/lib/api-client'

const ACTIVE_ASRAMA_STORAGE_KEY = 'askep.active-asrama'

export function readStoredActiveAsrama(): string | null {
  if (typeof window === 'undefined') return null
  try {
    return window.localStorage.getItem(ACTIVE_ASRAMA_STORAGE_KEY)
  } catch {
    return null
  }
}

export function storeActiveAsrama(id: string) {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.setItem(ACTIVE_ASRAMA_STORAGE_KEY, id)
  } catch {
    return
  }
}

export function clearStoredActiveAsrama() {
  if (typeof window === 'undefined') return
  try {
    window.localStorage.removeItem(ACTIVE_ASRAMA_STORAGE_KEY)
  } catch {
    return
  }
}

export function clearProtectedQueries(queryClient: QueryClient) {
  queryClient.removeQueries({
    predicate: (query) => {
      const root = query.queryKey[0]
      if (root === 'public') return false
      if (root === 'auth') return query.queryKey[1] === 'menus'
      return true
    },
  })
}

export function clearAuthClientState(queryClient: QueryClient) {
  setActiveAsramaId(null)
  clearStoredActiveAsrama()
  queryClient.removeQueries({ predicate: (query) => query.queryKey[0] !== 'public' })
  queryClient.setQueryData(['auth', 'me'], null)
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new Event(AUTH_SESSION_CLEARED_EVENT))
  }
}
