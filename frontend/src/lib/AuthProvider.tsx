import { useCallback, useEffect, useLayoutEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'

import { useQueryClient } from '@tanstack/react-query'

import { isUnauthorizedError, type MeMenuItem } from '@/features/auth/api'
import {
  useMeAsramasQuery,
  useMeMenusQuery,
  useMeQuery,
} from '@/features/auth/hooks/useAuthQueries'
import { AuthContext, type AuthContextValue, type PermissionAction } from '@/lib/auth-context'
import {
  clearProtectedQueries,
  clearStoredActiveAsrama,
  readStoredActiveAsrama,
  storeActiveAsrama,
} from '@/lib/auth-storage'
import {
  AUTH_SESSION_CLEARED_EVENT,
  AUTH_SESSION_ESTABLISHED_EVENT,
  AUTH_UNAUTHORIZED_EVENT,
  setActiveAsramaId as setApiActiveAsramaId,
} from '@/lib/api-client'

function findMenu(items: MeMenuItem[], kode: string): MeMenuItem | null {
  for (const item of items) {
    if (item.kode === kode) return item
    if (item.children?.length) {
      const found = findMenu(item.children, kode)
      if (found) return found
    }
  }
  return null
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const queryClient = useQueryClient()
  const [selectedAsramaId, setSelectedAsramaId] = useState<string | null>(() =>
    readStoredActiveAsrama(),
  )
  const [sessionCleared, setSessionCleared] = useState(false)

  const meQuery = useMeQuery()
  const hasMe = Boolean(meQuery.data) && !isUnauthorizedError(meQuery.error)
  const asramasQuery = useMeAsramasQuery(hasMe && !isUnauthorizedError(meQuery.error))
  const asramas = useMemo(
    () => (hasMe ? (asramasQuery.data?.asramas ?? []) : []),
    [asramasQuery.data?.asramas, hasMe],
  )
  const isSuperAdmin = hasMe
    ? (asramasQuery.data?.is_super_admin ?? meQuery.data?.is_super_admin ?? false)
    : false

  const activeAsramaId = useMemo(() => {
    if (!hasMe || asramasQuery.isPending) return selectedAsramaId
    if (isSuperAdmin) {
      return selectedAsramaId && asramas.some((item) => item.id === selectedAsramaId)
        ? selectedAsramaId
        : null
    }
    if (asramas.length === 0) return null
    if (selectedAsramaId && asramas.some((item) => item.id === selectedAsramaId)) {
      return selectedAsramaId
    }
    return asramas[0].id
  }, [asramas, asramasQuery.isPending, hasMe, isSuperAdmin, selectedAsramaId])

  useLayoutEffect(() => {
    setApiActiveAsramaId(hasMe ? activeAsramaId : null)
  }, [activeAsramaId, hasMe])

  const asramasReady = hasMe && asramasQuery.isSuccess && !isUnauthorizedError(asramasQuery.error)
  const menusQuery = useMeMenusQuery(asramasReady, activeAsramaId)

  const sessionExpired =
    isUnauthorizedError(meQuery.error) ||
    isUnauthorizedError(asramasQuery.error) ||
    isUnauthorizedError(menusQuery.error)
  const user = sessionCleared || sessionExpired ? null : (meQuery.data ?? null)

  useEffect(() => {
    const handleUnauthorized = () => {
      setSessionCleared(true)
      setSelectedAsramaId(null)
      setApiActiveAsramaId(null)
      clearStoredActiveAsrama()
      clearProtectedQueries(queryClient)
    }
    const handleSessionCleared = () => {
      setSessionCleared(true)
      setSelectedAsramaId(null)
    }
    const handleSessionEstablished = () => {
      setSessionCleared(false)
    }
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, handleUnauthorized)
    window.addEventListener(AUTH_SESSION_CLEARED_EVENT, handleSessionCleared)
    window.addEventListener(AUTH_SESSION_ESTABLISHED_EVENT, handleSessionEstablished)
    return () => {
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, handleUnauthorized)
      window.removeEventListener(AUTH_SESSION_CLEARED_EVENT, handleSessionCleared)
      window.removeEventListener(AUTH_SESSION_ESTABLISHED_EVENT, handleSessionEstablished)
    }
  }, [queryClient])

  const refetchAuth = useCallback(() => {
    setSelectedAsramaId(readStoredActiveAsrama())
    void meQuery.refetch()
    if (asramasReady) void asramasQuery.refetch()
    void menusQuery.refetch()
  }, [asramasQuery, asramasReady, meQuery, menusQuery])

  const selectAsrama = useCallback(
    (id: string | null) => {
      if (!isSuperAdmin && id === null) return
      const next =
        id && asramas.some((item) => item.id === id)
          ? id
          : isSuperAdmin
            ? null
            : (asramas[0]?.id ?? null)
      setApiActiveAsramaId(next)
      setSelectedAsramaId(next)
      if (next) storeActiveAsrama(next)
      else clearStoredActiveAsrama()
      clearProtectedQueries(queryClient)
    },
    [asramas, isSuperAdmin, queryClient],
  )

  const menus = useMemo(
    () => (user && asramasReady ? (menusQuery.data?.menus ?? []) : []),
    [asramasReady, menusQuery.data?.menus, user],
  )
  const menusLoading = Boolean(user) && asramasReady && menusQuery.isPending
  const menusError =
    user && asramasReady && !isUnauthorizedError(menusQuery.error) ? menusQuery.error : null

  const can = useCallback(
    (kode: string, action: PermissionAction = 'can_view') => {
      const menu = findMenu(menus, kode)
      return Boolean(menu?.aksi?.[action])
    },
    [menus],
  )

  const authError =
    !user && meQuery.error && !isUnauthorizedError(meQuery.error) ? meQuery.error : null

  const value = useMemo<AuthContextValue>(
    () => ({
      user,
      isLoading:
        !sessionCleared &&
        (meQuery.isPending || (hasMe && asramasQuery.isPending && !sessionExpired)),
      authError,
      refetchAuth,
      isSuperAdmin: Boolean(user) && isSuperAdmin,
      asramas: user ? asramas : [],
      asramasLoading: Boolean(user) && asramasQuery.isPending,
      asramasError:
        user && !isUnauthorizedError(asramasQuery.error) ? (asramasQuery.error ?? null) : null,
      activeAsramaId: user ? activeAsramaId : null,
      activeAsrama: user ? (asramas.find((item) => item.id === activeAsramaId) ?? null) : null,
      selectAsrama,
      menus,
      menusLoading,
      menusError,
      allAsrama: Boolean(user) && isSuperAdmin && activeAsramaId === null,
      can,
    }),
    [
      activeAsramaId,
      asramas,
      asramasQuery.error,
      asramasQuery.isPending,
      authError,
      can,
      isSuperAdmin,
      menus,
      menusError,
      menusLoading,
      hasMe,
      meQuery.isPending,
      refetchAuth,
      selectAsrama,
      sessionCleared,
      sessionExpired,
      user,
    ],
  )

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
