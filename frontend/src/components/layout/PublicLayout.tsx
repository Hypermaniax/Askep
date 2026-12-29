import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'

import { ButtonLink } from '@/components/ui/button-link'
import { PixelHeading } from '@/components/ui/pixel-heading'
import { cn } from '@/lib/utils'
import { useAuth } from '@/lib/auth-context'

const publicNav = [
  { to: '/', label: 'Beranda', end: true },
  { to: '/news', label: 'Berita', end: false },
  { to: '/activities', label: 'Kegiatan', end: false },
]

export function PublicLayout() {
  const { user } = useAuth()
  const location = useLocation()
  const authLinkState = { backgroundLocation: location }

  return (
    <div className="flex min-h-screen flex-col bg-background">
      <a
        href="#konten"
        className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus:rounded-base focus:border-2 focus:border-border focus:bg-secondary focus:px-3 focus:py-2 focus:text-sm focus:font-semibold focus:shadow-shadow"
      >
        Lewati ke konten utama
      </a>
      <header className="sticky top-0 z-40 border-b-2 border-border bg-card shadow-[0_2px_0_#111111]">
        <div className="flex w-full flex-wrap items-center justify-between gap-x-4 gap-y-3 px-4 py-3 sm:px-6 sm:py-4">
          <Link
            to="/"
            className="group flex shrink-0 items-center gap-3 rounded-base outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background"
          >
            <span
              className="grid size-9 shrink-0 grid-cols-2 grid-rows-2 gap-0.5 border-2 border-border bg-secondary p-0.5 shadow-hard-sm"
              aria-hidden="true"
            >
              <span className="border border-border bg-primary" />
              <span className="border border-border bg-card" />
              <span className="border border-border bg-card" />
              <span className="border border-border bg-primary" />
            </span>
            <span className="flex flex-col">
              <PixelHeading as="p" size="sm" className="text-xl leading-none">
                ASKEP
              </PixelHeading>
              <span className="mt-1 hidden text-[10px] font-semibold tracking-[0.12em] text-muted-foreground uppercase sm:block">
                Asrama Kepulauan Riau
              </span>
            </span>
          </Link>

          <nav
            aria-label="Navigasi publik"
            className="order-3 flex w-full items-center gap-1 rounded-base border-2 border-border bg-background p-1 sm:order-none sm:w-auto"
          >
            {publicNav.map((item) => (
              <NavLink
                key={item.to}
                to={item.to}
                end={item.end}
                className={({ isActive }) =>
                  cn(
                    'inline-flex h-8 flex-1 items-center justify-center rounded-base border-2 border-transparent px-3 text-sm font-semibold text-foreground transition-colors duration-150 outline-none hover:bg-accent focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background sm:flex-none',
                    isActive && 'border-border bg-primary text-primary-foreground shadow-hard-sm',
                  )
                }
              >
                {item.label}
              </NavLink>
            ))}
          </nav>

          <div className="flex shrink-0 items-center gap-2">
            {user ? (
              <>
                <ButtonLink variant="neutral" size="sm" to="/profile">
                  Profil
                </ButtonLink>
                <ButtonLink size="sm" to="/dashboard">
                  Ke Dashboard
                </ButtonLink>
              </>
            ) : (
              <>
                <ButtonLink variant="neutral" size="sm" to="/login" state={authLinkState}>
                  Masuk
                </ButtonLink>
                <ButtonLink size="sm" to="/register" state={authLinkState}>
                  Daftar
                </ButtonLink>
              </>
            )}
          </div>
        </div>
      </header>
      <main id="konten" className="w-full flex-1 px-4 py-8 sm:px-6 sm:py-12">
        <Outlet />
      </main>
      <footer className="border-t-2 border-border bg-card">
        <div className="flex w-full flex-col gap-1 px-4 py-5 text-sm text-muted-foreground sm:flex-row sm:items-center sm:justify-between sm:px-6">
          <p>Askep — Manajemen Asrama Kepulauan Riau</p>
          <p>Portal informasi dan manajemen asrama.</p>
        </div>
      </footer>
    </div>
  )
}
