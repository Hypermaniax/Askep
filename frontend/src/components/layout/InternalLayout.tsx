import { Link, Outlet } from 'react-router-dom'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { Spinner } from '@/components/ui/spinner'
import { ActiveAsramaPicker } from '@/features/auth/components/ActiveAsramaPicker'
import { LogoutButton } from '@/features/auth/components/LogoutButton'
import { useAuth } from '@/lib/auth-context'

import { InternalSidebarNav } from './InternalSidebarNav'

export function InternalLayout() {
  const { user, menus, menusLoading, menusError, refetchAuth } = useAuth()

  return (
    <div className="flex min-h-screen flex-col bg-background md:flex-row">
      <aside className="border-b-2 border-foreground bg-card p-4 md:min-h-screen md:w-64 md:shrink-0 md:overflow-y-auto md:border-r-2 md:border-b-0">
        <div className="flex flex-col gap-5">
          <Link to="/" className="w-fit focus-visible:outline-none">
            <PixelHeading as="p" size="sm" className="text-xl">
              ASKEP
            </PixelHeading>
          </Link>
          {menusLoading ? (
            <div className="flex items-center gap-2 text-xs text-muted-foreground" role="status">
              <Spinner />
              Memuat menu…
            </div>
          ) : menusError ? (
            <Alert variant="destructive">
              <AlertTitle>Menu gagal dimuat</AlertTitle>
              <AlertDescription className="gap-2">
                <Button size="xs" variant="neutral" onClick={refetchAuth}>
                  Coba lagi
                </Button>
              </AlertDescription>
            </Alert>
          ) : (
            <InternalSidebarNav menus={menus} />
          )}
          <p className="hidden text-xs leading-relaxed text-muted-foreground md:block">
            Menu dimuat dari server sesuai peran dan asrama aktif.
          </p>
        </div>
      </aside>
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="flex flex-wrap items-center justify-between gap-3 border-b-2 border-foreground bg-card px-4 py-3 sm:px-6">
          <div className="min-w-0">
            <p className="text-xs text-muted-foreground">Area internal</p>
            <p className="truncate text-sm font-semibold">{user?.nama}</p>
          </div>
          <div className="flex flex-wrap items-center gap-2 sm:gap-3">
            <ActiveAsramaPicker />
            <LogoutButton />
          </div>
        </header>
        <main className="flex-1 px-4 py-6 sm:px-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
