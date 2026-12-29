import type { ReactNode } from 'react'

import { Navigate, Outlet, useLocation } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { NoAccessState } from '@/components/ui/query-states'
import { Spinner } from '@/components/ui/spinner'
import { useAuth } from '@/lib/auth-context'

function AuthLoading() {
  return (
    <div
      className="flex min-h-[40vh] items-center justify-center gap-3 p-6 text-sm text-muted-foreground"
      role="status"
    >
      <Spinner className="size-5" />
      Memeriksa sesi…
    </div>
  )
}

export function RequireAuth() {
  const { user, isLoading, authError, refetchAuth } = useAuth()
  const location = useLocation()

  if (isLoading) return <AuthLoading />

  if (authError && !user) {
    return (
      <div className="mx-auto flex min-h-[40vh] max-w-md flex-col justify-center gap-4 p-6">
        <Alert variant="destructive">
          <AlertTitle>Sesi gagal dimuat</AlertTitle>
          <AlertDescription>Periksa koneksi lalu coba lagi.</AlertDescription>
        </Alert>
        <Button onClick={refetchAuth}>Coba lagi</Button>
      </div>
    )
  }

  if (!user) {
    const from = `${location.pathname}${location.search}`
    return <Navigate to="/login" replace state={{ from }} />
  }

  return <Outlet />
}

export function RequireGuest() {
  const { user, isLoading } = useAuth()
  const location = useLocation()

  if (isLoading) return <AuthLoading />

  if (user) {
    const state = location.state as { from?: string } | null
    const from =
      state?.from &&
      state.from.startsWith('/') &&
      !state.from.startsWith('/login') &&
      !state.from.startsWith('/register')
        ? state.from
        : '/dashboard'
    return <Navigate to={from} replace />
  }

  return <Outlet />
}

export function RequirePermission({
  menuKode,
  children,
}: {
  menuKode: string
  children: ReactNode
}) {
  const { menusLoading, menusError, can, refetchAuth } = useAuth()

  if (menusLoading) {
    return (
      <div
        className="flex min-h-[40vh] items-center justify-center gap-3 p-6 text-sm text-muted-foreground"
        role="status"
      >
        <Spinner className="size-5" />
        Memuat izin…
      </div>
    )
  }

  if (menusError) {
    return (
      <div className="mx-auto flex max-w-md flex-col gap-4">
        <Alert variant="destructive">
          <AlertTitle>Izin gagal dimuat</AlertTitle>
          <AlertDescription>Periksa koneksi lalu coba lagi.</AlertDescription>
        </Alert>
        <Button onClick={refetchAuth}>Coba lagi</Button>
      </div>
    )
  }

  if (!can(menuKode, 'can_view')) {
    return <NoAccessState description="Anda tidak memiliki akses ke halaman ini di asrama aktif." />
  }

  return <>{children}</>
}
